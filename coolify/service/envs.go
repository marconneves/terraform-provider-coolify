package service

import (
	"context"
	"fmt"
	"sort"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
	coolify_sdk "github.com/marconneves/coolify-sdk-go"
	sdkservice "github.com/marconneves/coolify-sdk-go/service"
)

// stringMap extracts a Go map from a Terraform map of strings.
func stringMap(ctx context.Context, m types.Map) (map[string]string, diag.Diagnostics) {
	out := map[string]string{}
	if m.IsNull() || m.IsUnknown() {
		return out, nil
	}
	diags := m.ElementsAs(ctx, &out, false)
	return out, diags
}

func sortedKeys(m map[string]string) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// syncEnvs reconciles the environment_variables map with the service:
//   - upserts every planned key in one bulk request;
//   - deletes the keys that were in the previous state but are no longer planned.
//
// Keys outside both maps (managed by coolify_service_env or by Coolify) are
// left untouched.
func syncEnvs(ctx context.Context, sdk *coolify_sdk.Sdk, serviceUUID string, plan, state types.Map) diag.Diagnostics {
	var diags diag.Diagnostics

	planned, d := stringMap(ctx, plan)
	diags.Append(d...)
	previous, d := stringMap(ctx, state)
	diags.Append(d...)
	if diags.HasError() {
		return diags
	}

	if len(planned) > 0 {
		items := make([]sdkservice.UpdateEnvsBulkRequestDataItem, 0, len(planned))
		for _, k := range sortedKeys(planned) {
			key, value := k, planned[k]
			items = append(items, sdkservice.UpdateEnvsBulkRequestDataItem{Key: &key, Value: &value})
		}
		if _, err := sdk.Service.UpdateEnvsBulk(ctx, serviceUUID, &sdkservice.UpdateEnvsBulkRequest{Data: items}); err != nil {
			diags.AddError("Client Error", fmt.Sprintf("Unable to bulk update service envs, got error: %s", err))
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

	current, err := sdk.Service.ListEnvs(ctx, serviceUUID)
	if err != nil {
		diags.AddError("Client Error", fmt.Sprintf("Unable to list service envs while reconciling deletes: %s", err))
		return diags
	}
	byKey := map[string]string{}
	for _, e := range current {
		if e.Key != nil && e.UUID != nil {
			byKey[*e.Key] = *e.UUID
		}
	}
	for _, k := range removed {
		envUUID, ok := byKey[k]
		if !ok {
			continue
		}
		if _, err := sdk.Service.DeleteEnv(ctx, serviceUUID, envUUID); err != nil {
			diags.AddError("Client Error", fmt.Sprintf("Unable to delete service env %s: %s", k, err))
			return diags
		}
	}
	return diags
}

// refreshEnvs lists the service envs and mirrors the configured keys.
func refreshEnvs(ctx context.Context, sdk *coolify_sdk.Sdk, data *ServiceModel) diag.Diagnostics {
	var diags diag.Diagnostics
	if data.EnvironmentVariables.IsNull() || data.EnvironmentVariables.IsUnknown() {
		data.EnvironmentVariables = types.MapNull(types.StringType)
		return diags
	}
	envs, err := sdk.Service.ListEnvs(ctx, data.Id.ValueString())
	if err != nil {
		diags.AddError("Client Error", fmt.Sprintf("Unable to list service envs, got error: %s", err))
		return diags
	}
	diags.Append(mapEnvsToModel(ctx, data, envs)...)
	return diags
}

// urlItems builds the urls payload from the configured map, sorted by name.
func urlItems(ctx context.Context, m types.Map) ([]sdkservice.CreateRequestUrlsItem, diag.Diagnostics) {
	raw, diags := stringMap(ctx, m)
	if diags.HasError() || len(raw) == 0 {
		return nil, diags
	}
	out := make([]sdkservice.CreateRequestUrlsItem, 0, len(raw))
	for _, k := range sortedKeys(raw) {
		name, u := k, raw[k]
		out = append(out, sdkservice.CreateRequestUrlsItem{Name: &name, URL: &u})
	}
	return out, diags
}
