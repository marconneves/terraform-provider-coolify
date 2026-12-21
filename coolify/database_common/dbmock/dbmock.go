// Package dbmock is a test helper: an in-memory Coolify that serves the
// database and database backup endpoints, shaped like the Coolify OpenAPI.
// Import it from _test.go files only.
package dbmock

import (
	"encoding/base64"
	"fmt"
	"reflect"
	"sort"
	"strings"
	"sync"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/marconneves/terraform-provider-coolify/shared/tests"
)

// Mock wraps tests.MockCoolify and records the JSON body of every request.
type Mock struct {
	*tests.MockCoolify
	mu     sync.Mutex
	bodies map[string][]map[string]any
	seq    int
}

// confFields are sent base64-encoded and stored decoded, like Coolify does.
var confFields = map[string]bool{
	"postgres_conf": true, "redis_conf": true, "keydb_conf": true, "mongo_conf": true,
	"mysql_conf": true, "mariadb_conf": true,
}

// placementFields are create-only fields that Coolify does not store on the
// database row as such.
var placementFields = map[string]bool{
	"server_uuid": true, "project_uuid": true, "environment_name": true, "environment_uuid": true,
	"destination_uuid": true, "instant_deploy": true, "tags": true,
}

// generated are the values Coolify generates when the create request does
// not carry them.
var generated = map[string]map[string]any{
	"mongodb":    {"image": "mongo:7", "mongo_initdb_root_username": "root", "mongo_initdb_root_password": "generated-mongo-pass", "mongo_initdb_database": "default", "mongo_conf": nil},
	"keydb":      {"image": "eqalpha/keydb:latest", "keydb_password": "generated-keydb-pass", "keydb_conf": nil},
	"dragonfly":  {"image": "docker.dragonflydb.io/dragonflydb/dragonfly", "dragonfly_password": "generated-dragonfly-pass"},
	"clickhouse": {"image": "clickhouse/clickhouse-server:25.3", "clickhouse_admin_user": "default", "clickhouse_admin_password": "generated-clickhouse-pass", "clickhouse_db": "default"},
	"influxdb":   {"image": "influxdb:2", "influxdb_admin_user": "admin", "influxdb_admin_password": "generated-influx-pass", "influxdb_admin_token": "generated-influx-token", "influxdb_org": "coolify", "influxdb_bucket": "default"},
	"postgresql": {"image": "postgres:17-alpine", "postgres_user": "postgres", "postgres_password": "generated-pg-pass", "postgres_db": "postgres", "postgres_conf": nil, "postgres_initdb_args": nil, "postgres_host_auth_method": nil},
	"redis":      {"image": "valkey/valkey:9-alpine", "redis_password": "generated-redis-pass", "redis_conf": nil},
	"mysql":      {"image": "mysql:8", "mysql_root_password": "generated-root", "mysql_user": "mysql", "mysql_password": "generated-mysql-pass", "mysql_database": "default", "mysql_conf": nil},
	"mariadb":    {"image": "mariadb:11", "mariadb_root_password": "generated-root", "mariadb_user": "mariadb", "mariadb_password": "generated-mariadb-pass", "mariadb_database": "default", "mariadb_conf": nil},
}

// New starts the fake Coolify with the database routes registered.
func New(t *testing.T) *Mock {
	m := &Mock{MockCoolify: tests.NewMockCoolify(t), bodies: map[string][]map[string]any{}}
	dbs := m.Collection("databases")
	backups := m.Collection("backups")

	record := func(r *tests.MockRequest) {
		m.mu.Lock()
		defer m.mu.Unlock()
		key := r.Method + " " + r.Path
		m.bodies[key] = append(m.bodies[key], r.Body)
	}
	decode := func(k string, v any) (any, error) {
		if !confFields[k] {
			return v, nil
		}
		s, ok := v.(string)
		if !ok {
			return v, nil
		}
		b, err := base64.StdEncoding.DecodeString(s)
		if err != nil {
			return nil, fmt.Errorf("The %s should be base64 encoded.", k)
		}
		return string(b), nil
	}
	notFound := map[string]any{"message": "Database not found."}

	m.Handle("POST", "/api/v1/databases/{kind}", func(r *tests.MockRequest) (int, any) {
		record(r)
		kind := r.Vars["kind"]
		defaults, ok := generated[kind]
		if !ok {
			return 404, map[string]any{"message": "Not found."}
		}
		m.mu.Lock()
		m.seq++
		uuid := fmt.Sprintf("db-%s-%d", kind, m.seq)
		m.mu.Unlock()
		db := map[string]any{
			"uuid": uuid, "name": "database-" + uuid, "description": nil,
			"public_port": nil, "public_port_timeout": 3600, "is_public": false,
			"status": "exited", "database_type": "standalone-" + kind,
			"limits_cpu_shares": 1024, "limits_cpus": "0", "limits_cpuset": nil, "limits_memory": "0",
			"limits_memory_reservation": "0", "limits_memory_swap": "0", "limits_memory_swappiness": 60,
			"internal_db_url": kind + "://internal", "external_db_url": "", "server_status": true,
			"destination": map[string]any{"uuid": "dest-1", "server": map[string]any{"uuid": r.Body["server_uuid"]}},
			"environment": map[string]any{"id": 1, "name": r.Body["environment_name"], "project": map[string]any{"uuid": r.Body["project_uuid"]}},
			"created_at":  "2026-01-01T00:00:00.000000Z", "updated_at": "2026-01-01T00:00:00.000000Z",
		}
		tests.Merge(db, defaults)
		for k, v := range r.Body {
			if placementFields[k] {
				continue
			}
			dv, err := decode(k, v)
			if err != nil {
				return 422, map[string]any{"message": "Validation failed.", "errors": map[string]any{k: err.Error()}}
			}
			db[k] = dv
		}
		if b, _ := r.Body["instant_deploy"].(bool); b {
			db["status"] = "running:healthy"
		}
		dbs[uuid] = db
		return 201, map[string]any{"uuid": uuid, "internal_db_url": db["internal_db_url"]}
	})
	m.Handle("GET", "/api/v1/databases/{uuid}", func(r *tests.MockRequest) (int, any) {
		if db, ok := dbs[r.Vars["uuid"]]; ok {
			return 200, db
		}
		return 404, notFound
	})
	m.Handle("PATCH", "/api/v1/databases/{uuid}", func(r *tests.MockRequest) (int, any) {
		record(r)
		db, ok := dbs[r.Vars["uuid"]].(map[string]any)
		if !ok {
			return 404, notFound
		}
		for k, v := range r.Body {
			if k == "instant_deploy" {
				continue
			}
			dv, err := decode(k, v)
			if err != nil {
				return 422, map[string]any{"message": "Validation failed.", "errors": map[string]any{k: err.Error()}}
			}
			db[k] = dv
		}
		return 200, map[string]any{"message": "Database updated."}
	})
	m.Handle("POST", "/api/v1/databases/{uuid}/start", func(r *tests.MockRequest) (int, any) {
		db, ok := dbs[r.Vars["uuid"]].(map[string]any)
		if !ok {
			return 404, notFound
		}
		db["status"] = "running:healthy"
		return 200, map[string]any{"message": "Database starting request queued."}
	})
	m.Handle("DELETE", "/api/v1/databases/{uuid}", func(r *tests.MockRequest) (int, any) {
		if _, ok := dbs[r.Vars["uuid"]]; !ok {
			return 404, notFound
		}
		delete(dbs, r.Vars["uuid"])
		return 200, map[string]any{"message": "Database deletion request queued."}
	})

	backupNotFound := map[string]any{"message": "Backup configuration not found."}
	m.Handle("GET", "/api/v1/databases/{uuid}/backups", func(r *tests.MockRequest) (int, any) {
		if _, ok := dbs[r.Vars["uuid"]]; !ok {
			return 404, notFound
		}
		list := []any{}
		keys := make([]string, 0, len(backups))
		for k := range backups {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			b := tests.As[map[string]any](backups[k])
			if b["database_uuid"] == r.Vars["uuid"] {
				list = append(list, b["data"])
			}
		}
		return 200, list
	})
	m.Handle("POST", "/api/v1/databases/{uuid}/backups", func(r *tests.MockRequest) (int, any) {
		record(r)
		if _, ok := dbs[r.Vars["uuid"]]; !ok {
			return 404, notFound
		}
		if _, ok := r.Body["frequency"]; !ok {
			return 422, map[string]any{"message": "Validation failed.", "errors": map[string]any{"frequency": "The frequency field is required."}}
		}
		m.mu.Lock()
		m.seq++
		uuid := fmt.Sprintf("bk-%d", m.seq)
		m.mu.Unlock()
		// Decimal columns come back as strings, booleans as booleans.
		data := map[string]any{
			"id": m.seq, "uuid": uuid, "enabled": true, "save_s3": false, "disable_local_backup": false,
			"s3_storage_id": nil, "s3_storage_uuid": nil, "s3_storage_uuids": []any{},
			"databases_to_backup": nil, "dump_all": false,
			"database_backup_retention_amount_locally": 0, "database_backup_retention_days_locally": 0,
			"database_backup_retention_max_storage_locally": "0.0000000",
			"database_backup_retention_amount_s3":           0, "database_backup_retention_days_s3": 0,
			"database_backup_retention_max_storage_s3": "0.0000000",
			"timeout": 3600, "missing_backup_notification_days": 7, "executions": []any{},
		}
		mergeBackup(data, r.Body)
		backups[uuid] = map[string]any{"database_uuid": r.Vars["uuid"], "data": data}
		return 201, map[string]any{"uuid": uuid, "message": "Backup configuration created successfully."}
	})
	m.Handle("PATCH", "/api/v1/databases/{uuid}/backups/{backup}", func(r *tests.MockRequest) (int, any) {
		record(r)
		b, ok := backups[r.Vars["backup"]].(map[string]any)
		if !ok || b["database_uuid"] != r.Vars["uuid"] {
			return 404, backupNotFound
		}
		mergeBackup(tests.As[map[string]any](b["data"]), r.Body)
		return 200, map[string]any{"message": "Database backup configuration updated"}
	})
	m.Handle("DELETE", "/api/v1/databases/{uuid}/backups/{backup}", func(r *tests.MockRequest) (int, any) {
		b, ok := backups[r.Vars["backup"]].(map[string]any)
		if !ok || b["database_uuid"] != r.Vars["uuid"] {
			return 404, backupNotFound
		}
		delete(backups, r.Vars["backup"])
		return 200, map[string]any{"message": "Backup configuration and all executions deleted."}
	})
	return m
}

func mergeBackup(dst, body map[string]any) {
	for k, v := range body {
		switch k {
		case "backup_now", "s3_storage_uuids":
			continue
		case "database_backup_retention_max_storage_locally", "database_backup_retention_max_storage_s3":
			if f, ok := v.(float64); ok {
				v = fmt.Sprintf("%.7f", f)
			}
		}
		dst[k] = v
	}
}

// Bodies returns the JSON bodies sent to "METHOD /path", in order.
func (m *Mock) Bodies(call string) []map[string]any {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]map[string]any(nil), m.bodies[call]...)
}

// SetDatabase changes fields of a stored database, as if done outside Terraform.
func (m *Mock) SetDatabase(uuid string, fields map[string]any) {
	if db, ok := m.Collection("databases")[uuid].(map[string]any); ok {
		tests.Merge(db, fields)
	}
}

// CheckBody checks that request number n (0-based; -1 is the last) sent to
// call has exactly want as body. Values are compared after JSON decoding
// (numbers are float64).
func (m *Mock) CheckBody(call string, n int, want map[string]any) func(*terraform.State) error {
	return func(*terraform.State) error {
		got, err := m.body(call, n)
		if err != nil {
			return err
		}
		if !reflect.DeepEqual(got, want) {
			return fmt.Errorf("%s body #%d:\n got  %v\n want %v", call, n, got, want)
		}
		return nil
	}
}

// CheckBodyHas checks that the body of request n to call carries the keys of
// want with those values, and none of the keys in absent.
func (m *Mock) CheckBodyHas(call string, n int, want map[string]any, absent ...string) func(*terraform.State) error {
	return func(*terraform.State) error {
		got, err := m.body(call, n)
		if err != nil {
			return err
		}
		var problems []string
		for k, v := range want {
			if gv, ok := got[k]; !ok || !reflect.DeepEqual(gv, v) {
				problems = append(problems, fmt.Sprintf("%s = %v (want %v)", k, gv, v))
			}
		}
		for _, k := range absent {
			if gv, ok := got[k]; ok {
				problems = append(problems, fmt.Sprintf("%s = %v (want absent)", k, gv))
			}
		}
		if len(problems) > 0 {
			return fmt.Errorf("%s body #%d: %s\nbody: %v", call, n, strings.Join(problems, "; "), got)
		}
		return nil
	}
}

// CheckCalls checks the number of requests sent to call.
func (m *Mock) CheckCalls(call string, want int) func(*terraform.State) error {
	return func(*terraform.State) error {
		got := 0
		for _, c := range m.MockCoolify.Calls {
			if c == call {
				got++
			}
		}
		if got != want {
			return fmt.Errorf("%s called %d times, want %d", call, got, want)
		}
		return nil
	}
}

func (m *Mock) body(call string, n int) (map[string]any, error) {
	bodies := m.Bodies(call)
	if n < 0 {
		n = len(bodies) + n
	}
	if n < 0 || n >= len(bodies) {
		return nil, fmt.Errorf("%s: no request #%d (got %d)", call, n, len(bodies))
	}
	return bodies[n], nil
}
