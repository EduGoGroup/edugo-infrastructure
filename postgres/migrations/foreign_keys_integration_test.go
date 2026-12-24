//go:build integration

package migrations

import (
	"database/sql"
	"maps"
	"os"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"

	"gorm.io/gorm"
	"gorm.io/gorm/schema"

	"github.com/EduGoGroup/edugo-infrastructure/postgres/internal/pgtest"
)

// GORM no crea la clave desde la etiqueta `constraint:` si la entidad no declara el campo de relación:
// cada una se escribe a mano en post_gorm.sql, y olvidarla no da ningún error. Estas pruebas lo dan para las
// que se llaman `_fkey`. Las declaradas con el prefijo `fk_` no se miran: casi ninguna existe aún en la base.

// foreignKey es una clave foránea vista desde la etiqueta de la entidad o desde pg_constraint.
type foreignKey struct{ Name, Table, Column, Target, OnDelete string }

// targetByColumn da el destino de cada columna: la etiqueta lleva el nombre y la regla, no el destino.
var targetByColumn = map[string]string{
	"user_id": "auth.users", "guardian_id": "auth.users", "student_id": "auth.users", // y las que acaban en _by
	"teacher_id": "academic.memberships", // y las que acaban en membership_id
	"system_id":  "iam.systems", "iam_role_id": "iam.roles",
	"school_id": "academic.schools", "academic_unit_id": "academic.academic_units", "parent_unit_id": "academic.academic_units",
	"subject_id": "academic.subjects", "period_id": "academic.academic_periods",
	"offering_id": "academic.subject_offerings", "subject_offering_id": "academic.subject_offerings",
	"grade_id": "academic.grades", "grade_item_id": "academic.grade_item",
	"invitation_id": "academic.school_invitations", "invitation_type_id": "academic.invitation_types",
	"material_id": "content.materials", "job_id": "content.material_pipeline_job", "chunk_id": "content.material_pipeline_chunk",
	"assessment_id": "assessment.assessment", "source_assessment_id": "assessment.assessment",
	"attempt_id": "assessment.assessment_attempt", "source_attempt_id": "assessment.assessment_attempt",
	"attempt_answer_id": "assessment.assessment_attempt_answer", "question_id": "assessment.question",
}

// modelRecorder se queda con las entidades que autoMigrateAll migra, sin migrarlas: una entidad nueva
// entra en la comparación sin tocar esta prueba.
type modelRecorder struct {
	gorm.Dialector
	migrator *recordingMigrator
}

type recordingMigrator struct {
	gorm.Migrator
	models []any
}

func (r modelRecorder) Migrator(*gorm.DB) gorm.Migrator { return r.migrator }

func (m *recordingMigrator) AutoMigrate(models ...any) error {
	m.models = append(m.models, models...)
	return nil
}

func noError(t *testing.T, err error, context ...string) {
	t.Helper()
	if err != nil {
		t.Fatal(err, context)
	}
}

func declaredForeignKeys(t *testing.T, db *sql.DB) map[string]foreignKey {
	t.Helper()
	gdb, err := openGORM(db)
	noError(t, err)
	recorder := &recordingMigrator{}
	gdb.Dialector = modelRecorder{gdb.Dialector, recorder}
	noError(t, autoMigrateAll(gdb))
	keys := map[string]foreignKey{}
	for _, model := range recorder.models {
		entity := reflect.TypeOf(model).Elem()
		for i := range entity.NumField() {
			field := entity.Field(i)
			name, rule, _ := strings.Cut(schema.ParseTagSetting(field.Tag.Get("gorm"), ";")["CONSTRAINT"], ",")
			if !strings.HasSuffix(name, "_fkey") {
				continue
			}
			column := field.Tag.Get("db")
			target := targetByColumn[column]
			switch {
			case strings.HasSuffix(column, "_by"):
				target = "auth.users"
			case strings.HasSuffix(column, "membership_id"):
				target = "academic.memberships"
			case target == "":
				t.Errorf("%s: falta el destino de la columna %s en targetByColumn", name, column)
			}
			keys[name] = foreignKey{name, model.(schema.Tabler).TableName(), column, target, strings.TrimPrefix(rule, "OnDelete:")}
		}
	}
	if len(keys) == 0 {
		t.Fatal("ninguna entidad declara claves: la lectura de las etiquetas no funciona")
	}
	return keys
}

func databaseForeignKeys(t *testing.T, db *sql.DB) map[string]foreignKey {
	t.Helper()
	gdb, err := openGORM(db)
	noError(t, err)
	var found []foreignKey
	noError(t, gdb.Raw(`
		SELECT c.conname AS name, c.conrelid::regclass AS "table", a.attname AS "column", c.confrelid::regclass AS target,
		       CASE c.confdeltype WHEN 'c' THEN 'CASCADE' WHEN 'r' THEN 'RESTRICT' WHEN 'n' THEN 'SET NULL' ELSE 'NO ACTION' END AS on_delete
		FROM pg_constraint c JOIN pg_attribute a ON a.attrelid = c.conrelid AND a.attnum = c.conkey[1]
		WHERE c.contype = 'f' AND cardinality(c.conkey) = 1`).Scan(&found).Error)
	keys := map[string]foreignKey{}
	for _, key := range found {
		keys[key.Name] = key
	}
	return keys
}

// migratedDatabase da una base recién migrada y sin seed.
func migratedDatabase(t *testing.T) *sql.DB {
	t.Helper()
	if testing.Short() || os.Getenv("ENABLE_INTEGRATION_TESTS") != "true" {
		t.Skip("Set ENABLE_INTEGRATION_TESTS=true to run integration tests")
	}
	db := pgtest.NewDatabase(t)
	noError(t, ApplyAll(db))
	return db
}

func TestDeclaredForeignKeysExist(t *testing.T) {
	db := migratedDatabase(t)
	declared, existing := declaredForeignKeys(t, db), databaseForeignKeys(t, db)
	for _, name := range slices.Sorted(maps.Keys(declared)) {
		want, got := declared[name], existing[name]
		if want.OnDelete == "" { // la etiqueta no declara regla: no hay con qué compararla
			want.OnDelete = got.OnDelete
		}
		if got == (foreignKey{}) {
			t.Errorf("%s: declarada y no existe en la base", name)
		} else if got != want {
			t.Errorf("%s: la entidad declara %+v y la base tiene %+v", name, want, got)
		}
	}
}

// La base se siembra con la línea nueva, y ni volver a migrar ni repetir cada bloque de claves falla.
// post_gorm.sql entero no se puede repetir sobre una base migrada, así que se repiten solo esos bloques.
func TestMigratingTwiceKeepsForeignKeys(t *testing.T) {
	db := migratedDatabase(t)
	_, err := Migrate(db, MigrateOptions{Force: true, DBUser: pgtest.User, SeedLine: SeedLineNext})
	noError(t, err)
	before := databaseForeignKeys(t, db)
	if again, err := Migrate(db, MigrateOptions{SeedLine: SeedLineNext}); err != nil || again.NeedsForce {
		t.Fatalf("la segunda migración = %+v, err %v", again, err)
	}
	content, err := sqlFiles.ReadFile("sql/post_gorm.sql")
	noError(t, err)
	blocks := regexp.MustCompile(`(?s)DO \$\$ BEGIN\s+ALTER TABLE \S+\s+ADD CONSTRAINT \w+_fkey\s.*?END \$\$;`).FindAllString(string(content), -1)
	if len(blocks) < len(declaredForeignKeys(t, db)) {
		t.Fatalf("solo se leyeron %d bloques de claves en post_gorm.sql", len(blocks))
	}
	for _, block := range blocks {
		_, err := db.Exec(block)
		noError(t, err, block)
	}
	if after := databaseForeignKeys(t, db); !maps.Equal(before, after) {
		t.Errorf("repetir los bloques cambia las claves: %d antes, %d después", len(before), len(after))
	}
}

// Quien tiene historial no se borra (R-196): lo impide la base, y la nota o la asistencia siguen ahí.
func TestHistoryBlocksDelete(t *testing.T) {
	db := migratedDatabase(t)
	insert := func(query string, args ...any) (id string) {
		t.Helper()
		noError(t, db.QueryRow(query+" RETURNING id", args...).Scan(&id), query)
		return id
	}
	school := insert(`INSERT INTO academic.schools (name, code, subscription_tier, created_at, updated_at) VALUES ('Escuela', 'FK', 'free', now(), now())`)
	unit := insert(`INSERT INTO academic.academic_units (school_id, name, code, type, created_at, updated_at) VALUES ($1, 'Unidad', 'FK', 'grade', now(), now())`, school)
	for _, tc := range []struct{ constraint, parent, history string }{
		{"grades_membership_fkey", "memberships", "grades"},
		{"grades_subject_fkey", "subjects", "grades"},
		{"grades_period_fkey", "academic_periods", "grades"},
		{"attendance_membership_fkey", "memberships", "attendance"},
		{"attendance_subject_fkey", "subjects", "attendance"},
		{"memberships_invitation_type_fkey", "invitation_types", "memberships"}, // un tipo en uso no se borra (R-199)
	} {
		t.Run(tc.constraint, func(t *testing.T) {
			user := insert(`INSERT INTO auth.users (email, first_name, last_name, created_at, updated_at) VALUES ($1, 'Ana', 'Paz', now(), now())`, tc.constraint+"@edugo.test")
			kind := insert(`INSERT INTO academic.invitation_types (key, label, created_at, updated_at) VALUES ($1, 'Estudiante', now(), now())`, tc.constraint)
			parents := map[string]string{
				"invitation_types": kind,
				"memberships":      insert(`INSERT INTO academic.memberships (user_id, school_id, academic_unit_id, invitation_type_id, enrolled_at, created_at, updated_at) VALUES ($1, $2, $3, $4, now(), now(), now())`, user, school, unit, kind),
				"subjects":         insert(`INSERT INTO academic.subjects (school_id, name, created_at, updated_at) VALUES ($1, $2, now(), now())`, school, tc.constraint),
				"academic_periods": insert(`INSERT INTO academic.academic_periods (school_id, academic_unit_id, name, type, start_date, end_date, academic_year, created_at, updated_at) VALUES ($1, $2, 'P1', 'semester', now(), now(), 2026, now(), now())`, school, unit),
			}
			history := parents["memberships"]
			switch tc.history {
			case "grades":
				history = insert(`INSERT INTO academic.grades (membership_id, subject_id, period_id, created_at, updated_at) VALUES ($1, $2, $3, now(), now())`, parents["memberships"], parents["subjects"], parents["academic_periods"])
			case "attendance":
				history = insert(`INSERT INTO academic.attendance (membership_id, subject_id, date, status, recorded_by, created_at) VALUES ($1, $2, now(), 'present', $3, now())`, parents["memberships"], parents["subjects"], user)
			}
			_, err := db.Exec(`DELETE FROM academic.`+tc.parent+` WHERE id = $1`, parents[tc.parent])
			if err == nil || !strings.Contains(err.Error(), `violates foreign key constraint "`+tc.constraint+`"`) {
				t.Errorf("borrar en %s = %v, se esperaba el rechazo de %s", tc.parent, err, tc.constraint)
			}
			if rule := databaseForeignKeys(t, db)[tc.constraint].OnDelete; rule != "RESTRICT" {
				t.Errorf("%s: su regla de borrado es %q, se esperaba RESTRICT", tc.constraint, rule)
			}
			var rows int
			if err := db.QueryRow(`SELECT count(*) FROM academic.`+tc.history+` WHERE id = $1`, history).Scan(&rows); err != nil || rows != 1 {
				t.Errorf("filas de %s tras el intento = %d (err %v), se esperaba 1", tc.history, rows, err)
			}
		})
	}
}
