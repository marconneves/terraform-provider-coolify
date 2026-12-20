package service

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
	coolify_sdk "github.com/marconneves/coolify-sdk-go"
	configure "github.com/marconneves/terraform-provider-coolify/shared"
)

var _ datasource.DataSource = &ServiceDataSource{}

func NewServiceDataSource() datasource.DataSource {
	return &ServiceDataSource{}
}

type ServiceDataSource struct {
	client *coolify_sdk.Sdk
}

// ServiceDataSourceModel is the state of the coolify_service data source.
type ServiceDataSourceModel struct {
	Id                            types.String `tfsdk:"id"`
	Name                          types.String `tfsdk:"name"`
	Description                   types.String `tfsdk:"description"`
	ServiceType                   types.String `tfsdk:"service_type"`
	Status                        types.String `tfsdk:"status"`
	ServerID                      types.Int64  `tfsdk:"server_id"`
	EnvironmentID                 types.Int64  `tfsdk:"environment_id"`
	DestinationID                 types.Int64  `tfsdk:"destination_id"`
	DestinationType               types.String `tfsdk:"destination_type"`
	ConnectToDockerNetwork        types.Bool   `tfsdk:"connect_to_docker_network"`
	IsContainerLabelEscapeEnabled types.Bool   `tfsdk:"is_container_label_escape_enabled"`
	DockerComposeRaw              types.String `tfsdk:"docker_compose_raw"`
	Applications                  types.List   `tfsdk:"applications"`
	Databases                     types.List   `tfsdk:"databases"`
}

var subResourceAttrTypes = map[string]attr.Type{
	"uuid":       types.StringType,
	"name":       types.StringType,
	"human_name": types.StringType,
	"fqdn":       types.StringType,
	"status":     types.StringType,
	"image":      types.StringType,
}

func (d *ServiceDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_service"
}

func (d *ServiceDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	subResource := func(kind string) schema.ListNestedAttribute {
		return schema.ListNestedAttribute{
			MarkdownDescription: fmt.Sprintf("%s of the service (containers defined in its compose file).", kind),
			Computed:            true,
			NestedObject: schema.NestedAttributeObject{
				Attributes: map[string]schema.Attribute{
					"uuid":       schema.StringAttribute{MarkdownDescription: "UUID.", Computed: true},
					"name":       schema.StringAttribute{MarkdownDescription: "Name in the compose file.", Computed: true},
					"human_name": schema.StringAttribute{MarkdownDescription: "Display name.", Computed: true},
					"fqdn":       schema.StringAttribute{MarkdownDescription: "Domains (applications only).", Computed: true},
					"status":     schema.StringAttribute{MarkdownDescription: "Status.", Computed: true},
					"image":      schema.StringAttribute{MarkdownDescription: "Docker image.", Computed: true},
				},
			},
		}
	}

	resp.Schema = schema.Schema{
		MarkdownDescription: "Read a Coolify service (one-click or custom Docker Compose) by UUID.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				MarkdownDescription: "Service UUID.",
				Required:            true,
			},
			"name":         schema.StringAttribute{MarkdownDescription: "Service name.", Computed: true},
			"description":  schema.StringAttribute{MarkdownDescription: "Service description.", Computed: true},
			"service_type": schema.StringAttribute{MarkdownDescription: "Service type (the one-click template, when there is one).", Computed: true},
			"status":       schema.StringAttribute{MarkdownDescription: "Service status.", Computed: true},
			"server_id":    schema.Int64Attribute{MarkdownDescription: "Internal ID of the server running the service.", Computed: true},
			"environment_id": schema.Int64Attribute{
				MarkdownDescription: "Internal ID of the environment of the service.",
				Computed:            true,
			},
			"destination_id":   schema.Int64Attribute{MarkdownDescription: "Internal ID of the destination.", Computed: true},
			"destination_type": schema.StringAttribute{MarkdownDescription: "Destination type.", Computed: true},
			"connect_to_docker_network": schema.BoolAttribute{
				MarkdownDescription: "Whether the service is connected to Coolify's predefined Docker network.",
				Computed:            true,
			},
			"is_container_label_escape_enabled": schema.BoolAttribute{
				MarkdownDescription: "Whether special characters in container labels are escaped.",
				Computed:            true,
			},
			"docker_compose_raw": schema.StringAttribute{MarkdownDescription: "Raw Docker Compose file of the service.", Computed: true},
			"applications":       subResource("Applications"),
			"databases":          subResource("Databases"),
		},
	}
}

func (d *ServiceDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	configure.ConfigureClient(ctx, req, &d.client)
}

func (d *ServiceDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data ServiceDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	svc, err := getService(ctx, d.client, data.Id.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to read service %s, got error: %s", data.Id.ValueString(), err))
		return
	}

	data.Name = configure.ValueStringValue(svc.Name, types.StringNull())
	data.Description = nullableString(svc.Description)
	data.ServiceType = configure.ValueStringValue(svc.ServiceType, types.StringNull())
	data.Status = configure.ValueStringValue(svc.Status, types.StringNull())
	data.ServerID = configure.ValueInt64Value(svc.ServerID, types.Int64Null())
	data.EnvironmentID = configure.ValueInt64Value(svc.EnvironmentID, types.Int64Null())
	data.DestinationID = configure.ValueInt64Value(svc.DestinationID, types.Int64Null())
	data.DestinationType = configure.ValueStringValue(svc.DestinationType, types.StringNull())
	data.ConnectToDockerNetwork = configure.ValueBoolValue(svc.ConnectToDockerNetwork, types.BoolNull())
	data.IsContainerLabelEscapeEnabled = configure.ValueBoolValue(svc.IsContainerLabelEscapeEnabled, types.BoolNull())
	data.DockerComposeRaw = configure.Base64String(svc.DockerComposeRaw, types.StringNull())

	var diags diag.Diagnostics
	data.Applications, diags = subResourceList(svc.Applications)
	resp.Diagnostics.Append(diags...)
	data.Databases, diags = subResourceList(svc.Databases)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func subResourceList(items []serviceSubResource) (types.List, diag.Diagnostics) {
	objectType := types.ObjectType{AttrTypes: subResourceAttrTypes}
	values := make([]attr.Value, 0, len(items))
	var diags diag.Diagnostics
	for _, item := range items {
		obj, d := types.ObjectValue(subResourceAttrTypes, map[string]attr.Value{
			"uuid":       configure.ValueStringValue(item.UUID, types.StringNull()),
			"name":       configure.ValueStringValue(item.Name, types.StringNull()),
			"human_name": configure.ValueStringValue(item.HumanName, types.StringNull()),
			"fqdn":       configure.ValueStringValue(item.FQDN, types.StringNull()),
			"status":     configure.ValueStringValue(item.Status, types.StringNull()),
			"image":      configure.ValueStringValue(item.Image, types.StringNull()),
		})
		diags.Append(d...)
		values = append(values, obj)
	}
	list, d := types.ListValue(objectType, values)
	diags.Append(d...)
	return list, diags
}
