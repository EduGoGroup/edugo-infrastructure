package next

import (
	"slices"
	"strings"
	"testing"

	"github.com/EduGoGroup/edugo-infrastructure/postgres/entities"
	"github.com/google/uuid"
)

// TestBooksContract: los dos recursos van bajo «Contenido» y fuera del menú; los diez permisos,
// cada uno con su recurso y su acción; y sus diez grants son del docente y de nadie más, en los
// ordinales 57 a 66.
func TestBooksContract(t *testing.T) {
	c := BuildContract()
	if err := Validate(c, BuildWorld()); err != nil {
		t.Fatalf("Validate() = %v", err)
	}

	resourceIDs := map[string]string{"books": ResourceBooksID, "book_sections": ResourceBookSectionsID}
	resources := 0
	for _, r := range c.Resources {
		if want, ok := resourceIDs[r.Key]; ok {
			resources++
			if r.ID.String() != want || r.ParentID == nil || r.ParentID.String() != ResourceContentID ||
				r.IsMenuVisible || r.Scope != "unit" || !r.IsActive {
				t.Errorf("resource %s = %+v", r.Key, r)
			}
		}
	}
	if resources != 2 {
		t.Errorf("resources = %d, want 2", resources)
	}

	const first = 56
	want := []string{
		"books.read", "books.create", "books.update", "books.delete", "books.download", "books.share",
		"book_sections.read", "book_sections.create", "book_sections.update", "book_sections.delete",
	}
	if len(c.Grants) < first+len(want) {
		t.Fatalf("grants = %d, want at least %d", len(c.Grants), first+len(want))
	}
	for i, key := range want {
		name := "content." + key
		resource, action, _ := strings.Cut(key, ".")
		g := c.Grants[first+i]
		if g.Pattern != name || g.RoleID.String() != RoleTeacherID || g.Effect != "allow" || g.ID != derivedID(domRoleGrant, first+i+1) {
			t.Errorf("grant %d = %+v, want the teacher's %s", first+i+1, g, name)
		}
		permissions, grants := 0, 0
		for _, p := range c.Permissions {
			if p.Name == name {
				permissions++
				if p.ResourceID.String() != resourceIDs[resource] || p.Action != action || p.Scope != "unit" || !p.IsActive {
					t.Errorf("permission %s = %+v", name, p)
				}
			}
		}
		for _, g := range c.Grants {
			if g.Pattern == name {
				grants++
			}
		}
		if permissions != 1 || grants != 1 {
			t.Errorf("%s: permissions/grants = %d/%d, want 1/1", name, permissions, grants)
		}
	}
}

// TestBooksWorld: un libro de prof.martinez en San Ignacio, compartido y confirmado, con el PDF de
// _demo/materials/; y Validate se queja si algo de eso no cuadra.
func TestBooksWorld(t *testing.T) {
	w := BuildWorld()
	if len(w.Books) != 1 {
		t.Fatalf("books = %d, want 1", len(w.Books))
	}
	b := w.Books[0]
	if b.ID.String() != BookFractionsID || b.SchoolID.String() != SchoolSanIgnacioID || b.UploadedByUserID.String() != TeacherUserID ||
		!b.IsShared || b.UploadStatus != "confirmed" || *b.PageCount != 2 || *b.FileName != "fracciones-equivalentes.pdf" ||
		*b.FileSizeBytes != 245760 || b.ObjectKey != "books/"+BookFractionsID+"/original.pdf" {
		t.Errorf("book = %+v", b)
	}

	for name, c := range map[string]struct {
		mutate func(*entities.Book)
		want   string
	}{
		"school":    {func(b *entities.Book) { b.SchoolID = b.UploadedByUserID }, "su escuela o su persona"},
		"person":    {func(b *entities.Book) { b.UploadedByUserID = uuid.New() }, "su escuela o su persona"},
		"key":       {func(b *entities.Book) { b.ObjectKey = "books/otro.pdf" }, `su clave "books/otro.pdf"`},
		"file size": {func(b *entities.Book) { b.FileSizeBytes = ptr(int64(1)) }, "no son los de un PDF"},
		"file name": {func(b *entities.Book) { b.FileName = ptr("otro.pdf") }, "no son los de un PDF"},
		"no file":   {func(b *entities.Book) { b.FileName = nil }, "no son los de un PDF"},
	} {
		w := BuildWorld()
		c.mutate(&w.Books[0])
		if err := Validate(BuildContract(), w); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s changed: Validate() = %v, want %q", name, err, c.want)
		}
	}
}

// TestBookSectionsWorld: el libro lleva dos secciones, de dos docentes de su escuela; y Validate se
// queja si algo no cuadra.
func TestBookSectionsWorld(t *testing.T) {
	w := BuildWorld()
	type section struct {
		id, author, name string
		from, to         int
	}
	got := []section{}
	for _, s := range w.BookSections {
		if s.BookID.String() != BookFractionsID {
			t.Errorf("section %s is not from the seeded book", s.Name)
		}
		got = append(got, section{s.ID.String(), s.CreatedByUserID.String(), s.Name, s.PageFrom, s.PageTo})
	}
	want := []section{
		{BookSectionFractionsID, TeacherUserID, "Fracciones equivalentes", 1, 2},
		{BookSectionExercisesID, NonOwnerTeacherUserID, "Tabla y ejercicios", 2, 2},
	}
	if !slices.Equal(got, want) {
		t.Errorf("sections = %+v, want %+v", got, want)
	}

	for name, c := range map[string]struct {
		mutate func(*World)
		want   string
	}{
		"book":         {func(w *World) { w.BookSections[0].BookID = uuid.New() }, "su libro no está"},
		"pending book": {func(w *World) { w.Books[0].UploadStatus = "pending" }, "su libro no está"},
		"no pages":     {func(w *World) { w.Books[0].PageCount = nil }, "su libro no está"},
		"page zero":    {func(w *World) { w.BookSections[0].PageFrom = 0 }, "de la 0 a la 2"},
		"backwards":    {func(w *World) { w.BookSections[1].PageTo = 1 }, "de la 2 a la 1"},
		"past the end": {func(w *World) { w.BookSections[0].PageTo = 3 }, "de la 1 a la 3"},
		"author":       {func(w *World) { w.BookSections[0].CreatedByUserID = id(SuperUserID) }, "no es de la escuela"},
		"author from another school": {func(w *World) {
			for i, m := range w.Memberships {
				if m.UserID.String() == NonOwnerTeacherUserID {
					w.Memberships[i].SchoolID = id(SchoolAcademyID)
				}
			}
		}, "no es de la escuela"},
	} {
		w := BuildWorld()
		c.mutate(&w)
		if err := Validate(BuildContract(), w); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s changed: Validate() = %v, want %q", name, err, c.want)
		}
	}
}
