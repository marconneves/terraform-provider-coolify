package database_influxdb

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

// CreateInfluxDB creates a new InfluxDB database resource.
func (r *InfluxDBResource) CreateInfluxDB(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data DatabaseInfluxDBModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	createDTO := database.CreateInfluxDBRequest{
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

		InfluxdbAdminUser:     configure.ValueStringPointer(data.InfluxdbAdminUser),
		InfluxdbAdminPassword: configure.ValueStringPointer(data.InfluxdbAdminPassword),
		InfluxdbAdminToken:    configure.ValueStringPointer(data.InfluxdbAdminToken),
		InfluxdbOrg:           configure.ValueStringPointer(data.InfluxdbOrg),
		InfluxdbBucket:        configure.ValueStringPointer(data.InfluxdbBucket),

		LimitsMemory:            configure.ValueStringPointer(data.LimitsMemory),
		LimitsMemorySwap:        configure.ValueStringPointer(data.LimitsMemorySwap),
		LimitsMemorySwappiness:  configure.Int64ToUintPtr(data.LimitsMemorySwappiness),
		LimitsMemoryReservation: configure.ValueStringPointer(data.LimitsMemoryReservation),
		LimitsCPUs:              configure.ValueStringPointer(data.LimitsCPUs),
		LimitsCpuset:            configure.ValueStringPointer(data.LimitsCPUSet),
		LimitsCPUShares:         configure.Int64ToUintPtr(data.LimitsCPUShares),
	}

	uuid, err := database_common.CreateDatabase("influxdb", func() (*models.CreatedDatabase, error) {
		return r.client.Database.CreateInfluxDB(ctx, &createDTO)
	})
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to create InfluxDB database, got error: %s", err))
		return
	}

	db, err := r.client.Database.Get(ctx, uuid)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to read InfluxDB database after creation, got error: %s", err))
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), uuid)...)
		return
	}

	mapInfluxDBResourceModel(&data, db)

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
