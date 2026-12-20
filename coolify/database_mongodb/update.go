package database_mongodb

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/marconneves/coolify-sdk-go/database"
	configure "github.com/marconneves/terraform-provider-coolify/shared"
)

// UpdateMongoDB updates a MongoDB database resource. Only the changed fields are
// sent; the SDK skips the request when nothing changed.
func (r *MongoDBResource) UpdateMongoDB(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan DatabaseMongoDBModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var state DatabaseMongoDBModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	updateDTO := database.UpdateDatabaseDTO{
		Name:              configure.DiffString(plan.Name, state.Name),
		Description:       configure.DiffString(plan.Description, state.Description),
		Image:             configure.DiffString(plan.Image, state.Image),
		IsPublic:          configure.DiffBool(plan.IsPublic, state.IsPublic),
		PublicPort:        configure.DiffInt64(plan.PublicPort, state.PublicPort),
		PublicPortTimeout: configure.DiffInt64(plan.PublicPortTimeout, state.PublicPortTimeout),

		MongoConf:               configure.DiffBase64String(plan.MongoConf, state.MongoConf),
		MongoInitdbRootUsername: configure.DiffString(plan.MongoInitdbRootUsername, state.MongoInitdbRootUsername),
		MongoInitdbRootPassword: configure.DiffString(plan.MongoInitdbRootPassword, state.MongoInitdbRootPassword),
		MongoInitdbDatabase:     configure.DiffString(plan.MongoInitdbDatabase, state.MongoInitdbDatabase),

		LimitsMemory:            configure.DiffString(plan.LimitsMemory, state.LimitsMemory),
		LimitsMemorySwap:        configure.DiffString(plan.LimitsMemorySwap, state.LimitsMemorySwap),
		LimitsMemorySwappiness:  configure.DiffInt64(plan.LimitsMemorySwappiness, state.LimitsMemorySwappiness),
		LimitsMemoryReservation: configure.DiffString(plan.LimitsMemoryReservation, state.LimitsMemoryReservation),
		LimitsCpus:              configure.DiffString(plan.LimitsCPUs, state.LimitsCPUs),
		LimitsCpuset:            configure.DiffString(plan.LimitsCPUSet, state.LimitsCPUSet),
		LimitsCPUShares:         configure.DiffInt64(plan.LimitsCPUShares, state.LimitsCPUShares),
	}

	if err := r.client.Database.Update(ctx, state.Id.ValueString(), &updateDTO); err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to update MongoDB database, got error: %s", err))
		return
	}

	db, err := r.client.Database.Get(ctx, state.Id.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to read MongoDB database after update, got error: %s", err))
		return
	}

	mapMongoDBResourceModel(&plan, db)

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}
