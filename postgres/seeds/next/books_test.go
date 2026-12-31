package next

import (
	"strings"
	"testing"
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
