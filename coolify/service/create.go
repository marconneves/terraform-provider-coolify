package service

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	sdkservice "github.com/marconneves/coolify-sdk-go/service"
	configure "github.com/marconneves/terraform-provider-coolify/shared"
)

// boolPointer returns nil for a null or unknown value, so unset optional
// fields are not sent (Coolify 4.7 answers 422 to unknown fields).
func boolPointer(b types.Bool) *bool {
	if b.IsNull() || b.IsUnknown() {
		return nil
	}
	return b.ValueBoolPointer()
}

// CreateService creates the service, upserts its environment variables and,
// when instant_deploy is set together with variables, starts it afterwards so
// the first start already has them.
func (r *ServiceResource) CreateService(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data ServiceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	envs, diags := stringMap(ctx, data.EnvironmentVariables)
	resp.Diagnostics.Append(diags...)
	urls, diags := urlItems(ctx, data.Urls)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	instantDeploy := boolPointer(data.InstantDeploy)
	startAfterEnvs := len(envs) > 0 && data.InstantDeploy.ValueBool()
	if startAfterEnvs {
		instantDeploy = nil
	}

	body := sdkservice.CreateRequest{
		Type:                          configure.ValueStringPointer(data.Type),
		Name:                          configure.ValueStringPointer(data.Name),
		Description:                   configure.ValueStringPointer(data.Description),
		ProjectUUID:                   data.ProjectUUID.ValueString(),
		ServerUUID:                    data.ServerUUID.ValueString(),
		EnvironmentName:               configure.ValueStringPointer(data.EnvironmentName),
		EnvironmentUUID:               configure.ValueStringPointer(data.EnvironmentUUID),
		DestinationUUID:               configure.ValueStringPointer(data.DestinationUUID),
		InstantDeploy:                 instantDeploy,
		DockerComposeRaw:              configure.Base64EncodeString(data.DockerComposeRaw),
		ConnectToDockerNetwork:        boolPointer(data.ConnectToDockerNetwork),
		IsContainerLabelEscapeEnabled: boolPointer(data.IsContainerLabelEscapeEnabled),
		Urls:                          urls,
	}
	if len(urls) > 0 {
		body.ForceDomainOverride = boolPointer(data.ForceDomainOverride)
	}

	created, err := r.client.Service.Create(ctx, &body)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to create service, got error: %s", err))
		return
	}
	if created.UUID == nil || *created.UUID == "" {
		resp.Diagnostics.AddError("Client Error", "Coolify created the service but returned no UUID.")
		return
	}
	data.Id = types.StringValue(*created.UUID)

	if len(envs) > 0 {
		if d := syncEnvs(ctx, r.client, *created.UUID, data.EnvironmentVariables, types.MapNull(types.StringType)); d.HasError() {
			resp.Diagnostics.Append(d...)
			resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Service %s created, but the environment variables were not applied.", *created.UUID))
			r.saveAfterPartialCreate(ctx, resp, data)
			return
		}
	}

	if startAfterEnvs {
		if _, err := r.client.Service.Start(ctx, *created.UUID); err != nil {
			resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Service %s created, but starting it failed: %s", *created.UUID, err))
			r.saveAfterPartialCreate(ctx, resp, data)
			return
		}
	}

	resp.Diagnostics.Append(r.refresh(ctx, &data, true)...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

// saveAfterPartialCreate stores the created service so a failed follow-up
// step does not leak it: the next apply updates it instead of creating another.
func (r *ServiceResource) saveAfterPartialCreate(ctx context.Context, resp *resource.CreateResponse, data ServiceModel) {
	if data.Name.IsUnknown() {
		data.Name = types.StringNull()
	}
	if data.Description.IsUnknown() {
		data.Description = types.StringNull()
	}
	if data.ConnectToDockerNetwork.IsUnknown() {
		data.ConnectToDockerNetwork = types.BoolNull()
	}
	if data.IsContainerLabelEscapeEnabled.IsUnknown() {
		data.IsContainerLabelEscapeEnabled = types.BoolNull()
	}
	data.ServiceType = types.StringNull()
	data.Status = types.StringNull()
	data.EnvironmentVariables = types.MapNull(types.StringType)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

// refresh reads the service and its envs into data. afterWrite keeps the
// planned docker_compose_raw and urls, so the state matches the plan Terraform
// just applied.
func (r *ServiceResource) refresh(ctx context.Context, data *ServiceModel, afterWrite bool) diag.Diagnostics {
	var diags diag.Diagnostics
	svc, err := getService(ctx, r.client, data.Id.ValueString())
	if err != nil {
		diags.AddError("Client Error", fmt.Sprintf("Unable to read service %s, got error: %s", data.Id.ValueString(), err))
		return diags
	}

	plannedCompose := data.DockerComposeRaw
	diags.Append(mapServiceToModel(ctx, data, svc)...)
	if afterWrite {
		data.DockerComposeRaw = plannedCompose
	} else {
		diags.Append(mapUrlsToModel(ctx, data, svc.Applications)...)
	}
	if diags.HasError() {
		return diags
	}

	diags.Append(refreshEnvs(ctx, r.client, data)...)
	return diags
}
