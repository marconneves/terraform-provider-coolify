package application_common

import (
	"context"
	"fmt"
	"sort"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
	coolify_sdk "github.com/marconneves/coolify-sdk-go"
	"github.com/marconneves/coolify-sdk-go/application"
)

// mapFromTfMap extracts a Go map from a Terraform map of strings.
func mapFromTfMap(ctx context.Context, m types.Map) (map[string]string, diag.Diagnostics) {
	var diags diag.Diagnostics
	out := map[string]string{}
	if m.IsNull() || m.IsUnknown() {
		return out, diags
	}
	diags.Append(m.ElementsAs(ctx, &out, false)...)
	return out, diags
}

// envDTOs converts a map into the bulk payload, sorted by key.
func envDTOs(values map[string]string) []application.EnvDTO {
	keys := make([]string, 0, len(values))
	for k := range values {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	out := make([]application.EnvDTO, 0, len(keys))
	for _, k := range keys {
		out = append(out, application.EnvDTO{Key: k, Value: values[k]})
	}
	return out
}

// SyncEnvs reconciles the environment_variables map with the application:
// every planned key is upserted in bulk and keys that were in the prior state
// but left the plan are deleted. Other variables (managed by
// coolify_application_env or created by Coolify) are left untouched.
func SyncEnvs(ctx context.Context, sdk *coolify_sdk.Sdk, applicationUUID string, plan, state types.Map) diag.Diagnostics {
	planned, diags := mapFromTfMap(ctx, plan)
	if diags.HasError() {
		return diags
	}
	previous, d := mapFromTfMap(ctx, state)
	diags.Append(d...)
	if diags.HasError() {
		return diags
	}

	if len(planned) > 0 {
		if _, err := sdk.Application.UpdateEnvsBulk(ctx, applicationUUID, envDTOs(planned)); err != nil {
			diags.AddError("Client Error", fmt.Sprintf("Unable to bulk update envs of application %s, got error: %s", applicationUUID, err))
			return diags
		}
	}

	removed := []string{}
	for k := range previous {
		if _, kept := planned[k]; !kept {
			removed = append(removed, k)
		}
	}
	if len(removed) == 0 {
		return diags
	}
	sort.Strings(removed)

	current, err := sdk.Application.ListEnvs(ctx, applicationUUID)
	if err != nil {
		diags.AddError("Client Error", fmt.Sprintf("Unable to list envs while reconciling deletes: %s", err))
		return diags
	}
	byKey := map[string]string{}
	for _, e := range *current {
		// Production copy only: the preview copy is removed with it.
		if !e.IsPreview {
			byKey[e.Key] = e.UUID
		}
	}
	for _, k := range removed {
		envUUID, ok := byKey[k]
		if !ok {
			continue
		}
		if err := sdk.Application.DeleteEnv(ctx, applicationUUID, envUUID); err != nil {
			diags.AddError("Client Error", fmt.Sprintf("Unable to delete env %s: %s", k, err))
			return diags
		}
	}
	return diags
}

// ReadEnvs returns the environment_variables map to store in the state. Only
// the keys tracked by the current value are mirrored back, so variables
// managed elsewhere do not show up as drift.
func ReadEnvs(ctx context.Context, sdk *coolify_sdk.Sdk, applicationUUID string, current types.Map) (types.Map, diag.Diagnostics) {
	var diags diag.Diagnostics
	envs, err := sdk.Application.ListEnvs(ctx, applicationUUID)
	if err != nil {
		diags.AddError("Client Error", fmt.Sprintf("Unable to list envs of application %s, got error: %s", applicationUUID, err))
		return current, diags
	}

	if current.IsNull() || current.IsUnknown() {
		return types.MapNull(types.StringType), diags
	}
	tracked := current.Elements()
	values := map[string]string{}
	for _, e := range *envs {
		if _, ok := tracked[e.Key]; ok && !e.IsPreview {
			values[e.Key] = e.Value
		}
	}
	m, d := types.MapValueFrom(ctx, types.StringType, values)
	diags.Append(d...)
	return m, diags
}
