package application_dockerimage

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/marconneves/coolify-sdk-go/application"
	common "github.com/marconneves/terraform-provider-coolify/coolify/application_common"
	configure "github.com/marconneves/terraform-provider-coolify/shared"
)

// runtimeFieldsChanged reports whether any field that requires the
// container to be redeployed differs between plan and state. Changes to
// metadata-only fields (name, description) and to the provider-side
// attributes (redeploy_on_update, wait_for_deployment, deployment_timeout) do
// not count, and neither do unknown plan values (Optional+Computed attributes
// left unset).
func runtimeFieldsChanged(plan, state ApplicationDockerImageModel) bool {
	return common.AnyChanged(
		common.Pair{plan.DockerRegistryImageName, state.DockerRegistryImageName},
		common.Pair{plan.DockerRegistryImageTag, state.DockerRegistryImageTag},
		common.Pair{plan.EnvironmentVariables, state.EnvironmentVariables},
		common.Pair{plan.PortsExposes, state.PortsExposes},
		common.Pair{plan.PortsMappings, state.PortsMappings},
		common.Pair{plan.Domains, state.Domains},
		common.Pair{plan.IsForceHTTPSEnabled, state.IsForceHTTPSEnabled},
		common.Pair{plan.ConnectToDockerNetwork, state.ConnectToDockerNetwork},
		common.Pair{plan.HealthCheckEnabled, state.HealthCheckEnabled},
		common.Pair{plan.HealthCheckPath, state.HealthCheckPath},
		common.Pair{plan.HealthCheckPort, state.HealthCheckPort},
		common.Pair{plan.HealthCheckHost, state.HealthCheckHost},
		common.Pair{plan.HealthCheckMethod, state.HealthCheckMethod},
		common.Pair{plan.HealthCheckReturnCode, state.HealthCheckReturnCode},
		common.Pair{plan.HealthCheckScheme, state.HealthCheckScheme},
		common.Pair{plan.HealthCheckResponseText, state.HealthCheckResponseText},
		common.Pair{plan.HealthCheckInterval, state.HealthCheckInterval},
		common.Pair{plan.HealthCheckTimeout, state.HealthCheckTimeout},
		common.Pair{plan.HealthCheckRetries, state.HealthCheckRetries},
		common.Pair{plan.HealthCheckStartPeriod, state.HealthCheckStartPeriod},
		common.Pair{plan.LimitsMemory, state.LimitsMemory},
		common.Pair{plan.LimitsMemorySwap, state.LimitsMemorySwap},
		common.Pair{plan.LimitsMemorySwappiness, state.LimitsMemorySwappiness},
		common.Pair{plan.LimitsMemoryReservation, state.LimitsMemoryReservation},
		common.Pair{plan.LimitsCpus, state.LimitsCpus},
		common.Pair{plan.LimitsCpuset, state.LimitsCpuset},
		common.Pair{plan.LimitsCPUShares, state.LimitsCPUShares},
		common.Pair{plan.CustomLabels, state.CustomLabels},
		common.Pair{plan.CustomDockerRunOptions, state.CustomDockerRunOptions},
		common.Pair{plan.Replicas, state.Replicas},
		common.Pair{plan.LoadBalancerStrategy, state.LoadBalancerStrategy},
		common.Pair{plan.IsStickySessionEnabled, state.IsStickySessionEnabled},
		common.Pair{plan.StickySessionCookieName, state.StickySessionCookieName},
		common.Pair{plan.StickySessionMaxAge, state.StickySessionMaxAge},
		common.Pair{plan.IPAllowlist, state.IPAllowlist},
	)
}

func (r *ApplicationDockerImageResource) UpdateApplication(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan ApplicationDockerImageModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var state ApplicationDockerImageModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	updateDTO := application.UpdateApplicationDTO{
		Name:                    configure.DiffString(plan.Name, state.Name),
		Description:             configure.DiffString(plan.Description, state.Description),
		DockerRegistryImageName: configure.DiffString(plan.DockerRegistryImageName, state.DockerRegistryImageName),
		DockerRegistryImageTag:  configure.DiffString(plan.DockerRegistryImageTag, state.DockerRegistryImageTag),
		PortsExposes:            configure.DiffString(plan.PortsExposes, state.PortsExposes),
		PortsMappings:           configure.DiffString(plan.PortsMappings, state.PortsMappings),
		Domains:                 configure.DiffString(plan.Domains, state.Domains),

		HealthCheckEnabled:      configure.DiffBool(plan.HealthCheckEnabled, state.HealthCheckEnabled),
		HealthCheckPath:         configure.DiffString(plan.HealthCheckPath, state.HealthCheckPath),
		HealthCheckPort:         configure.DiffString(plan.HealthCheckPort, state.HealthCheckPort),
		HealthCheckHost:         configure.DiffString(plan.HealthCheckHost, state.HealthCheckHost),
		HealthCheckMethod:       configure.DiffString(plan.HealthCheckMethod, state.HealthCheckMethod),
		HealthCheckReturnCode:   configure.DiffInt64(plan.HealthCheckReturnCode, state.HealthCheckReturnCode),
		HealthCheckScheme:       configure.DiffString(plan.HealthCheckScheme, state.HealthCheckScheme),
		HealthCheckResponseText: configure.DiffString(plan.HealthCheckResponseText, state.HealthCheckResponseText),
		HealthCheckInterval:     configure.DiffInt64(plan.HealthCheckInterval, state.HealthCheckInterval),
		HealthCheckTimeout:      configure.DiffInt64(plan.HealthCheckTimeout, state.HealthCheckTimeout),
		HealthCheckRetries:      configure.DiffInt64(plan.HealthCheckRetries, state.HealthCheckRetries),
		HealthCheckStartPeriod:  configure.DiffInt64(plan.HealthCheckStartPeriod, state.HealthCheckStartPeriod),

		LimitsMemory:            configure.DiffString(plan.LimitsMemory, state.LimitsMemory),
		LimitsMemorySwap:        configure.DiffString(plan.LimitsMemorySwap, state.LimitsMemorySwap),
		LimitsMemorySwappiness:  configure.DiffInt64(plan.LimitsMemorySwappiness, state.LimitsMemorySwappiness),
		LimitsMemoryReservation: configure.DiffString(plan.LimitsMemoryReservation, state.LimitsMemoryReservation),
		LimitsCpus:              configure.DiffString(plan.LimitsCpus, state.LimitsCpus),
		LimitsCpuset:            configure.DiffString(plan.LimitsCpuset, state.LimitsCpuset),
		LimitsCPUShares:         configure.DiffInt64(plan.LimitsCPUShares, state.LimitsCPUShares),

		CustomLabels:           configure.DiffString(plan.CustomLabels, state.CustomLabels),
		CustomDockerRunOptions: configure.DiffString(plan.CustomDockerRunOptions, state.CustomDockerRunOptions),

		IsForceHTTPSEnabled:    configure.DiffBool(plan.IsForceHTTPSEnabled, state.IsForceHTTPSEnabled),
		ConnectToDockerNetwork: configure.DiffBool(plan.ConnectToDockerNetwork, state.ConnectToDockerNetwork),

		// Coolify 4.8 only: sent only when the configured value changes.
		Replicas:                configure.DiffInt64(plan.Replicas, state.Replicas),
		LoadBalancerStrategy:    configure.DiffString(plan.LoadBalancerStrategy, state.LoadBalancerStrategy),
		IsStickySessionEnabled:  configure.DiffBool(plan.IsStickySessionEnabled, state.IsStickySessionEnabled),
		StickySessionCookieName: configure.DiffString(plan.StickySessionCookieName, state.StickySessionCookieName),
		StickySessionMaxAge:     configure.DiffInt64(plan.StickySessionMaxAge, state.StickySessionMaxAge),
		IPAllowlist:             configure.DiffString(plan.IPAllowlist, state.IPAllowlist),
	}

	if err := r.client.Application.Update(ctx, plan.Id.ValueString(), &updateDTO); err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to update docker image application, got error: %s", err))
		return
	}

	if !plan.EnvironmentVariables.Equal(state.EnvironmentVariables) {
		if diags := syncEnvs(ctx, r, plan.Id.ValueString(), plan.EnvironmentVariables, state.EnvironmentVariables); diags != nil {
			resp.Diagnostics.Append(diags...)
			if resp.Diagnostics.HasError() {
				return
			}
		}
	}

	deploymentUUID := ""
	if plan.RedeployOnUpdate.ValueBool() && runtimeFieldsChanged(plan, state) {
		var err error
		deploymentUUID, err = common.Start(ctx, r.client, plan.Id.ValueString(), common.Restart)
		if err != nil {
			resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Update succeeded but redeploy failed: %s", err))
			return
		}
	}

	app, err := r.client.Application.Get(ctx, plan.Id.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to read application after update, got error: %s", err))
		return
	}
	mapApplicationToModel(&plan, app)

	envs, err := r.client.Application.ListEnvs(ctx, plan.Id.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to list envs after update, got error: %s", err))
		return
	}
	resp.Diagnostics.Append(mapEnvsToModel(ctx, &plan, *envs)...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	if resp.Diagnostics.HasError() || deploymentUUID == "" {
		return
	}

	settings := common.DeploymentSettings{Wait: plan.WaitForDeployment, Timeout: plan.DeploymentTimeout}
	if err := common.Await(ctx, r.client, deploymentUUID, settings); err != nil {
		resp.Diagnostics.AddError("Deployment Failed", fmt.Sprintf("Application %s was updated, but its deployment did not succeed: %s", plan.Id.ValueString(), err))
	}
}
