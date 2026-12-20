package application_dockerfile

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/marconneves/coolify-sdk-go/application"
	common "github.com/marconneves/terraform-provider-coolify/coolify/application_common"
	configure "github.com/marconneves/terraform-provider-coolify/shared"
)

func (r *ApplicationDockerfileResource) UpdateApplication(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state ApplicationDockerfileModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	uuid := state.Id.ValueString()

	dto := application.UpdateApplicationDTO{
		Dockerfile: configure.DiffBase64String(plan.Dockerfile, state.Dockerfile),
	}
	common.ApplyUpdateDiff(&dto, &plan.AppFields, &state.AppFields)

	if err := r.client.Application.Update(ctx, uuid, &dto); err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to update dockerfile application, got error: %s", err))
		return
	}

	redeploy := plan.RedeployOnUpdate.ValueBool() &&
		(common.RuntimeChanged(&plan.AppFields, &state.AppFields) || common.Changed(plan.Dockerfile, state.Dockerfile))
	deploymentUUID, diags := common.AfterUpdate(ctx, r.client, &plan.AppFields, &state.AppFields, redeploy)
	resp.Diagnostics.Append(diags...)

	if !r.refresh(ctx, uuid, &plan, &resp.Diagnostics) {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	if resp.Diagnostics.HasError() || deploymentUUID == "" {
		return
	}

	if err := common.Await(ctx, r.client, deploymentUUID, plan.Deployment()); err != nil {
		resp.Diagnostics.AddError("Deployment Failed", fmt.Sprintf("Application %s was updated, but its deployment did not succeed: %s", uuid, err))
	}
}
