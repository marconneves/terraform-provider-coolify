package service_env

import (
	"context"
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	coolify_sdk "github.com/marconneves/coolify-sdk-go"
	sdkclient "github.com/marconneves/coolify-sdk-go/client"
	sdkservice "github.com/marconneves/coolify-sdk-go/service"
	configure "github.com/marconneves/terraform-provider-coolify/shared"
)

var _ resource.Resource = &ServiceEnvResource{}
var _ resource.ResourceWithImportState = &ServiceEnvResource{}

func NewServiceEnvResource() resource.Resource {
	return &ServiceEnvResource{}
}

type ServiceEnvResource struct {
	client *coolify_sdk.Sdk
}

func (r *ServiceEnvResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_service_env"
}

func (r *ServiceEnvResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	flag := func(description string) schema.BoolAttribute {
		return schema.BoolAttribute{
			MarkdownDescription: description,
			Optional:            true,
			Computed:            true,
			PlanModifiers:       []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()},
		}
	}

	resp.Schema = schema.Schema{
		MarkdownDescription: "Manage a single environment variable of a Coolify service. Use it to set per-variable flags (`is_literal`, `is_multiline`, `is_shown_once`, ...). For plain `KEY = value` pairs, the `environment_variables` map of `coolify_service` is simpler. Do not manage the same key in both.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				MarkdownDescription: "Environment variable UUID.",
				Computed:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"service_uuid": schema.StringAttribute{
				MarkdownDescription: "UUID of the service this variable belongs to.",
				Required:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"key": schema.StringAttribute{
				MarkdownDescription: "Environment variable name. Changing it replaces the variable.",
				Required:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"value": schema.StringAttribute{
				MarkdownDescription: "Environment variable value.",
				Required:            true,
				Sensitive:           true,
			},
			"is_literal":    flag("Treat the value as a literal (nothing is escaped or interpolated)."),
			"is_multiline":  flag("The value spans multiple lines."),
			"is_shown_once": flag("Lock the value: Coolify hides it in the UI and API responses afterwards. The lock is permanent; the value can still be replaced."),
			"is_runtime":    flag("Available at runtime. Coolify defaults it to `true`."),
			"is_buildtime":  flag("Available at build time. Coolify defaults it to `true`."),
			"comment": schema.StringAttribute{
				MarkdownDescription: "Comment, up to 256 characters.",
				Optional:            true,
			},
			"compose_services": schema.ListAttribute{
				MarkdownDescription: "Compose services that get this variable; empty or unset means all of them. Requires Coolify 4.8+.",
				Optional:            true,
				ElementType:         types.StringType,
			},
		},
	}
}

func (r *ServiceEnvResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	configure.ConfigureClient(ctx, req, &r.client)
}

func boolPointer(b types.Bool) *bool {
	if b.IsNull() || b.IsUnknown() {
		return nil
	}
	return b.ValueBoolPointer()
}

func composeServices(ctx context.Context, l types.List) ([]string, diag.Diagnostics) {
	if l.IsNull() || l.IsUnknown() {
		return nil, nil
	}
	var out []string
	diags := l.ElementsAs(ctx, &out, false)
	return out, diags
}

func (r *ServiceEnvResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data ServiceEnvModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	services, diags := composeServices(ctx, data.ComposeServices)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	body := sdkservice.CreateEnvRequest{
		Key:             data.Key.ValueStringPointer(),
		Value:           data.Value.ValueStringPointer(),
		IsLiteral:       boolPointer(data.IsLiteral),
		IsMultiline:     boolPointer(data.IsMultiline),
		IsShownOnce:     boolPointer(data.IsShownOnce),
		IsRuntime:       boolPointer(data.IsRuntime),
		IsBuildtime:     boolPointer(data.IsBuildtime),
		Comment:         configure.ValueStringPointer(data.Comment),
		ComposeServices: services,
	}

	created, err := r.client.Service.CreateEnv(ctx, data.ServiceUUID.ValueString(), &body)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to create service env, got error: %s", err))
		return
	}
	if created.UUID != nil {
		data.Id = types.StringValue(*created.UUID)
	}

	resp.Diagnostics.Append(r.refreshAfterWrite(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *ServiceEnvResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data ServiceEnvModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	envs, err := r.client.Service.ListEnvs(ctx, data.ServiceUUID.ValueString())
	if sdkclient.IsNotFound(err) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to list envs of service %s: %s", data.ServiceUUID.ValueString(), err))
		return
	}

	env := findEnv(envs, data.Id.ValueString(), data.Key.ValueString())
	if env == nil {
		resp.State.RemoveResource(ctx)
		return
	}
	resp.Diagnostics.Append(mapEnvToModel(ctx, &data, env)...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *ServiceEnvResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state ServiceEnvModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// The PATCH endpoint finds the variable by key and always needs the value.
	body := sdkservice.UpdateEnvRequest{
		Key:         plan.Key.ValueString(),
		Value:       plan.Value.ValueString(),
		IsLiteral:   configure.DiffBool(plan.IsLiteral, state.IsLiteral),
		IsMultiline: configure.DiffBool(plan.IsMultiline, state.IsMultiline),
		IsShownOnce: configure.DiffBool(plan.IsShownOnce, state.IsShownOnce),
		IsRuntime:   configure.DiffBool(plan.IsRuntime, state.IsRuntime),
		IsBuildtime: configure.DiffBool(plan.IsBuildtime, state.IsBuildtime),
		Comment:     configure.DiffString(plan.Comment, state.Comment),
	}
	if plan.Comment.IsNull() && !state.Comment.IsNull() {
		cleared := ""
		body.Comment = &cleared
	}
	if !plan.ComposeServices.Equal(state.ComposeServices) {
		services, diags := composeServices(ctx, plan.ComposeServices)
		resp.Diagnostics.Append(diags...)
		if resp.Diagnostics.HasError() {
			return
		}
		body.ComposeServices = services
	}

	if _, err := r.client.Service.UpdateEnv(ctx, plan.ServiceUUID.ValueString(), &body); err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to update service env, got error: %s", err))
		return
	}

	plan.Id = state.Id
	resp.Diagnostics.Append(r.refreshAfterWrite(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *ServiceEnvResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data ServiceEnvModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() || data.Id.ValueString() == "" {
		return
	}

	_, err := r.client.Service.DeleteEnv(ctx, data.ServiceUUID.ValueString(), data.Id.ValueString())
	if err != nil && !sdkclient.IsNotFound(err) {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to delete service env, got error: %s", err))
	}
}

// ImportState accepts "<service_uuid>/<env_uuid>".
func (r *ServiceEnvResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	parts := strings.Split(req.ID, "/")
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		resp.Diagnostics.AddError("Invalid import ID", fmt.Sprintf("Expected \"<service_uuid>/<env_uuid>\", got %q.", req.ID))
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("service_uuid"), parts[0])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), parts[1])...)
}

// refreshAfterWrite reads the variable back for its UUID and computed flags,
// keeping the planned value, comment and compose services so the state
// matches the plan Terraform applied.
func (r *ServiceEnvResource) refreshAfterWrite(ctx context.Context, data *ServiceEnvModel) diag.Diagnostics {
	var diags diag.Diagnostics
	envs, err := r.client.Service.ListEnvs(ctx, data.ServiceUUID.ValueString())
	if err != nil {
		diags.AddError("Client Error", fmt.Sprintf("Unable to list envs of service %s: %s", data.ServiceUUID.ValueString(), err))
		return diags
	}
	env := findEnv(envs, data.Id.ValueString(), data.Key.ValueString())
	if env == nil {
		diags.AddError("Client Error", fmt.Sprintf("Env %q not found on service %s after the API call.", data.Key.ValueString(), data.ServiceUUID.ValueString()))
		return diags
	}

	value, comment, services := data.Value, data.Comment, data.ComposeServices
	diags.Append(mapEnvToModel(ctx, data, env)...)
	data.Value, data.Comment, data.ComposeServices = value, comment, services
	return diags
}
