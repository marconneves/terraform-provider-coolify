package database_influxdb

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	coolify_sdk "github.com/marconneves/coolify-sdk-go"
	configure "github.com/marconneves/terraform-provider-coolify/shared"
)

var _ datasource.DataSource = &InfluxDBDataSource{}

// NewInfluxDBDataSource creates the coolify_database_influxdb data source.
func NewInfluxDBDataSource() datasource.DataSource {
	return &InfluxDBDataSource{}
}

// InfluxDBDataSource reads a Coolify InfluxDB database.
type InfluxDBDataSource struct {
	client *coolify_sdk.Sdk
}

func (d *InfluxDBDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_database_influxdb"
}

func (d *InfluxDBDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Get a Coolify InfluxDB database. Requires Coolify 4.8+.",

		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				MarkdownDescription: "Database UUID",
				Required:            true,
			},
			"name": schema.StringAttribute{
				MarkdownDescription: "Database name",
				Computed:            true,
			},
			"description": schema.StringAttribute{
				MarkdownDescription: "Database description",
				Computed:            true,
			},
			"server_uuid": schema.StringAttribute{
				MarkdownDescription: "UUID of the server (not filled by the data source)",
				Computed:            true,
			},
			"project_uuid": schema.StringAttribute{
				MarkdownDescription: "UUID of the project (not filled by the data source)",
				Computed:            true,
			},
			"environment_name": schema.StringAttribute{
				MarkdownDescription: "Name of the environment (not filled by the data source)",
				Computed:            true,
			},
			"destination_uuid": schema.StringAttribute{
				MarkdownDescription: "UUID of the destination (not filled by the data source)",
				Computed:            true,
			},
			"image": schema.StringAttribute{
				MarkdownDescription: "Docker image of the database",
				Computed:            true,
			},
			"is_public": schema.BoolAttribute{
				MarkdownDescription: "Whether the database is public",
				Computed:            true,
			},
			"public_port": schema.Int64Attribute{
				MarkdownDescription: "Public port",
				Computed:            true,
			},
			"public_port_timeout": schema.Int64Attribute{
				MarkdownDescription: "Proxy timeout of the public port, in seconds",
				Computed:            true,
			},
			"instant_deploy": schema.BoolAttribute{
				MarkdownDescription: "Not used by the data source",
				Computed:            true,
			},
			"influxdb_admin_user": schema.StringAttribute{
				MarkdownDescription: "InfluxDB admin user",
				Computed:            true,
			},
			"influxdb_admin_password": schema.StringAttribute{
				MarkdownDescription: "InfluxDB admin password",
				Computed:            true,
				Sensitive:           true,
			},
			"influxdb_admin_token": schema.StringAttribute{
				MarkdownDescription: "InfluxDB admin API token",
				Computed:            true,
				Sensitive:           true,
			},
			"influxdb_org": schema.StringAttribute{
				MarkdownDescription: "InfluxDB initial organization",
				Computed:            true,
			},
			"influxdb_bucket": schema.StringAttribute{
				MarkdownDescription: "InfluxDB initial bucket",
				Computed:            true,
			},
			"limits_memory": schema.StringAttribute{
				MarkdownDescription: "Memory limit, for example 512M. 0 means no limit.",
				Computed:            true,
			},
			"limits_memory_swap": schema.StringAttribute{
				MarkdownDescription: "Memory swap limit",
				Computed:            true,
			},
			"limits_memory_swappiness": schema.Int64Attribute{
				MarkdownDescription: "Memory swappiness",
				Computed:            true,
			},
			"limits_memory_reservation": schema.StringAttribute{
				MarkdownDescription: "Memory reservation (soft limit)",
				Computed:            true,
			},
			"limits_cpus": schema.StringAttribute{
				MarkdownDescription: "CPUs limit, for example 0.5",
				Computed:            true,
			},
			"limits_cpuset": schema.StringAttribute{
				MarkdownDescription: "CPUs the container may use, for example 0-1",
				Computed:            true,
			},
			"limits_cpu_shares": schema.Int64Attribute{
				MarkdownDescription: "CPU shares (relative weight)",
				Computed:            true,
			},
			"status": schema.StringAttribute{
				MarkdownDescription: "Container status",
				Computed:            true,
			},
		},
	}
}

func (d *InfluxDBDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	resp.Diagnostics.Append(configure.ConfigureClient(ctx, req, &d.client)...)
}

func (d *InfluxDBDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data DatabaseInfluxDBModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	db, err := d.client.Database.Get(ctx, data.Id.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to read InfluxDB database, got error: %s", err))
		return
	}

	mapInfluxDBResourceModel(&data, db)

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
