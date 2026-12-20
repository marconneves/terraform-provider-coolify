package service

import (
	"context"
	"net/url"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
	coolify_sdk "github.com/marconneves/coolify-sdk-go"
	"github.com/marconneves/coolify-sdk-go/models"
	configure "github.com/marconneves/terraform-provider-coolify/shared"
)

// ServiceModel describes the Terraform resource state of a Coolify service
// (a one-click template or a custom Docker Compose stack).
type ServiceModel struct {
	Id              types.String `tfsdk:"id"`
	Type            types.String `tfsdk:"type"`
	Name            types.String `tfsdk:"name"`
	Description     types.String `tfsdk:"description"`
	ProjectUUID     types.String `tfsdk:"project_uuid"`
	ServerUUID      types.String `tfsdk:"server_uuid"`
	EnvironmentName types.String `tfsdk:"environment_name"`
	EnvironmentUUID types.String `tfsdk:"environment_uuid"`
	DestinationUUID types.String `tfsdk:"destination_uuid"`

	DockerComposeRaw types.String `tfsdk:"docker_compose_raw"`
	Urls             types.Map    `tfsdk:"urls"`

	InstantDeploy                 types.Bool `tfsdk:"instant_deploy"`
	ConnectToDockerNetwork        types.Bool `tfsdk:"connect_to_docker_network"`
	IsContainerLabelEscapeEnabled types.Bool `tfsdk:"is_container_label_escape_enabled"`
	ForceDomainOverride           types.Bool `tfsdk:"force_domain_override"`
	RedeployOnUpdate              types.Bool `tfsdk:"redeploy_on_update"`

	EnvironmentVariables types.Map `tfsdk:"environment_variables"`

	DeleteConfigurations    types.Bool `tfsdk:"delete_configurations"`
	DeleteVolumes           types.Bool `tfsdk:"delete_volumes"`
	DeleteConnectedNetworks types.Bool `tfsdk:"delete_connected_networks"`
	DockerCleanup           types.Bool `tfsdk:"docker_cleanup"`

	ServiceType types.String `tfsdk:"service_type"`
	Status      types.String `tfsdk:"status"`
}

// serviceSubResource is an application or database of a service, as returned
// inside GET /services/{uuid}.
type serviceSubResource struct {
	UUID      *string `json:"uuid,omitempty"`
	Name      *string `json:"name,omitempty"`
	HumanName *string `json:"human_name,omitempty"`
	FQDN      *string `json:"fqdn,omitempty"`
	Status    *string `json:"status,omitempty"`
	Image     *string `json:"image,omitempty"`
}

// serviceDetail is the GET /services/{uuid} response. The SDK's models.Service
// follows the OpenAPI schema, which leaves out fields the API does return
// (status, applications, databases), so the response is decoded here.
type serviceDetail struct {
	models.Service
	Status       *string              `json:"status,omitempty"`
	Applications []serviceSubResource `json:"applications,omitempty"`
	Databases    []serviceSubResource `json:"databases,omitempty"`
}

// getService fetches a service by UUID with the extra fields the SDK model
// does not carry. Errors keep the SDK's *client.APIError so IsNotFound works.
func getService(ctx context.Context, sdk *coolify_sdk.Sdk, uuid string) (*serviceDetail, error) {
	out := new(serviceDetail)
	if err := sdk.Client.Do(ctx, "GET", "services/"+url.PathEscape(uuid), nil, nil, out); err != nil {
		return nil, err
	}
	return out, nil
}

// mapServiceToModel updates the model with the service returned by the API,
// keeping the configured values of write-only fields.
func mapServiceToModel(ctx context.Context, data *ServiceModel, svc *serviceDetail) diag.Diagnostics {
	var diags diag.Diagnostics

	if svc.UUID != nil {
		data.Id = types.StringValue(*svc.UUID)
	}
	data.Name = configure.ValueStringValue(svc.Name, data.Name)
	data.Description = nullableString(svc.Description)
	data.ConnectToDockerNetwork = configure.ValueBoolValue(svc.ConnectToDockerNetwork, data.ConnectToDockerNetwork)
	data.IsContainerLabelEscapeEnabled = configure.ValueBoolValue(svc.IsContainerLabelEscapeEnabled, data.IsContainerLabelEscapeEnabled)
	data.ServiceType = configure.ValueStringValue(svc.ServiceType, types.StringNull())
	data.Status = configure.ValueStringValue(svc.Status, types.StringNull())

	// type is immutable: only fill it when it is unknown (import).
	if data.Type.IsNull() || data.Type.IsUnknown() {
		if svc.ServiceType != nil && *svc.ServiceType != "" && (data.DockerComposeRaw.IsNull() || data.DockerComposeRaw.IsUnknown()) {
			data.Type = types.StringValue(*svc.ServiceType)
		} else {
			data.Type = types.StringNull()
		}
	}

	// docker_compose_raw is mirrored for custom compose services only; a
	// one-click service gets its compose from the template.
	if !data.DockerComposeRaw.IsNull() && !data.DockerComposeRaw.IsUnknown() {
		data.DockerComposeRaw = configure.Base64String(svc.DockerComposeRaw, data.DockerComposeRaw)
	} else if data.Type.IsNull() && svc.DockerComposeRaw != nil && *svc.DockerComposeRaw != "" {
		data.DockerComposeRaw = configure.Base64String(svc.DockerComposeRaw, types.StringNull())
	} else {
		data.DockerComposeRaw = types.StringNull()
	}
	return diags
}

// mapUrlsToModel refreshes the configured `urls` entries from the fqdn of the
// matching service applications. Entries not returned by the API keep their
// configured value.
func mapUrlsToModel(ctx context.Context, data *ServiceModel, apps []serviceSubResource) diag.Diagnostics {
	if data.Urls.IsNull() || data.Urls.IsUnknown() {
		return nil
	}
	current := map[string]string{}
	diags := data.Urls.ElementsAs(ctx, &current, false)
	if diags.HasError() {
		return diags
	}
	for _, app := range apps {
		if app.Name == nil {
			continue
		}
		if _, tracked := current[*app.Name]; !tracked {
			continue
		}
		if app.FQDN == nil {
			current[*app.Name] = ""
			continue
		}
		current[*app.Name] = *app.FQDN
	}
	m, d := types.MapValueFrom(ctx, types.StringType, current)
	diags.Append(d...)
	if !diags.HasError() {
		data.Urls = m
	}
	return diags
}

// mapEnvsToModel mirrors only the keys present in the configured map, leaving
// variables managed elsewhere (coolify_service_env, Coolify defaults) out.
func mapEnvsToModel(ctx context.Context, data *ServiceModel, envs []models.EnvironmentVariable) diag.Diagnostics {
	if data.EnvironmentVariables.IsNull() || data.EnvironmentVariables.IsUnknown() {
		data.EnvironmentVariables = types.MapNull(types.StringType)
		return nil
	}

	configured := map[string]string{}
	diags := data.EnvironmentVariables.ElementsAs(ctx, &configured, false)
	if diags.HasError() {
		return diags
	}

	values := map[string]string{}
	for _, e := range envs {
		if e.Key == nil {
			continue
		}
		previous, tracked := configured[*e.Key]
		if !tracked {
			continue
		}
		if e.Value == nil {
			// Locked (shown once) values are not returned.
			values[*e.Key] = previous
			continue
		}
		values[*e.Key] = *e.Value
	}

	m, d := types.MapValueFrom(ctx, types.StringType, values)
	diags.Append(d...)
	if !diags.HasError() {
		data.EnvironmentVariables = m
	}
	return diags
}

// nullableString maps a nullable API string, treating "" as null.
func nullableString(v *string) types.String {
	if v == nil || *v == "" {
		return types.StringNull()
	}
	return types.StringValue(*v)
}
