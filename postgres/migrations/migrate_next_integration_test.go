//go:build integration
// +build integration

package migrations_test

import (
	"database/sql"
	"os"
	"strings"
	"testing"

	"github.com/EduGoGroup/edugo-infrastructure/postgres/migrations"
	"github.com/EduGoGroup/edugo-infrastructure/postgres/seeds/next"
)

func countRows(t *testing.T, db *sql.DB, query string) int {
	t.Helper()
	var n int
	if err := db.QueryRow(query).Scan(&n); err != nil {
		t.Fatalf("%s: %v", query, err)
	}
	return n
}

// TestMigrateSeedLine cubre la rama de la línea de seed en Migrate: la nueva
// siembra seeds/next y no system; sin línea hace lo de hoy; las combinaciones
// sin sentido fallan antes de tocar la base; y la fila de versión distingue las
// dos líneas.
func TestMigrateSeedLine(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}
	if os.Getenv("ENABLE_INTEGRATION_TESTS") != "true" {
		t.Skip("Set ENABLE_INTEGRATION_TESTS=true to run integration tests")
	}

	db := setupPostgres(t)
	defer func() { _ = db.Close() }()

	// 1. Sin línea: lo de hoy (la regresión).
	current, err := migrations.Migrate(db, migrations.MigrateOptions{Force: true, DBUser: "test"})
	if err != nil {
		t.Fatalf("Migrate without a line: %v", err)
	}
	if current.ContentHash != migrations.ExpectedContentHash() {
		t.Errorf("current line hash = %q, want ExpectedContentHash %q", current.ContentHash, migrations.ExpectedContentHash())
	}
	systemRoles := countRows(t, db, `SELECT count(*) FROM iam.roles`)
	if systemRoles <= 3 {
		t.Fatalf("the current line left %d roles, want the whole system seed", systemRoles)
	}
	status, err := migrations.Status(db)
	if err != nil || status.NeedsForce {
		t.Fatalf("Status on the current line: needsForce=%v err=%v", status != nil && status.NeedsForce, err)
	}

	// 2. Las combinaciones inválidas fallan sin borrar nada.
	invalid := []migrations.MigrateOptions{
		{Force: true, DBUser: "test", SeedLine: migrations.SeedLineNext, PlaygroundV2: "base"},
		{Force: true, DBUser: "test", SeedLine: migrations.SeedLineNext, SeedUpToLayer: "L0-minimal"},
		{Force: true, DBUser: "test", SeedLine: "beta"},
	}
	for _, opts := range invalid {
		if _, err := migrations.Migrate(db, opts); err == nil || !strings.Contains(err.Error(), "SeedLine") {
			t.Errorf("Migrate(%+v) error = %v, want a SeedLine error", opts, err)
		}
		if got := countRows(t, db, `SELECT count(*) FROM iam.roles`); got != systemRoles {
			t.Fatalf("an invalid SeedLine touched the database: roles %d -> %d", systemRoles, got)
		}
	}

	// 3. Sobre una base de la línea de hoy, pedir la nueva sin forzar no la da
	//    por al día.
	skipped, err := migrations.Migrate(db, migrations.MigrateOptions{DBUser: "test", SeedLine: migrations.SeedLineNext})
	if err != nil || !skipped.Skipped || !skipped.NeedsForce {
		t.Fatalf("Migrate next without force on a current base = %+v, err %v; want Skipped and NeedsForce", skipped, err)
	}

	// 4. La línea nueva: siembra seeds/next y nada de system.
	line, err := migrations.Migrate(db, migrations.MigrateOptions{Force: true, DBUser: "test", SeedLine: migrations.SeedLineNext})
	if err != nil {
		t.Fatalf("Migrate with the next line: %v", err)
	}
	// Los roles y las claves de la línea crecen con cada MVP/historia (AR-03.1
	// suma `guardian`, HU-02.1 sumó permisos): se cuentan desde su contrato.
	if got, want := countRows(t, db, `SELECT count(*) FROM iam.roles`), len(next.BuildContract().Roles); got != want {
		t.Errorf("the next line left %d roles, want %d", got, want)
	}
	// Las claves de la línea crecen con cada historia (HU-02.1 suma las de
	// materiales): se cuentan desde su contrato.
	if got, want := countRows(t, db, `SELECT count(*) FROM iam.permissions`), len(next.BuildContract().Permissions); got != want {
		t.Errorf("the next line left %d permissions, want %d", got, want)
	}
	if got := countRows(t, db, `SELECT count(*) FROM academic.schools`); got != 2 {
		t.Errorf("the next line left %d schools, want 2", got)
	}
	if got := countRows(t, db, `SELECT count(*) FROM auth.users WHERE email = 'super_admin@edugo.system'`); got != 0 {
		t.Errorf("the system bootstrap user is in a next-line base")
	}

	// 5. La fila de versión guarda el hash de la línea: distinto del de hoy.
	if line.ContentHash != migrations.ExpectedContentHashForLine(migrations.SeedLineNext) {
		t.Errorf("next line hash = %q, want %q", line.ContentHash, migrations.ExpectedContentHashForLine(migrations.SeedLineNext))
	}
	if line.ContentHash == migrations.ExpectedContentHash() {
		t.Errorf("the next line stores the same hash as the current one")
	}
	if migrations.ExpectedContentHashForLine("") != migrations.ExpectedContentHash() ||
		migrations.ExpectedContentHashForLine(migrations.SeedLineCurrent) != migrations.ExpectedContentHash() {
		t.Errorf("the current line hash changed")
	}

	// 6. Un Status sin línea no da «al día» a una base de la línea nueva.
	status, err = migrations.Status(db)
	if err != nil {
		t.Fatalf("Status on a next-line base: %v", err)
	}
	if !status.NeedsForce {
		t.Errorf("Status without a line says a next-line base is up to date")
	}

	// 7. Con la línea y sin forzar, sí está al día; sin línea, pide forzar.
	again, err := migrations.Migrate(db, migrations.MigrateOptions{DBUser: "test", SeedLine: migrations.SeedLineNext})
	if err != nil || !again.Skipped || again.NeedsForce {
		t.Errorf("Migrate next without force on a next base = %+v, err %v; want Skipped without NeedsForce", again, err)
	}
	other, err := migrations.Migrate(db, migrations.MigrateOptions{DBUser: "test"})
	if err != nil || !other.Skipped || !other.NeedsForce {
		t.Errorf("Migrate current without force on a next base = %+v, err %v; want Skipped and NeedsForce", other, err)
	}
}
