package next

import (
	"slices"
	"strings"
	"testing"

	"github.com/google/uuid"
)

// TestTeacherTopicsContract: los permisos de temas son del docente y de nadie más, detrás de
// todos los grants que ya había, el de asignar el último (AR-06.14); y el alumno no lleva ninguno.
func TestTeacherTopicsContract(t *testing.T) {
	c := BuildContract()
	if err := Validate(c, BuildWorld()); err != nil {
		t.Fatalf("Validate() = %v", err)
	}

	const first = 66
	want := []string{"read", "create", "update", "delete", "download", "assign"}
	var got []string
	for i, g := range c.Grants {
		action, ok := strings.CutPrefix(g.Pattern, "content.materials.")
		if !ok {
			continue
		}
		got = append(got, action)
		// Ni el alumno, ni el representante, ni el directivo (school_admin, el administrador de la escuela).
		if g.RoleID.String() != RoleTeacherID || g.Effect != "allow" || i < first || g.ID != derivedID(domRoleGrant, i+1) {
			t.Errorf("grant %d = %+v, want the teacher's, after the first %d", i+1, g, first)
		}
	}
	if !slices.Equal(got, want) {
		t.Errorf("content.materials grants = %v, want %v", got, want)
	}

	for _, action := range want {
		found := 0
		for _, p := range c.Permissions {
			if p.Name == "content.materials."+action {
				found++
				if p.ResourceID.String() != ResourceMaterialsID || p.Action != action || p.Scope != "unit" || !p.IsActive {
					t.Errorf("permission %s = %+v", p.Name, p)
				}
			}
		}
		if found != 1 {
			t.Errorf("permission content.materials.%s: %d rows, want 1", action, found)
		}
	}
}

// TestTeacherTopicsWorld: todo tema lleva una materia de su escuela; «Fracciones equivalentes» tiene
// dos secciones, en orden y de dos docentes; y el otro tema, ninguna.
func TestTeacherTopicsWorld(t *testing.T) {
	w := BuildWorld()
	subjectSchool, sectionAuthor := map[uuid.UUID]uuid.UUID{}, map[uuid.UUID]string{}
	for _, s := range w.Subjects {
		subjectSchool[s.ID] = s.SchoolID
	}
	for _, s := range w.BookSections {
		sectionAuthor[s.ID] = s.CreatedByUserID.String()
	}
	if len(w.Materials) != 2 {
		t.Errorf("materials = %d, want the same two", len(w.Materials))
	}
	for _, m := range w.Materials {
		if school, ok := subjectSchool[m.SubjectID]; !ok || school != m.SchoolID {
			t.Errorf("material %q: its subject %s is not one of its school", m.Title, m.SubjectID)
		}
	}

	type link struct {
		topic, section, author string
		order                  int
	}
	got := make([]link, 0, len(w.MaterialSections))
	for _, s := range w.MaterialSections {
		got = append(got, link{s.MaterialID.String(), s.SectionID.String(), sectionAuthor[s.SectionID], s.SortOrder})
	}
	want := []link{
		{MaterialFractionsID, BookSectionFractionsID, TeacherUserID, 1},
		{MaterialFractionsID, BookSectionExercisesID, NonOwnerTeacherUserID, 2},
	}
	if !slices.Equal(got, want) {
		t.Errorf("material sections = %v, want %v", got, want)
	}
}
