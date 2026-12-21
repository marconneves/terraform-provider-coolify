package destination_test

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

func newDestinationMock(t *testing.T) (*tests.MockCoolify, *recorder) {
	m := tests.NewMockCoolify(t)
	rec := &recorder{bodies: map[string][]map[string]any{}}
	dests := m.Collection("destinations")
	created := 0
	m.Handle("POST", "/api/v1/servers/{server}/destinations", func(r *tests.MockRequest) (int, any) {
		rec.add(r)
		created++
		uuid := fmt.Sprintf("d%d", created)
		d := map[string]any{
			"uuid": uuid, "name": "generated-name", "network": r.Body["network"], "type": "standalone",
			"server_uuid": r.Vars["server"], "created_at": "2024-01-01T00:00:00Z", "updated_at": "2024-01-01T00:00:00Z",
		}
		tests.Merge(d, r.Body)
		dests[uuid] = d
		return 201, d
	})
	m.Handle("GET", "/api/v1/destinations/{uuid}", func(r *tests.MockRequest) (int, any) {
		if d, ok := dests[r.Vars["uuid"]]; ok {
			return 200, d
		}
		return 404, map[string]any{"message": "Destination not found."}
	})
	m.Handle("PATCH", "/api/v1/destinations/{uuid}", func(r *tests.MockRequest) (int, any) {
		rec.add(r)
		d := tests.As[map[string]any](dests[r.Vars["uuid"]])
		tests.Merge(d, r.Body)
		return 200, d
	})
	m.Handle("DELETE", "/api/v1/destinations/{uuid}", func(r *tests.MockRequest) (int, any) {
		delete(dests, r.Vars["uuid"])
		return 200, map[string]any{"message": "Destination deleted."}
	})
	return m, rec
}

func destinationConfig(network, name string) string {
	n := ""
	if name != "" {
		n = fmt.Sprintf("name = %q", name)
	}
	return fmt.Sprintf(`
resource "coolify_destination" "test" {
  server_uuid = "srv1"
  network     = %q
  %s
}
`, network, n)
}

func TestDestinationResourceMock(t *testing.T) {
	m, rec := newDestinationMock(t)
	var firstID string
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: tests.ProviderFactories,
		CheckDestroy: func(*terraform.State) error {
			if len(m.Collection("destinations")) != 0 {
				return fmt.Errorf("destinations left: %v", m.Collection("destinations"))
			}
			return nil
		},
		Steps: []resource.TestStep{
			{
				Config: m.ProviderConfig() + destinationConfig("net-a", ""),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("coolify_destination.test", "name", "generated-name"),
					resource.TestCheckResourceAttr("coolify_destination.test", "type", "standalone"),
					resource.TestCheckResourceAttr("coolify_destination.test", "server_uuid", "srv1"),
					func(s *terraform.State) error {
						firstID = s.RootModule().Resources["coolify_destination.test"].Primary.ID
						body := rec.last("POST /api/v1/servers/srv1/destinations")
						if len(body) != 1 || body["network"] != "net-a" {
							return fmt.Errorf("unexpected create body: %v", body)
						}
						return nil
					},
				),
			},
			{
				Config: m.ProviderConfig() + destinationConfig("net-a", "apps"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("coolify_destination.test", "name", "apps"),
					func(s *terraform.State) error {
						if id := s.RootModule().Resources["coolify_destination.test"].Primary.ID; id != firstID {
							return fmt.Errorf("renaming must update in place, id %s -> %s", firstID, id)
						}
						if body := rec.last("PATCH /api/v1/destinations/" + firstID); len(body) != 1 || body["name"] != "apps" {
							return fmt.Errorf("unexpected update body: %v", body)
						}
						return nil
					},
				),
			},
			{ResourceName: "coolify_destination.test", ImportState: true, ImportStateVerify: true},
			{
				// A new network replaces the destination.
				Config: m.ProviderConfig() + destinationConfig("net-b", "apps"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("coolify_destination.test", "network", "net-b"),
					func(s *terraform.State) error {
						if id := s.RootModule().Resources["coolify_destination.test"].Primary.ID; id == firstID {
							return fmt.Errorf("changing the network must replace the destination")
						}
						if !m.Called("DELETE /api/v1/destinations/" + firstID) {
							return fmt.Errorf("old destination was not deleted")
						}
						return nil
					},
				),
			},
		},
	})
}
