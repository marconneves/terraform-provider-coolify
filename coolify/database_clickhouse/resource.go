package database_clickhouse

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	coolify_sdk "github.com/marconneves/coolify-sdk-go"
	"github.com/marconneves/terraform-provider-coolify/coolify/database_common"
	configure "github.com/marconneves/terraform-provider-coolify/shared"
)

var _ resource.Resource = &ClickhouseResource{}
var _ resource.ResourceWithImportState = &ClickhouseResource{}

// NewClickhouseResource creates the coolify_database_clickhouse resource.
func NewClickhouseResource() resource.Resource {
	return &ClickhouseResource{}
}

// ClickhouseResource manages a Coolify ClickHouse database.
type ClickhouseResource struct {
	client *coolify_sdk.Sdk
}

func (r *ClickhouseResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_database_clickhouse"
}

func (r *ClickhouseResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manage Coolify ClickHouse databases.",

		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				MarkdownDescription: "Database UUID",
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"name": schema.StringAttribute{
				MarkdownDescription: "Database name",
				Required:            true,
			},
			"description": schema.StringAttribute{
				MarkdownDescription: "Database description",
				Optional:            true,
				Computed:            true,
			},
			"server_uuid": schema.StringAttribute{
				MarkdownDescription: "UUID of the server. Changing it forces a new database.",
				Required:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"project_uuid": schema.StringAttribute{
				MarkdownDescription: "UUID of the project. Changing it forces a new database.",
				Required:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"environment_name": schema.StringAttribute{
				MarkdownDescription: "Name of the environment. Changing it forces a new database.",
				Required:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"destination_uuid": schema.StringAttribute{
				MarkdownDescription: "UUID of the destination, when the server has more than one. Changing it forces a new database.",
				Optional:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"image": schema.StringAttribute{
				MarkdownDescription: "Docker image of the database",
				Optional:            true,
				Computed:            true,
			},
			"is_public": schema.BoolAttribute{
				MarkdownDescription: "Whether the database is reachable from outside the server",
				Optional:            true,
				Computed:            true,
			},
			"public_port": schema.Int64Attribute{
				MarkdownDescription: "Public port (1024-65535), used when is_public is true",
				Optional:            true,
				Computed:            true,
			},
			"public_port_timeout": schema.Int64Attribute{
				MarkdownDescription: "Proxy timeout of the public port, in seconds",
				Optional:            true,
				Computed:            true,
			},
			"instant_deploy": schema.BoolAttribute{
				MarkdownDescription: "Start the database right after the creation. Only used on create.",
				Optional:            true,
			},

			"clickhouse_admin_user": schema.StringAttribute{
				MarkdownDescription: "ClickHouse admin user",
				Optional:            true,
				Computed:            true,
			},
			"clickhouse_admin_password": schema.StringAttribute{
				MarkdownDescription: "ClickHouse admin password",
				Optional:            true,
				Computed:            true,
				Sensitive:           true,
			},

			"limits_memory": schema.StringAttribute{
				MarkdownDescription: "Memory limit, for example 512M. 0 means no limit.",
				Optional:            true,
				Computed:            true,
			},
			"limits_memory_swap": schema.StringAttribute{
				MarkdownDescription: "Memory swap limit",
				Optional:            true,
				Computed:            true,
			},
			"limits_memory_swappiness": schema.Int64Attribute{
				MarkdownDescription: "Memory swappiness",
				Optional:            true,
				Computed:            true,
			},
			"limits_memory_reservation": schema.StringAttribute{
				MarkdownDescription: "Memory reservation (soft limit)",
				Optional:            true,
				Computed:            true,
			},
			"limits_cpus": schema.StringAttribute{
				MarkdownDescription: "CPUs limit, for example 0.5",
				Optional:            true,
				Computed:            true,
			},
			"limits_cpuset": schema.StringAttribute{
				MarkdownDescription: "CPUs the container may use, for example 0-1",
				Optional:            true,
				Computed:            true,
			},
			"limits_cpu_shares": schema.Int64Attribute{
				MarkdownDescription: "CPU shares (relative weight)",
				Optional:            true,
				Computed:            true,
			},

			"status": schema.StringAttribute{
				MarkdownDescription: "Container status, for example running:healthy or exited:unhealthy",
				Computed:            true,
			},
		},
	}
}

func (r *ClickhouseResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	resp.Diagnostics.Append(configure.ConfigureClient(ctx, req, &r.client)...)
}

func (r *ClickhouseResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	r.CreateClickhouse(ctx, req, resp)
}

func (r *ClickhouseResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	r.ReadClickhouse(ctx, req, resp)
}

func (r *ClickhouseResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	r.UpdateClickhouse(ctx, req, resp)
}

func (r *ClickhouseResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	r.DeleteClickhouse(ctx, req, resp)
}

// ImportState imports a database by its UUID.
func (r *ClickhouseResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	database_common.ImportDatabaseState(ctx, r.client, req, resp)
}
