package migrations_test

import (
	"os"
	"testing"

	"github.com/EduGoGroup/edugo-infrastructure/postgres/internal/pgtest"
	"github.com/EduGoGroup/edugo-infrastructure/postgres/migrations"
)

func TestN5InfraGate(t *testing.T) {
	if os.Getenv("ENABLE_INTEGRATION_TESTS") != "true" {
		t.Skip("Set ENABLE_INTEGRATION_TESTS=true")
	}
	db := pgtest.NewDatabase(t)
	_, err := migrations.Migrate(db, migrations.MigrateOptions{Force: true, DBUser: "test"})
	if err != nil {
		t.Fatalf("migrate: %v", err)
	}
	var dtExists, scExists bool
	_ = db.QueryRow(`SELECT EXISTS (SELECT 1 FROM information_schema.tables WHERE table_schema='notifications' AND table_name='device_tokens')`).Scan(&dtExists)
	_ = db.QueryRow(`SELECT EXISTS (SELECT 1 FROM information_schema.tables WHERE table_schema='auth' AND table_name='service_clients')`).Scan(&scExists)
	if !dtExists {
		t.Fatal("missing notifications.device_tokens")
	}
	if !scExists {
		t.Fatal("missing auth.service_clients")
	}
	var count int
	_ = db.QueryRow(`SELECT COUNT(*) FROM auth.service_clients WHERE is_active = true AND client_id IN ('edugo-worker','edugo-api-learning')`).Scan(&count)
	if count != 2 {
		t.Fatalf("expected 2 active M2M clients, got %d", count)
	}
	var idx1, idx2 bool
	_ = db.QueryRow(`SELECT EXISTS (SELECT 1 FROM pg_indexes WHERE indexname='idx_device_tokens_user_active')`).Scan(&idx1)
	_ = db.QueryRow(`SELECT EXISTS (SELECT 1 FROM pg_indexes WHERE indexname='idx_service_clients_active')`).Scan(&idx2)
	if !idx1 || !idx2 {
		t.Fatalf("partial indexes missing: device=%v service=%v", idx1, idx2)
	}
}
