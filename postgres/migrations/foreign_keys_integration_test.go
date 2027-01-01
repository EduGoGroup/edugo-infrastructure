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
// cada una se escribe a mano en post_gorm.sql, y olvidarla no da ningún error. Estas pruebas lo dan, y exigen
// que cada etiqueta diga su regla de borrado.

// foreignKey es una clave foránea vista desde la etiqueta de la entidad o desde pg_constraint.
type foreignKey struct{ Name, Table, Column, Target, OnDelete string }

// targetByColumn da el destino de cada columna: la etiqueta lleva el nombre y la regla, no el destino.
var targetByColumn = map[string]string{
	"user_id": "auth.users", "guardian_id": "auth.users", "student_id": "auth.users", // y las que acaban en _by
	"uploaded_by_user_id": "auth.users", "created_by_user_id": "auth.users",
	"teacher_id": "academic.memberships", // y las que acaban en membership_id
	"system_id":  "iam.systems", "iam_role_id": "iam.roles", "role_id": "iam.roles", "parent_role_id": "iam.roles",
	"resource_id": "iam.resources", "parent_id": "iam.resources", "template_id": "ui_config.screen_templates",
	"concept_type_id": "academic.concept_types",
	"school_id":       "academic.schools", "academic_unit_id": "academic.academic_units", "parent_unit_id": "academic.academic_units",
	"subject_id": "academic.subjects", "period_id": "academic.academic_periods",
	"offering_id": "academic.subject_offerings", "subject_offering_id": "academic.subject_offerings",
	"grade_id": "academic.grades", "grade_item_id": "academic.grade_item",
	"invitation_id": "academic.school_invitations", "invitation_type_id": "academic.invitation_types",
	"material_id": "content.materials", "job_id": "content.material_pipeline_job", "chunk_id": "content.material_pipeline_chunk",
	"book_id": "content.books", "section_id": "content.book_sections",
	"assessment_id": "assessment.assessment", "source_assessment_id": "assessment.assessment",
	"attempt_id": "assessment.assessment_attempt", "source_attempt_id": "assessment.assessment_attempt",
	"attempt_answer_id": "assessment.assessment_attempt_answer", "question_id": "assessment.question",
}

// knownMissing son las claves declaradas que faltan a propósito. La prueba falla también cuando una ya existe:
// entonces se quita de aquí.
var knownMissing = map[string]string{
	"fk_schools_concept_type": "las escuelas de playground_v2/base apuntan a tipos que no existen (R-204)",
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
			if name == "" {
				continue
			}
			column := field.Tag.Get("db")
			if column == "" { // ScreenUserPreference no lleva etiqueta `db`
				column = schema.NamingStrategy{}.ColumnName("", field.Name)
			}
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
		if want.OnDelete == "" {
			t.Errorf("%s: la etiqueta no dice su regla de borrado", name)
		}
		if reason, missing := knownMissing[name]; missing {
			if got != (foreignKey{}) {
				t.Errorf("%s: ya existe; quítala de knownMissing (%s)", name, reason)
			}
			continue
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
	blocks := regexp.MustCompile(`(?s)DO \$\$ BEGIN\s+ALTER TABLE \S+\s+ADD CONSTRAINT \w+\s+FOREIGN KEY.*?END \$\$;`).FindAllString(string(content), -1)
	if len(blocks) < len(declaredForeignKeys(t, db))-len(knownMissing) {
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

type insertFunc func(query string, args ...any) string

func inserter(t *testing.T, db *sql.DB) insertFunc {
	return func(query string, args ...any) (id string) {
		t.Helper()
		noError(t, db.QueryRow(query+" RETURNING id", args...).Scan(&id), query)
		return id
	}
}

// assertDeleteRejected borra el padre y espera que lo impida esa clave, con regla RESTRICT, y que la fila hija siga.
func assertDeleteRejected(t *testing.T, db *sql.DB, constraint, parent, parentID, child, childID string) {
	t.Helper()
	_, err := db.Exec(`DELETE FROM `+parent+` WHERE id = $1`, parentID)
	if err == nil || !strings.Contains(err.Error(), `violates foreign key constraint "`+constraint+`"`) {
		t.Errorf("borrar en %s = %v, se esperaba el rechazo de %s", parent, err, constraint)
	}
	if rule := databaseForeignKeys(t, db)[constraint].OnDelete; rule != "RESTRICT" {
		t.Errorf("%s: su regla de borrado es %q, se esperaba RESTRICT", constraint, rule)
	}
	var rows int
	if err := db.QueryRow(`SELECT count(*) FROM `+child+` WHERE id = $1`, childID).Scan(&rows); err != nil || rows != 1 {
		t.Errorf("filas de %s tras el intento = %d (err %v), se esperaba 1", child, rows, err)
	}
}

// Quien tiene historial no se borra (R-196 y R-203): lo impide la base, y su nota, su asistencia o su intento siguen ahí.
func TestHistoryBlocksDelete(t *testing.T) {
	db := migratedDatabase(t)
	insert := inserter(t, db)
	school := insert(`INSERT INTO academic.schools (name, code, subscription_tier, created_at, updated_at) VALUES ('Escuela', 'FK', 'free', now(), now())`)
	unit := insert(`INSERT INTO academic.academic_units (school_id, name, code, type, created_at, updated_at) VALUES ($1, 'Unidad', 'FK', 'grade', now(), now())`, school)
	for _, tc := range []struct{ constraint, parent, history string }{
		{"grades_membership_fkey", "academic.memberships", "academic.grades"},
		{"grades_subject_fkey", "academic.subjects", "academic.grades"},
		{"grades_period_fkey", "academic.academic_periods", "academic.grades"},
		{"attendance_membership_fkey", "academic.memberships", "academic.attendance"},
		{"attendance_subject_fkey", "academic.subjects", "academic.attendance"},
		{"grade_item_membership_fkey", "academic.memberships", "academic.grade_item"},
		{"grade_item_subject_fkey", "academic.subjects", "academic.grade_item"},
		{"grade_item_period_fkey", "academic.academic_periods", "academic.grade_item"},
		{"assessment_attempt_student_fkey", "academic.memberships", "assessment.assessment_attempt"},
		{"materials_uploaded_by_fkey", "auth.users", "content.materials"}, // la persona autora (AR-06.4)
		{"assessment_created_by_fkey", "auth.users", "assessment.assessment"},
		{"memberships_invitation_type_fkey", "academic.invitation_types", "academic.memberships"}, // un tipo en uso no se borra (R-199)
	} {
		t.Run(tc.constraint, func(t *testing.T) {
			kind := insert(`INSERT INTO academic.invitation_types (key, label, created_at, updated_at) VALUES ($1, 'Estudiante', now(), now())`, tc.constraint)
			member := func(name string) (user, membership string) {
				user = insert(`INSERT INTO auth.users (email, first_name, last_name, created_at, updated_at) VALUES ($1, 'Ana', 'Paz', now(), now())`, tc.constraint+name+"@edugo.test")
				return user, insert(`INSERT INTO academic.memberships (user_id, school_id, academic_unit_id, invitation_type_id, enrolled_at, created_at, updated_at) VALUES ($1, $2, $3, $4, now(), now(), now())`, user, school, unit, kind)
			}
			user, student := member("")
			subject := insert(`INSERT INTO academic.subjects (school_id, name, created_at, updated_at) VALUES ($1, $2, now(), now())`, school, tc.constraint)
			period := insert(`INSERT INTO academic.academic_periods (school_id, academic_unit_id, name, type, start_date, end_date, academic_year, created_at, updated_at) VALUES ($1, $2, 'P1', 'semester', now(), now(), 2026, now(), now())`, school, unit)
			parents := map[string]string{"academic.invitation_types": kind, "academic.memberships": student, "academic.subjects": subject, "academic.academic_periods": period}
			history := student
			newUser := func(name string) string {
				return insert(`INSERT INTO auth.users (email, first_name, last_name, created_at, updated_at) VALUES ($1, 'Ana', 'Paz', now(), now())`, tc.constraint+name+"@edugo.test")
			}
			switch tc.history {
			case "academic.grades":
				history = insert(`INSERT INTO academic.grades (membership_id, subject_id, period_id, created_at, updated_at) VALUES ($1, $2, $3, now(), now())`, student, subject, period)
			case "academic.attendance":
				history = insert(`INSERT INTO academic.attendance (membership_id, subject_id, date, status, recorded_by, created_at) VALUES ($1, $2, now(), 'present', $3, now())`, student, subject, user)
			case "academic.grade_item": // el autor es otro miembro: su clave ya era RESTRICT y taparía la del alumno
				_, author := member("-author")
				history = insert(`INSERT INTO academic.grade_item (membership_id, subject_id, period_id, title, created_by_membership_id, created_at, updated_at) VALUES ($1, $2, $3, 'Tarea', $4, now(), now())`, student, subject, period, author)
			case "assessment.assessment_attempt":
				exam := insert(`INSERT INTO assessment.assessment (school_id, created_by_user_id, subject_id, title, pass_threshold, created_at, updated_at) VALUES ($1, $2, $3, 'Examen', 60, now(), now())`, school, user, subject)
				history = insert(`INSERT INTO assessment.assessment_attempt (assessment_id, student_membership_id, started_at, created_at, updated_at) VALUES ($1, $2, now(), now(), now())`, exam, student)
			// Sin membresía: la única clave que puede frenar el borrado es la de su autoría.
			case "content.materials":
				parents["auth.users"] = newUser("-author")
				history = insert(`INSERT INTO content.materials (school_id, uploaded_by_user_id, subject_id, title, created_at, updated_at) VALUES ($1, $2, $3, 'Tema', now(), now())`, school, parents["auth.users"], subject)
			case "assessment.assessment":
				parents["auth.users"] = newUser("-author")
				history = insert(`INSERT INTO assessment.assessment (school_id, created_by_user_id, subject_id, title, pass_threshold, created_at, updated_at) VALUES ($1, $2, $3, 'Examen', 60, now(), now())`, school, parents["auth.users"], subject)
			}
			assertDeleteRejected(t, db, tc.constraint, tc.parent, parents[tc.parent], tc.history, history)
		})
	}
}

// El autor por membresía y los cuatro CHECK de valores cerrados ya no existen (AR-06.4).
func TestAuthorMembershipAndValueChecksAreGone(t *testing.T) {
	db := migratedDatabase(t)
	var columns, checks int
	noError(t, db.QueryRow(`SELECT count(*) FROM information_schema.columns
		WHERE (table_schema, table_name, column_name) IN (('content', 'materials', 'uploaded_by_membership_id'), ('assessment', 'assessment', 'created_by_membership_id'))`).Scan(&columns))
	noError(t, db.QueryRow(`SELECT count(*) FROM pg_constraint
		WHERE conname IN ('materials_status_check', 'assessment_source_type_check', 'assessment_status_check', 'assessment_purpose_check')`).Scan(&checks))
	if columns != 0 || checks != 0 {
		t.Errorf("quedan %d columnas y %d CHECK, se esperaba 0 y 0", columns, checks)
	}
}

// Lo que está en uso no se borra (R-203), y un rol solo se da a un usuario que existe.
func TestInUseBlocksDelete(t *testing.T) {
	db := migratedDatabase(t)
	insert := inserter(t, db)
	const giveRole = `INSERT INTO iam.user_roles (user_id, role_id, granted_at, created_at, updated_at) VALUES ($1, $2, now(), now(), now())`
	user := insert(`INSERT INTO auth.users (email, first_name, last_name, created_at, updated_at) VALUES ('uso@edugo.test', 'Ana', 'Paz', now(), now())`)
	role := insert(`INSERT INTO iam.roles (name, display_name, created_at, updated_at) VALUES ('in_use', 'En uso', now(), now())`)
	resource := insert(`INSERT INTO iam.resources (key, display_name, created_at, updated_at) VALUES ('in_use', 'En uso', now(), now())`)
	template := insert(`INSERT INTO ui_config.screen_templates (pattern, name, created_at, updated_at) VALUES ('list', 'En uso', now(), now())`)
	instance := insert(`INSERT INTO ui_config.screen_instances (screen_key, template_id, name, created_at, updated_at) VALUES ('in-use', $1, 'En uso', now(), now())`, template)
	for _, tc := range []struct{ constraint, parent, parentID, child, childID string }{
		{"fk_user_roles_role", "iam.roles", role, "iam.user_roles", insert(giveRole, user, role)},
		{"fk_resource_screens_resource", "iam.resources", resource, "ui_config.resource_screens", insert(`INSERT INTO ui_config.resource_screens (resource_id, resource_key, screen_key, screen_type, created_at, updated_at) VALUES ($1, 'in_use', 'in-use', 'list', now(), now())`, resource)},
		{"fk_screen_instances_template", "ui_config.screen_templates", template, "ui_config.screen_instances", instance},
	} {
		t.Run(tc.constraint, func(t *testing.T) {
			assertDeleteRejected(t, db, tc.constraint, tc.parent, tc.parentID, tc.child, tc.childID)
		})
	}
	if _, err := db.Exec(giveRole, "00000000-0000-0000-0000-000000000001", role); err == nil || !strings.Contains(err.Error(), `"fk_user_roles_user"`) {
		t.Errorf("dar un rol a un usuario que no existe = %v, se esperaba el rechazo de fk_user_roles_user", err)
	}
}
