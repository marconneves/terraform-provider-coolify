package application_git

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/marconneves/coolify-sdk-go/application"
	common "github.com/marconneves/terraform-provider-coolify/coolify/application_common"
	configure "github.com/marconneves/terraform-provider-coolify/shared"
)

// buildFieldsChanged reports whether a git or build setting changed.
func buildFieldsChanged(plan, state *ApplicationGitModel) bool {
	return common.AnyChanged(
		common.Pair{plan.GitRepository, state.GitRepository},
		common.Pair{plan.GitBranch, state.GitBranch},
		common.Pair{plan.GitCommitSHA, state.GitCommitSHA},
		common.Pair{plan.BuildPack, state.BuildPack},
		common.Pair{plan.BaseDirectory, state.BaseDirectory},
		common.Pair{plan.PublishDirectory, state.PublishDirectory},
		common.Pair{plan.InstallCommand, state.InstallCommand},
		common.Pair{plan.BuildCommand, state.BuildCommand},
		common.Pair{plan.StartCommand, state.StartCommand},
		common.Pair{plan.DockerfileLocation, state.DockerfileLocation},
		common.Pair{plan.DockerComposeLocation, state.DockerComposeLocation},
	)
}

func (r *ApplicationGitResource) UpdateApplication(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state ApplicationGitModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	uuid := state.Id.ValueString()

	dto := application.UpdateApplicationDTO{
		GitRepository:         configure.DiffString(plan.GitRepository, state.GitRepository),
		GitBranch:             configure.DiffString(plan.GitBranch, state.GitBranch),
		GitCommitSHA:          configure.DiffString(plan.GitCommitSHA, state.GitCommitSHA),
		BuildPack:             configure.DiffString(plan.BuildPack, state.BuildPack),
		BaseDirectory:         configure.DiffString(plan.BaseDirectory, state.BaseDirectory),
		PublishDirectory:      configure.DiffString(plan.PublishDirectory, state.PublishDirectory),
		InstallCommand:        configure.DiffString(plan.InstallCommand, state.InstallCommand),
		BuildCommand:          configure.DiffString(plan.BuildCommand, state.BuildCommand),
		StartCommand:          configure.DiffString(plan.StartCommand, state.StartCommand),
		DockerfileLocation:    configure.DiffString(plan.DockerfileLocation, state.DockerfileLocation),
		DockerComposeLocation: configure.DiffString(plan.DockerComposeLocation, state.DockerComposeLocation),
		IsAutoDeployEnabled:   configure.DiffBool(plan.IsAutoDeployEnabled, state.IsAutoDeployEnabled),
	}
	common.ApplyUpdateDiff(&dto, &plan.AppFields, &state.AppFields)

	if err := r.client.Application.Update(ctx, uuid, &dto); err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to update git application, got error: %s", err))
		return
	}

	redeploy := plan.RedeployOnUpdate.ValueBool() && (common.RuntimeChanged(&plan.AppFields, &state.AppFields) || buildFieldsChanged(&plan, &state))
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
