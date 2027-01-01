package next

import (
	"slices"
	"strings"
	"testing"

	"github.com/EduGoGroup/edugo-infrastructure/postgres/entities"
	"github.com/google/uuid"
)

// schoolAdminAdmissionPermissions son los nueve permisos de la AR-05.1 en el
// orden de sus grants, con su id, su recurso y el id de su grant (43 a 51).
var schoolAdminAdmissionPermissions = []struct{ key, id, resource, grant string }{
	{"academic.invitations.create", "5eed0003-0000-0000-0000-000000000037", ResourceInvitationsID, "5eed0004-0000-0000-0000-000000000043"},
	{"academic.invitations.read", "5eed0003-0000-0000-0000-000000000038", ResourceInvitationsID, "5eed0004-0000-0000-0000-000000000044"},
	{"academic.invitations.revoke", "5eed0003-0000-0000-0000-000000000039", ResourceInvitationsID, "5eed0004-0000-0000-0000-000000000045"},
	{"academic.join_requests.read", "5eed0003-0000-0000-0000-000000000040", ResourceJoinRequestsID, "5eed0004-0000-0000-0000-000000000046"},
	{"academic.join_requests.reject", "5eed0003-0000-0000-0000-000000000041", ResourceJoinRequestsID, "5eed0004-0000-0000-0000-000000000047"},
	{"academic.join_request_approvals.school.teacher", "5eed0003-0000-0000-0000-000000000042", ResourceJoinRequestsID, "5eed0004-0000-0000-0000-000000000048"},
	{"academic.join_request_approvals.school.student", "5eed0003-0000-0000-0000-000000000043", ResourceJoinRequestsID, "5eed0004-0000-0000-0000-000000000049"},
	{"academic.join_request_approvals.unit.teacher", "5eed0003-0000-0000-0000-000000000044", ResourceJoinRequestsID, "5eed0004-0000-0000-0000-000000000050"},
	{"academic.join_request_approvals.unit.student", "5eed0003-0000-0000-0000-000000000045", ResourceJoinRequestsID, "5eed0004-0000-0000-0000-000000000051"},
}

func schoolAdminAdmissionPermissionKeys() []string {
	var keys []string
	for _, p := range schoolAdminAdmissionPermissions {
		keys = append(keys, p.key)
	}
	return keys
}

// TestAdmissionsContract fija los dos recursos, los nueve permisos, sus grants
// en su sitio (43 a 51) y solo al directivo, y el tipo `guardian`. Los 42 grants
// anteriores los fijan, id a id, TestSchoolAdminContractRoleAndGrants y
// TestContractRolesAndGrants.
func TestAdmissionsContract(t *testing.T) {
	c := BuildContract()
	if err := Validate(c, BuildWorld()); err != nil {
		t.Fatalf("Validate() = %v", err)
	}

	resources := map[string]entities.Resource{}
	for _, r := range c.Resources {
		resources[r.ID.String()] = r
	}
	for _, want := range []struct {
		id, key, name, icon string
		order               int
	}{
		{ResourceInvitationsID, "invitations", "Invitaciones", "ticket", 5},
		{ResourceJoinRequestsID, "join_requests", "Solicitudes", "user-plus", 6},
	} {
		r := resources[want.id]
		if r.Key != want.key || r.DisplayName != want.name || r.Icon == nil || *r.Icon != want.icon ||
			r.ParentID == nil || r.ParentID.String() != ResourceAcademicID ||
			r.SortOrder != want.order || !r.IsMenuVisible || r.Scope != "school" || !r.IsActive {
			t.Errorf("resource %s = %+v", want.key, r)
		}
	}

	// Su sitio es fijo: lo que venga después (la AR-06.3 suma 3 permisos y 1 grant,
	// la AR-06.7 y la AR-06.8, 2 y 2 cada una, la AR-06.10, 10 y 10, la AR-06.13b, 3 y 5, y la AR-06.14, 1 y 1) va detrás y no los mueve.
	const firstPermission, firstGrant = 36, 42
	const laterPermissions, laterGrants = 21, 21
	n := len(schoolAdminAdmissionPermissions)
	if len(c.Permissions) != firstPermission+n+laterPermissions || len(c.Grants) != firstGrant+n+laterGrants {
		t.Fatalf("permissions/grants = %d/%d, want %d/%d", len(c.Permissions), len(c.Grants),
			firstPermission+n+laterPermissions, firstGrant+n+laterGrants)
	}
	permissions := c.Permissions[firstPermission : firstPermission+n]
	for i, want := range schoolAdminAdmissionPermissions {
		p, g := permissions[i], c.Grants[firstGrant+i]
		if p.Name != want.key || p.ID.String() != want.id || p.ResourceID.String() != want.resource ||
			!strings.HasSuffix(p.Name, "."+p.Action) || p.Scope != "school" || !p.IsActive || !p.IsSystem {
			t.Errorf("permission[%d] = %+v, want %+v", i, p, want)
		}
		if g.ID.String() != want.grant || g.Pattern != want.key || g.RoleID.String() != RoleSchoolAdminID || g.Effect != "allow" {
			t.Errorf("grant[%d] = %+v, want %+v", firstGrant+i, g, want)
		}
	}

	last := c.InvitationTypes[len(c.InvitationTypes)-1]
	if len(c.InvitationTypes) != 4 || last.ID.String() != "5eed0008-0000-0000-0000-000000000004" ||
		last.Key != "guardian" || last.Label != "Representante" || !last.RequiresUnit {
		t.Errorf("invitation types = %+v", c.InvitationTypes)
	}
}

// TestAdmissionsGrantNothingElse: ningún otro rol gana un permiso de admisiones,
// y el directivo no recibe los que la ficha prohíbe (los de representante son de
// la HU-05.4; `memberships.revoke`, de la HU-05.5; el resto, de nadie).
func TestAdmissionsGrantNothingElse(t *testing.T) {
	keys := schoolAdminAdmissionPermissionKeys()
	forbidden := []string{
		"academic.join_request_approvals.school.guardian", "academic.join_request_approvals.unit.guardian",
		"academic.join_requests.create", "academic.memberships.revoke", "academic.memberships.create",
		"academic.memberships.delete", "academic.memberships.assign", "academic.memberships.activate",
	}
	c := BuildContract()
	for _, g := range c.Grants {
		if g.RoleID.String() != RoleSchoolAdminID && slices.Contains(keys, g.Pattern) {
			t.Errorf("role %s gained %q", g.RoleID, g.Pattern)
		}
		if slices.Contains(forbidden, g.Pattern) {
			t.Errorf("grant %q is in the forbidden list", g.Pattern)
		}
	}
	for _, p := range c.Permissions {
		if slices.Contains(forbidden, p.Name) {
			t.Errorf("permission %q is in the forbidden list", p.Name)
		}
	}
}

// TestInvitationRolesPerSchool fija las ocho equivalencias: cuatro por escuela,
// cada tipo a su rol y ningún par repetido.
func TestInvitationRolesPerSchool(t *testing.T) {
	type pair struct{ school, invitationType string }
	want := map[pair]string{}
	for _, school := range []string{SchoolSanIgnacioID, SchoolAcademyID} {
		want[pair{school, InvitationTypeTeacherID}] = RoleTeacherID
		want[pair{school, InvitationTypeStudentID}] = RoleStudentID
		want[pair{school, InvitationTypeGuardianID}] = RoleGuardianID
		want[pair{school, InvitationTypeAdminID}] = RoleSchoolAdminID
	}
	rows := BuildWorld().InvitationRoles
	if len(rows) != 8 {
		t.Fatalf("invitation roles = %d, want 8", len(rows))
	}
	for i, e := range rows {
		if e.ID != derivedID(0x0009, i+1) {
			t.Errorf("invitation role[%d] id = %s", i, e.ID)
		}
		key := pair{e.SchoolID.String(), e.InvitationTypeID.String()}
		if role, ok := want[key]; !ok || role != e.IAMRoleID.String() {
			t.Errorf("invitation role %+v gives %s, want %q (repeated or unknown if empty)", key, e.IAMRoleID, role)
		}
		delete(want, key)
	}
}

// TestApplicantsHaveNoSchool: las tres cuentas llevan su `sub` y nada más.
func TestApplicantsHaveNoSchool(t *testing.T) {
	w := BuildWorld()
	want := map[string]string{
		"00000000-0000-0000-0000-000000000022": "prof.ibarra@edugo.test Tomás Ibarra",
		"00000000-0000-0000-0000-000000000023": "est.lucas@edugo.test Lucas Peña",
		"00000000-0000-0000-0000-000000000024": "tutor.silva@edugo.test Andrea Silva",
	}
	found := 0
	for _, u := range w.Users {
		if name, ok := want[u.ID.String()]; ok {
			found++
			if got := u.Email + " " + u.FirstName + " " + u.LastName; got != name || !u.IsActive {
				t.Errorf("user %s = %q (active %v), want %q", u.ID, got, u.IsActive, name)
			}
		}
	}
	if found != len(want) {
		t.Errorf("applicants = %d, want %d", found, len(want))
	}
	hasNone := func(kind string, user uuid.UUID) {
		if _, ok := want[user.String()]; ok {
			t.Errorf("applicant %s has a %s", user, kind)
		}
	}
	for _, m := range w.Memberships {
		hasNone("membership", m.UserID)
	}
	for _, ur := range w.UserRoles {
		hasNone("role", ur.UserID)
	}
	for _, gr := range w.GuardianRelations {
		hasNone("guardian relation", gr.GuardianID)
		hasNone("guardian relation", gr.StudentID)
	}
}

// TestValidateInvitationRolesRedCases: una equivalencia que no resuelve, o que
// repite tipo y escuela, falla y nombra su fila.
func TestValidateInvitationRolesRedCases(t *testing.T) {
	stranger := uuid.MustParse("5eed00ff-0000-0000-0000-000000000001")
	first, second := derivedID(domInvitationRole, 1).String(), derivedID(domInvitationRole, 2).String()
	for _, tc := range []struct {
		name   string
		mutate func(*World)
		want   string
	}{
		{"school outside the world", func(w *World) { w.InvitationRoles[0].SchoolID = stranger },
			"equivalencia " + first + ": su escuela"},
		{"type outside the contract", func(w *World) { w.InvitationRoles[0].InvitationTypeID = stranger },
			"equivalencia " + first + ": su tipo de invitación"},
		{"role outside the contract", func(w *World) { w.InvitationRoles[0].IAMRoleID = stranger },
			"equivalencia " + first + ": su rol"},
		{"same type and school twice", func(w *World) { w.InvitationRoles[1].InvitationTypeID = w.InvitationRoles[0].InvitationTypeID },
			"equivalencia " + second + ": repite el tipo y la escuela de " + first},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := BuildWorld()
			tc.mutate(&w)
			err := Validate(BuildContract(), w)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("Validate = %v, want an error containing %q", err, tc.want)
			}
			t.Logf("rojo, como debe: %v", err)
		})
	}
}
