//go:build integration

package migrations

import (
	"strings"
	"testing"
)

// TestMaterialSubject: todo tema lleva materia, y una materia con temas no se borra (ADR 0056 §2, AR-06.13b).
func TestMaterialSubject(t *testing.T) {
	db := migratedDatabase(t)
	insert := inserter(t, db)
	school := insert(`INSERT INTO academic.schools (name, code, subscription_tier, created_at, updated_at) VALUES ('Escuela', 'topic-subject', 'free', now(), now())`)
	author := insert(`INSERT INTO auth.users (email, first_name, last_name, created_at, updated_at) VALUES ('topic-subject@edugo.test', 'Ana', 'Paz', now(), now())`)
	subject := func(name string) string {
		return insert(`INSERT INTO academic.subjects (school_id, name, created_at, updated_at) VALUES ($1, $2, now(), now())`, school, name)
	}
	used, free := subject("Con temas"), subject("Sin temas")
	topic := insert(`INSERT INTO content.materials (school_id, uploaded_by_user_id, subject_id, title, created_at, updated_at) VALUES ($1, $2, $3, 'Tema', now(), now())`, school, author, used)
	expectSubject := func(t *testing.T) {
		t.Helper()
		var got string
		noError(t, db.QueryRow(`SELECT subject_id FROM content.materials WHERE id = $1`, topic).Scan(&got))
		if got != used {
			t.Errorf("subject_id = %s, want %s", got, used)
		}
	}

	t.Run("a topic without a subject is rejected", func(t *testing.T) {
		for name, statement := range map[string]string{
			"insert": `INSERT INTO content.materials (school_id, uploaded_by_user_id, title, created_at, updated_at) SELECT school_id, uploaded_by_user_id, 'Sin materia', now(), now() FROM content.materials WHERE id = $1`,
			"update": `UPDATE content.materials SET subject_id = NULL WHERE id = $1`,
		} {
			if _, err := db.Exec(statement, topic); err == nil || !strings.Contains(err.Error(), `"subject_id"`) || !strings.Contains(err.Error(), "not-null") {
				t.Errorf("%s: error = %v, want the not-null of subject_id", name, err)
			}
		}
		expectSubject(t)
	})

	t.Run("a subject with topics is not deleted, and the topic stays", func(t *testing.T) {
		_, err := db.Exec(`DELETE FROM academic.subjects WHERE id = $1`, used)
		expectRejectedBy(t, err, "materials_subject_fkey")
		expectSubject(t)
	})

	t.Run("a subject without topics is deleted", func(t *testing.T) {
		_, err := db.Exec(`DELETE FROM academic.subjects WHERE id = $1`, free)
		noError(t, err)
	})

	t.Run("a school is deleted with its subjects and topics", func(t *testing.T) {
		_, err := db.Exec(`DELETE FROM academic.schools WHERE id = $1`, school)
		noError(t, err)
		var left int
		noError(t, db.QueryRow(`SELECT (SELECT count(*) FROM content.materials WHERE id = $1) + (SELECT count(*) FROM academic.subjects WHERE id = $2)`, topic, used).Scan(&left))
		if left != 0 {
			t.Errorf("rows left = %d, want 0", left)
		}
	})
}
