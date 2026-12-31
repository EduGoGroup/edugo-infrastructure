package next

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/EduGoGroup/edugo-infrastructure/postgres/entities"
)

// TestSchoolAdminContractRoleAndGrants fija el rol `school_admin` de la AR-04.1:
// «Administrador de Escuela», alcance `school`, landing `dashboard-schooladmin`,
// al final de c.Roles para no mover los 19 grants existentes, y con exactamente
// sus treinta y dos grants (ordinales 20 a 51), sin comodines ni permisos excluidos, y sin
// que los cuatro roles previos ganen ningún permiso nuevo.
func TestSchoolAdminContractRoleAndGrants(t *testing.T) {
	c := BuildContract()
	if err := Validate(c, BuildWorld()); err != nil {
		t.Fatalf("Validate() = %v", err)
	}

	if len(c.Roles) == 0 || c.Roles[len(c.Roles)-1].Name != RoleSchoolAdmin {
		t.Fatalf("c.Roles must end with %q, got %+v", RoleSchoolAdmin, c.Roles)
	}

	adminRole := c.Roles[len(c.Roles)-1]
	if adminRole.ID.String() != RoleSchoolAdminID ||
		adminRole.DisplayName != "Administrador de Escuela" ||
		adminRole.Scope != "school" ||
		adminRole.LandingScreenKey == nil || *adminRole.LandingScreenKey != ScreenSchoolAdminDashboardKey ||
		!adminRole.IsActive || !adminRole.IsSystem {
		t.Errorf("school_admin role = %+v", adminRole)
	}

	roleByID := map[string]string{}
	for _, r := range c.Roles {
		roleByID[r.ID.String()] = r.Name
	}

	// Los diecinueve grants anteriores a la AR-04.1 quedan intactos, id a id, y
	// ninguno lleva `reports.*` ni `context.*`.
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
		"guardian academic.announcements.read",
		"guardian academic.my_wards_grades.read:own",
		"guardian academic.my_wards_attendance.read:own",
		"guardian academic.my_wards_assessments.read:own",
		"guardian academic.my_wards_materials.read:own",
		"guardian dashboard.view",
		"guardian academic.my_wards_materials.download",
	}
	if len(c.Grants) != len(wantFirst)+37 {
		t.Fatalf("len(c.Grants) = %d, want %d", len(c.Grants), len(wantFirst)+37)
	}

	var adminGrants []entities.RoleGrant
	for i, g := range c.Grants {
		wantID := derivedID(domRoleGrant, i+1)
		if g.ID != wantID {
			t.Errorf("grant[%d] id = %s, want %s", i, g.ID, wantID)
		}
		if i < len(wantFirst) {
			if got := roleByID[g.RoleID.String()] + " " + g.Pattern; got != wantFirst[i] {
				t.Errorf("grant[%d] = %q, want %q", i, got, wantFirst[i])
			}
			if strings.HasPrefix(g.Pattern, "reports.") || strings.HasPrefix(g.Pattern, "context.") {
				t.Errorf("prior role gained %q on grant[%d]", g.Pattern, i)
			}
		}
		if g.RoleID.String() == RoleSchoolAdminID {
			adminGrants = append(adminGrants, g)
		}
	}

	wantAdminGrants := []struct {
		id, pattern string
	}{
		{"5eed0004-0000-0000-0000-000000000020", PermAnnouncementsRead},
		{"5eed0004-0000-0000-0000-000000000021", PermAnnouncementsCreate},
		{"5eed0004-0000-0000-0000-000000000022", PermAnnouncementsUpdate},
		{"5eed0004-0000-0000-0000-000000000023", PermAnnouncementsDelete},
		{"5eed0004-0000-0000-0000-000000000024", PermReportsStatsSchool},
		{"5eed0004-0000-0000-0000-000000000025", PermContextBrowseUnits},
		{"5eed0004-0000-0000-0000-000000000026", PermUnitsRead},
		{"5eed0004-0000-0000-0000-000000000027", PermUnitsCreate},
		{"5eed0004-0000-0000-0000-000000000028", PermUnitsUpdate},
		{"5eed0004-0000-0000-0000-000000000029", PermUnitsDelete},
		{"5eed0004-0000-0000-0000-000000000030", PermPeriodsRead},
		{"5eed0004-0000-0000-0000-000000000031", PermPeriodsCreate},
		{"5eed0004-0000-0000-0000-000000000032", PermPeriodsUpdate},
		{"5eed0004-0000-0000-0000-000000000033", PermPeriodsActivate},
		{"5eed0004-0000-0000-0000-000000000034", PermSubjectsRead},
		{"5eed0004-0000-0000-0000-000000000035", PermSubjectsCreate},
		{"5eed0004-0000-0000-0000-000000000036", PermSubjectsUpdate},
		{"5eed0004-0000-0000-0000-000000000037", PermSubjectOfferingsRead},
		{"5eed0004-0000-0000-0000-000000000038", PermSubjectOfferingsCreate},
		{"5eed0004-0000-0000-0000-000000000039", PermSubjectOfferingsUpdate},
		{"5eed0004-0000-0000-0000-000000000040", PermMembershipsRead},
		{"5eed0004-0000-0000-0000-000000000041", PermMembershipsUpdate},
		{"5eed0004-0000-0000-0000-000000000042", PermSubjectOfferingsEnroll},
		{"5eed0004-0000-0000-0000-000000000043", PermInvitationsCreate},
		{"5eed0004-0000-0000-0000-000000000044", PermInvitationsRead},
		{"5eed0004-0000-0000-0000-000000000045", PermInvitationsRevoke},
		{"5eed0004-0000-0000-0000-000000000046", PermJoinRequestsRead},
		{"5eed0004-0000-0000-0000-000000000047", PermJoinRequestsReject},
		{"5eed0004-0000-0000-0000-000000000048", PermApproveSchoolTeacher},
		{"5eed0004-0000-0000-0000-000000000049", PermApproveSchoolStudent},
		{"5eed0004-0000-0000-0000-000000000050", PermApproveUnitTeacher},
		{"5eed0004-0000-0000-0000-000000000051", PermApproveUnitStudent},
	}
	if len(adminGrants) != len(wantAdminGrants) {
		t.Fatalf("school_admin grants = %d, want %d", len(adminGrants), len(wantAdminGrants))
	}

	forbidden := []string{
		"reports.stats.global", "academic.memberships.create", "academic.memberships.delete",
		"academic.memberships.revoke", "academic.memberships.activate", "academic.memberships.assign",
		"academic.periods.delete", "academic.subjects.delete", "academic.subject_offerings.delete",
		"context.browse_schools", "dashboard.view",
	}
	for i, want := range wantAdminGrants {
		g := adminGrants[i]
		if g.ID.String() != want.id || g.Pattern != want.pattern || g.Effect != "allow" {
			t.Errorf("school_admin grant[%d] = %+v, want %+v", i, g, want)
		}
		if strings.Contains(g.Pattern, "*") {
			t.Errorf("school_admin grant %q must not be a wildcard", g.Pattern)
		}
		if strings.HasPrefix(g.Pattern, "admin.") || strings.HasPrefix(g.Pattern, "menu.") ||
			strings.HasPrefix(g.Pattern, "screens.") || slices.Contains(forbidden, g.Pattern) {
			t.Errorf("school_admin grant %q is in the forbidden list", g.Pattern)
		}
	}

	var foundAdminType bool
	for _, it := range c.InvitationTypes {
		if it.Key == "admin" {
			foundAdminType = true
			if it.ID.String() != InvitationTypeAdminID || it.Label != "Administrador" || it.RequiresUnit {
				t.Errorf("admin invitation type = %+v", it)
			}
		}
	}
	if !foundAdminType {
		t.Fatal("missing invitation type admin")
	}
}

// TestSchoolAdminDashboardAndResources fija los recursos `reports` («Inicio») y
// `context` (fuera del menú), la pantalla `dashboard-schooladmin` con sus cinco
// métricas y sus cinco atajos (el quinto, `open-memberships`, en school_admin_members_test.go), y su resource_screen por defecto.
func TestSchoolAdminDashboardAndResources(t *testing.T) {
	c := BuildContract()

	resourcesByKey := map[string]entities.Resource{}
	for _, r := range c.Resources {
		resourcesByKey[r.Key] = r
	}
	reports, ok := resourcesByKey[ResourceReportsKey]
	if !ok || reports.ID.String() != ResourceReportsID || reports.DisplayName != "Inicio" ||
		reports.ParentID != nil || reports.SortOrder != 1 || !reports.IsMenuVisible || reports.Scope != "school" {
		t.Errorf("reports resource = %+v (ok=%v)", reports, ok)
	}
	ctxRes, ok := resourcesByKey[ResourceContextKey]
	if !ok || ctxRes.ID.String() != ResourceContextID || ctxRes.ParentID != nil || ctxRes.IsMenuVisible {
		t.Errorf("context resource = %+v (ok=%v)", ctxRes, ok)
	}

	var dash *entities.ScreenInstance
	for i := range c.Screens {
		if c.Screens[i].ScreenKey == ScreenSchoolAdminDashboardKey {
			dash = &c.Screens[i]
			break
		}
	}
	if dash == nil {
		t.Fatalf("missing screen %q", ScreenSchoolAdminDashboardKey)
	}
	if dash.ID.String() != ScreenSchoolAdminDashboardID ||
		dash.TemplateID.String() != TemplateDashboardID ||
		dash.Scope != "school" ||
		dash.RequiredPermission == nil || *dash.RequiredPermission != PermReportsStatsSchool {
		t.Errorf("screen = %+v", dash)
	}

	var slot struct {
		Rendering string `json:"rendering"`
		APIPrefix string `json:"api_prefix"`
		StatsPath string `json:"stats_path"`
		Metrics   []struct {
			Key    string `json:"key"`
			Format string `json:"format"`
		} `json:"metrics"`
		ActionsAdded []struct {
			ID         string `json:"id"`
			Scope      string `json:"scope"`
			Label      string `json:"label"`
			Opens      string `json:"opens"`
			Permission string `json:"permission"`
		} `json:"actions_added"`
	}
	if err := json.Unmarshal(dash.SlotData, &slot); err != nil {
		t.Fatalf("slot_data: %v", err)
	}
	if slot.Rendering != RenderingCombined || slot.APIPrefix != "academic" || slot.StatsPath != SchoolStatsAPIPath {
		t.Errorf("slot = %+v", slot)
	}
	wantMetrics := []string{"total_students", "total_teachers", "total_units", "total_subjects", "pending_memberships"}
	if len(slot.Metrics) != len(wantMetrics) {
		t.Fatalf("metrics = %+v", slot.Metrics)
	}
	for i, key := range wantMetrics {
		if slot.Metrics[i].Key != key || slot.Metrics[i].Format != "integer" {
			t.Errorf("metric[%d] = %+v, want key=%s format=integer", i, slot.Metrics[i], key)
		}
	}
	if len(slot.ActionsAdded) != 5 || slot.ActionsAdded[0].ID != "open-announcements" ||
		slot.ActionsAdded[0].Label != "Anuncios" || slot.ActionsAdded[0].Opens != ScreenAnnouncementsListKey ||
		slot.ActionsAdded[0].Permission != PermAnnouncementsRead ||
		slot.ActionsAdded[1].ID != "open-units" || slot.ActionsAdded[1].Label != "Unidades" ||
		slot.ActionsAdded[1].Opens != ScreenUnitsListKey || slot.ActionsAdded[1].Permission != PermUnitsRead ||
		slot.ActionsAdded[2].ID != "open-periods" || slot.ActionsAdded[2].Label != "Períodos" ||
		slot.ActionsAdded[2].Opens != ScreenPeriodsListKey || slot.ActionsAdded[2].Permission != PermPeriodsRead ||
		slot.ActionsAdded[3].ID != "open-subjects" || slot.ActionsAdded[3].Label != "Materias" ||
		slot.ActionsAdded[3].Opens != ScreenSubjectsListKey || slot.ActionsAdded[3].Permission != PermSubjectsRead {
		t.Errorf("actions_added = %+v", slot.ActionsAdded)
	}

	var foundRS bool
	for _, rs := range c.ResourceScreens {
		if rs.ResourceKey == ResourceReportsKey && rs.ScreenKey == ScreenSchoolAdminDashboardKey {
			foundRS = true
			if rs.ScreenType != "dashboard" || !rs.IsDefault || !rs.IsActive {
				t.Errorf("resource_screen = %+v", rs)
			}
		}
	}
	if !foundRS {
		t.Fatal("missing resource_screen for reports -> dashboard-schooladmin")
	}
}

// TestSchoolAdminWorldAccountMembershipAndRole fija la cuenta Carmen Valdes
// (`…0002`), su membresía `bb…14` sin unidad y después de la de sofia, y su
// `user_role` `cc…02` en San Ignacio sin unidad.
func TestSchoolAdminWorldAccountMembershipAndRole(t *testing.T) {
	w := BuildWorld()

	var foundUser *entities.User
	for i := range w.Users {
		if w.Users[i].ID.String() == SchoolAdminUserID {
			foundUser = &w.Users[i]
			break
		}
	}
	if foundUser == nil || foundUser.Email != SchoolAdminEmail ||
		foundUser.FirstName != "Carmen" || foundUser.LastName != "Valdes" || !foundUser.IsActive {
		t.Errorf("school_admin user = %+v", foundUser)
	}

	sofiaIdx, adminIdx := -1, -1
	var adminMembership entities.Membership
	for i, m := range w.Memberships {
		if m.ID.String() == MembershipStudentFifthAID {
			sofiaIdx = i
		}
		if m.ID.String() == MembershipSchoolAdminSanIgnacioID {
			adminIdx = i
			adminMembership = m
		}
	}
	if sofiaIdx < 0 || adminIdx <= sofiaIdx {
		t.Fatalf("membership order: sofia=%d, admin=%d (admin must be after sofia)", sofiaIdx, adminIdx)
	}
	if adminMembership.UserID.String() != SchoolAdminUserID ||
		adminMembership.SchoolID.String() != SchoolSanIgnacioID ||
		adminMembership.AcademicUnitID != nil ||
		adminMembership.InvitationTypeID.String() != InvitationTypeAdminID ||
		adminMembership.Status != "active" {
		t.Errorf("admin membership = %+v", adminMembership)
	}

	var foundUR *entities.UserRole
	for i := range w.UserRoles {
		if w.UserRoles[i].ID.String() == UserRoleSchoolAdminIgnacioID {
			foundUR = &w.UserRoles[i]
			break
		}
	}
	if foundUR == nil || foundUR.UserID.String() != SchoolAdminUserID ||
		foundUR.RoleID.String() != RoleSchoolAdminID ||
		foundUR.SchoolID == nil || foundUR.SchoolID.String() != SchoolSanIgnacioID ||
		foundUR.AcademicUnitID != nil || !foundUR.IsActive {
		t.Errorf("admin user_role = %+v", foundUR)
	}
}

// TestTwoSchoolsAdminWorld fija la cuenta Elena Rojas (`…0003`, HU-04.1b): dos
// membresías activas de tipo `admin`, las dos sin unidad y una por escuela, y
// el rol `school_admin` en cada una. Ninguna otra cuenta es directiva de dos
// escuelas.
func TestTwoSchoolsAdminWorld(t *testing.T) {
	w := BuildWorld()

	users := 0
	for _, u := range w.Users {
		if u.ID.String() == TwoSchoolsAdminUserID {
			users++
			if u.Email != TwoSchoolsAdminEmail || u.FirstName != "Elena" || u.LastName != "Rojas" || !u.IsActive {
				t.Errorf("two schools admin user = %+v", u)
			}
		}
	}
	if users != 1 {
		t.Fatalf("two schools admin users = %d, want 1", users)
	}

	memberships := map[string]string{}
	for _, m := range w.Memberships {
		if m.UserID.String() != TwoSchoolsAdminUserID {
			continue
		}
		if m.AcademicUnitID != nil || m.InvitationTypeID.String() != InvitationTypeAdminID || m.Status != "active" {
			t.Errorf("membership %s = %+v", m.ID, m)
		}
		memberships[m.SchoolID.String()] = m.ID.String()
	}
	wantMemberships := map[string]string{
		SchoolSanIgnacioID: MembershipTwoSchoolsAdminIgnacioID,
		SchoolAcademyID:    MembershipTwoSchoolsAdminAcademyID,
	}
	if len(memberships) != 2 || memberships[SchoolSanIgnacioID] != wantMemberships[SchoolSanIgnacioID] ||
		memberships[SchoolAcademyID] != wantMemberships[SchoolAcademyID] {
		t.Errorf("memberships by school = %v, want %v", memberships, wantMemberships)
	}

	adminSchools := map[string]map[string]bool{}
	for _, ur := range w.UserRoles {
		if ur.RoleID.String() != RoleSchoolAdminID || ur.SchoolID == nil {
			continue
		}
		if ur.UserID.String() == TwoSchoolsAdminUserID && (ur.AcademicUnitID != nil || !ur.IsActive) {
			t.Errorf("user_role %s = %+v", ur.ID, ur)
		}
		if adminSchools[ur.UserID.String()] == nil {
			adminSchools[ur.UserID.String()] = map[string]bool{}
		}
		adminSchools[ur.UserID.String()][ur.SchoolID.String()] = true
	}
	for user, schools := range adminSchools {
		want := 1
		if user == TwoSchoolsAdminUserID {
			want = 2
		}
		if len(schools) != want {
			t.Errorf("school_admin %s has %d schools, want %d", user, len(schools), want)
		}
	}
	if err := Validate(BuildContract(), w); err != nil {
		t.Errorf("Validate: %v", err)
	}
}

// TestValidateSchoolAdminRedCases afirma los dos casos rojos del plan de pruebas:
// sin el tipo de invitación `admin` falla nombrando `bb…14`; con un comodín
// `academic.*` en el directivo falla por comodín.
func TestValidateSchoolAdminRedCases(t *testing.T) {
	t.Run("missing admin invitation type names membership bb...14", func(t *testing.T) {
		c, w := BuildContract(), BuildWorld()
		var filtered []entities.InvitationType
		for _, it := range c.InvitationTypes {
			if it.ID.String() != InvitationTypeAdminID {
				filtered = append(filtered, it)
			}
		}
		c.InvitationTypes = filtered
		err := Validate(c, w)
		if err == nil || !strings.Contains(err.Error(), MembershipSchoolAdminSanIgnacioID) {
			t.Fatalf("Validate = %v, want error containing %s", err, MembershipSchoolAdminSanIgnacioID)
		}
		t.Logf("rojo, como debe: %v", err)
	})

	t.Run("wildcard grant academic.* on school_admin is rejected", func(t *testing.T) {
		c, w := BuildContract(), BuildWorld()
		for i := range c.Grants {
			if c.Grants[i].RoleID.String() == RoleSchoolAdminID {
				c.Grants[i].Pattern = "academic.*"
				break
			}
		}
		err := Validate(c, w)
		if err == nil || !strings.Contains(err.Error(), "no es un permiso del contrato") {
			t.Fatalf("Validate = %v, want wildcard/contract rejection", err)
		}
		t.Logf("rojo, como debe: %v", err)
	})
}
