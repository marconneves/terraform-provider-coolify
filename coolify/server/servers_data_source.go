package server

import (
	"context"
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	coolify_sdk "github.com/marconneves/coolify-sdk-go"
	configure "github.com/marconneves/terraform-provider-coolify/shared"
)

var _ datasource.DataSource = &ServersDataSource{}

func NewServersDataSource() datasource.DataSource {
	return &ServersDataSource{}
}

type ServersDataSource struct {
	client *coolify_sdk.Sdk
}

// ServersDataSourceModel is the state of the coolify_servers data source.
type ServersDataSourceModel struct {
	Servers []ServerItemModel `tfsdk:"servers"`
}

// ServerItemModel is one server of the coolify_servers data source.
type ServerItemModel struct {
	ID            types.String `tfsdk:"id"`
	Name          types.String `tfsdk:"name"`
	Description   types.String `tfsdk:"description"`
	IP            types.String `tfsdk:"ip"`
	Port          types.Int64  `tfsdk:"port"`
	User          types.String `tfsdk:"user"`
	ProxyType     types.String `tfsdk:"proxy_type"`
	IsReachable   types.Bool   `tfsdk:"is_reachable"`
	IsUsable      types.Bool   `tfsdk:"is_usable"`
	IsBuildServer types.Bool   `tfsdk:"is_build_server"`
}

func (d *ServersDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_servers"
}

func (d *ServersDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Lists all servers of the team.",

		Attributes: map[string]schema.Attribute{
			"servers": schema.ListNestedAttribute{
				MarkdownDescription: "The servers",
				Computed:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id":              schema.StringAttribute{MarkdownDescription: "Server UUID", Computed: true},
						"name":            schema.StringAttribute{MarkdownDescription: "Server name", Computed: true},
						"description":     schema.StringAttribute{MarkdownDescription: "Server description", Computed: true},
						"ip":              schema.StringAttribute{MarkdownDescription: "Server IP address", Computed: true},
						"port":            schema.Int64Attribute{MarkdownDescription: "SSH port", Computed: true},
						"user":            schema.StringAttribute{MarkdownDescription: "SSH user", Computed: true},
						"proxy_type":      schema.StringAttribute{MarkdownDescription: "Proxy type: `traefik`, `caddy` or `none` (null when the API does not return it)", Computed: true},
						"is_reachable":    schema.BoolAttribute{MarkdownDescription: "Whether Coolify can reach the server", Computed: true},
						"is_usable":       schema.BoolAttribute{MarkdownDescription: "Whether the server is usable", Computed: true},
						"is_build_server": schema.BoolAttribute{MarkdownDescription: "Whether the server is a build server", Computed: true},
					},
				},
			},
		},
	}
}

func (d *ServersDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	resp.Diagnostics.Append(configure.ConfigureClient(ctx, req, &d.client)...)
}

func (d *ServersDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	servers, err := d.client.Server.ListWithContext(ctx)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to list servers, got error: %s", err))
		return
	}

	data := ServersDataSourceModel{Servers: make([]ServerItemModel, 0, len(*servers))}
	for _, s := range *servers {
		item := ServerItemModel{
			ID:            types.StringValue(s.UUID),
			Name:          types.StringValue(s.Name),
			Description:   types.StringPointerValue(s.Description),
			IP:            types.StringValue(s.IP),
			Port:          types.Int64Value(int64(s.Port)),
			User:          types.StringValue(s.User),
			ProxyType:     types.StringPointerValue(s.ProxyType),
			IsReachable:   types.BoolNull(),
			IsUsable:      types.BoolNull(),
			IsBuildServer: types.BoolNull(),
		}
		if s.ProxyType == nil && s.Proxy != nil && s.Proxy.Type != "" {
			item.ProxyType = types.StringValue(strings.ToLower(s.Proxy.Type))
		}
		if s.Settings != nil {
			item.IsReachable = types.BoolValue(s.Settings.IsReachable)
			item.IsUsable = types.BoolValue(s.Settings.IsUsable)
			item.IsBuildServer = types.BoolValue(s.Settings.IsBuildServer)
		}
		data.Servers = append(data.Servers, item)
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
