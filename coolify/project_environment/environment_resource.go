package project_environment

import (
	"context"
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	coolify_sdk "github.com/marconneves/coolify-sdk-go"
	sdkclient "github.com/marconneves/coolify-sdk-go/client"
	configure "github.com/marconneves/terraform-provider-coolify/shared"
)

var _ resource.Resource = &EnvironmentResource{}
var _ resource.ResourceWithImportState = &EnvironmentResource{}

func NewEnvironmentResource() resource.Resource {
	return &EnvironmentResource{}
}

type EnvironmentResource struct {
	client *coolify_sdk.Sdk
}

// EnvironmentResourceModel is the state of the coolify_project_environment resource.
type EnvironmentResourceModel struct {
	Id          types.String `tfsdk:"id"`
	ProjectUUID types.String `tfsdk:"project_uuid"`
	Name        types.String `tfsdk:"name"`
	Description types.String `tfsdk:"description"`
}

func (r *EnvironmentResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_project_environment"
}

func (r *EnvironmentResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manage an environment of a Coolify project. Coolify only deletes empty environments: remove the resources of the environment first.",

		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				MarkdownDescription: "Environment UUID",
				Computed:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"project_uuid": schema.StringAttribute{
				MarkdownDescription: "UUID of the project that owns the environment. Changing it creates a new environment.",
				Required:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"name": schema.StringAttribute{
				MarkdownDescription: "Environment name",
				Required:            true,
			},
			"description": schema.StringAttribute{
				MarkdownDescription: "Environment description",
				Optional:            true,
				Computed:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
		},
	}
}

func (r *EnvironmentResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	resp.Diagnostics.Append(configure.ConfigureClient(ctx, req, &r.client)...)
}

func mapEnvironmentResourceModel(data *EnvironmentResourceModel, env *coolify_sdk.EnvironmentData) {
	if env.UUID != "" {
		data.Id = types.StringValue(env.UUID)
	}
	data.Name = types.StringValue(env.Name)
	data.Description = types.StringValue(env.Description)
}

func (r *EnvironmentResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan EnvironmentResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	projectUUID := plan.ProjectUUID.ValueString()

	created, err := r.client.Project.CreateEnvironment(ctx, projectUUID, &coolify_sdk.ProjectCreateEnvironmentRequest{
		Name: plan.Name.ValueStringPointer(),
	})
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to create environment, got error: %s", err))
		return
	}
	if created.UUID == nil || *created.UUID == "" {
		resp.Diagnostics.AddError("Client Error", "Coolify did not return the UUID of the new environment.")
		return
	}
	envUUID := *created.UUID
	plan.Id = types.StringValue(envUUID)
	tflog.Trace(ctx, "Created an environment", map[string]interface{}{"uuid": envUUID})

	// The create endpoint only takes the name: set the description afterwards.
	if description := configure.ValueStringPointer(plan.Description); description != nil && *description != "" {
		if _, err := r.client.Project.UpdateEnvironment(ctx, projectUUID, envUUID, &coolify_sdk.ProjectUpdateEnvironmentRequest{
			Description: description,
		}); err != nil {
			// Save what exists so that the next apply retries the description.
			plan.Description = types.StringNull()
			resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
			resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to set the environment description, got error: %s", err))
			return
		}
	}

	env, err := r.client.Project.EnvironmentWithContext(ctx, projectUUID, envUUID)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to read environment after creation, got error: %s", err))
		return
	}
	mapEnvironmentResourceModel(&plan, env)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *EnvironmentResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state EnvironmentResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	env, err := r.client.Project.EnvironmentWithContext(ctx, state.ProjectUUID.ValueString(), state.Id.ValueString())
	if err != nil {
		if sdkclient.IsNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to read environment, got error: %s", err))
		return
	}
	mapEnvironmentResourceModel(&state, env)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *EnvironmentResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state EnvironmentResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	projectUUID := state.ProjectUUID.ValueString()
	envUUID := state.Id.ValueString()

	body := coolify_sdk.ProjectUpdateEnvironmentRequest{
		Name:        configure.DiffString(plan.Name, state.Name),
		Description: configure.DiffString(plan.Description, state.Description),
	}
	if body.Name != nil || body.Description != nil {
		if _, err := r.client.Project.UpdateEnvironment(ctx, projectUUID, envUUID, &body); err != nil {
			resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to update environment, got error: %s", err))
			return
		}
	}

	env, err := r.client.Project.EnvironmentWithContext(ctx, projectUUID, envUUID)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to read environment after update, got error: %s", err))
		return
	}
	plan.Id = state.Id
	mapEnvironmentResourceModel(&plan, env)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *EnvironmentResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state EnvironmentResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	_, err := r.client.Project.DeleteEnvironment(ctx, state.ProjectUUID.ValueString(), state.Id.ValueString())
	if err != nil && !sdkclient.IsNotFound(err) {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to delete environment (it must be empty), got error: %s", err))
	}
}

// ImportState takes "<project_uuid>/<environment_name_or_uuid>"; Read then
// resolves a name to the environment UUID.
func (r *EnvironmentResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	parts := strings.SplitN(req.ID, "/", 2)
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		resp.Diagnostics.AddError("Invalid Import ID", fmt.Sprintf("Expected \"<project_uuid>/<environment_name_or_uuid>\", got %q.", req.ID))
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("project_uuid"), parts[0])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), parts[1])...)
}
