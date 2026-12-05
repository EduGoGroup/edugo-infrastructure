package migrations

import (
	"crypto/sha256"
	"database/sql"
	"fmt"

	postgresSeeds "github.com/EduGoGroup/edugo-infrastructure/postgres/seeds"
	"github.com/EduGoGroup/edugo-infrastructure/postgres/seeds/next"
	"github.com/EduGoGroup/edugo-infrastructure/postgres/seeds/playground_v2"
	"github.com/EduGoGroup/edugo-infrastructure/postgres/seeds/system"
)

// MigrateOptions configura el comportamiento de Migrate.
type MigrateOptions struct {
	Force         bool   // Eliminar y recrear todos los schemas
	SeedUpToLayer string // Aplicar system seed hasta esta capa (vacío = todas)
	PlaygroundV2  string // Si se setea, aplica el playground v2 tras ApplySystem.
	DBUser        string // Usuario PostgreSQL (para GRANT tras drop)
	// SeedLine elige la línea de seed. Vacío o SeedLineCurrent = la de hoy
	// (system + el mundo de PlaygroundV2). SeedLineNext = la línea nueva
	// (seeds/next): salta system y playground_v2 y no admite SeedUpToLayer ni
	// PlaygroundV2.
	SeedLine string
}

// Líneas de seed que acepta MigrateOptions.SeedLine.
const (
	SeedLineCurrent = "current"
	SeedLineNext    = "next"
)

// validateSeedLine normaliza la línea ("" y "current" son la de hoy) y rechaza
// las combinaciones sin sentido. Se llama antes de tocar la base.
func validateSeedLine(opts MigrateOptions) (string, error) {
	switch opts.SeedLine {
	case "", SeedLineCurrent:
		return SeedLineCurrent, nil
	case SeedLineNext:
		if opts.PlaygroundV2 != "" || opts.SeedUpToLayer != "" {
			return "", fmt.Errorf("SeedLine %q no admite PlaygroundV2 ni SeedUpToLayer", SeedLineNext)
		}
		return SeedLineNext, nil
	default:
		return "", fmt.Errorf("SeedLine desconocida %q (válidas: %q, %q)", opts.SeedLine, SeedLineCurrent, SeedLineNext)
	}
}

// MigrateResult contiene el resultado de una migración.
type MigrateResult struct {
	Version     string // Versión del schema aplicado
	ContentHash string // Hash combinado de archivos SQL
	ExecutionID string // UUID generado por PostgreSQL
	Skipped     bool   // true si la BD ya estaba actualizada
	NeedsForce  bool   // true si hay tablas pero version/hash no coincide
	Forced      bool   // true si se ejecutó con Force=true
}

// ExpectedContentHash calcula el hash SHA256 combinado de migraciones + seeds.
func ExpectedContentHash() string {
	mHash := ComputeFilesHash()
	sHash := postgresSeeds.ComputeFilesHash()
	combined := sha256.New()
	combined.Write([]byte(mHash))
	combined.Write([]byte(sHash))
	return fmt.Sprintf("%x", combined.Sum(nil))[:16]
}

// ExpectedContentHashForLine es el hash que guarda la fila de versión de una
// base sembrada con la línea dada. Para la línea de hoy ("" o "current") es
// ExpectedContentHash, sin cambios; para "next" mezcla el hash de las
// migraciones con next.SeedVersion(), de modo que un Status sin línea diga
// «desactualizada» sobre una base de la línea nueva, y al revés.
func ExpectedContentHashForLine(line string) string {
	if line != SeedLineNext {
		return ExpectedContentHash()
	}
	combined := sha256.New()
	combined.Write([]byte(ComputeFilesHash()))
	combined.Write([]byte("seed-line:" + SeedLineNext + ":" + next.SeedVersion()))
	return fmt.Sprintf("%x", combined.Sum(nil))[:16]
}

// Migrate ejecuta el flujo completo de migración de PostgreSQL.
// Flujo: ApplyPreGORM → autoMigrateAll (GORM) → ApplyPostGORM → seeds.
// Si la BD ya tiene tablas y no se fuerza, retorna Skipped=true.
func Migrate(db *sql.DB, opts MigrateOptions) (MigrateResult, error) {
	line, err := validateSeedLine(opts)
	if err != nil {
		return MigrateResult{}, err
	}
	expectedHash := ExpectedContentHashForLine(line)

	if opts.Force {
		if err := dropSchemas(db, opts.DBUser); err != nil {
			return MigrateResult{}, fmt.Errorf("error eliminando schemas: %w", err)
		}
	} else if hasTables(db) {
		current, err := readSchemaVersion(db)
		if err == nil && current.Version == SchemaVersion && current.ContentHash == expectedHash {
			return MigrateResult{
				Version:     current.Version,
				ContentHash: current.ContentHash,
				ExecutionID: current.ExecutionID,
				Skipped:     true,
			}, nil
		}
		return MigrateResult{
			Skipped:    true,
			NeedsForce: true,
		}, nil
	}

	// Step 1: schemas, extensions, ENUM types, shared trigger functions
	if err := ApplyPreGORM(db); err != nil {
		return MigrateResult{}, fmt.Errorf("error en pre-GORM: %w", err)
	}

	// Step 2: GORM AutoMigrate (idempotent — adds missing columns/indexes)
	gdb, err := openGORM(db)
	if err != nil {
		return MigrateResult{}, fmt.Errorf("error abriendo GORM: %w", err)
	}
	if err := autoMigrateAll(gdb); err != nil {
		return MigrateResult{}, fmt.Errorf("error en AutoMigrate: %w", err)
	}

	// Step 3: triggers, views, IAM functions, partial indexes, analytics tables
	if err := ApplyPostGORM(db); err != nil {
		return MigrateResult{}, fmt.Errorf("error en post-GORM: %w", err)
	}

	if line == SeedLineNext {
		// La línea nueva trae su contrato y su mundo juntos: ni system ni
		// playground_v2 corren.
		if err := next.Apply(gdb); err != nil {
			return MigrateResult{}, fmt.Errorf("error aplicando la línea de seed %q: %w", SeedLineNext, err)
		}
	} else if err := system.ApplySystem(db, opts.SeedUpToLayer); err != nil {
		return MigrateResult{}, fmt.Errorf("error aplicando system seeds: %w", err)
	}

	if line != SeedLineNext && opts.PlaygroundV2 != "" {
		// playground_v2.Apply usa registry propio. "all" expande a los fixtures
		// autónomos (base, mp10_material, f6_representante); un escenario on-top
		// (plan 053 T5.2) falla aquí listando los usuarios ausentes, porque en una
		// BD recién forzada no existen los usuarios que crea la API (el camino es
		// migrar con base, crear los usuarios y llamar a playground_v2.ApplyOnTop).
		// Acá tratamos al valor como opaco: pasamos lo que venga desde el CLI.
		if err := playground_v2.Apply(gdb, opts.PlaygroundV2); err != nil {
			return MigrateResult{}, fmt.Errorf("error aplicando playground_v2 %q: %w", opts.PlaygroundV2, err)
		}
	}

	desc := "Migracion completa (GORM AutoMigrate)"
	if opts.Force {
		desc = "Migracion forzada (recreacion completa, GORM AutoMigrate)"
	}

	record, err := writeSchemaVersion(db, SchemaVersion, expectedHash, opts.Force, desc)
	if err != nil {
		return MigrateResult{
			Version:     SchemaVersion,
			ContentHash: expectedHash,
			Forced:      opts.Force,
		}, fmt.Errorf("migracion exitosa pero error registrando version: %w", err)
	}

	return MigrateResult{
		Version:     record.Version,
		ContentHash: record.ContentHash,
		ExecutionID: record.ExecutionID,
		Forced:      opts.Force,
	}, nil
}

// Status retorna el estado actual del schema en la BD sin modificar nada.
func Status(db *sql.DB) (*MigrateResult, error) {
	current, err := readSchemaVersion(db)
	if err != nil {
		return nil, err
	}
	expectedHash := ExpectedContentHash()
	return &MigrateResult{
		Version:     current.Version,
		ContentHash: current.ContentHash,
		ExecutionID: current.ExecutionID,
		NeedsForce:  current.Version != SchemaVersion || current.ContentHash != expectedHash,
	}, nil
}
