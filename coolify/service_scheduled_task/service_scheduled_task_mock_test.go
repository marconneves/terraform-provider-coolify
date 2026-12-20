package service_scheduled_task_test

import (
	"fmt"
	"sort"
	"strings"
	"sync"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/marconneves/terraform-provider-coolify/shared/tests"
)

type taskMock struct {
	*tests.MockCoolify
	mu      sync.Mutex
	tasks   map[string]map[string]any
	creates []map[string]any
	patches []map[string]any
	deleted []string
}

func newTaskMock(t *testing.T) *taskMock {
	m := &taskMock{MockCoolify: tests.NewMockCoolify(t), tasks: map[string]map[string]any{}}
	m.Handle("GET", "/api/v1/services/{uuid}/scheduled-tasks", func(r *tests.MockRequest) (int, any) {
		if r.Vars["uuid"] != "s1" {
			return 404, map[string]any{"message": "Service not found."}
		}
		m.mu.Lock()
		defer m.mu.Unlock()
		out := []map[string]any{}
		for _, task := range m.tasks {
			out = append(out, task)
		}
		return 200, out
	})
	m.Handle("POST", "/api/v1/services/{uuid}/scheduled-tasks", func(r *tests.MockRequest) (int, any) {
		m.mu.Lock()
		defer m.mu.Unlock()
		m.creates = append(m.creates, r.Body)
		task := map[string]any{
			"id": 1, "uuid": "t1", "enabled": true, "container": nil, "timeout": 300, "use_shell": true,
			"consecutive_failures": 0, "failing_since": nil, "disabled_reason": nil,
			"created_at": "2026-12-20T00:00:00Z", "updated_at": "2026-12-20T00:00:00Z",
		}
		tests.Merge(task, r.Body)
		m.tasks["t1"] = task
		return 201, task
	})
	m.Handle("PATCH", "/api/v1/services/{uuid}/scheduled-tasks/{task_uuid}", func(r *tests.MockRequest) (int, any) {
		m.mu.Lock()
		defer m.mu.Unlock()
		m.patches = append(m.patches, r.Body)
		task, ok := m.tasks[r.Vars["task_uuid"]]
		if !ok {
			return 404, map[string]any{"message": "Scheduled task not found."}
		}
		tests.Merge(task, r.Body)
		return 200, task
	})
	m.Handle("DELETE", "/api/v1/services/{uuid}/scheduled-tasks/{task_uuid}", func(r *tests.MockRequest) (int, any) {
		m.mu.Lock()
		defer m.mu.Unlock()
		m.deleted = append(m.deleted, r.Vars["task_uuid"])
		delete(m.tasks, r.Vars["task_uuid"])
		return 200, map[string]any{"message": "Scheduled task deleted."}
	})
	return m
}

func keys(body map[string]any) string {
	out := []string{}
	for k := range body {
		out = append(out, k)
	}
	sort.Strings(out)
	return strings.Join(out, ",")
}

func taskConfig(m *taskMock, frequency, extra string) string {
	return m.ProviderConfig() + fmt.Sprintf(`
resource "coolify_service_scheduled_task" "test" {
  service_uuid = "s1"
  name         = "cleanup"
  command      = "php artisan cleanup"
  frequency    = %q
  container    = "app"
%s
}
`, frequency, extra)
}

func TestServiceScheduledTaskResourceMock(t *testing.T) {
	m := newTaskMock(t)
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: tests.ProviderFactories,
		CheckDestroy: func(*terraform.State) error {
			if strings.Join(m.deleted, ",") != "t1" {
				return fmt.Errorf("deleted = %v, want [t1]", m.deleted)
			}
			return nil
		},
		Steps: []resource.TestStep{
			{
				Config: taskConfig(m, "0 3 * * *", ""),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("coolify_service_scheduled_task.test", "id", "t1"),
					resource.TestCheckResourceAttr("coolify_service_scheduled_task.test", "timeout", "300"),
					resource.TestCheckResourceAttr("coolify_service_scheduled_task.test", "enabled", "true"),
					resource.TestCheckResourceAttr("coolify_service_scheduled_task.test", "use_shell", "true"),
					func(*terraform.State) error {
						if got := keys(m.creates[0]); got != "command,container,frequency,name" {
							return fmt.Errorf("create body keys = %s (unset fields must not be sent)", got)
						}
						return nil
					},
				),
			},
			{
				Config: taskConfig(m, "daily", "  enabled = false\n  timeout = 600"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("coolify_service_scheduled_task.test", "frequency", "daily"),
					resource.TestCheckResourceAttr("coolify_service_scheduled_task.test", "enabled", "false"),
					resource.TestCheckResourceAttr("coolify_service_scheduled_task.test", "timeout", "600"),
					func(*terraform.State) error {
						if len(m.patches) != 1 {
							return fmt.Errorf("expected 1 PATCH, got %d", len(m.patches))
						}
						if got := keys(m.patches[0]); got != "enabled,frequency,timeout" {
							return fmt.Errorf("PATCH body keys = %s, want only the changed fields", got)
						}
						return nil
					},
				),
			},
			{
				ResourceName:      "coolify_service_scheduled_task.test",
				ImportState:       true,
				ImportStateId:     "s1/t1",
				ImportStateVerify: true,
			},
			{
				// Removed outside Terraform: Read drops it and the plan recreates it.
				PreConfig: func() {
					m.mu.Lock()
					delete(m.tasks, "t1")
					m.mu.Unlock()
				},
				Config:             taskConfig(m, "daily", "  enabled = false\n  timeout = 600"),
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
		},
	})
}
