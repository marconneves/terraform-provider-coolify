package application_scheduled_task_test

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/marconneves/terraform-provider-coolify/shared/tests"
)

type taskMock struct {
	*tests.MockCoolify
	tasks  map[string]map[string]any
	bodies map[string][]map[string]any
}

func newTaskMock(t *testing.T) *taskMock {
	m := &taskMock{MockCoolify: tests.NewMockCoolify(t), tasks: map[string]map[string]any{}, bodies: map[string][]map[string]any{}}
	m.Handle("GET", "/api/v1/applications/{uuid}/scheduled-tasks", func(r *tests.MockRequest) (int, any) {
		if r.Vars["uuid"] != "app1" {
			return 404, map[string]any{"message": "Application not found."}
		}
		out := []map[string]any{}
		for _, task := range m.tasks {
			out = append(out, task)
		}
		return 200, out
	})
	m.Handle("POST", "/api/v1/applications/{uuid}/scheduled-tasks", func(r *tests.MockRequest) (int, any) {
		m.bodies["POST"] = append(m.bodies["POST"], r.Body)
		task := tests.Merge(map[string]any{
			"id": 1, "uuid": "task1", "enabled": true, "container": nil, "timeout": 300, "use_shell": true,
			"consecutive_failures": 0, "failing_since": nil, "disabled_reason": nil,
			"created_at": "2026-12-20T10:00:00.000000Z", "updated_at": "2026-12-20T10:00:00.000000Z",
		}, r.Body)
		m.tasks["task1"] = task
		return 201, task
	})
	m.Handle("PATCH", "/api/v1/applications/{uuid}/scheduled-tasks/{task}", func(r *tests.MockRequest) (int, any) {
		m.bodies["PATCH"] = append(m.bodies["PATCH"], r.Body)
		task, ok := m.tasks[r.Vars["task"]]
		if !ok {
			return 404, map[string]any{"message": "Scheduled task not found."}
		}
		return 200, tests.Merge(task, r.Body)
	})
	m.Handle("DELETE", "/api/v1/applications/{uuid}/scheduled-tasks/{task}", func(r *tests.MockRequest) (int, any) {
		delete(m.tasks, r.Vars["task"])
		return 200, map[string]any{"message": "Scheduled task deleted."}
	})
	return m
}

func taskConfig(m *taskMock, frequency, extra string) string {
	return m.ProviderConfig() + fmt.Sprintf(`
resource "coolify_application_scheduled_task" "test" {
  application_uuid = "app1"
  name             = "scheduler"
  command          = "php artisan schedule:run"
  frequency        = %q
%s
}
`, frequency, extra)
}

func check(f func() error) resource.TestCheckFunc {
	return func(*terraform.State) error { return f() }
}

func TestApplicationScheduledTaskResourceMock(t *testing.T) {
	m := newTaskMock(t)
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: tests.ProviderFactories,
		CheckDestroy: func(*terraform.State) error {
			if len(m.tasks) != 0 {
				return fmt.Errorf("tasks left: %v", m.tasks)
			}
			return nil
		},
		Steps: []resource.TestStep{
			{
				Config: taskConfig(m, "* * * * *", ""),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("coolify_application_scheduled_task.test", "id", "task1"),
					resource.TestCheckResourceAttr("coolify_application_scheduled_task.test", "timeout", "300"),
					resource.TestCheckResourceAttr("coolify_application_scheduled_task.test", "enabled", "true"),
					resource.TestCheckNoResourceAttr("coolify_application_scheduled_task.test", "container"),
					check(func() error {
						want := map[string]any{"name": "scheduler", "command": "php artisan schedule:run", "frequency": "* * * * *"}
						if body := m.bodies["POST"][0]; !reflect.DeepEqual(body, want) {
							return fmt.Errorf("create body = %v, want %v", body, want)
						}
						return nil
					}),
				),
			},
			{
				Config: taskConfig(m, "*/5 * * * *", `
  container = "worker"
  timeout   = 600
  enabled   = false
`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("coolify_application_scheduled_task.test", "frequency", "*/5 * * * *"),
					resource.TestCheckResourceAttr("coolify_application_scheduled_task.test", "enabled", "false"),
					check(func() error {
						want := map[string]any{"frequency": "*/5 * * * *", "container": "worker", "timeout": float64(600), "enabled": false}
						if body := m.bodies["PATCH"][0]; !reflect.DeepEqual(body, want) {
							return fmt.Errorf("update body = %v, want %v", body, want)
						}
						return nil
					}),
				),
			},
			{
				ResourceName:      "coolify_application_scheduled_task.test",
				ImportState:       true,
				ImportStateId:     "app1/task1",
				ImportStateVerify: true,
			},
		},
	})
}
