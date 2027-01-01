//go:build integration

package migrations

import (
	"database/sql"
	"strings"
	"testing"
)

// bookFixture es un libro con dos secciones, una de ellas en uso por un tema. Quien subió el libro y quien
// creó las secciones son personas distintas, para que cada clave de autoría se pruebe sola.
type bookFixture struct {
	school, uploader, author, book, usedSection, freeSection, topic string
}

func newBookFixture(t *testing.T, db *sql.DB, name string) bookFixture {
	t.Helper()
	insert := inserter(t, db)
	person := func(role string) string {
		return insert(`INSERT INTO auth.users (email, first_name, last_name, created_at, updated_at) VALUES ($1, 'Ana', 'Paz', now(), now())`, name+"-"+role+"@edugo.test")
	}
	f := bookFixture{
		school:   insert(`INSERT INTO academic.schools (name, code, subscription_tier, created_at, updated_at) VALUES ('Escuela', $1, 'free', now(), now())`, name),
		uploader: person("uploader"), author: person("author"),
	}
	f.book = insert(`INSERT INTO content.books (school_id, uploaded_by_user_id, title, object_key, created_at, updated_at) VALUES ($1, $2, 'Libro', 'books/libro.pdf', now(), now())`, f.school, f.uploader)
	section := func(title string) string {
		return insert(`INSERT INTO content.book_sections (book_id, name, page_from, page_to, created_by_user_id, created_at, updated_at) VALUES ($1, $2, 1, 4, $3, now(), now())`, f.book, title, f.author)
	}
	f.usedSection, f.freeSection = section("En uso"), section("Libre")
	subject := insert(`INSERT INTO academic.subjects (school_id, name, created_at, updated_at) VALUES ($1, 'Materia', now(), now())`, f.school)
	f.topic = insert(`INSERT INTO content.materials (school_id, uploaded_by_user_id, subject_id, title, created_at, updated_at) VALUES ($1, $2, $3, 'Tema', now(), now())`, f.school, person("topic"), subject)
	noError(t, linkSection(db, f.topic, f.usedSection))
	return f
}

func linkSection(db *sql.DB, topic, section string) error {
	_, err := db.Exec(`INSERT INTO content.material_section (material_id, section_id, created_at) VALUES ($1, $2, now())`, topic, section)
	return err
}

// expectBookRows afirma cuántos libros, secciones y enlaces quedan del libro.
func expectBookRows(t *testing.T, db *sql.DB, f bookFixture, books, sections, links int) {
	t.Helper()
	var got [3]int
	noError(t, db.QueryRow(`SELECT (SELECT count(*) FROM content.books WHERE id = $1),
		(SELECT count(*) FROM content.book_sections WHERE book_id = $1),
		(SELECT count(*) FROM content.material_section WHERE section_id IN ($2, $3))`,
		f.book, f.usedSection, f.freeSection).Scan(&got[0], &got[1], &got[2]))
	if want := [3]int{books, sections, links}; got != want {
		t.Errorf("libros, secciones y enlaces = %v, se esperaba %v", got, want)
	}
}

func expectRejectedBy(t *testing.T, err error, constraint string) {
	t.Helper()
	if err == nil || !strings.Contains(err.Error(), `"`+constraint+`"`) {
		t.Errorf("error = %v, se esperaba el rechazo de %s", err, constraint)
	}
}

// TestBookSchema prueba por conducta lo que guarda la base de libros, secciones y sus enlaces (ADR 0056).
func TestBookSchema(t *testing.T) {
	db := migratedDatabase(t)
	remove := func(table, id string) error {
		_, err := db.Exec(`DELETE FROM `+table+` WHERE id = $1`, id)
		return err
	}

	t.Run("a section in use is not deleted", func(t *testing.T) {
		f := newBookFixture(t, db, "section-in-use")
		expectRejectedBy(t, remove("content.book_sections", f.usedSection), "material_section_section_fkey")
		expectBookRows(t, db, f, 1, 2, 1)
	})

	t.Run("a book with a section in use is not deleted and loses nothing", func(t *testing.T) {
		f := newBookFixture(t, db, "book-in-use")
		expectRejectedBy(t, remove("content.books", f.book), "material_section_section_fkey")
		expectBookRows(t, db, f, 1, 2, 1)
	})

	t.Run("a book nobody uses takes its sections", func(t *testing.T) {
		f := newBookFixture(t, db, "book-free")
		_, err := db.Exec(`DELETE FROM content.material_section WHERE material_id = $1`, f.topic)
		noError(t, err)
		noError(t, remove("content.books", f.book))
		expectBookRows(t, db, f, 0, 0, 0)
	})

	t.Run("a deleted topic takes its links and leaves the section", func(t *testing.T) {
		f := newBookFixture(t, db, "topic-deleted")
		noError(t, remove("content.materials", f.topic))
		expectBookRows(t, db, f, 1, 2, 0)
	})

	t.Run("the authors are not deleted", func(t *testing.T) {
		f := newBookFixture(t, db, "authors")
		expectRejectedBy(t, remove("auth.users", f.uploader), "books_uploaded_by_fkey")
		expectRejectedBy(t, remove("auth.users", f.author), "book_sections_created_by_fkey")
		expectBookRows(t, db, f, 1, 2, 1)
	})

	t.Run("a topic does not repeat a section", func(t *testing.T) {
		f := newBookFixture(t, db, "repeated")
		expectRejectedBy(t, linkSection(db, f.topic, f.usedSection), "material_section_pkey")
		noError(t, linkSection(db, f.topic, f.freeSection))
		expectBookRows(t, db, f, 1, 2, 2)
	})

	t.Run("a new book is private, pending and without file data", func(t *testing.T) {
		f := newBookFixture(t, db, "defaults")
		var shared bool
		var status string
		var fileName sql.NullString
		var size, pages sql.NullInt64
		noError(t, db.QueryRow(`SELECT is_shared, upload_status, file_name, file_size_bytes, page_count FROM content.books WHERE id = $1`, f.book).
			Scan(&shared, &status, &fileName, &size, &pages))
		if shared || status != "pending" || fileName.Valid || size.Valid || pages.Valid {
			t.Errorf("libro nuevo = compartido %v, %q, archivo %v, tamaño %v, páginas %v", shared, status, fileName, size, pages)
		}
	})
}
