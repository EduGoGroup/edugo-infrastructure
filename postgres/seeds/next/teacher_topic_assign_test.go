package next

import "testing"

// TestTeacherTopicAssignContract: el permiso cuelga de los temas y solo lo lleva el docente, detrás de
// todos los grants que ya había.
func TestTeacherTopicAssignContract(t *testing.T) {
	c := BuildContract()
	if err := Validate(c, BuildWorld()); err != nil {
		t.Fatalf("Validate() = %v", err)
	}
	permissions, grants := 0, 0
	for _, p := range c.Permissions {
		if p.Name == "content.materials.assign" {
			permissions++
			if p.ID.String() != PermMaterialsAssignID || p.ResourceID.String() != ResourceMaterialsID || p.Action != "assign" || p.Scope != "unit" || !p.IsActive {
				t.Errorf("permission = %+v", p)
			}
		}
	}
	for i, g := range c.Grants {
		if g.Pattern == "content.materials.assign" {
			grants++
			// Ni el alumno, ni el representante, ni el directivo.
			if i+1 != 72 || g.RoleID.String() != RoleTeacherID || g.Effect != "allow" || g.ID != derivedID(domRoleGrant, 72) {
				t.Errorf("grant %d = %+v, want the teacher's, the 72nd", i+1, g)
			}
		}
	}
	if permissions != 1 || grants != 1 {
		t.Errorf("permissions/grants = %d/%d, want 1/1", permissions, grants)
	}
}
