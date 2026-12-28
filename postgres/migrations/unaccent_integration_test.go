package migrations_test

import (
	"testing"

	"github.com/EduGoGroup/edugo-infrastructure/postgres/migrations"
)

// TestUnaccentExtension (AR-06.3): la base recién migrada sabe comparar sin
// tildes. La función vive en `public`, que es donde la buscan learning y
// academic, y repetir la migración no falla.
func TestUnaccentExtension(t *testing.T) {
	db := migratedPostgres(t)

	check := func(moment string) {
		t.Helper()
		var got string
		if err := db.QueryRow(`SELECT public.unaccent('Fracción')`).Scan(&got); err != nil {
			t.Fatalf("%s: unaccent: %v", moment, err)
		}
		if got != "Fraccion" {
			t.Errorf("%s: unaccent('Fracción') = %q, se esperaba %q", moment, got, "Fraccion")
		}
		var schema string
		if err := db.QueryRow(`SELECT n.nspname FROM pg_extension e
			JOIN pg_namespace n ON n.oid = e.extnamespace WHERE e.extname = 'unaccent'`).Scan(&schema); err != nil {
			t.Fatalf("%s: esquema de la extensión: %v", moment, err)
		}
		if schema != "public" {
			t.Errorf("%s: la extensión vive en %q, se esperaba public", moment, schema)
		}
	}

	check("primera migración")
	if _, err := migrations.Migrate(db, migrations.MigrateOptions{Force: true, DBUser: "test"}); err != nil {
		t.Fatalf("segunda migración: %v", err)
	}
	check("segunda migración")
}
