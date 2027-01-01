package next

import (
	"fmt"
	"strings"
	"testing"

	"github.com/EduGoGroup/edugo-infrastructure/postgres/entities"
)

// TestGuardianContractRoleAndGrant fija el rol `guardian` de la AR-03.1:
// «Apoderado», alcance `unit`, landing `dashboard-guardian` (HU-03.5), al final de
// c.Roles para no mover los doce grants existentes, y con sus siete grants:
// `academic.announcements.read` (ordinal 13, AR-03.1),
// `academic.my_wards_grades.read:own` (14, HU-03.3),
// `academic.my_wards_attendance.read:own` (15, HU-03.3),
// `academic.my_wards_assessments.read:own` (16, HU-03.4),
// `academic.my_wards_materials.read:own` (17, HU-03.4),
// `dashboard.view` (18, HU-03.5) y
// `academic.my_wards_materials.download` (19, HU-03.6).
func TestGuardianContractRoleAndGrant(t *testing.T) {
	c := BuildContract()
	if err := Validate(c, BuildWorld()); err != nil {
		t.Fatalf("Validate() = %v", err)
	}

	var guardianRole entities.Role
	var foundGuardian bool
	for _, r := range c.Roles {
		if r.Name == RoleGuardian {
			guardianRole = r
			foundGuardian = true
			break
		}
	}
	if !foundGuardian {
		t.Fatalf("missing role %q in %+v", RoleGuardian, c.Roles)
	}
	if guardianRole.ID.String() != RoleGuardianID ||
		guardianRole.DisplayName != "Apoderado" ||
		guardianRole.Scope != "unit" ||
		guardianRole.LandingScreenKey == nil || *guardianRole.LandingScreenKey != ScreenGuardianDashboardKey ||
		!guardianRole.IsActive || !guardianRole.IsSystem {
		t.Errorf("guardian role = %+v", guardianRole)
	}

	roleByID := map[string]string{}
	for _, r := range c.Roles {
		roleByID[r.ID.String()] = r.Name
	}

	// Los doce grants anteriores a la AR-03.1, literales y en su orden: sus ids
	// salen de la posición, así que mover uno cambiaría filas ya sembradas.
	wantFirst := []string{
		"super_admin *",
		"teacher academic.announcements.read",
		"teacher academic.announcements.create",
		"teacher academic.announcements.update",
		"teacher academic.announcements.delete",
		"teacher content.assessments.read",
		"teacher content.assessments.review",
		"teacher content.assessments.create",
		"student content.materials_student.read",
		"student content.materials_student.download",
		"student content.assessments_student.read",
		"student content.assessments_student.attempt",
	}
	if len(c.Grants) != len(wantFirst)+7+52 {
		t.Fatalf("len(c.Grants) = %d, want %d", len(c.Grants), len(wantFirst)+7+52)
	}

	var guardianGrants []entities.RoleGrant
	for i, g := range c.Grants {
		wantID := derivedID(domRoleGrant, i+1)
		if g.ID != wantID {
			t.Errorf("grant[%d] id = %s, want %s", i, g.ID, wantID)
		}
		if got := roleByID[g.RoleID.String()] + " " + g.Pattern; i < len(wantFirst) && got != wantFirst[i] {
			t.Errorf("grant[%d] = %q, want %q", i, got, wantFirst[i])
		}
		if g.RoleID.String() == RoleGuardianID {
			guardianGrants = append(guardianGrants, g)
		}
	}

	if len(guardianGrants) != 7 {
		t.Fatalf("guardian grants = %d, want 7", len(guardianGrants))
	}
	wantGuardianGrants := []struct {
		id, pattern string
	}{
		{"5eed0004-0000-0000-0000-000000000013", PermAnnouncementsRead},
		{"5eed0004-0000-0000-0000-000000000014", PermMyWardsGradesReadOwn},
		{"5eed0004-0000-0000-0000-000000000015", PermMyWardsAttendanceReadOwn},
		{"5eed0004-0000-0000-0000-000000000016", PermMyWardsAssessmentsReadOwn},
		{"5eed0004-0000-0000-0000-000000000017", PermMyWardsMaterialsReadOwn},
		{"5eed0004-0000-0000-0000-000000000018", PermDashboardView},
		{"5eed0004-0000-0000-0000-000000000019", PermMyWardsMaterialsDownload},
	}
	for i, want := range wantGuardianGrants {
		g := guardianGrants[i]
		if g.ID.String() != want.id || g.Pattern != want.pattern || g.Effect != "allow" {
			t.Errorf("guardian grant[%d] = %+v, want %+v", i, g, want)
		}
	}
}

// TestGuardianWorldAccountsMembershipsRolesAndLinks fija las cuatro cuentas
// nuevas, ninguna membresía para los tutores, las tres membresías de Carlos y
// Diego (Diego en 5to A, propuesta 2), los seis user_roles y los cuatro vínculos.
func TestGuardianWorldAccountsMembershipsRolesAndLinks(t *testing.T) {
	w := BuildWorld()

	usersByID := map[string]entities.User{}
	for _, u := range w.Users {
		usersByID[u.ID.String()] = u
	}
	wantUsers := []struct {
		id, email, firstName, lastName string
	}{
		{GuardianMendozaUserID, GuardianMendozaEmail, "Laura", "Mendoza"},
		{GuardianCastroUserID, GuardianCastroEmail, "Miguel", "Castro"},
		{StudentCarlosUserID, StudentCarlosEmail, "Carlos", "Mendoza"},
		{StudentDiegoUserID, StudentDiegoEmail, "Diego", "Vargas"},
	}
	for _, want := range wantUsers {
		u, ok := usersByID[want.id]
		if !ok {
			t.Fatalf("missing user %s (%s)", want.email, want.id)
		}
		if u.Email != want.email || u.FirstName != want.firstName || u.LastName != want.lastName || !u.IsActive {
			t.Errorf("user %s = %+v", want.id, u)
		}
	}

	// Ningún tutor tiene membresía propia (ADR 0026).
	for _, m := range w.Memberships {
		uid := m.UserID.String()
		if uid == GuardianMendozaUserID || uid == GuardianCastroUserID {
			t.Errorf("guardian %s must not have membership %s", uid, m.ID)
		}
	}

	if len(w.Memberships) != 13 || len(w.UserRoles) != 17 {
		t.Errorf("memberships = %d, user_roles = %d, want 13 and 17", len(w.Memberships), len(w.UserRoles))
	}

	membershipsByID := map[string]entities.Membership{}
	for _, m := range w.Memberships {
		membershipsByID[m.ID.String()] = m
	}
	wantMemberships := []struct {
		id, userID, schoolID, unitID string
	}{
		{MembershipCarlosFifthAID, StudentCarlosUserID, SchoolSanIgnacioID, UnitFifthAID},
		{MembershipCarlosClassMondayID, StudentCarlosUserID, SchoolAcademyID, UnitClassMondayID},
		{MembershipDiegoFifthAID, StudentDiegoUserID, SchoolSanIgnacioID, UnitFifthAID},
	}
	for _, want := range wantMemberships {
		m, ok := membershipsByID[want.id]
		if !ok {
			t.Fatalf("missing membership %s", want.id)
		}
		if m.UserID.String() != want.userID ||
			m.SchoolID.String() != want.schoolID ||
			m.AcademicUnitID == nil || m.AcademicUnitID.String() != want.unitID ||
			m.InvitationTypeID.String() != InvitationTypeStudentID ||
			m.Status != "active" {
			t.Errorf("membership %s = %+v, want %+v", want.id, m, want)
		}
	}

	userRolesByID := map[string]entities.UserRole{}
	for _, ur := range w.UserRoles {
		userRolesByID[ur.ID.String()] = ur
	}
	wantUserRoles := []struct {
		id, userID, roleID, schoolID string
	}{
		{UserRoleStudentCarlosIgnacioID, StudentCarlosUserID, RoleStudentID, SchoolSanIgnacioID},
		{UserRoleStudentCarlosAcademyID, StudentCarlosUserID, RoleStudentID, SchoolAcademyID},
		{UserRoleStudentDiegoIgnacioID, StudentDiegoUserID, RoleStudentID, SchoolSanIgnacioID},
		{UserRoleGuardianMendozaIgnacioID, GuardianMendozaUserID, RoleGuardianID, SchoolSanIgnacioID},
		{UserRoleGuardianCastroIgnacioID, GuardianCastroUserID, RoleGuardianID, SchoolSanIgnacioID},
		{UserRoleGuardianCastroAcademyID, GuardianCastroUserID, RoleGuardianID, SchoolAcademyID},
	}
	for _, want := range wantUserRoles {
		ur, ok := userRolesByID[want.id]
		if !ok {
			t.Fatalf("missing user_role %s", want.id)
		}
		if ur.UserID.String() != want.userID ||
			ur.RoleID.String() != want.roleID ||
			ur.SchoolID == nil || ur.SchoolID.String() != want.schoolID ||
			ur.AcademicUnitID != nil ||
			!ur.IsActive ||
			ur.GrantedBy == nil || ur.GrantedBy.String() != SuperUserID {
			t.Errorf("user_role %s = %+v, want %+v", want.id, ur, want)
		}
	}

	if len(w.GuardianRelations) != 4 {
		t.Fatalf("len(w.GuardianRelations) = %d, want 4", len(w.GuardianRelations))
	}
	wantLinks := []struct {
		id, guardianID, studentID, schoolID string
	}{
		{GuardianRelationMendozaSofiaID, GuardianMendozaUserID, StudentUserID, SchoolSanIgnacioID},
		{GuardianRelationCastroCarlosIgnacioID, GuardianCastroUserID, StudentCarlosUserID, SchoolSanIgnacioID},
		{GuardianRelationCastroCarlosAcademyID, GuardianCastroUserID, StudentCarlosUserID, SchoolAcademyID},
		{GuardianRelationCastroDiegoIgnacioID, GuardianCastroUserID, StudentDiegoUserID, SchoolSanIgnacioID},
	}
	for i, want := range wantLinks {
		got := w.GuardianRelations[i]
		if got.ID.String() != want.id ||
			got.GuardianID.String() != want.guardianID ||
			got.StudentID.String() != want.studentID ||
			got.SchoolID.String() != want.schoolID ||
			got.AcademicUnitID != nil ||
			got.RelationshipType != "parent" ||
			!got.IsPrimary ||
			!got.IsActive ||
			got.Status != "active" {
			t.Errorf("guardian_relation[%d] = %+v, want %+v", i, got, want)
		}
	}
}

// TestValidateGuardiansRedCases afirma los casos rojos de validateGuardians:
// cada mutación invalida un vínculo y el error devuelto incluye su id.
func TestValidateGuardiansRedCases(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(*World)
		wantID string
	}{
		{
			name: "guardian without user_role in school (remove cc...19)",
			mutate: func(w *World) {
				var filtered []entities.UserRole
				for _, ur := range w.UserRoles {
					if ur.ID.String() != UserRoleGuardianCastroAcademyID {
						filtered = append(filtered, ur)
					}
				}
				w.UserRoles = filtered
			},
			wantID: GuardianRelationCastroCarlosAcademyID,
		},
		{
			name: "student without membership in school (remove bb...02)",
			mutate: func(w *World) {
				var filtered []entities.Membership
				for _, m := range w.Memberships {
					if m.ID.String() != MembershipCarlosClassMondayID {
						filtered = append(filtered, m)
					}
				}
				w.Memberships = filtered
			},
			wantID: GuardianRelationCastroCarlosAcademyID,
		},
		{
			name: "student membership without unit in school",
			mutate: func(w *World) {
				for i := range w.Memberships {
					if w.Memberships[i].ID.String() == MembershipCarlosClassMondayID {
						w.Memberships[i].AcademicUnitID = nil
					}
				}
			},
			wantID: GuardianRelationCastroCarlosAcademyID,
		},
		{
			name: "guardian missing from world",
			mutate: func(w *World) {
				w.GuardianRelations[0].GuardianID = id("9a000000-0000-0000-0000-000000000099")
			},
			wantID: GuardianRelationMendozaSofiaID,
		},
		{
			name: "student missing from world",
			mutate: func(w *World) {
				w.GuardianRelations[3].StudentID = id("9a000000-0000-0000-0000-000000000098")
			},
			wantID: GuardianRelationCastroDiegoIgnacioID,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c, w := BuildContract(), BuildWorld()
			tc.mutate(&w)
			err := Validate(c, w)
			if err == nil {
				t.Fatalf("Validate passed, want an error containing %q", tc.wantID)
			}
			msg := fmt.Sprintf("%v", err)
			if !strings.Contains(msg, tc.wantID) {
				t.Errorf("Validate error = %q, want it to contain link id %q", msg, tc.wantID)
			}
			t.Logf("rojo, como debe: %v", err)
		})
	}
}
