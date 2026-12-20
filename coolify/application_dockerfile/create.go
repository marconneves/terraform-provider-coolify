package application_dockerfile

import (
	"context"
	"encoding/base64"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/marconneves/coolify-sdk-go/application"
	common "github.com/marconneves/terraform-provider-coolify/coolify/application_common"
)

func (r *ApplicationDockerfileResource) CreateApplication(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data ApplicationDockerfileModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	request := &application.CreateDockerfileRequest{
		ProjectUUID: data.ProjectUUID.ValueString(),
		ServerUUID:  data.ServerUUID.ValueString(),
		// Coolify only accepts a base64 encoded Dockerfile.
		Dockerfile: base64.StdEncoding.EncodeToString([]byte(data.Dockerfile.ValueString())),
	}
	if err := data.ApplyCreateFields(request); err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to build the create request: %s", err))
		return
	}

	res, err := r.client.Application.CreateDockerfile(ctx, request)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to create dockerfile application, got error: %s", err))
		return
	}
	if res.UUID == nil || *res.UUID == "" {
		resp.Diagnostics.AddError("Client Error", "Coolify did not return the uuid of the new application.")
		return
	}
	uuid := *res.UUID

	deploymentUUID, diags := common.AfterCreate(ctx, r.client, uuid, &data.AppFields)
	resp.Diagnostics.Append(diags...)

	if !r.refresh(ctx, uuid, &data, &resp.Diagnostics) {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
	if resp.Diagnostics.HasError() || deploymentUUID == "" {
		return
	}

	if err := common.Await(ctx, r.client, deploymentUUID, data.Deployment()); err != nil {
		resp.Diagnostics.AddError("Deployment Failed", fmt.Sprintf("Application %s was created, but its deployment did not succeed: %s", uuid, err))
	}
}

// refresh reads the application back into data. It reports false when the
// application could not be read and the state must not be written.
func (r *ApplicationDockerfileResource) refresh(ctx context.Context, uuid string, data *ApplicationDockerfileModel, diags *diag.Diagnostics) bool {
	app, found, d := common.Refresh(ctx, r.client, uuid, &data.AppFields)
	diags.Append(d...)
	if d.HasError() {
		return false
	}
	if !found {
		diags.AddError("Client Error", fmt.Sprintf("Application %s was not found right after being written.", uuid))
		return false
	}
	mapApplicationToModel(data, app)
	return true
}
