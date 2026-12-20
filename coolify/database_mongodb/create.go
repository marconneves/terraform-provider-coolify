package database_mongodb

import (
	"context"
	"fmt"
	"github.com/marconneves/coolify-sdk-go/models"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/marconneves/coolify-sdk-go/database"
	"github.com/marconneves/terraform-provider-coolify/coolify/database_common"
	configure "github.com/marconneves/terraform-provider-coolify/shared"
)

// CreateMongoDB creates a new MongoDB database resource.
func (r *MongoDBResource) CreateMongoDB(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data DatabaseMongoDBModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	createDTO := database.CreateMongoDBRequest{
		ServerUUID:        data.ServerUUID.ValueString(),
		ProjectUUID:       data.ProjectUUID.ValueString(),
		EnvironmentName:   configure.ValueStringPointer(data.EnvironmentName),
		Name:              configure.ValueStringPointer(data.Name),
		Description:       configure.ValueStringPointer(data.Description),
		Image:             configure.ValueStringPointer(data.Image),
		IsPublic:          database_common.BoolPointer(data.IsPublic),
		PublicPort:        configure.Int64ToUintPtr(data.PublicPort),
		PublicPortTimeout: configure.Int64ToUintPtr(data.PublicPortTimeout),
		InstantDeploy:     database_common.BoolPointer(data.InstantDeploy),
		DestinationUUID:   configure.ValueStringPointer(data.DestinationUUID),

		MongoConf:               configure.Base64EncodeString(data.MongoConf),
		MongoInitdbRootUsername: configure.ValueStringPointer(data.MongoInitdbRootUsername),

		LimitsMemory:            configure.ValueStringPointer(data.LimitsMemory),
		LimitsMemorySwap:        configure.ValueStringPointer(data.LimitsMemorySwap),
		LimitsMemorySwappiness:  configure.Int64ToUintPtr(data.LimitsMemorySwappiness),
		LimitsMemoryReservation: configure.ValueStringPointer(data.LimitsMemoryReservation),
		LimitsCPUs:              configure.ValueStringPointer(data.LimitsCPUs),
		LimitsCpuset:            configure.ValueStringPointer(data.LimitsCPUSet),
		LimitsCPUShares:         configure.Int64ToUintPtr(data.LimitsCPUShares),
	}

	// The create endpoint does not take these fields: they are applied with an
	// update right after the creation, and the database is only started after
	// it so that the container starts with them.
	postCreate := database.UpdateDatabaseDTO{
		MongoInitdbRootPassword: configure.ValueStringPointer(data.MongoInitdbRootPassword),
		MongoInitdbDatabase:     configure.ValueStringPointer(data.MongoInitdbDatabase),
	}
	hasPostCreate := postCreate.MongoInitdbRootPassword != nil || postCreate.MongoInitdbDatabase != nil
	startAfterCreate := hasPostCreate && data.InstantDeploy.ValueBool()
	if startAfterCreate {
		createDTO.InstantDeploy = nil
	}

	uuid, err := database_common.CreateDatabase("mongodb", func() (*models.CreatedDatabase, error) {
		return r.client.Database.CreateMongoDB(ctx, &createDTO)
	})
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to create MongoDB database, got error: %s", err))
		return
	}

	if hasPostCreate {
		if err := r.client.Database.Update(ctx, uuid, &postCreate); err != nil {
			resp.Diagnostics.AddError("Client Error", fmt.Sprintf("MongoDB database %s was created but setting its initial values failed, got error: %s", uuid, err))
			resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), uuid)...)
			return
		}
	}
	if startAfterCreate {
		if err := r.client.Database.Start(ctx, uuid); err != nil {
			resp.Diagnostics.AddError("Client Error", fmt.Sprintf("MongoDB database %s was created but starting it failed, got error: %s", uuid, err))
			resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), uuid)...)
			return
		}
	}

	db, err := r.client.Database.Get(ctx, uuid)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to read MongoDB database after creation, got error: %s", err))
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), uuid)...)
		return
	}

	mapMongoDBResourceModel(&data, db)

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
