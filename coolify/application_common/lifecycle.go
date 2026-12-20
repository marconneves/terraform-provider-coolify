package application_common

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	coolify_sdk "github.com/marconneves/coolify-sdk-go"
	"github.com/marconneves/coolify-sdk-go/application"
	sdkclient "github.com/marconneves/coolify-sdk-go/client"
)

// AfterCreate runs the steps that follow the creation of an application:
// the environment_variables map is stored and, when instant_deploy is true,
// the first deployment is started. It returns the deployment uuid.
func AfterCreate(ctx context.Context, sdk *coolify_sdk.Sdk, applicationUUID string, f *AppFields) (string, diag.Diagnostics) {
	var diags diag.Diagnostics
	if !f.EnvironmentVariables.IsNull() && !f.EnvironmentVariables.IsUnknown() && len(f.EnvironmentVariables.Elements()) > 0 {
		diags.Append(SyncEnvs(ctx, sdk, applicationUUID, f.EnvironmentVariables, f.EnvironmentVariables)...)
		if diags.HasError() {
			return "", diags
		}
	}
	if !f.InstantDeploy.ValueBool() {
		return "", diags
	}
	deploymentUUID, err := Start(ctx, sdk, applicationUUID, Deploy)
	if err != nil {
		diags.AddError("Client Error", fmt.Sprintf("Application %s created, but its first deployment could not be started: %s", applicationUUID, err))
	}
	return deploymentUUID, diags
}

// AfterUpdate reconciles environment_variables and, when redeploy is true,
// starts a new deployment. It returns the deployment uuid.
func AfterUpdate(ctx context.Context, sdk *coolify_sdk.Sdk, plan, state *AppFields, redeploy bool) (string, diag.Diagnostics) {
	var diags diag.Diagnostics
	applicationUUID := state.Id.ValueString()
	if !plan.EnvironmentVariables.Equal(state.EnvironmentVariables) {
		diags.Append(SyncEnvs(ctx, sdk, applicationUUID, plan.EnvironmentVariables, state.EnvironmentVariables)...)
		if diags.HasError() {
			return "", diags
		}
	}
	if !redeploy {
		return "", diags
	}
	deploymentUUID, err := Start(ctx, sdk, applicationUUID, Deploy)
	if err != nil {
		diags.AddError("Client Error", fmt.Sprintf("Update succeeded but redeploy failed: %s", err))
	}
	return deploymentUUID, diags
}

// Refresh reads the application and its tracked environment variables into
// f. It returns found=false when the application no longer exists.
func Refresh(ctx context.Context, sdk *coolify_sdk.Sdk, applicationUUID string, f *AppFields) (*application.Application, bool, diag.Diagnostics) {
	var diags diag.Diagnostics
	app, err := sdk.Application.Get(ctx, applicationUUID)
	if sdkclient.IsNotFound(err) {
		return nil, false, diags
	}
	if err != nil {
		diags.AddError("Client Error", fmt.Sprintf("Unable to read application %s, got error: %s", applicationUUID, err))
		return nil, true, diags
	}
	f.MapApplication(app)
	envs, d := ReadEnvs(ctx, sdk, applicationUUID, f.EnvironmentVariables)
	diags.Append(d...)
	f.EnvironmentVariables = envs
	f.SetProviderDefaults()
	return app, true, diags
}
