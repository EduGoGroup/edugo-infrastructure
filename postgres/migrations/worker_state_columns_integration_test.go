package migrations_test

import (
	"database/sql"
	"os"
	"strings"
	"testing"

	"github.com/EduGoGroup/edugo-infrastructure/postgres/entities"
	"github.com/google/uuid"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// TestWorkerStateColumns_Shape (AR-WORKER.1 §2 y §6): verifica las 9 columnas
// nuevas en las 5 tablas tras una migración limpia, con tipos, largos,
// nulabilidad y valores por defecto exactos.
func TestWorkerStateColumns_Shape(t *testing.T) {
	db := migratedPostgres(t)

	type columnSpec struct {
		schema      string
		table       string
		column      string
		dataType    string
		charMaxLen  sql.NullInt64
		isNullable  string
		wantDefault sql.NullString
	}

	specs := []columnSpec{
		{"content", "material_pipeline_job", "outcome", "character varying", sql.NullInt64{Int64: 20, Valid: true}, "YES", sql.NullString{String: "NULL::character varying", Valid: true}},
		{"content", "material_pipeline_job", "waiting_on", "character varying", sql.NullInt64{Int64: 20, Valid: true}, "YES", sql.NullString{String: "NULL::character varying", Valid: true}},
		{"content", "material_pipeline_job", "reason_code", "character varying", sql.NullInt64{Int64: 40, Valid: true}, "YES", sql.NullString{String: "NULL::character varying", Valid: true}},
		{"content", "material_pipeline_job", "resume_count", "integer", sql.NullInt64{}, "NO", sql.NullString{String: "0", Valid: true}},
		{"content", "material_pipeline_job", "next_resume_at", "timestamp with time zone", sql.NullInt64{}, "YES", sql.NullString{}},
		{"content", "material_pipeline_chunk", "reason_code", "character varying", sql.NullInt64{Int64: 40, Valid: true}, "YES", sql.NullString{String: "NULL::character varying", Valid: true}},
		{"content", "material_pipeline_candidate", "reason_code", "character varying", sql.NullInt64{Int64: 40, Valid: true}, "YES", sql.NullString{String: "NULL::character varying", Valid: true}},
		{"assessment", "assessment_attempt_answer", "ai_review_reason", "character varying", sql.NullInt64{Int64: 40, Valid: true}, "YES", sql.NullString{String: "NULL::character varying", Valid: true}},
		{"assessment", "ai_failure", "cause_detail", "character varying", sql.NullInt64{Int64: 20, Valid: true}, "YES", sql.NullString{String: "NULL::character varying", Valid: true}},
	}

	for _, s := range specs {
		var dataType, isNullable string
		var charMaxLen sql.NullInt64
		var colDefault sql.NullString
		err := db.QueryRow(`
			SELECT data_type, character_maximum_length, is_nullable, column_default
			FROM information_schema.columns
			WHERE table_schema = $1 AND table_name = $2 AND column_name = $3`,
			s.schema, s.table, s.column,
		).Scan(&dataType, &charMaxLen, &isNullable, &colDefault)
		if err != nil {
			t.Errorf("%s.%s.%s no encontrada: %v", s.schema, s.table, s.column, err)
			continue
		}
		if dataType != s.dataType {
			t.Errorf("%s.%s.%s data_type = %q, se esperaba %q", s.schema, s.table, s.column, dataType, s.dataType)
		}
		if charMaxLen != s.charMaxLen {
			t.Errorf("%s.%s.%s character_maximum_length = %v, se esperaba %v", s.schema, s.table, s.column, charMaxLen, s.charMaxLen)
		}
		if isNullable != s.isNullable {
			t.Errorf("%s.%s.%s is_nullable = %q, se esperaba %q", s.schema, s.table, s.column, isNullable, s.isNullable)
		}
		if colDefault != s.wantDefault {
			t.Errorf("%s.%s.%s column_default = %v, se esperaba %v", s.schema, s.table, s.column, colDefault, s.wantDefault)
		}
	}

	// Verifica que resume_count tome DEFAULT 0 al insertar sin especificarlo.
	tx, err := db.Begin()
	if err != nil {
		t.Fatalf("Error abriendo transacción: %v", err)
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.Exec(`SET LOCAL session_replication_role = replica`); err != nil {
		t.Fatalf("Error desactivando FK en sesión: %v", err)
	}
	jobID := uuid.New()
	if _, err := tx.Exec(`
		INSERT INTO content.material_pipeline_job (id, material_id, school_id, requested_by_membership_id, status, phase, created_at, updated_at)
		VALUES ($1, $2, $3, $4, 'pending', 0, now(), now())`,
		jobID, uuid.New(), uuid.New(), uuid.New(),
	); err != nil {
		t.Fatalf("Error insertando material_pipeline_job por defecto: %v", err)
	}
	var resumeCount int
	if err := tx.QueryRow(`SELECT resume_count FROM content.material_pipeline_job WHERE id = $1`, jobID).Scan(&resumeCount); err != nil {
		t.Fatalf("Error leyendo resume_count: %v", err)
	}
	if resumeCount != 0 {
		t.Errorf("resume_count por defecto = %d, se esperaba 0", resumeCount)
	}
}

// TestWorkerStateColumns_NewChecks (AR-WORKER.1 §2 y §6): verifica que los 3
// CHECK nuevos aceptan NULL y sus valores válidos, y rechazan valores ajenos.
func TestWorkerStateColumns_NewChecks(t *testing.T) {
	db := migratedPostgres(t)

	tx, err := db.Begin()
	if err != nil {
		t.Fatalf("Error abriendo transacción: %v", err)
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.Exec(`SET LOCAL session_replication_role = replica`); err != nil {
		t.Fatalf("Error desactivando FK en sesión: %v", err)
	}

	execWithSavepoint := func(query string, args ...any) error {
		if _, err := tx.Exec(`SAVEPOINT sp_check`); err != nil {
			t.Fatalf("Error creando savepoint: %v", err)
		}
		_, err := tx.Exec(query, args...)
		if err != nil {
			if _, rbErr := tx.Exec(`ROLLBACK TO SAVEPOINT sp_check`); rbErr != nil {
				t.Fatalf("Error haciendo rollback a savepoint: %v", rbErr)
			}
			return err
		}
		if _, relErr := tx.Exec(`RELEASE SAVEPOINT sp_check`); relErr != nil {
			t.Fatalf("Error liberando savepoint: %v", relErr)
		}
		return nil
	}

	const insertJob = `
		INSERT INTO content.material_pipeline_job (id, material_id, school_id, requested_by_membership_id, status, phase, outcome, waiting_on, created_at, updated_at)
		VALUES ($1, $2, $3, $4, 'processing', 1, $5, $6, now(), now())`

	// outcome: NULL y 'degraded' permitidos; ajenos rechazados.
	if err := execWithSavepoint(insertJob, uuid.New(), uuid.New(), uuid.New(), uuid.New(), nil, nil); err != nil {
		t.Errorf("outcome=NULL y waiting_on=NULL deberían aceptarse: %v", err)
	}
	if err := execWithSavepoint(insertJob, uuid.New(), uuid.New(), uuid.New(), uuid.New(), "degraded", "service"); err != nil {
		t.Errorf("outcome='degraded' y waiting_on='service' deberían aceptarse: %v", err)
	}
	for _, badOutcome := range []string{"ok", "failed", "partial"} {
		err := execWithSavepoint(insertJob, uuid.New(), uuid.New(), uuid.New(), uuid.New(), badOutcome, nil)
		if err == nil {
			t.Errorf("outcome=%q debería rechazarse por material_pipeline_job_outcome_check", badOutcome)
		} else if !strings.Contains(err.Error(), "material_pipeline_job_outcome_check") {
			t.Errorf("outcome=%q: el error no nombra material_pipeline_job_outcome_check: %v", badOutcome, err)
		}
	}

	// waiting_on: valores ajenos a 'service' rechazados.
	for _, badWaiting := range []string{"worker", "data", "user"} {
		err := execWithSavepoint(insertJob, uuid.New(), uuid.New(), uuid.New(), uuid.New(), nil, badWaiting)
		if err == nil {
			t.Errorf("waiting_on=%q debería rechazarse por material_pipeline_job_waiting_on_check", badWaiting)
		} else if !strings.Contains(err.Error(), "material_pipeline_job_waiting_on_check") {
			t.Errorf("waiting_on=%q: el error no nombra material_pipeline_job_waiting_on_check: %v", badWaiting, err)
		}
	}

	// ai_failure.cause_detail: NULL y los 5 valores permitidos; ajenos rechazados.
	const insertFailure = `
		INSERT INTO assessment.ai_failure (target_type, target_id, status, cause_class, cause_detail, created_at, updated_at)
		VALUES ('attempt', $1, 'retrying', 'data', $2, now(), now())`

	if err := execWithSavepoint(insertFailure, uuid.New(), nil); err != nil {
		t.Errorf("cause_detail=NULL debería aceptarse: %v", err)
	}
	for _, validDetail := range []string{"quality", "time", "service", "data", "unknown"} {
		if err := execWithSavepoint(insertFailure, uuid.New(), validDetail); err != nil {
			t.Errorf("cause_detail=%q debería aceptarse: %v", validDetail, err)
		}
	}
	for _, badDetail := range []string{"other", "timeout", "infra"} {
		err := execWithSavepoint(insertFailure, uuid.New(), badDetail)
		if err == nil {
			t.Errorf("cause_detail=%q debería rechazarse por ai_failure_cause_detail_check", badDetail)
		} else if !strings.Contains(err.Error(), "ai_failure_cause_detail_check") {
			t.Errorf("cause_detail=%q: el error no nombra ai_failure_cause_detail_check: %v", badDetail, err)
		}
	}
}

// TestWorkerStateColumns_ExistingChecksUnchanged (AR-WORKER.1 §6 + enmienda
// 2026-12-08): verifica pg_get_constraintdef literal de los 7 CHECK previos.
func TestWorkerStateColumns_ExistingChecksUnchanged(t *testing.T) {
	db := migratedPostgres(t)

	expected := []struct {
		table   string
		conname string
		def     string
	}{
		{
			"content.material_pipeline_job",
			"material_pipeline_job_status_check",
			"CHECK (((status)::text = ANY ((ARRAY['pending'::character varying, 'processing'::character varying, 'done'::character varying, 'failed'::character varying])::text[])))",
		},
		{
			"content.material_pipeline_chunk",
			"material_pipeline_chunk_status_check",
			"CHECK (((status)::text = ANY ((ARRAY['pending'::character varying, 'processing'::character varying, 'done'::character varying, 'failed'::character varying])::text[])))",
		},
		{
			"content.material_pipeline_candidate",
			"material_pipeline_candidate_status_check",
			"CHECK (((status)::text = ANY ((ARRAY['candidate'::character varying, 'dropped_dup'::character varying, 'dropped_irrelevant'::character varying, 'selected'::character varying])::text[])))",
		},
		{
			"assessment.ai_failure",
			"ai_failure_target_type_check",
			"CHECK (((target_type)::text = ANY ((ARRAY['attempt'::character varying, 'question'::character varying])::text[])))",
		},
		{
			"assessment.ai_failure",
			"ai_failure_status_check",
			"CHECK (((status)::text = ANY ((ARRAY['retrying'::character varying, 'failed'::character varying, 'resolved'::character varying, 'cancelled'::character varying])::text[])))",
		},
		{
			"assessment.ai_failure",
			"ai_failure_cause_class_check",
			"CHECK (((cause_class)::text = ANY ((ARRAY['service'::character varying, 'data'::character varying])::text[])))",
		},
		{
			"assessment.question",
			"question_llm_prep_status_check",
			"CHECK (((llm_prep_status)::text = ANY ((ARRAY['none'::character varying, 'pending'::character varying, 'processing'::character varying, 'ready'::character varying, 'failed'::character varying, 'stale'::character varying])::text[])))",
		},
	}

	for _, tc := range expected {
		var got string
		err := db.QueryRow(`
			SELECT pg_get_constraintdef(oid)
			FROM pg_constraint
			WHERE conrelid = $1::regclass AND contype = 'c' AND conname = $2`,
			tc.table, tc.conname,
		).Scan(&got)
		if err != nil {
			t.Errorf("Error leyendo %s.%s: %v", tc.table, tc.conname, err)
			continue
		}
		if got != tc.def {
			t.Errorf("%s.%s:\n got: %q\nwant: %q", tc.table, tc.conname, got, tc.def)
		}
	}
}

// TestWorkerStateColumns_AutoMigrateExistingTableChecks (AR-WORKER.1 §10):
// comprueba empíricamente en una base vacía de pgtest si AutoMigrate crea o no
// los CHECK declarados en etiquetas GORM sobre columnas añadidas a tablas que
// ya existían antes de la migración. Las dos tablas previas se crean con un DDL
// mínimo escrito aquí (sin índices ni UNIQUE): no es el esquema 3.114.0 entero,
// así que no sustituye al ensayo del camino aditivo (§4 de la ficha).
func TestWorkerStateColumns_AutoMigrateExistingTableChecks(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}
	if os.Getenv("ENABLE_INTEGRATION_TESTS") != "true" {
		t.Skip("Set ENABLE_INTEGRATION_TESTS=true to run integration tests")
	}

	db := setupPostgres(t)
	defer func() { _ = db.Close() }()

	priorDDL := []string{
		`CREATE SCHEMA IF NOT EXISTS content`,
		`CREATE SCHEMA IF NOT EXISTS assessment`,
		`CREATE TABLE content.material_pipeline_job (
			id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
			material_id uuid NOT NULL,
			school_id uuid NOT NULL,
			requested_by_membership_id uuid NOT NULL,
			status varchar(20) NOT NULL DEFAULT 'pending',
			phase smallint NOT NULL DEFAULT 0,
			params jsonb DEFAULT NULL,
			assessment_id uuid DEFAULT NULL,
			last_error text DEFAULT NULL,
			created_at timestamptz NOT NULL,
			updated_at timestamptz NOT NULL,
			completed_at timestamptz DEFAULT NULL,
			CONSTRAINT material_pipeline_job_status_check CHECK (status IN ('pending','processing','done','failed'))
		)`,
		`CREATE TABLE assessment.ai_failure (
			id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
			target_type varchar(20) NOT NULL,
			target_id uuid NOT NULL,
			status varchar(20) NOT NULL,
			cause_class varchar(20) NOT NULL,
			last_error text DEFAULT NULL,
			retry_count integer NOT NULL DEFAULT 0,
			next_retry_at timestamptz DEFAULT NULL,
			closed_at timestamptz DEFAULT NULL,
			created_at timestamptz NOT NULL,
			updated_at timestamptz NOT NULL,
			CONSTRAINT ai_failure_target_type_check CHECK (target_type IN ('attempt','question')),
			CONSTRAINT ai_failure_status_check CHECK (status IN ('retrying','failed','resolved','cancelled')),
			CONSTRAINT ai_failure_cause_class_check CHECK (cause_class IN ('service','data'))
		)`,
	}
	for _, stmt := range priorDDL {
		if _, err := db.Exec(stmt); err != nil {
			t.Fatalf("Error creando tabla previa (%s): %v", stmt, err)
		}
	}

	gdb, err := gorm.Open(postgres.New(postgres.Config{
		Conn:       db,
		DriverName: "postgres",
	}), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("Error abriendo GORM: %v", err)
	}

	if err := gdb.AutoMigrate(&entities.MaterialPipelineJob{}, &entities.AIFailure{}); err != nil {
		t.Fatalf("Error en AutoMigrate sobre tablas existentes: %v", err)
	}

	jobChecks := checkConstraints(t, db, "content.material_pipeline_job")
	failureChecks := checkConstraints(t, db, "assessment.ai_failure")
	t.Logf("CHECK en material_pipeline_job tras AutoMigrate sobre tabla existente: %v", jobChecks)
	t.Logf("CHECK en ai_failure tras AutoMigrate sobre tabla existente: %v", failureChecks)

	for _, want := range []string{"material_pipeline_job_outcome_check", "material_pipeline_job_waiting_on_check"} {
		if !containsName(jobChecks, want) {
			t.Errorf("AutoMigrate NO creó el CHECK %s sobre tabla existente (quedan: %v)", want, jobChecks)
		}
	}
	if !containsName(failureChecks, "ai_failure_cause_detail_check") {
		t.Errorf("AutoMigrate NO creó el CHECK ai_failure_cause_detail_check sobre tabla existente (quedan: %v)", failureChecks)
	}
}

// TestPipelineChunkPageColumns_Shape (HU-PDF.3): content.material_pipeline_chunk
// gains page_from and page_to as plain nullable integers, with no default and no
// CHECK on them; a chunk written before the HU keeps both NULL.
func TestPipelineChunkPageColumns_Shape(t *testing.T) {
	db := migratedPostgres(t)

	for _, column := range []string{"page_from", "page_to"} {
		var dataType, isNullable string
		var colDefault sql.NullString
		err := db.QueryRow(`
			SELECT data_type, is_nullable, column_default
			FROM information_schema.columns
			WHERE table_schema = 'content' AND table_name = 'material_pipeline_chunk' AND column_name = $1`,
			column,
		).Scan(&dataType, &isNullable, &colDefault)
		if err != nil {
			t.Errorf("content.material_pipeline_chunk.%s no encontrada: %v", column, err)
			continue
		}
		if dataType != "integer" {
			t.Errorf("%s data_type = %q, se esperaba integer", column, dataType)
		}
		if isNullable != "YES" {
			t.Errorf("%s is_nullable = %q, se esperaba YES", column, isNullable)
		}
		if colDefault.Valid {
			t.Errorf("%s column_default = %q, se esperaba ninguno", column, colDefault.String)
		}

		var checks int
		err = db.QueryRow(`
			SELECT count(*)
			FROM information_schema.constraint_column_usage u
			JOIN information_schema.check_constraints c
			  ON c.constraint_schema = u.constraint_schema AND c.constraint_name = u.constraint_name
			WHERE u.table_schema = 'content' AND u.table_name = 'material_pipeline_chunk' AND u.column_name = $1`,
			column,
		).Scan(&checks)
		if err != nil {
			t.Errorf("contando CHECK de %s: %v", column, err)
			continue
		}
		if checks != 0 {
			t.Errorf("%s tiene %d CHECK, se esperaba 0", column, checks)
		}
	}
}
