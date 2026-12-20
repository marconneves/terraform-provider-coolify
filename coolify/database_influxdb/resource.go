package database_influxdb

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

var _ resource.Resource = &InfluxDBResource{}
var _ resource.ResourceWithImportState = &InfluxDBResource{}

// NewInfluxDBResource creates the coolify_database_influxdb resource.
func NewInfluxDBResource() resource.Resource {
	return &InfluxDBResource{}
}

// InfluxDBResource manages a Coolify InfluxDB database.
type InfluxDBResource struct {
	client *coolify_sdk.Sdk
}

func (r *InfluxDBResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_database_influxdb"
}

func (r *InfluxDBResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manage Coolify InfluxDB databases. Requires Coolify 4.8+.",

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

			"influxdb_admin_user": schema.StringAttribute{
				MarkdownDescription: "InfluxDB admin user. Can only change before the first start.",
				Optional:            true,
				Computed:            true,
			},
			"influxdb_admin_password": schema.StringAttribute{
				MarkdownDescription: "InfluxDB admin password. Can only change before the first start.",
				Optional:            true,
				Computed:            true,
				Sensitive:           true,
			},
			"influxdb_admin_token": schema.StringAttribute{
				MarkdownDescription: "InfluxDB admin API token. Can only change before the first start.",
				Optional:            true,
				Computed:            true,
				Sensitive:           true,
			},
			"influxdb_org": schema.StringAttribute{
				MarkdownDescription: "InfluxDB initial organization. Can only change before the first start.",
				Optional:            true,
				Computed:            true,
			},
			"influxdb_bucket": schema.StringAttribute{
				MarkdownDescription: "InfluxDB initial bucket. Can only change before the first start.",
				Optional:            true,
				Computed:            true,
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

func (r *InfluxDBResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	resp.Diagnostics.Append(configure.ConfigureClient(ctx, req, &r.client)...)
}

func (r *InfluxDBResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	r.CreateInfluxDB(ctx, req, resp)
}

func (r *InfluxDBResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	r.ReadInfluxDB(ctx, req, resp)
}

func (r *InfluxDBResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	r.UpdateInfluxDB(ctx, req, resp)
}

func (r *InfluxDBResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	r.DeleteInfluxDB(ctx, req, resp)
}

// ImportState imports a database by its UUID.
func (r *InfluxDBResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	database_common.ImportDatabaseState(ctx, r.client, req, resp)
}
