package provider

import (
	"context"
	"os"

	"github.com/marconneves/terraform-provider-coolify/coolify/application_dockerimage"
	"github.com/marconneves/terraform-provider-coolify/coolify/application_env"
	"github.com/marconneves/terraform-provider-coolify/coolify/database_mariadb"
	"github.com/marconneves/terraform-provider-coolify/coolify/database_mysql"
	"github.com/marconneves/terraform-provider-coolify/coolify/database_postgresql"
	"github.com/marconneves/terraform-provider-coolify/coolify/database_redis"
	"github.com/marconneves/terraform-provider-coolify/coolify/private_key"
	"github.com/marconneves/terraform-provider-coolify/coolify/project"
	"github.com/marconneves/terraform-provider-coolify/coolify/project_environment"
	"github.com/marconneves/terraform-provider-coolify/coolify/server"
	"github.com/marconneves/terraform-provider-coolify/coolify/team"
	"github.com/marconneves/terraform-provider-coolify/coolify/team_members"

	coolify_sdk "github.com/marconneves/coolify-sdk-go"
	sdkclient "github.com/marconneves/coolify-sdk-go/client"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// Ensure CoolifyProvider satisfies various provider interfaces.
var _ provider.Provider = &CoolifyProvider{}

// CoolifyProvider defines the provider implementation.
type CoolifyProvider struct {
	version string
}

// CoolifyProviderModel describes the provider data model.
type CoolifyProviderModel struct {
	Address    types.String `tfsdk:"address"`
	Token      types.String `tfsdk:"token"`
	MaxRetries types.Int64  `tfsdk:"max_retries"`
}

const (
	ENV_KEY_ADDRESS = "COOLIFY_ADDRESS"
	ENV_KEY_TOKEN   = "COOLIFY_TOKEN"

	DEFAULT_COOLIFY_ENDPOINT = "https://app.coolify.io"
)

func (p *CoolifyProvider) Metadata(ctx context.Context, req provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "coolify"
	resp.Version = p.version
}

func (p *CoolifyProvider) Schema(ctx context.Context, req provider.SchemaRequest, resp *provider.SchemaResponse) {
	hasEnvToken := os.Getenv(ENV_KEY_TOKEN) != ""
	resp.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"address": schema.StringAttribute{
				MarkdownDescription: "Coolify endpoint. If not set, checks env for `" + ENV_KEY_ADDRESS + "`. Default: `" + DEFAULT_COOLIFY_ENDPOINT + "`.",
				Optional:            true,
			},
			"token": schema.StringAttribute{
				Required:            !hasEnvToken,
				Optional:            hasEnvToken,
				Sensitive:           true,
				MarkdownDescription: "Coolify token. If not set, checks env for `" + ENV_KEY_TOKEN + "`.",
			},
			"max_retries": schema.Int64Attribute{
				Optional: true,
				MarkdownDescription: "How many times a request is retried after a transient failure. Default: `3`; `0` disables retries. " +
					"429 (rate limit) is retried for every request; 502, 503, 504 and network errors only for reads and deletes, " +
					"never for create/update/deploy calls, so nothing is applied twice.",
			},
		},
	}
}

func (p *CoolifyProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	var data CoolifyProviderModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	apiEndpoint := getAPIEndpoint(data.Address)
	apiToken := getAPIToken(data.Token, resp)

	if resp.Diagnostics.HasError() {
		return
	}

	opts := []sdkclient.Option{sdkclient.WithUserAgent("terraform-provider-coolify/" + p.version)}
	if !data.MaxRetries.IsNull() && !data.MaxRetries.IsUnknown() {
		if data.MaxRetries.ValueInt64() < 0 {
			resp.Diagnostics.AddAttributeError(path.Root("max_retries"), "Invalid max_retries", "max_retries must be 0 or greater.")
			return
		}
		policy := sdkclient.DefaultRetryPolicy
		policy.MaxRetries = int(data.MaxRetries.ValueInt64())
		opts = append(opts, sdkclient.WithRetryPolicy(policy))
	}

	client := coolify_sdk.Init(apiEndpoint, apiToken, opts...)
	resp.DataSourceData = client
	resp.ResourceData = client
}

func getAPIEndpoint(address types.String) string {
	if !address.IsNull() && address.ValueString() != "" {
		return address.ValueString()
	}
	if apiEndpointFromEnv, found := os.LookupEnv(ENV_KEY_ADDRESS); found && apiEndpointFromEnv != "" {
		return apiEndpointFromEnv
	}
	return DEFAULT_COOLIFY_ENDPOINT
}

func getAPIToken(token types.String, resp *provider.ConfigureResponse) string {
	if !token.IsNull() && token.ValueString() != "" {
		return token.ValueString()
	}
	if apiTokenFromEnv, found := os.LookupEnv(ENV_KEY_TOKEN); found && apiTokenFromEnv != "" {
		return apiTokenFromEnv
	}
	resp.Diagnostics.AddAttributeError(path.Root("token"), "Failed to configure client", "No token provided")
	return ""
}

func (p *CoolifyProvider) Resources(ctx context.Context) []func() resource.Resource {
	resources := []func() resource.Resource{
		project.NewProjectResource,
		server.NewServerResource,
		database_postgresql.NewPostgresResource,
		database_redis.NewRedisResource,
		database_mysql.NewMySQLResource,
		database_mariadb.NewMariaDBResource,
		application_dockerimage.NewApplicationDockerImageResource,
		application_env.NewApplicationEnvResource,
	}
	for _, group := range [][]func() resource.Resource{applicationResources(), databaseResources(), serviceResources(), infraResources()} {
		resources = append(resources, group...)
	}
	return resources
}

func (p *CoolifyProvider) DataSources(ctx context.Context) []func() datasource.DataSource {
	dataSources := []func() datasource.DataSource{
		team.NewTeamDataSource,
		team_members.NewTeamMembersDataSource,
		project.NewProjectDataSource,
		project_environment.NewEnvironmentDataSource,
		server.NewServerDataSource,
		private_key.NewPrivateKeyDataSource,
		database_postgresql.NewPostgresDataSource,
		database_redis.NewRedisDataSource,
		database_mysql.NewMySQLDataSource,
		database_mariadb.NewMariaDBDataSource,
		application_dockerimage.NewApplicationDockerImageDataSource,
	}
	for _, group := range [][]func() datasource.DataSource{applicationDataSources(), databaseDataSources(), serviceDataSources(), infraDataSources()} {
		dataSources = append(dataSources, group...)
	}
	return dataSources
}

func New(version string) func() provider.Provider {
	return func() provider.Provider {
		return &CoolifyProvider{
			version: version,
		}
	}
}
