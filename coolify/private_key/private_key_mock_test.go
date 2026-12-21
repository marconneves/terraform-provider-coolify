package private_key_test

import (
	"fmt"
	"sync"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/marconneves/terraform-provider-coolify/shared/tests"
)

const (
	testKey1 = "-----BEGIN OPENSSH PRIVATE KEY-----\nkey-one\n-----END OPENSSH PRIVATE KEY-----\n"
	testKey2 = "-----BEGIN OPENSSH PRIVATE KEY-----\nkey-two\n-----END OPENSSH PRIVATE KEY-----\n"
)

// bodies records the request bodies per "METHOD path".
type bodies struct {
	mu sync.Mutex
	m  map[string][]map[string]any
}

func (b *bodies) add(r *tests.MockRequest) {
	b.mu.Lock()
	defer b.mu.Unlock()
	k := r.Method + " " + r.Path
	b.m[k] = append(b.m[k], r.Body)
}

func (b *bodies) last(k string) map[string]any {
	b.mu.Lock()
	defer b.mu.Unlock()
	if len(b.m[k]) == 0 {
		return nil
	}
	return b.m[k][len(b.m[k])-1]
}

func newPrivateKeyMock(t *testing.T) (*tests.MockCoolify, *bodies) {
	m := tests.NewMockCoolify(t)
	b := &bodies{m: map[string][]map[string]any{}}
	keys := m.Collection("keys")
	publicKey := func(k string) string { return "ssh-ed25519 AAAA" + fmt.Sprint(len(k)) + " " + k[36:43] }
	m.Handle("POST", "/api/v1/security/keys", func(r *tests.MockRequest) (int, any) {
		b.add(r)
		k := tests.Merge(map[string]any{
			"id": 7, "uuid": "k1", "description": "", "is_git_related": false, "team_id": 0,
			"created_at": "2024-01-01T00:00:00Z", "updated_at": "2024-01-01T00:00:00Z",
			"fingerprint": "SHA256:one", "key_type": "ed25519",
		}, r.Body)
		k["public_key"] = publicKey(tests.As[string](k["private_key"]))
		keys["k1"] = k
		return 201, map[string]any{"uuid": "k1"}
	})
	m.Handle("GET", "/api/v1/security/keys/{uuid}", func(r *tests.MockRequest) (int, any) {
		if k, ok := keys[r.Vars["uuid"]]; ok {
			return 200, k
		}
		return 404, map[string]any{"message": "Private Key not found."}
	})
	m.Handle("PATCH", "/api/v1/security/keys/{uuid}", func(r *tests.MockRequest) (int, any) {
		b.add(r)
		k := tests.As[map[string]any](keys[r.Vars["uuid"]])
		tests.Merge(k, r.Body)
		if pk, ok := r.Body["private_key"].(string); ok {
			k["public_key"] = publicKey(pk)
			k["fingerprint"] = "SHA256:two"
		}
		return 201, map[string]any{"uuid": r.Vars["uuid"]}
	})
	m.Handle("DELETE", "/api/v1/security/keys/{uuid}", func(r *tests.MockRequest) (int, any) {
		delete(keys, r.Vars["uuid"])
		return 200, map[string]any{"message": "Private Key deleted."}
	})
	return m, b
}

func privateKeyConfig(name, description, key string) string {
	desc := ""
	if description != "" {
		desc = fmt.Sprintf("description = %q", description)
	}
	return fmt.Sprintf(`
resource "coolify_private_key" "test" {
  name        = %q
  %s
  private_key = %q
}
`, name, desc, key)
}

func TestPrivateKeyResourceMock(t *testing.T) {
	m, b := newPrivateKeyMock(t)
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: tests.ProviderFactories,
		CheckDestroy: func(*terraform.State) error {
			if !m.Called("DELETE /api/v1/security/keys/k1") {
				return fmt.Errorf("private key was not deleted")
			}
			return nil
		},
		Steps: []resource.TestStep{
			{
				Config: m.ProviderConfig() + privateKeyConfig("deploy", "", testKey1),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("coolify_private_key.test", "id", "k1"),
					resource.TestCheckResourceAttr("coolify_private_key.test", "name", "deploy"),
					resource.TestCheckResourceAttr("coolify_private_key.test", "description", ""),
					resource.TestCheckResourceAttr("coolify_private_key.test", "private_key", testKey1),
					resource.TestCheckResourceAttr("coolify_private_key.test", "fingerprint", "SHA256:one"),
					resource.TestCheckResourceAttrSet("coolify_private_key.test", "public_key"),
					func(*terraform.State) error {
						body := b.last("POST /api/v1/security/keys")
						if body["name"] != "deploy" || body["private_key"] != testKey1 {
							return fmt.Errorf("unexpected create body: %v", body)
						}
						if _, ok := body["description"]; ok {
							return fmt.Errorf("description must not be sent when unset: %v", body)
						}
						return nil
					},
				),
			},
			{
				Config: m.ProviderConfig() + privateKeyConfig("deploy2", "ci key", testKey2),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("coolify_private_key.test", "name", "deploy2"),
					resource.TestCheckResourceAttr("coolify_private_key.test", "description", "ci key"),
					resource.TestCheckResourceAttr("coolify_private_key.test", "private_key", testKey2),
					resource.TestCheckResourceAttr("coolify_private_key.test", "fingerprint", "SHA256:two"),
					func(*terraform.State) error {
						body := b.last("PATCH /api/v1/security/keys/k1")
						if len(body) != 3 || body["name"] != "deploy2" || body["description"] != "ci key" || body["private_key"] != testKey2 {
							return fmt.Errorf("unexpected update body: %v", body)
						}
						return nil
					},
				),
			},
			{
				// Only the description changes: the key must not be sent again.
				Config: m.ProviderConfig() + privateKeyConfig("deploy2", "ci", testKey2),
				Check: func(*terraform.State) error {
					body := b.last("PATCH /api/v1/security/keys/k1")
					if len(body) != 1 || body["description"] != "ci" {
						return fmt.Errorf("unexpected update body: %v", body)
					}
					return nil
				},
			},
			{ResourceName: "coolify_private_key.test", ImportState: true, ImportStateVerify: true},
		},
	})
}

func TestPrivateKeyResourceMockGone(t *testing.T) {
	m, _ := newPrivateKeyMock(t)
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: tests.ProviderFactories,
		Steps: []resource.TestStep{
			{Config: m.ProviderConfig() + privateKeyConfig("deploy", "", testKey1)},
			{
				// Deleted outside Terraform: Read drops it and the plan recreates it.
				PreConfig:          func() { delete(m.Collection("keys"), "k1") },
				Config:             m.ProviderConfig() + privateKeyConfig("deploy", "", testKey1),
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
		},
	})
}
