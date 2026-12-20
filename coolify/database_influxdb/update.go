package database_influxdb

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/marconneves/coolify-sdk-go/database"
	configure "github.com/marconneves/terraform-provider-coolify/shared"
)

// UpdateInfluxDB updates a InfluxDB database resource. Only the changed fields are
// sent; the SDK skips the request when nothing changed.
func (r *InfluxDBResource) UpdateInfluxDB(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan DatabaseInfluxDBModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var state DatabaseInfluxDBModel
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

		InfluxdbAdminUser:     configure.DiffString(plan.InfluxdbAdminUser, state.InfluxdbAdminUser),
		InfluxdbAdminPassword: configure.DiffString(plan.InfluxdbAdminPassword, state.InfluxdbAdminPassword),
		InfluxdbAdminToken:    configure.DiffString(plan.InfluxdbAdminToken, state.InfluxdbAdminToken),
		InfluxdbOrg:           configure.DiffString(plan.InfluxdbOrg, state.InfluxdbOrg),
		InfluxdbBucket:        configure.DiffString(plan.InfluxdbBucket, state.InfluxdbBucket),

		LimitsMemory:            configure.DiffString(plan.LimitsMemory, state.LimitsMemory),
		LimitsMemorySwap:        configure.DiffString(plan.LimitsMemorySwap, state.LimitsMemorySwap),
		LimitsMemorySwappiness:  configure.DiffInt64(plan.LimitsMemorySwappiness, state.LimitsMemorySwappiness),
		LimitsMemoryReservation: configure.DiffString(plan.LimitsMemoryReservation, state.LimitsMemoryReservation),
		LimitsCpus:              configure.DiffString(plan.LimitsCPUs, state.LimitsCPUs),
		LimitsCpuset:            configure.DiffString(plan.LimitsCPUSet, state.LimitsCPUSet),
		LimitsCPUShares:         configure.DiffInt64(plan.LimitsCPUShares, state.LimitsCPUShares),
	}

	if err := r.client.Database.Update(ctx, state.Id.ValueString(), &updateDTO); err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to update InfluxDB database, got error: %s", err))
		return
	}

	db, err := r.client.Database.Get(ctx, state.Id.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to read InfluxDB database after update, got error: %s", err))
		return
	}

	mapInfluxDBResourceModel(&plan, db)

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}
