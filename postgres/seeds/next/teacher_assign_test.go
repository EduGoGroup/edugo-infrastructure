package next

import (
	"testing"

	"github.com/EduGoGroup/edugo-infrastructure/postgres/entities"
)

// TestTeacherAssignContract: los dos permisos cuelgan de las evaluaciones y solo los lleva el
// docente, en los ordinales 55 y 56.
func TestTeacherAssignContract(t *testing.T) {
	c := BuildContract()
	if err := Validate(c, BuildWorld()); err != nil {
		t.Fatalf("Validate() = %v", err)
	}
	want := map[string]struct {
		id      string
		ordinal int
	}{
		"content.assessments.publish": {PermAssessmentsPublishID, 55},
		"content.assessments.assign":  {PermAssessmentsAssignID, 56},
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

// TestTeacherAssignWorld: prof.martinez lleva tres clases en San Ignacio con una sola
// membresía, así que sigue entrando directo; y cada clase tiene los alumnos que se esperan.
func TestTeacherAssignWorld(t *testing.T) {
	w := BuildWorld()

	memberships := 0
	for _, m := range w.Memberships {
		if m.UserID.String() == TeacherUserID && m.SchoolID.String() == SchoolSanIgnacioID {
			memberships++
		}
	}
	if memberships != 1 {
		t.Errorf("teacher memberships in San Ignacio = %d, want 1", memberships)
	}

	students := map[string]int{}
	for _, e := range w.Enrollments {
		students[e.OfferingID.String()]++
	}
	classes := map[string]entities.SubjectOffering{}
	for _, o := range w.Offerings {
		classes[o.ID.String()] = o
	}
	for _, want := range []struct {
		offering, subject, unit string
		students                int
	}{
		{OfferingMathID, SubjectMathID, UnitFifthAID, 5},
		{OfferingMathFifthBID, SubjectMathID, UnitFifthBID, 1},
		{OfferingLanguageID, SubjectLanguageID, UnitFifthAID, 0},
	} {
		o := classes[want.offering]
		if o.SubjectID.String() != want.subject || o.AcademicUnitID.String() != want.unit || !o.IsActive ||
			o.PeriodID.String() != PeriodSanIgnacioID || o.TeacherMembershipID == nil || o.TeacherMembershipID.String() != MembershipTeacherFifthAID {
			t.Errorf("offering %s = %+v", want.offering, o)
		}
		if students[want.offering] != want.students {
			t.Errorf("offering %s students = %d, want %d", want.offering, students[want.offering], want.students)
		}
	}

	for _, u := range w.Units {
		if u.ID.String() == UnitFifthBID && (u.Name != "5to B" || u.ParentUnitID == nil || u.ParentUnitID.String() != UnitSanIgnacioRootID) {
			t.Errorf("unit 5to B = %+v", u)
		}
	}
	for _, m := range w.Memberships {
		if m.UserID.String() == StudentEmiliaUserID && (m.AcademicUnitID == nil || m.AcademicUnitID.String() != UnitFifthBID || m.Status != "active") {
			t.Errorf("emilia's membership = %+v", m)
		}
	}
}
