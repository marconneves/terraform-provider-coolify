package service

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	coolify_sdk "github.com/marconneves/coolify-sdk-go"
	configure "github.com/marconneves/terraform-provider-coolify/shared"
)

var _ resource.Resource = &ServiceResource{}
var _ resource.ResourceWithImportState = &ServiceResource{}
var _ resource.ResourceWithValidateConfig = &ServiceResource{}

func NewServiceResource() resource.Resource {
	return &ServiceResource{}
}

type ServiceResource struct {
	client *coolify_sdk.Sdk
}

func (r *ServiceResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_service"
}

// requiresReplaceUnlessImported replaces the resource when the value changes,
// except when the prior state has no value. The API does not return these
// placement fields, so an imported service has them null; filling them in the
// configuration must not destroy it.
func requiresReplaceUnlessImported() planmodifier.String {
	return stringplanmodifier.RequiresReplaceIf(
		func(ctx context.Context, req planmodifier.StringRequest, resp *stringplanmodifier.RequiresReplaceIfFuncResponse) {
			resp.RequiresReplace = !req.StateValue.IsNull()
		},
		"Changing the value replaces the service (except right after an import, when the API did not return it).",
		"Changing the value replaces the service (except right after an import, when the API did not return it).",
	)
}

func (r *ServiceResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	placement := func(description string, required bool) schema.StringAttribute {
		return schema.StringAttribute{
			MarkdownDescription: description,
			Required:            required,
			Optional:            !required,
			PlanModifiers:       []planmodifier.String{requiresReplaceUnlessImported()},
		}
	}

	resp.Schema = schema.Schema{
		MarkdownDescription: "Manage a Coolify service: either a one-click template (`type`, e.g. `plausible`) or a custom Docker Compose stack (`docker_compose_raw`). The `environment_variables` map is upserted through the service env endpoints after creation; variables not listed are left untouched, so single variables can be managed with `coolify_service_env`.",

		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				MarkdownDescription: "Service UUID assigned by Coolify.",
				Computed:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"type": schema.StringAttribute{
				MarkdownDescription: "One-click service type (e.g. `plausible`, `uptime-kuma`, `gitea-with-mysql`). Exactly one of `type` or `docker_compose_raw` must be set. Changing it replaces the service.",
				Optional:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"docker_compose_raw": schema.StringAttribute{
				MarkdownDescription: "Docker Compose file of a custom service, in plain YAML (the provider base64-encodes it for the API). Exactly one of `type` or `docker_compose_raw` must be set.",
				Optional:            true,
			},
			"name": schema.StringAttribute{
				MarkdownDescription: "Service name. Coolify generates one when omitted.",
				Optional:            true,
				Computed:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"description": schema.StringAttribute{
				MarkdownDescription: "Service description.",
				Optional:            true,
				Computed:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"project_uuid":     placement("Coolify project UUID. Changing it replaces the service.", true),
			"server_uuid":      placement("Coolify server UUID. Changing it replaces the service.", true),
			"environment_name": placement("Environment name. Provide either `environment_name` or `environment_uuid`.", false),
			"environment_uuid": placement("Environment UUID. Provide either `environment_name` or `environment_uuid`.", false),
			"destination_uuid": placement("Destination UUID. Required when the server has multiple destinations.", false),

			"urls": schema.MapAttribute{
				MarkdownDescription: "Domains per compose service: the key is the service name in the compose file, the value a comma-separated list of URLs (e.g. `https://analytics.example.com`). Removing an entry does not clear the domain in Coolify; set it to `\"\"` to clear it.",
				Optional:            true,
				ElementType:         types.StringType,
			},
			"force_domain_override": schema.BoolAttribute{
				MarkdownDescription: "Apply `urls` even if Coolify detects that another resource uses the same domain. Sent only with `urls`.",
				Optional:            true,
			},
			"instant_deploy": schema.BoolAttribute{
				MarkdownDescription: "Start the service right after creation. Only used on create.",
				Optional:            true,
			},
			"connect_to_docker_network": schema.BoolAttribute{
				MarkdownDescription: "Connect the service to Coolify's predefined Docker network.",
				Optional:            true,
				Computed:            true,
				PlanModifiers:       []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()},
			},
			"is_container_label_escape_enabled": schema.BoolAttribute{
				MarkdownDescription: "Escape special characters (such as `$`) in container labels. Turn it off to use environment variables inside labels.",
				Optional:            true,
				Computed:            true,
				PlanModifiers:       []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()},
			},
			"redeploy_on_update": schema.BoolAttribute{
				MarkdownDescription: "When `true`, restart the service (`POST /services/{uuid}/restart`) after an update that changed `docker_compose_raw`, `urls`, `environment_variables`, `connect_to_docker_network` or `is_container_label_escape_enabled`. Coolify only stores the configuration on update; without this flag the change applies on the next manual restart.",
				Optional:            true,
			},

			"environment_variables": schema.MapAttribute{
				MarkdownDescription: "Environment variables to upsert in bulk on the service. Variables not listed here are left untouched; removing a key deletes that variable. Values are sensitive.",
				Optional:            true,
				Sensitive:           true,
				ElementType:         types.StringType,
			},

			"delete_configurations": schema.BoolAttribute{
				MarkdownDescription: "On destroy, delete the configuration files of the service. Coolify's default applies when unset.",
				Optional:            true,
			},
			"delete_volumes": schema.BoolAttribute{
				MarkdownDescription: "On destroy, delete the volumes of the service. Coolify's default applies when unset.",
				Optional:            true,
			},
			"delete_connected_networks": schema.BoolAttribute{
				MarkdownDescription: "On destroy, delete the networks connected to the service. Coolify's default applies when unset.",
				Optional:            true,
			},
			"docker_cleanup": schema.BoolAttribute{
				MarkdownDescription: "On destroy, run docker cleanup on the server. Coolify's default applies when unset.",
				Optional:            true,
			},

			"service_type": schema.StringAttribute{
				MarkdownDescription: "Service type reported by Coolify.",
				Computed:            true,
			},
			"status": schema.StringAttribute{
				MarkdownDescription: "Service status reported by Coolify (e.g. `running:healthy`, `exited`).",
				Computed:            true,
			},
		},
	}
}

func (r *ServiceResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var data ServiceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if !data.Type.IsUnknown() && !data.DockerComposeRaw.IsUnknown() {
		hasType := !data.Type.IsNull()
		hasCompose := !data.DockerComposeRaw.IsNull()
		if hasType == hasCompose {
			resp.Diagnostics.AddAttributeError(path.Root("type"), "Invalid service source",
				"Exactly one of `type` (one-click service) or `docker_compose_raw` (custom compose) must be set.")
		}
	}

	if data.EnvironmentName.IsNull() && data.EnvironmentUUID.IsNull() {
		resp.Diagnostics.AddAttributeError(path.Root("environment_name"), "Missing environment",
			"Provide either `environment_name` or `environment_uuid`.")
	}
}

func (r *ServiceResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	configure.ConfigureClient(ctx, req, &r.client)
}

func (r *ServiceResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	r.CreateService(ctx, req, resp)
}

func (r *ServiceResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	r.ReadService(ctx, req, resp)
}

func (r *ServiceResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	r.UpdateService(ctx, req, resp)
}

func (r *ServiceResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	r.DeleteService(ctx, req, resp)
}

func (r *ServiceResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}
