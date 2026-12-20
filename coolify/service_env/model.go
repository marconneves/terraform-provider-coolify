package service_env

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/marconneves/coolify-sdk-go/models"
	configure "github.com/marconneves/terraform-provider-coolify/shared"
)

// ServiceEnvModel describes one environment variable of a Coolify service.
type ServiceEnvModel struct {
	Id              types.String `tfsdk:"id"`
	ServiceUUID     types.String `tfsdk:"service_uuid"`
	Key             types.String `tfsdk:"key"`
	Value           types.String `tfsdk:"value"`
	IsLiteral       types.Bool   `tfsdk:"is_literal"`
	IsMultiline     types.Bool   `tfsdk:"is_multiline"`
	IsShownOnce     types.Bool   `tfsdk:"is_shown_once"`
	IsRuntime       types.Bool   `tfsdk:"is_runtime"`
	IsBuildtime     types.Bool   `tfsdk:"is_buildtime"`
	Comment         types.String `tfsdk:"comment"`
	ComposeServices types.List   `tfsdk:"compose_services"`
}

// mapEnvToModel copies the env returned by the API into the model. A locked
// (shown once) value is not returned, so the known value is kept.
func mapEnvToModel(ctx context.Context, data *ServiceEnvModel, env *models.EnvironmentVariable) diag.Diagnostics {
	var diags diag.Diagnostics

	data.Id = configure.ValueStringValue(env.UUID, data.Id)
	data.Key = configure.ValueStringValue(env.Key, data.Key)
	if env.Value != nil && !(env.IsShownOnce != nil && *env.IsShownOnce && *env.Value == "") {
		data.Value = types.StringValue(*env.Value)
	}
	data.IsLiteral = configure.ValueBoolValue(env.IsLiteral, data.IsLiteral)
	data.IsMultiline = configure.ValueBoolValue(env.IsMultiline, data.IsMultiline)
	data.IsShownOnce = configure.ValueBoolValue(env.IsShownOnce, data.IsShownOnce)
	data.IsRuntime = configure.ValueBoolValue(env.IsRuntime, data.IsRuntime)
	data.IsBuildtime = configure.ValueBoolValue(env.IsBuildtime, data.IsBuildtime)

	if env.Comment != nil && *env.Comment != "" {
		data.Comment = types.StringValue(*env.Comment)
	} else if !data.Comment.IsNull() && data.Comment.ValueString() != "" {
		data.Comment = types.StringNull()
	}

	// compose_services is only returned by Coolify 4.8+; mirror it when the
	// configuration manages it.
	if !data.ComposeServices.IsNull() && !data.ComposeServices.IsUnknown() && env.ComposeServices != nil {
		list, d := types.ListValueFrom(ctx, types.StringType, env.ComposeServices)
		diags.Append(d...)
		if !d.HasError() {
			data.ComposeServices = list
		}
	}
	return diags
}

// findEnv returns the env with the given UUID or, when uuid is empty, key.
func findEnv(envs []models.EnvironmentVariable, uuid, key string) *models.EnvironmentVariable {
	for i := range envs {
		e := &envs[i]
		if uuid != "" && e.UUID != nil && *e.UUID == uuid {
			return e
		}
	}
	if key == "" {
		return nil
	}
	for i := range envs {
		e := &envs[i]
		if e.Key != nil && *e.Key == key {
			return e
		}
	}
	return nil
}
