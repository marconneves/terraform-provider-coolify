// Package apptest extends the in-memory Coolify mock (shared/tests) with the
// application, environment variable and deployment endpoints used by the
// coolify_application_* resource tests.
package apptest

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	common "github.com/marconneves/terraform-provider-coolify/coolify/application_common"
	"github.com/marconneves/terraform-provider-coolify/shared/tests"
)

// Fields48 are the application fields that only exist in Coolify 4.8.
var Fields48 = []string{
	"replicas", "is_sticky_session_enabled", "sticky_session_cookie_name", "sticky_session_max_age",
	"load_balancer_strategy", "ip_allowlist", "custom_docker_build_options",
	"use_production_values_in_previews", "is_pr_deployments_public_approval_required",
}

// Request is a recorded request body.
type Request struct {
	Call string
	Body map[string]any
}

// Apps is a fake Coolify instance with applications.
type Apps struct {
	*tests.MockCoolify

	// Coolify47 makes the fake answer 422 to 4.8 fields, like Coolify 4.7.
	Coolify47 bool
	// DeploymentStatus is the final status of every deployment (default finished).
	DeploymentStatus string

	mu          sync.Mutex
	apps        map[string]map[string]any
	envs        map[string][]map[string]any
	deployments map[string]map[string]any
	requests    []Request
	seq         int
	last        string
}

// New starts the fake instance. Deployments are polled every few
// milliseconds so the wait tests run fast.
func New(t *testing.T) *Apps {
	common.PollInterval = 5 * time.Millisecond
	a := &Apps{
		MockCoolify:      tests.NewMockCoolify(t),
		Coolify47:        true,
		DeploymentStatus: "finished",
		apps:             map[string]map[string]any{},
		envs:             map[string][]map[string]any{},
		deployments:      map[string]map[string]any{},
	}
	a.routes()
	return a
}

// Requests returns the bodies recorded for "METHOD /path".
func (a *Apps) Requests(call string) []map[string]any {
	a.mu.Lock()
	defer a.mu.Unlock()
	out := []map[string]any{}
	for _, r := range a.requests {
		if r.Call == call {
			out = append(out, r.Body)
		}
	}
	return out
}

// LastRequest returns the last body recorded for "METHOD /path" (nil if none).
func (a *Apps) LastRequest(call string) map[string]any {
	all := a.Requests(call)
	if len(all) == 0 {
		return nil
	}
	return all[len(all)-1]
}

// Count returns how many times "METHOD /path" was called.
func (a *Apps) Count(call string) int {
	n := 0
	for _, c := range a.MockCoolify.Calls {
		if c == call {
			n++
		}
	}
	return n
}

// App returns the stored application.
func (a *Apps) App(uuid string) map[string]any {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.apps[uuid]
}

// AddApp stores an application created outside of the provider.
func (a *Apps) AddApp(uuid string, fields map[string]any) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.apps[uuid] = tests.Merge(defaultApp(uuid), fields)
}

func (a *Apps) record(r *tests.MockRequest) {
	a.requests = append(a.requests, Request{Call: r.Method + " " + r.Path, Body: r.Body})
}

func (a *Apps) reject48(body map[string]any) (int, any, bool) {
	if !a.Coolify47 {
		return 0, nil, false
	}
	errs := map[string]any{}
	for _, f := range Fields48 {
		if _, ok := body[f]; ok {
			errs[f] = []string{"This field is not allowed."}
		}
	}
	if len(errs) == 0 {
		return 0, nil, false
	}
	return 422, map[string]any{"message": "Validation failed.", "errors": errs}, true
}

// defaultApp is an application as GET /applications/{uuid} returns it.
func defaultApp(uuid string) map[string]any {
	return map[string]any{
		"id": 1, "uuid": uuid, "name": "app-" + uuid, "description": nil, "fqdn": nil,
		"config_hash": "hash", "repository_project_id": nil,
		"git_repository": "", "git_branch": "", "git_commit_sha": "HEAD", "git_full_url": nil,
		"docker_registry_image_name": nil, "docker_registry_image_tag": nil,
		"build_pack": "nixpacks", "static_image": "nginx:alpine",
		"install_command": "", "build_command": "", "start_command": "",
		"ports_exposes": "3000", "ports_mappings": nil, "custom_network_aliases": nil,
		"base_directory": "/", "publish_directory": "",
		"health_check_enabled": false, "health_check_path": "/", "health_check_port": nil,
		"health_check_host": "localhost", "health_check_method": "GET", "health_check_return_code": 200,
		"health_check_scheme": "http", "health_check_response_text": nil, "health_check_interval": 5,
		"health_check_timeout": 5, "health_check_retries": 10, "health_check_start_period": 5,
		"health_check_type": "http", "health_check_command": nil,
		"limits_memory": "0", "limits_memory_swap": "0", "limits_memory_swappiness": 60,
		"limits_memory_reservation": "0", "limits_cpus": "0", "limits_cpuset": nil, "limits_cpu_shares": 1024,
		"status": "exited:unhealthy", "preview_url_template": "{{pr_id}}.{{domain}}",
		"destination_type": "App\\Models\\StandaloneDocker", "destination_id": 1,
		"source_id": nil, "private_key_id": nil, "environment_id": 7,
		"dockerfile": nil, "dockerfile_location": "/Dockerfile", "custom_labels": nil,
		"dockerfile_target_build": nil, "docker_compose_location": "/docker-compose.yaml",
		"custom_docker_run_options": nil, "redirect": "both",
		"created_at": "2026-12-20T10:00:00.000000Z", "updated_at": "2026-12-20T10:00:00.000000Z",
		"deleted_at": nil, "compose_parsing_version": "5",
		"is_http_basic_auth_enabled": false, "custom_healthcheck_found": false,
		"settings": map[string]any{"id": 1, "is_auto_deploy_enabled": true, "is_static": false},
	}
}

// applyBody copies a create or update payload on the stored application, the
// way Coolify maps request fields to columns.
func applyBody(app map[string]any, body map[string]any) {
	for k, v := range body {
		switch k {
		case "project_uuid", "server_uuid", "environment_name", "environment_uuid", "destination_uuid",
			"instant_deploy", "github_app_uuid", "private_key_uuid", "autogenerate_domain", "force_domain_override":
		case "domains":
			app["fqdn"] = v
		case "is_auto_deploy_enabled":
			tests.As[map[string]any](app["settings"])[k] = v
		case "git_repository":
			// Coolify stores GitHub repositories as owner/repo.
			repo := fmt.Sprint(v)
			repo = strings.TrimSuffix(strings.TrimPrefix(repo, "https://github.com/"), ".git")
			app[k] = repo
		case "dockerfile":
			if decoded, err := base64.StdEncoding.DecodeString(fmt.Sprint(v)); err == nil {
				app[k] = string(decoded)
			} else {
				app[k] = v
			}
		default:
			app[k] = v
		}
	}
}

func (a *Apps) routes() {
	create := func(r *tests.MockRequest) (int, any) {
		a.mu.Lock()
		defer a.mu.Unlock()
		a.record(r)
		if status, out, rejected := a.reject48(r.Body); rejected {
			return status, out
		}
		a.seq++
		uuid := fmt.Sprintf("app%d", a.seq)
		app := defaultApp(uuid)
		switch {
		case strings.HasSuffix(r.Path, "/dockerfile"):
			app["build_pack"] = "dockerfile"
			app["ports_exposes"] = "80"
		case strings.HasSuffix(r.Path, "/dockerimage"):
			app["build_pack"] = "dockerimage"
			app["docker_registry_image_tag"] = "latest"
		}
		applyBody(app, r.Body)
		a.apps[uuid] = app
		return 201, map[string]any{"uuid": uuid}
	}
	for _, kind := range []string{"public", "private-github-app", "private-deploy-key", "dockerfile", "dockerimage"} {
		a.Handle("POST", "/api/v1/applications/"+kind, create)
	}

	a.Handle("GET", "/api/v1/applications/{uuid}", func(r *tests.MockRequest) (int, any) {
		a.mu.Lock()
		defer a.mu.Unlock()
		if app, ok := a.apps[r.Vars["uuid"]]; ok {
			return 200, app
		}
		return 404, map[string]any{"message": "Application not found."}
	})
	a.Handle("PATCH", "/api/v1/applications/{uuid}", func(r *tests.MockRequest) (int, any) {
		a.mu.Lock()
		defer a.mu.Unlock()
		a.record(r)
		app, ok := a.apps[r.Vars["uuid"]]
		if !ok {
			return 404, map[string]any{"message": "Application not found."}
		}
		if status, out, rejected := a.reject48(r.Body); rejected {
			return status, out
		}
		applyBody(app, r.Body)
		return 200, map[string]any{"uuid": r.Vars["uuid"]}
	})
	a.Handle("DELETE", "/api/v1/applications/{uuid}", func(r *tests.MockRequest) (int, any) {
		a.mu.Lock()
		defer a.mu.Unlock()
		delete(a.apps, r.Vars["uuid"])
		return 200, map[string]any{"message": "Application deletion request queued."}
	})

	a.Handle("GET", "/api/v1/applications/{uuid}/envs", func(r *tests.MockRequest) (int, any) {
		a.mu.Lock()
		defer a.mu.Unlock()
		out := a.envs[r.Vars["uuid"]]
		if out == nil {
			out = []map[string]any{}
		}
		return 200, out
	})
	a.Handle("PATCH", "/api/v1/applications/{uuid}/envs/bulk", func(r *tests.MockRequest) (int, any) {
		a.mu.Lock()
		defer a.mu.Unlock()
		a.record(r)
		uuid := r.Vars["uuid"]
		items, _ := r.Body["data"].([]any)
		for _, item := range items {
			e := tests.As[map[string]any](item)
			found := false
			for _, existing := range a.envs[uuid] {
				if existing["key"] == e["key"] {
					existing["value"], existing["real_value"] = e["value"], e["value"]
					found = true
				}
			}
			if !found {
				a.seq++
				for _, preview := range []bool{false, true} {
					a.envs[uuid] = append(a.envs[uuid], map[string]any{
						"id": a.seq, "uuid": fmt.Sprintf("env%d-%v", a.seq, preview), "key": e["key"], "value": e["value"],
						"real_value": e["value"], "is_preview": preview, "is_literal": false, "is_multiline": false,
						"is_runtime": true, "is_buildtime": true, "is_shared": false, "is_shown_once": false,
						"resourceable_type": "App\\Models\\Application", "resourceable_id": 1, "comment": nil,
						"version": "4.0.0", "created_at": "2026-12-20T10:00:00.000000Z", "updated_at": "2026-12-20T10:00:00.000000Z",
					})
				}
			}
		}
		return 201, a.envs[uuid]
	})
	a.Handle("DELETE", "/api/v1/applications/{uuid}/envs/{env}", func(r *tests.MockRequest) (int, any) {
		a.mu.Lock()
		defer a.mu.Unlock()
		uuid := r.Vars["uuid"]
		key := ""
		for _, e := range a.envs[uuid] {
			if e["uuid"] == r.Vars["env"] {
				key = fmt.Sprint(e["key"])
			}
		}
		kept := []map[string]any{}
		for _, e := range a.envs[uuid] {
			// Deleting the production copy removes the preview copy too.
			if fmt.Sprint(e["key"]) != key {
				kept = append(kept, e)
			}
		}
		a.envs[uuid] = kept
		return 200, map[string]any{"message": "Environment variable deleted."}
	})

	deploy := func(r *tests.MockRequest) (int, any) {
		a.mu.Lock()
		defer a.mu.Unlock()
		if _, ok := a.apps[r.Vars["uuid"]]; !ok {
			return 404, map[string]any{"message": "Application not found."}
		}
		a.seq++
		id := fmt.Sprintf("dep%d", a.seq)
		a.last = id
		a.deployments[id] = map[string]any{
			"id": a.seq, "application_id": "1", "deployment_uuid": id, "pull_request_id": 0,
			"force_rebuild": false, "commit": "HEAD", "status": "queued", "is_webhook": false, "is_api": true,
			"created_at": "2026-12-20T10:00:00.000000Z", "updated_at": "2026-12-20T10:00:00.000000Z",
			"logs": "[]", "restart_only": strings.HasSuffix(r.Path, "/restart"), "polls": 0,
		}
		message := "Deployment request queued."
		if strings.HasSuffix(r.Path, "/restart") {
			message = "Restart request queued."
		}
		return 200, map[string]any{"message": message, "deployment_uuid": id}
	}
	a.Handle("POST", "/api/v1/applications/{uuid}/start", deploy)
	a.Handle("POST", "/api/v1/applications/{uuid}/restart", deploy)

	a.Handle("GET", "/api/v1/deployments/{uuid}", func(r *tests.MockRequest) (int, any) {
		a.mu.Lock()
		defer a.mu.Unlock()
		d, ok := a.deployments[r.Vars["uuid"]]
		if !ok {
			return 404, map[string]any{"message": "Deployment not found."}
		}
		polls := tests.As[int](d["polls"]) + 1
		d["polls"] = polls
		switch polls {
		case 1:
			d["status"] = "in_progress"
		default:
			d["status"] = a.DeploymentStatus
			if a.DeploymentStatus == "failed" {
				logs, _ := json.Marshal([]map[string]any{
					{"command": nil, "output": "Building docker image.", "type": "stdout", "timestamp": "2026-12-20T10:00:01Z", "hidden": false, "batch": 1},
					{"command": "docker build", "output": "secret internals", "type": "stdout", "timestamp": "2026-12-20T10:00:02Z", "hidden": true, "batch": 1},
					{"command": nil, "output": "npm ERR! missing script: build", "type": "stderr", "timestamp": "2026-12-20T10:00:03Z", "hidden": false, "batch": 1},
				})
				d["logs"] = string(logs)
			}
		}
		out := map[string]any{}
		for k, v := range d {
			if k != "polls" {
				out[k] = v
			}
		}
		return 200, out
	})
}

// LastDeployment returns the uuid of the last deployment started.
func (a *Apps) LastDeployment() string {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.last
}

// Polls returns how many times the deployment was polled.
func (a *Apps) Polls(deploymentUUID string) int {
	a.mu.Lock()
	defer a.mu.Unlock()
	if d, ok := a.deployments[deploymentUUID]; ok {
		return tests.As[int](d["polls"])
	}
	return 0
}
