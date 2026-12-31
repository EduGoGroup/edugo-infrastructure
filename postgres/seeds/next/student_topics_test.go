package next

import (
	"strings"
	"testing"

	"github.com/EduGoGroup/edugo-infrastructure/postgres/entities"
)

// TestStudentTopicsContract fija los dos recursos y los tres permisos de la
// AR-06.3, y que las pantallas del alumno cuelgan de su recurso y no del del
// docente.
func TestStudentTopicsContract(t *testing.T) {
	c := BuildContract()
	if err := Validate(c, BuildWorld()); err != nil {
		t.Fatalf("Validate() = %v", err)
	}

	resources := map[string]entities.Resource{}
	for _, r := range c.Resources {
		resources[r.Key] = r
	}
	topics, teaching := resources[ResourceMaterialsStudentKey], resources[ResourceMyTeachingKey]
	if topics.ID.String() != ResourceMaterialsStudentID || topics.DisplayName != "Materiales" || !topics.IsMenuVisible ||
		topics.SortOrder != 1 || topics.ParentID == nil || topics.ParentID.String() != ResourceContentID {
		t.Errorf("materials_student = %+v", topics)
	}
	if teaching.ID.String() != ResourceMyTeachingID || teaching.IsMenuVisible ||
		teaching.ParentID == nil || teaching.ParentID.String() != ResourceAcademicID {
		t.Errorf("my_teaching = %+v, want it under academic and out of the menu", teaching)
	}

	wantPermissions := map[string][2]string{
		"content.materials_student.read":     {PermMaterialsStudentReadID, ResourceMaterialsStudentID},
		"content.materials_student.download": {PermMaterialsStudentDownloadID, ResourceMaterialsStudentID},
		"academic.my_teaching.read:own":      {PermMyTeachingReadOwnID, ResourceMyTeachingID},
	}
	for _, p := range c.Permissions {
		want, ok := wantPermissions[p.Name]
		if !ok {
			continue
		}
		if p.ID.String() != want[0] || p.ResourceID.String() != want[1] || !p.IsActive {
			t.Errorf("permission %s = %+v", p.Name, p)
		}
		delete(wantPermissions, p.Name)
	}
	if len(wantPermissions) != 0 {
		t.Errorf("missing permissions: %v", wantPermissions)
	}

	screens := map[string]string{}
	for _, rs := range c.ResourceScreens {
		if rs.ResourceKey == ResourceMaterialsKey || rs.ResourceKey == ResourceMyTeachingKey {
			t.Errorf("resource %q has the screen %q, want none", rs.ResourceKey, rs.ScreenKey)
		}
		if rs.ResourceKey == ResourceMaterialsStudentKey {
			screens[rs.ScreenKey] = rs.ID.String()
		}
	}
	if len(screens) != 2 || screens[ScreenMyMaterialsListKey] != ResourceScreenMaterialsListID ||
		screens[ScreenMaterialDetailKey] != ResourceScreenMaterialsDetailID {
		t.Errorf("materials_student screens = %v, want the same two rows as before", screens)
	}
}

// TestStudentTopicsMoveNoGrant: el contrato sin la AR-06.3 tenía 51 grants. Los
// 51 conservan su id y solo dos cambian de patrón, los del alumno; el 52 es el
// del docente. Los siguientes son de la AR-06.7, la AR-06.8 y la AR-06.10.
func TestStudentTopicsMoveNoGrant(t *testing.T) {
	c := BuildContract()
	if len(c.Grants) != 66 {
		t.Fatalf("grants = %d, want 66", len(c.Grants))
	}
	for i, g := range c.Grants {
		if g.ID != derivedID(domRoleGrant, i+1) {
			t.Errorf("grant[%d] id = %s, want its ordinal", i, g.ID)
		}
	}
	for ordinal, want := range map[int][2]string{
		8:  {RoleTeacherID, "content.assessments.create"},
		9:  {RoleStudentID, "content.materials_student.read"},
		10: {RoleStudentID, "content.materials_student.download"},
		11: {RoleStudentID, "content.assessments_student.read"},
		51: {RoleSchoolAdminID, PermApproveUnitStudent},
		52: {RoleTeacherID, "academic.my_teaching.read:own"},
	} {
		g := c.Grants[ordinal-1]
		if g.RoleID.String() != want[0] || g.Pattern != want[1] || g.Effect != "allow" {
			t.Errorf("grant %d = %+v, want %v", ordinal, g, want)
		}
	}
}

// TestNobodyHasTheTeacherTopicsYet: ningún permiso se siembra antes de cerrar la
// ruta que abre. Los de `content.materials` los da la AR-06.13b, al docente.
func TestNobodyHasTheTeacherTopicsYet(t *testing.T) {
	for _, g := range BuildContract().Grants {
		if strings.HasPrefix(g.Pattern, "content.materials.") {
			t.Errorf("role %s has %q: its routes are not closed yet", g.RoleID, g.Pattern)
		}
	}
}
