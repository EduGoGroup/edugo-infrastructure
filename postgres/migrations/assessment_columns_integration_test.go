package migrations_test

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"github.com/EduGoGroup/edugo-infrastructure/postgres/entities"
)

// TestAssessmentHasOnePassThreshold (AR-06.7): una sola nota de corte, obligatoria y sin
// valor por defecto.
func TestAssessmentHasOnePassThreshold(t *testing.T) {
	db := migratedPostgres(t)

	count := func(query string) (n int) {
		t.Helper()
		if err := db.QueryRow(query).Scan(&n); err != nil {
			t.Fatalf("%s: %v", query, err)
		}
		return n
	}
	if n := count(`SELECT count(*) FROM information_schema.columns WHERE table_schema = 'assessment'
		AND table_name = 'assessment' AND column_name IN ('passing_score', 'mongo_document_id')`); n != 0 {
		t.Errorf("columnas retiradas que siguen = %d", n)
	}
	if n := count(`SELECT count(*) FROM information_schema.columns WHERE table_schema = 'assessment'
		AND table_name = 'assessment' AND column_name = 'pass_threshold' AND is_nullable = 'NO' AND column_default IS NULL`); n != 1 {
		t.Error("pass_threshold tiene que ser obligatoria y sin valor por defecto")
	}
	if n := count(`SELECT count(*) FROM pg_indexes WHERE indexname = 'assessment_mongo_unique'`); n != 0 {
		t.Error("sigue el índice assessment_mongo_unique")
	}
	if checks := checkConstraints(t, db, "assessment.assessment"); len(checks) != 0 {
		t.Errorf("assessment.assessment no lleva CHECK, tiene %v", checks)
	}
}

// TestAssessmentEmptyValuesAreKept (AR-06.7c): 0 puntos y no enseñar las correctas son datos, y la entidad
// los guarda. Quien inserta en SQL sin nombrar la columna sigue recibiendo su valor por defecto.
func TestAssessmentEmptyValuesAreKept(t *testing.T) {
	db := migratedPostgres(t)
	gormDB, err := gorm.Open(postgres.New(postgres.Config{Conn: db}), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	insert := func(query string, args ...any) (id uuid.UUID) {
		t.Helper()
		if err := db.QueryRow(query+" RETURNING id", args...).Scan(&id); err != nil {
			t.Fatalf("%s: %v", query, err)
		}
		return id
	}
	school := insert(`INSERT INTO academic.schools (name, code, subscription_tier, created_at, updated_at) VALUES ('Escuela', 'empty-values', 'free', now(), now())`)
	person := insert(`INSERT INTO auth.users (email, first_name, last_name, created_at, updated_at) VALUES ('empty-values@edugo.test', 'Ana', 'Paz', now(), now())`)
	subject := insert(`INSERT INTO academic.subjects (school_id, name, created_at, updated_at) VALUES ($1, 'Historia', now(), now())`, school)

	now := time.Now().UTC()
	assessment := entities.Assessment{ID: uuid.New(), SchoolID: school, CreatedByUserID: person, SubjectID: subject, Title: "Con la entidad",
		SourceType: "manual", Status: "draft", Purpose: "exam", PassThreshold: 60, CreatedAt: now, UpdatedAt: now}
	if err := gormDB.Create(&assessment).Error; err != nil {
		t.Fatal(err)
	}
	question := entities.Question{ID: uuid.New(), AssessmentID: assessment.ID, QuestionText: "¿Cuál?", QuestionType: "open_ended",
		LLMPrepStatus: "none", CreatedAt: now, UpdatedAt: now}
	if err := gormDB.Create(&question).Error; err != nil {
		t.Fatal(err)
	}
	bySQL := insert(`INSERT INTO assessment.assessment (school_id, created_by_user_id, subject_id, title, pass_threshold, created_at, updated_at)
		VALUES ($1, $2, $3, 'En SQL', 60, now(), now())`, school, person, subject)
	insert(`INSERT INTO assessment.question (assessment_id, question_text, question_type, created_at, updated_at) VALUES ($1, '¿Cuál?', 'open_ended', now(), now())`, bySQL)

	for _, want := range []struct {
		name         string
		id           uuid.UUID
		showsCorrect bool
		points       int
	}{{"la entidad vacía", assessment.ID, false, 0}, {"un INSERT sin la columna", bySQL, true, 1}} {
		var shows bool
		var points int
		if err := db.QueryRow(`SELECT a.show_correct_answers, q.points FROM assessment.assessment a JOIN assessment.question q ON q.assessment_id = a.id WHERE a.id = $1`, want.id).
			Scan(&shows, &points); err != nil {
			t.Fatal(err)
		}
		if shows != want.showsCorrect || points != want.points {
			t.Errorf("%s guarda show_correct_answers = %v y points = %d; se esperaba %v y %d", want.name, shows, points, want.showsCorrect, want.points)
		}
	}
}
