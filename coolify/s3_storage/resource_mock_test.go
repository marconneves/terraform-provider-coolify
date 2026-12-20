package s3_storage_test

import (
	"fmt"
	"sync"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/marconneves/terraform-provider-coolify/shared/tests"
)

type recorder struct {
	mu     sync.Mutex
	bodies map[string][]map[string]any
}

func (r *recorder) add(req *tests.MockRequest) {
	r.mu.Lock()
	defer r.mu.Unlock()
	k := req.Method + " " + req.Path
	r.bodies[k] = append(r.bodies[k], req.Body)
}

func (r *recorder) last(k string) map[string]any {
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.bodies[k]) == 0 {
		return nil
	}
	return r.bodies[k][len(r.bodies[k])-1]
}

func newS3Mock(t *testing.T) (*tests.MockCoolify, *recorder) {
	m := tests.NewMockCoolify(t)
	rec := &recorder{bodies: map[string][]map[string]any{}}
	storages := m.Collection("s3")
	// The API never returns key and secret.
	view := func(s map[string]any) map[string]any {
		out := map[string]any{}
		for k, v := range s {
			if k != "key" && k != "secret" {
				out[k] = v
			}
		}
		return out
	}
	m.Handle("POST", "/api/v1/s3-storages", func(r *tests.MockRequest) (int, any) {
		rec.add(r)
		storages["s1"] = tests.Merge(map[string]any{
			"uuid": "s1", "type": "s3", "description": nil, "use_path_style_endpoint": true,
			"skip_tls_verification": false, "private_key_uuid": nil, "sftp_host_key": nil,
			"is_usable": true, "team_id": 0, "created_at": "2024-01-01T00:00:00Z", "updated_at": "2024-01-01T00:00:00Z",
		}, r.Body)
		return 201, map[string]any{"uuid": "s1"}
	})
	m.Handle("GET", "/api/v1/s3-storages/{uuid}", func(r *tests.MockRequest) (int, any) {
		if s, ok := storages[r.Vars["uuid"]]; ok {
			return 200, view(s.(map[string]any))
		}
		return 404, map[string]any{"message": "S3 storage not found."}
	})
	m.Handle("PATCH", "/api/v1/s3-storages/{uuid}", func(r *tests.MockRequest) (int, any) {
		rec.add(r)
		tests.Merge(storages[r.Vars["uuid"]].(map[string]any), r.Body)
		return 200, map[string]any{"uuid": r.Vars["uuid"]}
	})
	m.Handle("DELETE", "/api/v1/s3-storages/{uuid}", func(r *tests.MockRequest) (int, any) {
		delete(storages, r.Vars["uuid"])
		return 200, map[string]any{"message": "S3 storage deleted."}
	})
	return m, rec
}

func s3Config(name, bucket, secret, extra string) string {
	return fmt.Sprintf(`
resource "coolify_s3_storage" "test" {
  name     = %q
  endpoint = "https://s3.example.com"
  bucket   = %q
  region   = "us-east-1"
  key      = "AKIA"
  secret   = %q
  %s
}
`, name, bucket, secret, extra)
}

func TestS3StorageResourceMock(t *testing.T) {
	m, rec := newS3Mock(t)
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: tests.ProviderFactories,
		CheckDestroy: func(*terraform.State) error {
			if !m.Called("DELETE /api/v1/s3-storages/s1") {
				return fmt.Errorf("S3 storage was not deleted")
			}
			return nil
		},
		Steps: []resource.TestStep{
			{
				Config: m.ProviderConfig() + s3Config("backups", "b1", "s3cr3t", ""),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("coolify_s3_storage.test", "id", "s1"),
					resource.TestCheckResourceAttr("coolify_s3_storage.test", "bucket", "b1"),
					resource.TestCheckResourceAttr("coolify_s3_storage.test", "description", ""),
					resource.TestCheckResourceAttr("coolify_s3_storage.test", "secret", "s3cr3t"),
					resource.TestCheckResourceAttr("coolify_s3_storage.test", "use_path_style_endpoint", "true"),
					resource.TestCheckResourceAttr("coolify_s3_storage.test", "skip_tls_verification", "false"),
					resource.TestCheckResourceAttr("coolify_s3_storage.test", "is_usable", "true"),
					func(*terraform.State) error {
						body := rec.last("POST /api/v1/s3-storages")
						want := map[string]any{"name": "backups", "endpoint": "https://s3.example.com", "bucket": "b1", "region": "us-east-1", "key": "AKIA", "secret": "s3cr3t"}
						if len(body) != len(want) {
							return fmt.Errorf("unexpected create body (only set fields may be sent): %v", body)
						}
						for k, v := range want {
							if body[k] != v {
								return fmt.Errorf("create body %s = %v, want %v", k, body[k], v)
							}
						}
						return nil
					},
				),
			},
			{
				Config: m.ProviderConfig() + s3Config("backups", "b2", "n3w", `description = "prod backups"
  skip_tls_verification = true`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("coolify_s3_storage.test", "bucket", "b2"),
					resource.TestCheckResourceAttr("coolify_s3_storage.test", "description", "prod backups"),
					resource.TestCheckResourceAttr("coolify_s3_storage.test", "skip_tls_verification", "true"),
					resource.TestCheckResourceAttr("coolify_s3_storage.test", "secret", "n3w"),
					func(*terraform.State) error {
						body := rec.last("PATCH /api/v1/s3-storages/s1")
						want := map[string]any{"bucket": "b2", "secret": "n3w", "description": "prod backups", "skip_tls_verification": true}
						if len(body) != len(want) {
							return fmt.Errorf("unexpected update body (only changed fields may be sent): %v", body)
						}
						for k, v := range want {
							if body[k] != v {
								return fmt.Errorf("update body %s = %v, want %v", k, body[k], v)
							}
						}
						return nil
					},
				),
			},
			{
				ResourceName:            "coolify_s3_storage.test",
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"key", "secret"},
			},
		},
	})
}
