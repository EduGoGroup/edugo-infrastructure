package next

import "testing"

// TestTeacherAssessmentEdit: los dos permisos cuelgan de las evaluaciones y solo los lleva
// el docente, en los ordinales 53 y 54.
func TestTeacherAssessmentEdit(t *testing.T) {
	c := BuildContract()
	if err := Validate(c, BuildWorld()); err != nil {
		t.Fatalf("Validate() = %v", err)
	}
	want := map[string]struct {
		id      string
		ordinal int
	}{
		"content.assessments.update": {PermAssessmentsUpdateID, 53},
		"content.assessments.delete": {PermAssessmentsDeleteID, 54},
	}
	permissions, grants := 0, 0
	for _, p := range c.Permissions {
		if w, ok := want[p.Name]; ok {
			permissions++
			if p.ID.String() != w.id || p.ResourceID.String() != ResourceAssessmentsID || !p.IsActive {
				t.Errorf("permission %s = %+v", p.Name, p)
			}
		}
	}
	for i, g := range c.Grants {
		if w, ok := want[g.Pattern]; ok {
			grants++
			if i+1 != w.ordinal || g.RoleID.String() != RoleTeacherID || g.Effect != "allow" || g.ID != derivedID(domRoleGrant, i+1) {
				t.Errorf("grant %d = %+v, want the teacher's", i+1, g)
			}
		}
	}
	if permissions != 2 || grants != 2 {
		t.Errorf("permissions/grants = %d/%d, want 2/2", permissions, grants)
	}
}
