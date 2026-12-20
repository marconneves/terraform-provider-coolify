package application_common

import (
	"encoding/json"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/marconneves/coolify-sdk-go/application"
	configure "github.com/marconneves/terraform-provider-coolify/shared"
)

// AppFields holds the attributes shared by the applications built by Coolify
// (coolify_application_git and coolify_application_dockerfile). Resource
// models embed it by value.
type AppFields struct {
	Id              types.String `tfsdk:"id"`
	Name            types.String `tfsdk:"name"`
	Description     types.String `tfsdk:"description"`
	ProjectUUID     types.String `tfsdk:"project_uuid"`
	ServerUUID      types.String `tfsdk:"server_uuid"`
	EnvironmentName types.String `tfsdk:"environment_name"`
	EnvironmentUUID types.String `tfsdk:"environment_uuid"`
	DestinationUUID types.String `tfsdk:"destination_uuid"`

	PortsExposes  types.String `tfsdk:"ports_exposes"`
	PortsMappings types.String `tfsdk:"ports_mappings"`
	Domains       types.String `tfsdk:"domains"`

	InstantDeploy          types.Bool   `tfsdk:"instant_deploy"`
	IsForceHTTPSEnabled    types.Bool   `tfsdk:"is_force_https_enabled"`
	ConnectToDockerNetwork types.Bool   `tfsdk:"connect_to_docker_network"`
	RedeployOnUpdate       types.Bool   `tfsdk:"redeploy_on_update"`
	WaitForDeployment      types.Bool   `tfsdk:"wait_for_deployment"`
	DeploymentTimeout      types.String `tfsdk:"deployment_timeout"`

	HealthCheckEnabled      types.Bool   `tfsdk:"health_check_enabled"`
	HealthCheckPath         types.String `tfsdk:"health_check_path"`
	HealthCheckPort         types.String `tfsdk:"health_check_port"`
	HealthCheckHost         types.String `tfsdk:"health_check_host"`
	HealthCheckMethod       types.String `tfsdk:"health_check_method"`
	HealthCheckReturnCode   types.Int64  `tfsdk:"health_check_return_code"`
	HealthCheckScheme       types.String `tfsdk:"health_check_scheme"`
	HealthCheckResponseText types.String `tfsdk:"health_check_response_text"`
	HealthCheckInterval     types.Int64  `tfsdk:"health_check_interval"`
	HealthCheckTimeout      types.Int64  `tfsdk:"health_check_timeout"`
	HealthCheckRetries      types.Int64  `tfsdk:"health_check_retries"`
	HealthCheckStartPeriod  types.Int64  `tfsdk:"health_check_start_period"`

	LimitsMemory            types.String `tfsdk:"limits_memory"`
	LimitsMemorySwap        types.String `tfsdk:"limits_memory_swap"`
	LimitsMemorySwappiness  types.Int64  `tfsdk:"limits_memory_swappiness"`
	LimitsMemoryReservation types.String `tfsdk:"limits_memory_reservation"`
	LimitsCpus              types.String `tfsdk:"limits_cpus"`
	LimitsCpuset            types.String `tfsdk:"limits_cpuset"`
	LimitsCPUShares         types.Int64  `tfsdk:"limits_cpu_shares"`

	CustomLabels             types.String `tfsdk:"custom_labels"`
	CustomDockerRunOptions   types.String `tfsdk:"custom_docker_run_options"`
	CustomDockerBuildOptions types.String `tfsdk:"custom_docker_build_options"`

	Replicas                types.Int64  `tfsdk:"replicas"`
	LoadBalancerStrategy    types.String `tfsdk:"load_balancer_strategy"`
	IsStickySessionEnabled  types.Bool   `tfsdk:"is_sticky_session_enabled"`
	StickySessionCookieName types.String `tfsdk:"sticky_session_cookie_name"`
	StickySessionMaxAge     types.Int64  `tfsdk:"sticky_session_max_age"`
	IPAllowlist             types.String `tfsdk:"ip_allowlist"`

	EnvironmentVariables types.Map `tfsdk:"environment_variables"`

	Status types.String `tfsdk:"status"`
	FQDN   types.String `tfsdk:"fqdn"`
}

// Deployment returns the rollout settings of the resource.
func (f *AppFields) Deployment() DeploymentSettings {
	return DeploymentSettings{Wait: f.WaitForDeployment, Timeout: f.DeploymentTimeout}
}

// SetProviderDefaults fills the provider-only attributes that have a default
// when they are null (after an import or an upgrade of the provider).
func (f *AppFields) SetProviderDefaults() {
	SetDeploymentDefaults(&f.WaitForDeployment, &f.DeploymentTimeout)
}

// SetDeploymentDefaults fills wait_for_deployment and deployment_timeout with
// their defaults when they are null.
func SetDeploymentDefaults(wait *types.Bool, timeout *types.String) {
	if wait.IsNull() || wait.IsUnknown() {
		*wait = types.BoolValue(false)
	}
	if timeout.IsNull() || timeout.IsUnknown() {
		*timeout = types.StringValue(DefaultDeploymentTimeout)
	}
}

// createFields is the part of the create payload shared by every
// application type. Coolify uses the same JSON names in all create endpoints.
// instant_deploy is not sent: the provider deploys after the environment
// variables are in place (see Trigger).
type createFields struct {
	EnvironmentName *string `json:"environment_name,omitempty"`
	EnvironmentUUID *string `json:"environment_uuid,omitempty"`
	DestinationUUID *string `json:"destination_uuid,omitempty"`
	Name            *string `json:"name,omitempty"`
	Description     *string `json:"description,omitempty"`
	PortsExposes    *string `json:"ports_exposes,omitempty"`
	PortsMappings   *string `json:"ports_mappings,omitempty"`
	Domains         *string `json:"domains,omitempty"`

	IsForceHTTPSEnabled    *bool `json:"is_force_https_enabled,omitempty"`
	ConnectToDockerNetwork *bool `json:"connect_to_docker_network,omitempty"`

	HealthCheckEnabled      *bool   `json:"health_check_enabled,omitempty"`
	HealthCheckPath         *string `json:"health_check_path,omitempty"`
	HealthCheckPort         *string `json:"health_check_port,omitempty"`
	HealthCheckHost         *string `json:"health_check_host,omitempty"`
	HealthCheckMethod       *string `json:"health_check_method,omitempty"`
	HealthCheckReturnCode   *int    `json:"health_check_return_code,omitempty"`
	HealthCheckScheme       *string `json:"health_check_scheme,omitempty"`
	HealthCheckResponseText *string `json:"health_check_response_text,omitempty"`
	HealthCheckInterval     *int    `json:"health_check_interval,omitempty"`
	HealthCheckTimeout      *int    `json:"health_check_timeout,omitempty"`
	HealthCheckRetries      *int    `json:"health_check_retries,omitempty"`
	HealthCheckStartPeriod  *int    `json:"health_check_start_period,omitempty"`

	LimitsMemory            *string `json:"limits_memory,omitempty"`
	LimitsMemorySwap        *string `json:"limits_memory_swap,omitempty"`
	LimitsMemorySwappiness  *int    `json:"limits_memory_swappiness,omitempty"`
	LimitsMemoryReservation *string `json:"limits_memory_reservation,omitempty"`
	LimitsCpus              *string `json:"limits_cpus,omitempty"`
	LimitsCpuset            *string `json:"limits_cpuset,omitempty"`
	LimitsCPUShares         *int    `json:"limits_cpu_shares,omitempty"`

	CustomLabels             *string `json:"custom_labels,omitempty"`
	CustomDockerRunOptions   *string `json:"custom_docker_run_options,omitempty"`
	CustomDockerBuildOptions *string `json:"custom_docker_build_options,omitempty"`

	Replicas                *int    `json:"replicas,omitempty"`
	LoadBalancerStrategy    *string `json:"load_balancer_strategy,omitempty"`
	IsStickySessionEnabled  *bool   `json:"is_sticky_session_enabled,omitempty"`
	StickySessionCookieName *string `json:"sticky_session_cookie_name,omitempty"`
	StickySessionMaxAge     *int    `json:"sticky_session_max_age,omitempty"`
	IPAllowlist             *string `json:"ip_allowlist,omitempty"`
}

func boolPtr(v types.Bool) *bool {
	if v.IsNull() || v.IsUnknown() {
		return nil
	}
	b := v.ValueBool()
	return &b
}

func (f *AppFields) createFields() createFields {
	return createFields{
		EnvironmentName: configure.ValueStringPointer(f.EnvironmentName),
		EnvironmentUUID: configure.ValueStringPointer(f.EnvironmentUUID),
		DestinationUUID: configure.ValueStringPointer(f.DestinationUUID),
		Name:            configure.ValueStringPointer(f.Name),
		Description:     configure.ValueStringPointer(f.Description),
		PortsExposes:    configure.ValueStringPointer(f.PortsExposes),
		PortsMappings:   configure.ValueStringPointer(f.PortsMappings),
		Domains:         configure.ValueStringPointer(f.Domains),

		IsForceHTTPSEnabled:    boolPtr(f.IsForceHTTPSEnabled),
		ConnectToDockerNetwork: boolPtr(f.ConnectToDockerNetwork),

		HealthCheckEnabled:      boolPtr(f.HealthCheckEnabled),
		HealthCheckPath:         configure.ValueStringPointer(f.HealthCheckPath),
		HealthCheckPort:         configure.ValueStringPointer(f.HealthCheckPort),
		HealthCheckHost:         configure.ValueStringPointer(f.HealthCheckHost),
		HealthCheckMethod:       configure.ValueStringPointer(f.HealthCheckMethod),
		HealthCheckReturnCode:   configure.Int64ToUintPtr(f.HealthCheckReturnCode),
		HealthCheckScheme:       configure.ValueStringPointer(f.HealthCheckScheme),
		HealthCheckResponseText: configure.ValueStringPointer(f.HealthCheckResponseText),
		HealthCheckInterval:     configure.Int64ToUintPtr(f.HealthCheckInterval),
		HealthCheckTimeout:      configure.Int64ToUintPtr(f.HealthCheckTimeout),
		HealthCheckRetries:      configure.Int64ToUintPtr(f.HealthCheckRetries),
		HealthCheckStartPeriod:  configure.Int64ToUintPtr(f.HealthCheckStartPeriod),

		LimitsMemory:            configure.ValueStringPointer(f.LimitsMemory),
		LimitsMemorySwap:        configure.ValueStringPointer(f.LimitsMemorySwap),
		LimitsMemorySwappiness:  configure.Int64ToUintPtr(f.LimitsMemorySwappiness),
		LimitsMemoryReservation: configure.ValueStringPointer(f.LimitsMemoryReservation),
		LimitsCpus:              configure.ValueStringPointer(f.LimitsCpus),
		LimitsCpuset:            configure.ValueStringPointer(f.LimitsCpuset),
		LimitsCPUShares:         configure.Int64ToUintPtr(f.LimitsCPUShares),

		CustomLabels:             configure.ValueStringPointer(f.CustomLabels),
		CustomDockerRunOptions:   configure.ValueStringPointer(f.CustomDockerRunOptions),
		CustomDockerBuildOptions: configure.ValueStringPointer(f.CustomDockerBuildOptions),

		Replicas:                configure.Int64ToUintPtr(f.Replicas),
		LoadBalancerStrategy:    configure.ValueStringPointer(f.LoadBalancerStrategy),
		IsStickySessionEnabled:  boolPtr(f.IsStickySessionEnabled),
		StickySessionCookieName: configure.ValueStringPointer(f.StickySessionCookieName),
		StickySessionMaxAge:     configure.Int64ToUintPtr(f.StickySessionMaxAge),
		IPAllowlist:             configure.ValueStringPointer(f.IPAllowlist),
	}
}

// ApplyCreateFields copies the shared fields set in the plan into a create
// request of the SDK (CreatePublicRequest, CreateDockerfileRequest, ...).
// Fields left unset by the user are not sent, so attributes that only exist
// in Coolify 4.8 never reach a 4.7 instance unless configured.
func (f *AppFields) ApplyCreateFields(request any) error {
	return MergeJSON(request, f.createFields())
}

// MergeJSON overlays the JSON fields of src on dst (a pointer to a struct).
func MergeJSON(dst any, src any) error {
	base := map[string]any{}
	raw, err := json.Marshal(dst)
	if err != nil {
		return fmt.Errorf("encode request: %w", err)
	}
	if err := json.Unmarshal(raw, &base); err != nil {
		return fmt.Errorf("decode request: %w", err)
	}
	overlay := map[string]any{}
	raw, err = json.Marshal(src)
	if err != nil {
		return fmt.Errorf("encode request: %w", err)
	}
	if err := json.Unmarshal(raw, &overlay); err != nil {
		return fmt.Errorf("decode request: %w", err)
	}
	for k, v := range overlay {
		base[k] = v
	}
	raw, err = json.Marshal(base)
	if err != nil {
		return fmt.Errorf("encode request: %w", err)
	}
	return json.Unmarshal(raw, dst)
}

// ApplyUpdateDiff sets on dto the shared fields that differ between plan and
// state. Unchanged and unset fields stay nil and are not sent.
func ApplyUpdateDiff(dto *application.UpdateApplicationDTO, plan, state *AppFields) {
	dto.Name = configure.DiffString(plan.Name, state.Name)
	dto.Description = configure.DiffString(plan.Description, state.Description)
	dto.PortsExposes = configure.DiffString(plan.PortsExposes, state.PortsExposes)
	dto.PortsMappings = configure.DiffString(plan.PortsMappings, state.PortsMappings)
	dto.Domains = configure.DiffString(plan.Domains, state.Domains)

	dto.IsForceHTTPSEnabled = configure.DiffBool(plan.IsForceHTTPSEnabled, state.IsForceHTTPSEnabled)
	dto.ConnectToDockerNetwork = configure.DiffBool(plan.ConnectToDockerNetwork, state.ConnectToDockerNetwork)

	dto.HealthCheckEnabled = configure.DiffBool(plan.HealthCheckEnabled, state.HealthCheckEnabled)
	dto.HealthCheckPath = configure.DiffString(plan.HealthCheckPath, state.HealthCheckPath)
	dto.HealthCheckPort = configure.DiffString(plan.HealthCheckPort, state.HealthCheckPort)
	dto.HealthCheckHost = configure.DiffString(plan.HealthCheckHost, state.HealthCheckHost)
	dto.HealthCheckMethod = configure.DiffString(plan.HealthCheckMethod, state.HealthCheckMethod)
	dto.HealthCheckReturnCode = configure.DiffInt64(plan.HealthCheckReturnCode, state.HealthCheckReturnCode)
	dto.HealthCheckScheme = configure.DiffString(plan.HealthCheckScheme, state.HealthCheckScheme)
	dto.HealthCheckResponseText = configure.DiffString(plan.HealthCheckResponseText, state.HealthCheckResponseText)
	dto.HealthCheckInterval = configure.DiffInt64(plan.HealthCheckInterval, state.HealthCheckInterval)
	dto.HealthCheckTimeout = configure.DiffInt64(plan.HealthCheckTimeout, state.HealthCheckTimeout)
	dto.HealthCheckRetries = configure.DiffInt64(plan.HealthCheckRetries, state.HealthCheckRetries)
	dto.HealthCheckStartPeriod = configure.DiffInt64(plan.HealthCheckStartPeriod, state.HealthCheckStartPeriod)

	dto.LimitsMemory = configure.DiffString(plan.LimitsMemory, state.LimitsMemory)
	dto.LimitsMemorySwap = configure.DiffString(plan.LimitsMemorySwap, state.LimitsMemorySwap)
	dto.LimitsMemorySwappiness = configure.DiffInt64(plan.LimitsMemorySwappiness, state.LimitsMemorySwappiness)
	dto.LimitsMemoryReservation = configure.DiffString(plan.LimitsMemoryReservation, state.LimitsMemoryReservation)
	dto.LimitsCpus = configure.DiffString(plan.LimitsCpus, state.LimitsCpus)
	dto.LimitsCpuset = configure.DiffString(plan.LimitsCpuset, state.LimitsCpuset)
	dto.LimitsCPUShares = configure.DiffInt64(plan.LimitsCPUShares, state.LimitsCPUShares)

	dto.CustomLabels = configure.DiffString(plan.CustomLabels, state.CustomLabels)
	dto.CustomDockerRunOptions = configure.DiffString(plan.CustomDockerRunOptions, state.CustomDockerRunOptions)
	dto.CustomDockerBuildOptions = configure.DiffString(plan.CustomDockerBuildOptions, state.CustomDockerBuildOptions)

	dto.Replicas = configure.DiffInt64(plan.Replicas, state.Replicas)
	dto.LoadBalancerStrategy = configure.DiffString(plan.LoadBalancerStrategy, state.LoadBalancerStrategy)
	dto.IsStickySessionEnabled = configure.DiffBool(plan.IsStickySessionEnabled, state.IsStickySessionEnabled)
	dto.StickySessionCookieName = configure.DiffString(plan.StickySessionCookieName, state.StickySessionCookieName)
	dto.StickySessionMaxAge = configure.DiffInt64(plan.StickySessionMaxAge, state.StickySessionMaxAge)
	dto.IPAllowlist = configure.DiffString(plan.IPAllowlist, state.IPAllowlist)
}

// Changed reports whether plan holds a new value for an attribute. An unknown
// plan value (an Optional+Computed attribute left unset) is not a change.
func Changed(plan, state attr.Value) bool {
	return !plan.IsUnknown() && !plan.Equal(state)
}

// Pair is a (plan, state) couple of values of the same attribute.
type Pair [2]attr.Value

// AnyChanged reports whether any (plan, state) pair changed.
func AnyChanged(pairs ...Pair) bool {
	for _, p := range pairs {
		if Changed(p[0], p[1]) {
			return true
		}
	}
	return false
}

// RuntimeChanged reports whether a field that only takes effect after a new
// deployment differs between plan and state. name, description and the
// provider-only attributes do not count.
func RuntimeChanged(plan, state *AppFields) bool {
	return AnyChanged(
		Pair{plan.PortsExposes, state.PortsExposes},
		Pair{plan.PortsMappings, state.PortsMappings},
		Pair{plan.Domains, state.Domains},
		Pair{plan.IsForceHTTPSEnabled, state.IsForceHTTPSEnabled},
		Pair{plan.ConnectToDockerNetwork, state.ConnectToDockerNetwork},
		Pair{plan.EnvironmentVariables, state.EnvironmentVariables},
		Pair{plan.HealthCheckEnabled, state.HealthCheckEnabled},
		Pair{plan.HealthCheckPath, state.HealthCheckPath},
		Pair{plan.HealthCheckPort, state.HealthCheckPort},
		Pair{plan.HealthCheckHost, state.HealthCheckHost},
		Pair{plan.HealthCheckMethod, state.HealthCheckMethod},
		Pair{plan.HealthCheckReturnCode, state.HealthCheckReturnCode},
		Pair{plan.HealthCheckScheme, state.HealthCheckScheme},
		Pair{plan.HealthCheckResponseText, state.HealthCheckResponseText},
		Pair{plan.HealthCheckInterval, state.HealthCheckInterval},
		Pair{plan.HealthCheckTimeout, state.HealthCheckTimeout},
		Pair{plan.HealthCheckRetries, state.HealthCheckRetries},
		Pair{plan.HealthCheckStartPeriod, state.HealthCheckStartPeriod},
		Pair{plan.LimitsMemory, state.LimitsMemory},
		Pair{plan.LimitsMemorySwap, state.LimitsMemorySwap},
		Pair{plan.LimitsMemorySwappiness, state.LimitsMemorySwappiness},
		Pair{plan.LimitsMemoryReservation, state.LimitsMemoryReservation},
		Pair{plan.LimitsCpus, state.LimitsCpus},
		Pair{plan.LimitsCpuset, state.LimitsCpuset},
		Pair{plan.LimitsCPUShares, state.LimitsCPUShares},
		Pair{plan.CustomLabels, state.CustomLabels},
		Pair{plan.CustomDockerRunOptions, state.CustomDockerRunOptions},
		Pair{plan.CustomDockerBuildOptions, state.CustomDockerBuildOptions},
		Pair{plan.Replicas, state.Replicas},
		Pair{plan.LoadBalancerStrategy, state.LoadBalancerStrategy},
		Pair{plan.IsStickySessionEnabled, state.IsStickySessionEnabled},
		Pair{plan.StickySessionCookieName, state.StickySessionCookieName},
		Pair{plan.StickySessionMaxAge, state.StickySessionMaxAge},
		Pair{plan.IPAllowlist, state.IPAllowlist},
	)
}

// MapApplication copies the application returned by the API into the shared
// fields, keeping the plan value of fields the API does not return.
func (f *AppFields) MapApplication(app *application.Application) {
	f.Id = types.StringValue(app.UUID)
	f.Name = types.StringValue(app.Name)
	f.Description = configure.ValueStringValue(app.Description, f.Description)
	f.PortsExposes = types.StringValue(app.PortsExposes)
	f.PortsMappings = configure.ValueStringValue(app.PortsMappings, f.PortsMappings)
	f.Domains = configure.ValueStringValue(app.FQDN, f.Domains)

	f.HealthCheckEnabled = types.BoolValue(app.HealthCheckEnabled)
	f.HealthCheckPath = types.StringValue(app.HealthCheckPath)
	f.HealthCheckPort = configure.ValueStringValue(app.HealthCheckPort, f.HealthCheckPort)
	f.HealthCheckHost = configure.ValueStringValue(app.HealthCheckHost, f.HealthCheckHost)
	f.HealthCheckMethod = types.StringValue(app.HealthCheckMethod)
	f.HealthCheckReturnCode = types.Int64Value(int64(app.HealthCheckReturnCode))
	f.HealthCheckScheme = types.StringValue(app.HealthCheckScheme)
	f.HealthCheckResponseText = configure.ValueStringValue(app.HealthCheckResponseText, f.HealthCheckResponseText)
	f.HealthCheckInterval = types.Int64Value(int64(app.HealthCheckInterval))
	f.HealthCheckTimeout = types.Int64Value(int64(app.HealthCheckTimeout))
	f.HealthCheckRetries = types.Int64Value(int64(app.HealthCheckRetries))
	f.HealthCheckStartPeriod = types.Int64Value(int64(app.HealthCheckStartPeriod))

	f.LimitsMemory = types.StringValue(app.LimitsMemory)
	f.LimitsMemorySwap = types.StringValue(app.LimitsMemorySwap)
	f.LimitsMemorySwappiness = types.Int64Value(int64(app.LimitsMemorySwappiness))
	f.LimitsMemoryReservation = types.StringValue(app.LimitsMemoryReservation)
	f.LimitsCpus = types.StringValue(app.LimitsCpus)
	f.LimitsCpuset = configure.ValueStringValue(app.LimitsCpuset, f.LimitsCpuset)
	f.LimitsCPUShares = types.Int64Value(int64(app.LimitsCPUShares))

	f.CustomLabels = configure.ValueStringValue(app.CustomLabels, f.CustomLabels)
	f.CustomDockerRunOptions = configure.ValueStringValue(app.CustomDockerRunOptions, f.CustomDockerRunOptions)
	f.CustomDockerBuildOptions = configure.ValueStringValue(app.CustomDockerBuildOptions, f.CustomDockerBuildOptions)

	MapScaling(app, &f.Replicas, &f.LoadBalancerStrategy, &f.IsStickySessionEnabled, &f.StickySessionCookieName, &f.StickySessionMaxAge, &f.IPAllowlist)

	f.Status = types.StringValue(app.Status)
	f.FQDN = configure.ValueStringValue(app.FQDN, types.StringNull())
}

// MapScaling copies the Coolify 4.8 scaling and access fields. A 4.7 instance
// does not return them, so the current value is kept (null when unknown).
func MapScaling(app *application.Application, replicas *types.Int64, strategy *types.String, sticky *types.Bool, cookie *types.String, maxAge *types.Int64, allowlist *types.String) {
	*replicas = configure.ValueInt64Value(app.Replicas, *replicas)
	*strategy = configure.ValueStringValue(app.LoadBalancerStrategy, *strategy)
	*sticky = configure.ValueBoolValue(app.IsStickySessionEnabled, *sticky)
	*cookie = configure.ValueStringValue(app.StickySessionCookieName, *cookie)
	*maxAge = configure.ValueInt64Value(app.StickySessionMaxAge, *maxAge)
	*allowlist = configure.ValueStringValue(app.IPAllowlist, *allowlist)
}
