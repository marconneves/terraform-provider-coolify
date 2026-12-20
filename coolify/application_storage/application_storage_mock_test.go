package application_storage_test

import (
	"fmt"
	"reflect"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/marconneves/terraform-provider-coolify/shared/tests"
)

// storageMock fakes the storage endpoints of application "app1".
type storageMock struct {
	*tests.MockCoolify
	persistent []map[string]any
	files      []map[string]any
	bodies     map[string][]map[string]any
	seq        int
}

func newStorageMock(t *testing.T) *storageMock {
	m := &storageMock{MockCoolify: tests.NewMockCoolify(t), bodies: map[string][]map[string]any{}}
	notFound := func(r *tests.MockRequest) bool { return r.Vars["uuid"] != "app1" }

	m.Handle("GET", "/api/v1/applications/{uuid}/storages", func(r *tests.MockRequest) (int, any) {
		if notFound(r) {
			return 404, map[string]any{"message": "Application not found."}
		}
		return 200, map[string]any{"persistent_storages": m.persistent, "file_storages": m.files}
	})
	m.Handle("POST", "/api/v1/applications/{uuid}/storages", func(r *tests.MockRequest) (int, any) {
		m.bodies["POST"] = append(m.bodies["POST"], r.Body)
		m.seq++
		uuid := fmt.Sprintf("st%d", m.seq)
		common := map[string]any{
			"id": m.seq, "uuid": uuid, "mount_path": r.Body["mount_path"], "resource_type": "App\\Models\\Application",
			"resource_id": 1, "is_preview_suffix_enabled": true,
			"created_at": "2026-12-20T10:00:00.000000Z", "updated_at": "2026-12-20T10:00:00.000000Z",
		}
		var s map[string]any
		if r.Body["type"] == "persistent" {
			s = tests.Merge(common, map[string]any{"name": "app1-" + fmt.Sprint(r.Body["name"]), "host_path": nil, "container_id": nil, "is_readonly": false})
			m.persistent = append(m.persistent, s)
		} else {
			fsPath, _ := r.Body["fs_path"].(string)
			if fsPath == "" {
				fsPath = fmt.Sprint(r.Body["mount_path"])
			}
			if fsPath[0] != '/' {
				fsPath = "/" + fsPath
			}
			isDirectory, _ := r.Body["is_directory"].(bool)
			s = tests.Merge(common, map[string]any{
				"fs_path": "/data/coolify/applications/app1" + fsPath, "content": r.Body["content"],
				"is_directory": isDirectory, "is_based_on_git": false, "chown": nil, "chmod": nil,
			})
			m.files = append(m.files, s)
		}
		return 201, s
	})
	m.Handle("PATCH", "/api/v1/applications/{uuid}/storages", func(r *tests.MockRequest) (int, any) {
		m.bodies["PATCH"] = append(m.bodies["PATCH"], r.Body)
		for _, s := range append(append([]map[string]any{}, m.persistent...), m.files...) {
			if s["uuid"] == r.Body["uuid"] {
				for _, k := range []string{"name", "mount_path", "content"} {
					if v, ok := r.Body[k]; ok {
						s[k] = v
					}
				}
				return 200, s
			}
		}
		return 404, map[string]any{"message": "Storage not found."}
	})
	m.Handle("DELETE", "/api/v1/applications/{uuid}/storages/{storage}", func(r *tests.MockRequest) (int, any) {
		keep := func(list []map[string]any) []map[string]any {
			out := []map[string]any{}
			for _, s := range list {
				if s["uuid"] != r.Vars["storage"] {
					out = append(out, s)
				}
			}
			return out
		}
		m.persistent, m.files = keep(m.persistent), keep(m.files)
		return 200, map[string]any{"message": "Storage deleted."}
	})
	return m
}

func (m *storageMock) last(method string) map[string]any {
	if len(m.bodies[method]) == 0 {
		return nil
	}
	return m.bodies[method][len(m.bodies[method])-1]
}

func check(f func() error) resource.TestCheckFunc {
	return func(*terraform.State) error { return f() }
}

func storageConfig(m *storageMock, volumeMount, content string) string {
	return m.ProviderConfig() + fmt.Sprintf(`
resource "coolify_application_storage" "data" {
  application_uuid = "app1"
  type             = "persistent"
  name             = "data"
  mount_path       = %q
}

resource "coolify_application_storage" "config" {
  application_uuid = "app1"
  type             = "file"
  mount_path       = "/app/config.json"
  fs_path          = "config.json"
  content          = %q

  # Keeps the creation order (and the fake uuids) stable.
  depends_on = [coolify_application_storage.data]
}
`, volumeMount, content)
}

func TestApplicationStorageResourceMock(t *testing.T) {
	m := newStorageMock(t)
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: tests.ProviderFactories,
		CheckDestroy: func(*terraform.State) error {
			if len(m.persistent)+len(m.files) != 0 {
				return fmt.Errorf("storages left: %v %v", m.persistent, m.files)
			}
			return nil
		},
		Steps: []resource.TestStep{
			{
				Config: storageConfig(m, "/app/data", `{"a":1}`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet("coolify_application_storage.data", "id"),
					// Coolify prefixes the volume name; the configured name is kept.
					resource.TestCheckResourceAttr("coolify_application_storage.data", "name", "data"),
					resource.TestCheckResourceAttr("coolify_application_storage.data", "is_directory", "false"),
					resource.TestCheckResourceAttr("coolify_application_storage.config", "fs_path", "config.json"),
					resource.TestCheckResourceAttr("coolify_application_storage.config", "content", `{"a":1}`),
					check(func() error {
						for _, body := range m.bodies["POST"] {
							if body["type"] == "persistent" {
								want := map[string]any{"type": "persistent", "name": "data", "mount_path": "/app/data"}
								if !reflect.DeepEqual(body, want) {
									return fmt.Errorf("persistent create body = %v, want %v", body, want)
								}
							}
						}
						return nil
					}),
				),
			},
			{
				Config: storageConfig(m, "/app/data", `{"a":2}`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("coolify_application_storage.config", "content", `{"a":2}`),
					check(func() error {
						if n := len(m.bodies["PATCH"]); n != 1 {
							return fmt.Errorf("PATCH calls = %d, want 1; calls %v", n, m.Calls)
						}
						body := m.last("PATCH")
						want := map[string]any{"uuid": "st2", "type": "file", "content": `{"a":2}`}
						if !reflect.DeepEqual(body, want) {
							return fmt.Errorf("update body = %v, want %v", body, want)
						}
						return nil
					}),
				),
			},
			{
				Config: storageConfig(m, "/var/lib/data", `{"a":2}`),
				Check: check(func() error {
					body := m.last("PATCH")
					want := map[string]any{"uuid": "st1", "type": "persistent", "mount_path": "/var/lib/data"}
					if !reflect.DeepEqual(body, want) {
						return fmt.Errorf("update body = %v, want %v", body, want)
					}
					return nil
				}),
			},
			{
				ResourceName:            "coolify_application_storage.data",
				ImportState:             true,
				ImportStateId:           "app1/st1",
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"name"},
			},
			{
				ResourceName:            "coolify_application_storage.config",
				ImportState:             true,
				ImportStateId:           "app1/st2",
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"fs_path"},
			},
			{
				ResourceName:  "coolify_application_storage.config",
				ImportState:   true,
				ImportStateId: "st2",
				ExpectError:   regexp.MustCompile(`application_uuid>/<storage_uuid>`),
			},
		},
	})
}

func TestApplicationStorageResourceMockValidation(t *testing.T) {
	m := newStorageMock(t)
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: tests.ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: m.ProviderConfig() + `
resource "coolify_application_storage" "bad" {
  application_uuid = "app1"
  type             = "persistent"
  mount_path       = "/data"
  content          = "x"
}
`,
				ExpectError: regexp.MustCompile("`name` is required"),
			},
		},
	})
}
