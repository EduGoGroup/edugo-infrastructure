// Package testdb provee un helper compartido para los tests integration
// del seed E2E (paquete `seeds/e2e`). Encapsula el setup de Postgres
// con dos modos:
//
//   - Local (default): pide una base vacía a `pgtest` (un servidor
//     Postgres por corrida), aplica migrations completas y el
//     production seed. Útil para CI local y nightly contra Docker.
//   - Cloud (override): si la variable POSTGRES_URI está definida en el
//     environment, abre conexión directa a esa URI (Neon u otro) sin
//     levantar contenedor. Útil para los benchmarks que miden la cota
//     real contra cloud.
//
// El cleanup de la base y de la conexión se registra con
// tb.Cleanup() — no es necesario llamarlo manualmente desde el test.
package testdb

import (
	"context"
	"database/sql"
	"os"
	"testing"

	_ "github.com/lib/pq"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"

	"github.com/EduGoGroup/edugo-infrastructure/postgres/internal/pgtest"
	"github.com/EduGoGroup/edugo-infrastructure/postgres/migrations"
	"github.com/EduGoGroup/edugo-infrastructure/postgres/seeds/system"
)

// StartPostgres prepara una BD lista para los tests integration del
// seed E2E. Si POSTGRES_URI está definido, abre conexión directa contra
// esa URI y asume que ya tiene migrations + production seed aplicados
// (modo cloud / Neon). En caso contrario, pide una base vacía a
// `pgtest` (un servidor por corrida), aplica
// migrations.Migrate(Force=true) y system.ApplySystem sobre la BD
// efímera.
//
// Devuelve el *gorm.DB listo para usar. La conexión se cierra y la base
// se borra automáticamente con tb.Cleanup().
func StartPostgres(tb testing.TB) *gorm.DB {
	tb.Helper()
	if uri := os.Getenv("POSTGRES_URI"); uri != "" {
		return openExisting(tb, uri)
	}
	return startContainer(tb, "")
}

// StartPostgresUpTo es igual que StartPostgres pero limita el system
// seed a las capas hasta `upToLayer` inclusive (vacío = todas). Útil
// para scenarios cuyo assert depende de aislamiento de capa (p.ej.
// l3_isolation, que validan ausencia de filas introducidas por L4).
//
// En modo cloud (POSTGRES_URI definido) `upToLayer` se ignora — la BD
// remota se asume ya seedeada.
func StartPostgresUpTo(tb testing.TB, upToLayer string) *gorm.DB {
	tb.Helper()
	if uri := os.Getenv("POSTGRES_URI"); uri != "" {
		return openExisting(tb, uri)
	}
	return startContainer(tb, upToLayer)
}

// openExisting abre una conexión directa contra una URI existente
// (modo cloud). No aplica migrations ni seeds: asume que la BD ya está
// preparada.
func openExisting(tb testing.TB, uri string) *gorm.DB {
	tb.Helper()
	sqlDB, err := sql.Open("postgres", uri)
	if err != nil {
		tb.Fatalf("testdb: sql.Open POSTGRES_URI: %v", err)
	}
	if err := sqlDB.PingContext(context.Background()); err != nil {
		tb.Fatalf("testdb: ping POSTGRES_URI: %v", err)
	}
	tb.Cleanup(func() { _ = sqlDB.Close() })
	return openGORM(tb, sqlDB)
}

// startContainer pide una base vacía a `pgtest` (un servidor Postgres
// por corrida), aplica las migraciones completas (Force=true) y el
// production seed mínimo que las fixtures E2E necesitan (resources, roles, permisos, ui_config).
// Mantiene paridad con el patrón canónico de
// migrations/migrations_integration_test.go.
func startContainer(tb testing.TB, upToLayer string) *gorm.DB {
	tb.Helper()
	sqlDB := pgtest.NewDatabase(tb)

	if _, err := migrations.Migrate(sqlDB, migrations.MigrateOptions{
		Force:         true,
		DBUser:        "test",
		SeedUpToLayer: upToLayer,
	}); err != nil {
		tb.Fatalf("testdb: migrations.Migrate: %v", err)
	}
	// migrations.Migrate ya aplica el system seed cuando opts.Force
	// dispara el flujo completo; lo invocamos de nuevo para cubrir el
	// caso (poco probable en este helper) de un no-op donde la BD haya
	// quedado con tablas pero sin seeds. Es idempotente vía OnConflict.
	if err := system.ApplySystem(sqlDB, upToLayer); err != nil {
		tb.Fatalf("testdb: system.ApplySystem: %v", err)
	}
	return openGORM(tb, sqlDB)
}

// openGORM envuelve un *sql.DB en gorm.DB con logger silencioso.
func openGORM(tb testing.TB, sqlDB *sql.DB) *gorm.DB {
	tb.Helper()
	gdb, err := gorm.Open(postgres.New(postgres.Config{Conn: sqlDB}), &gorm.Config{
		Logger: gormlogger.Default.LogMode(gormlogger.Silent),
	})
	if err != nil {
		tb.Fatalf("testdb: gorm.Open: %v", err)
	}
	return gdb
}

// IntegrationGate decide si los tests integration deben correr. Devuelve
// true si ENABLE_INTEGRATION_TESTS=true. El caller suele invocarla así:
//
//	if !testdb.IntegrationGate() {
//	    t.Skip("Set ENABLE_INTEGRATION_TESTS=true to run integration tests")
//	}
func IntegrationGate() bool {
	return os.Getenv("ENABLE_INTEGRATION_TESTS") == "true"
}
