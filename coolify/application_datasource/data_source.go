// Package application_datasource implements the coolify_application data
// source, which reads any application whatever its build pack.
package application_datasource

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	coolify_sdk "github.com/marconneves/coolify-sdk-go"
	"github.com/marconneves/coolify-sdk-go/application"
	sdkclient "github.com/marconneves/coolify-sdk-go/client"
	configure "github.com/marconneves/terraform-provider-coolify/shared"
)

var _ datasource.DataSource = &ApplicationDataSource{}

func NewApplicationDataSource() datasource.DataSource {
	return &ApplicationDataSource{}
}

type ApplicationDataSource struct {
	client *coolify_sdk.Sdk
}

// ApplicationDataSourceModel mirrors the data source schema.
type ApplicationDataSourceModel struct {
	Id                      types.String `tfsdk:"id"`
	Name                    types.String `tfsdk:"name"`
	Description             types.String `tfsdk:"description"`
	FQDN                    types.String `tfsdk:"fqdn"`
	Status                  types.String `tfsdk:"status"`
	BuildPack               types.String `tfsdk:"build_pack"`
	GitRepository           types.String `tfsdk:"git_repository"`
	GitBranch               types.String `tfsdk:"git_branch"`
	GitCommitSHA            types.String `tfsdk:"git_commit_sha"`
	DockerRegistryImageName types.String `tfsdk:"docker_registry_image_name"`
	DockerRegistryImageTag  types.String `tfsdk:"docker_registry_image_tag"`
	PortsExposes            types.String `tfsdk:"ports_exposes"`
	PortsMappings           types.String `tfsdk:"ports_mappings"`
	BaseDirectory           types.String `tfsdk:"base_directory"`
	PublishDirectory        types.String `tfsdk:"publish_directory"`
	DockerfileLocation      types.String `tfsdk:"dockerfile_location"`
	EnvironmentID           types.Int64  `tfsdk:"environment_id"`
	DestinationID           types.Int64  `tfsdk:"destination_id"`
	HealthCheckEnabled      types.Bool   `tfsdk:"health_check_enabled"`
	HealthCheckPath         types.String `tfsdk:"health_check_path"`
	LimitsMemory            types.String `tfsdk:"limits_memory"`
	LimitsCpus              types.String `tfsdk:"limits_cpus"`
	Replicas                types.Int64  `tfsdk:"replicas"`
	CreatedAt               types.String `tfsdk:"created_at"`
	UpdatedAt               types.String `tfsdk:"updated_at"`
}

func (d *ApplicationDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_application"
}

func computedString(description string) schema.StringAttribute {
	return schema.StringAttribute{MarkdownDescription: description, Computed: true}
}

func (d *ApplicationDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Read any Coolify application by UUID, whatever its build pack (git repository, Dockerfile, Docker image or Docker Compose).",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				MarkdownDescription: "Application UUID.",
				Required:            true,
			},
			"name":                       computedString("Application name."),
			"description":                computedString("Application description."),
			"fqdn":                       computedString("Application URLs, comma-separated."),
			"status":                     computedString("Application status (e.g. `running:healthy`, `exited:unhealthy`)."),
			"build_pack":                 computedString("Build pack: `nixpacks`, `static`, `dockerfile`, `dockercompose` or `dockerimage`."),
			"git_repository":             computedString("Git repository (empty for Dockerfile and Docker image applications)."),
			"git_branch":                 computedString("Git branch."),
			"git_commit_sha":             computedString("Git commit built by Coolify (`HEAD` for the latest commit of the branch)."),
			"docker_registry_image_name": computedString("Docker image name (Docker image applications)."),
			"docker_registry_image_tag":  computedString("Docker image tag (Docker image applications)."),
			"ports_exposes":              computedString("Exposed container ports, comma-separated."),
			"ports_mappings":             computedString("Host-to-container port mappings, comma-separated."),
			"base_directory":             computedString("Base directory of the build."),
			"publish_directory":          computedString("Publish directory of static builds."),
			"dockerfile_location":        computedString("Path of the Dockerfile inside the base directory."),
			"environment_id": schema.Int64Attribute{
				MarkdownDescription: "Numeric ID of the environment the application belongs to (the API does not return the environment UUID).",
				Computed:            true,
			},
			"destination_id": schema.Int64Attribute{
				MarkdownDescription: "Numeric ID of the destination (Docker network) the application runs on.",
				Computed:            true,
			},
			"health_check_enabled": schema.BoolAttribute{
				MarkdownDescription: "Whether the health check is enabled.",
				Computed:            true,
			},
			"health_check_path": computedString("Health check path."),
			"limits_memory":     computedString("Memory limit (`0` means no limit)."),
			"limits_cpus":       computedString("CPU limit (`0` means no limit)."),
			"replicas": schema.Int64Attribute{
				MarkdownDescription: "Number of containers. Null on Coolify versions before 4.8.",
				Computed:            true,
			},
			"created_at": computedString("Creation time."),
			"updated_at": computedString("Last update time."),
		},
	}
}

func (d *ApplicationDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	configure.ConfigureClient(ctx, req, &d.client)
}

func mapApplication(data *ApplicationDataSourceModel, app *application.Application) {
	data.Id = types.StringValue(app.UUID)
	data.Name = types.StringValue(app.Name)
	data.Description = configure.ValueStringValue(app.Description, types.StringNull())
	data.FQDN = configure.ValueStringValue(app.FQDN, types.StringNull())
	data.Status = types.StringValue(app.Status)
	data.BuildPack = types.StringValue(app.BuildPack)
	data.GitRepository = types.StringValue(app.GitRepository)
	data.GitBranch = types.StringValue(app.GitBranch)
	data.GitCommitSHA = types.StringValue(app.GitCommitSHA)
	data.DockerRegistryImageName = configure.ValueStringValue(app.DockerRegistryImageName, types.StringNull())
	data.DockerRegistryImageTag = configure.ValueStringValue(app.DockerRegistryImageTag, types.StringNull())
	data.PortsExposes = types.StringValue(app.PortsExposes)
	data.PortsMappings = configure.ValueStringValue(app.PortsMappings, types.StringNull())
	data.BaseDirectory = types.StringValue(app.BaseDirectory)
	data.PublishDirectory = types.StringValue(app.PublishDirectory)
	data.DockerfileLocation = types.StringValue(app.DockerfileLocation)
	data.EnvironmentID = types.Int64Value(int64(app.EnvironmentID))
	data.DestinationID = types.Int64Value(int64(app.DestinationID))
	data.HealthCheckEnabled = types.BoolValue(app.HealthCheckEnabled)
	data.HealthCheckPath = types.StringValue(app.HealthCheckPath)
	data.LimitsMemory = types.StringValue(app.LimitsMemory)
	data.LimitsCpus = types.StringValue(app.LimitsCpus)
	data.Replicas = configure.ValueInt64Value(app.Replicas, types.Int64Null())
	data.CreatedAt = types.StringValue(app.CreatedAt)
	data.UpdatedAt = types.StringValue(app.UpdatedAt)
}

func (d *ApplicationDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data ApplicationDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	app, err := d.client.Application.Get(ctx, data.Id.ValueString())
	if sdkclient.IsNotFound(err) {
		resp.Diagnostics.AddError("Application Not Found", fmt.Sprintf("No application with UUID %q.", data.Id.ValueString()))
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to read application, got error: %s", err))
		return
	}

	mapApplication(&data, app)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
