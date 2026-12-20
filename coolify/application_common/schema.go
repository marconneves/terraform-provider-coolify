package application_common

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// Requires48 is appended to the description of fields that only exist in
// Coolify 4.8. They are sent only when set, so 4.7 instances keep working.
const Requires48 = " Requires Coolify 4.8+; sent only when set (Coolify 4.7 rejects it with 422)."

func optionalString(description string) schema.StringAttribute {
	return schema.StringAttribute{MarkdownDescription: description, Optional: true, Computed: true}
}

func optionalInt(description string) schema.Int64Attribute {
	return schema.Int64Attribute{MarkdownDescription: description, Optional: true, Computed: true}
}

func optionalBool(description string) schema.BoolAttribute {
	return schema.BoolAttribute{MarkdownDescription: description, Optional: true, Computed: true}
}

func replaceString(description string, required bool) schema.StringAttribute {
	return schema.StringAttribute{
		MarkdownDescription: description,
		Required:            required,
		Optional:            !required,
		PlanModifiers:       []planmodifier.String{RequiresReplaceUnlessImported()},
	}
}

// RequiresReplaceUnlessImported forces a new resource when the value changes,
// except when the prior state is null. The API does not return some create-only
// attributes (project, server, environment, source...), so they are null
// after an import; filling them from the configuration must not destroy the
// imported resource.
func RequiresReplaceUnlessImported() planmodifier.String {
	return stringplanmodifier.RequiresReplaceIf(
		func(ctx context.Context, req planmodifier.StringRequest, resp *stringplanmodifier.RequiresReplaceIfFuncResponse) {
			resp.RequiresReplace = !req.StateValue.IsNull()
		},
		"Changing the value forces a new resource, unless the prior value is unknown (after an import).",
		"Changing the value forces a new resource, unless the prior value is unknown (after an import).",
	)
}

// DeploymentAttributes returns wait_for_deployment and deployment_timeout.
func DeploymentAttributes() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"wait_for_deployment": schema.BoolAttribute{
			MarkdownDescription: "When `true`, wait for the deployment started by `instant_deploy` (on create) or by `redeploy_on_update` (on update) to finish, polling `GET /api/v1/deployments/{uuid}`, and fail with the deployment status and the last log lines when it does not end as `finished`. Defaults to `false`. A failed deployment on create marks the resource as tainted.",
			Optional:            true,
			Computed:            true,
			Default:             booldefault.StaticBool(false),
		},
		"deployment_timeout": schema.StringAttribute{
			MarkdownDescription: "How long to wait for a deployment when `wait_for_deployment` is `true`, as a Go duration (`90s`, `15m`, `1h`). Defaults to `" + DefaultDeploymentTimeout + "`.",
			Optional:            true,
			Computed:            true,
			Default:             stringdefault.StaticString(DefaultDeploymentTimeout),
			Validators:          []validator.String{Duration()},
		},
	}
}

// ScalingAttributes returns the Coolify 4.8 scaling and access attributes.
func ScalingAttributes() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"replicas": optionalInt("Number of containers of the application on its server. Not used by the `dockercompose` build pack." + Requires48),
		"load_balancer_strategy": schema.StringAttribute{
			MarkdownDescription: "How the proxy spreads requests between replicas: `round_robin`, `least_connections`, `least_time` or `client_ip`." + Requires48,
			Optional:            true,
			Computed:            true,
			Validators:          []validator.String{OneOf("round_robin", "least_connections", "least_time", "client_ip")},
		},
		"is_sticky_session_enabled":  optionalBool("Keep a visitor on the same replica with a cookie." + Requires48),
		"sticky_session_cookie_name": optionalString("Name of the sticky session cookie: lowercase letters, digits, `-` and `_`, starting with a letter." + Requires48),
		"sticky_session_max_age":     optionalInt("Lifetime of the sticky session cookie in seconds. Null lasts until the browser closes." + Requires48),
		"ip_allowlist":               optionalString("Comma-separated IP addresses or CIDR ranges allowed to reach the application through the proxy. An empty string allows everyone." + Requires48),
	}
}

// AppAttributes returns the attributes shared by coolify_application_git and
// coolify_application_dockerfile (see AppFields).
func AppAttributes() map[string]schema.Attribute {
	attrs := map[string]schema.Attribute{
		"id": schema.StringAttribute{
			MarkdownDescription: "Application UUID assigned by Coolify.",
			Computed:            true,
			PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
		},
		"name":             optionalString("Application name. Coolify generates one when omitted."),
		"description":      optionalString("Application description."),
		"project_uuid":     replaceString("Coolify project UUID.", true),
		"server_uuid":      replaceString("Coolify server UUID.", true),
		"environment_name": replaceString("Environment name. Provide either `environment_name` or `environment_uuid`.", false),
		"environment_uuid": replaceString("Environment UUID. Provide either `environment_name` or `environment_uuid`.", false),
		"destination_uuid": replaceString("Destination UUID. Required when the server has more than one destination.", false),

		"ports_exposes":  optionalString("Container ports to expose, comma-separated (e.g. `\"3000\"` or `\"80,443\"`)."),
		"ports_mappings": optionalString("Host-to-container port mappings, comma-separated (e.g. `\"8080:80\"`)."),
		"domains":        optionalString("Application URLs, comma-separated (e.g. `\"https://app.example.com\"`)."),

		"instant_deploy": schema.BoolAttribute{
			MarkdownDescription: "Deploy right after creation. The provider triggers the deployment (`POST /applications/{uuid}/start`) after `environment_variables` are stored, so the first build already sees them.",
			Optional:            true,
		},
		"is_force_https_enabled": schema.BoolAttribute{
			MarkdownDescription: "Redirect HTTP to HTTPS.",
			Optional:            true,
		},
		"connect_to_docker_network": schema.BoolAttribute{
			MarkdownDescription: "Connect the application to Coolify's predefined Docker network.",
			Optional:            true,
		},
		"redeploy_on_update": schema.BoolAttribute{
			MarkdownDescription: "When `true`, deploy the application again (`POST /applications/{uuid}/start`, which rebuilds it) after an update that changed a field used at build or run time. Coolify's update endpoint only stores the configuration. Changes to `name`, `description` and the provider-only attributes (`redeploy_on_update`, `wait_for_deployment`, `deployment_timeout`) do not trigger a deployment.",
			Optional:            true,
		},

		"health_check_enabled":       optionalBool("Enable the container health check."),
		"health_check_path":          optionalString("Health check path."),
		"health_check_port":          optionalString("Health check port."),
		"health_check_host":          optionalString("Health check host."),
		"health_check_method":        optionalString("Health check HTTP method."),
		"health_check_return_code":   optionalInt("Expected health check HTTP status code."),
		"health_check_scheme":        optionalString("Health check scheme (`http` or `https`)."),
		"health_check_response_text": optionalString("Expected health check response body."),
		"health_check_interval":      optionalInt("Health check interval in seconds."),
		"health_check_timeout":       optionalInt("Health check timeout in seconds."),
		"health_check_retries":       optionalInt("Health check retries."),
		"health_check_start_period":  optionalInt("Health check start period in seconds."),

		"limits_memory":             optionalString("Memory limit (e.g. `512M`, `0` for no limit)."),
		"limits_memory_swap":        optionalString("Memory swap limit."),
		"limits_memory_swappiness":  optionalInt("Memory swappiness."),
		"limits_memory_reservation": optionalString("Memory reservation."),
		"limits_cpus":               optionalString("CPU limit (e.g. `0.5`, `0` for no limit)."),
		"limits_cpuset":             optionalString("CPUs the container may use (e.g. `0-1`)."),
		"limits_cpu_shares":         optionalInt("CPU shares."),

		"custom_labels":               optionalString("Custom Docker container labels."),
		"custom_docker_run_options":   optionalString("Custom `docker run` options."),
		"custom_docker_build_options": optionalString("Custom `docker build` options, such as `--cache-from` and `--cache-to`." + Requires48),

		"environment_variables": schema.MapAttribute{
			MarkdownDescription: "Environment variables upserted in bulk on the application. Variables not listed here are left untouched, so single entries can be managed with `coolify_application_env`; a key removed from the map is deleted. Values are sensitive.",
			Optional:            true,
			Sensitive:           true,
			ElementType:         types.StringType,
		},

		"status": schema.StringAttribute{
			MarkdownDescription: "Application status reported by Coolify.",
			Computed:            true,
		},
		"fqdn": schema.StringAttribute{
			MarkdownDescription: "Application URLs as stored by Coolify, comma-separated.",
			Computed:            true,
		},
	}
	for k, v := range DeploymentAttributes() {
		attrs[k] = v
	}
	for k, v := range ScalingAttributes() {
		attrs[k] = v
	}
	return attrs
}
