package service

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	sdkclient "github.com/marconneves/coolify-sdk-go/client"
	sdkservice "github.com/marconneves/coolify-sdk-go/service"
	configure "github.com/marconneves/terraform-provider-coolify/shared"
)

// runtimeFieldsChanged reports whether a change needs a restart to apply.
// Metadata (name, description) and provider-side toggles do not count.
func runtimeFieldsChanged(plan, state ServiceModel) bool {
	return !plan.DockerComposeRaw.Equal(state.DockerComposeRaw) ||
		!plan.Urls.Equal(state.Urls) ||
		!plan.EnvironmentVariables.Equal(state.EnvironmentVariables) ||
		!plan.ConnectToDockerNetwork.Equal(state.ConnectToDockerNetwork) ||
		!plan.IsContainerLabelEscapeEnabled.Equal(state.IsContainerLabelEscapeEnabled)
}

func (r *ServiceResource) UpdateService(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state ServiceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	uuid := state.Id.ValueString()
	plan.Id = state.Id

	body := sdkservice.UpdateRequest{
		Name:                          configure.DiffString(plan.Name, state.Name),
		Description:                   configure.DiffString(plan.Description, state.Description),
		DockerComposeRaw:              configure.DiffBase64String(plan.DockerComposeRaw, state.DockerComposeRaw),
		ConnectToDockerNetwork:        configure.DiffBool(plan.ConnectToDockerNetwork, state.ConnectToDockerNetwork),
		IsContainerLabelEscapeEnabled: configure.DiffBool(plan.IsContainerLabelEscapeEnabled, state.IsContainerLabelEscapeEnabled),
	}
	if !plan.Urls.Equal(state.Urls) {
		items, diags := urlItems(ctx, plan.Urls)
		resp.Diagnostics.Append(diags...)
		if resp.Diagnostics.HasError() {
			return
		}
		for _, item := range items {
			body.Urls = append(body.Urls, sdkservice.UpdateRequestUrlsItem{Name: item.Name, URL: item.URL})
		}
		if len(body.Urls) > 0 {
			body.ForceDomainOverride = boolPointer(plan.ForceDomainOverride)
		}
	}

	// Coolify answers 400 "Empty JSON." to an empty PATCH.
	empty, err := sdkclient.IsEmptyJSONObject(&body)
	if err != nil {
		resp.Diagnostics.AddError("Internal Error", fmt.Sprintf("Unable to encode the service update: %s", err))
		return
	}
	if !empty {
		if _, err := r.client.Service.Update(ctx, uuid, &body); err != nil {
			resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to update service, got error: %s", err))
			return
		}
	}

	if !plan.EnvironmentVariables.Equal(state.EnvironmentVariables) {
		resp.Diagnostics.Append(syncEnvs(ctx, r.client, uuid, plan.EnvironmentVariables, state.EnvironmentVariables)...)
		if resp.Diagnostics.HasError() {
			return
		}
	}

	if plan.RedeployOnUpdate.ValueBool() && runtimeFieldsChanged(plan, state) {
		if _, err := r.client.Service.Restart(ctx, uuid, nil); err != nil {
			resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Service updated, but the restart failed: %s", err))
			return
		}
	}

	resp.Diagnostics.Append(r.refresh(ctx, &plan, true)...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}
