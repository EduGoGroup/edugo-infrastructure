package next

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/EduGoGroup/edugo-infrastructure/postgres/entities"
)

// TestTeacherAssessmentsContract fija el contrato de la HU-02.5: el recurso
// Contenido › Evaluaciones, los tres permisos (`read`, `review` y `create`,
// propuesta 2) en el rol `teacher` y las dos pantallas SDUI total
// (`assessments-management-list` y `assessment-review-dashboard`).
func TestTeacherAssessmentsContract(t *testing.T) {
	c := BuildContract()

	if err := Validate(c, BuildWorld()); err != nil {
		t.Fatalf("Validate() = %v", err)
	}

	// Recurso Contenido › Evaluaciones visible en el menú.
	var res *entities.Resource
	for i := range c.Resources {
		if c.Resources[i].Key == ResourceAssessmentsKey {
			res = &c.Resources[i]
		}
	}
	if res == nil {
		t.Fatalf("missing resource %q", ResourceAssessmentsKey)
	}
	if res.ParentID == nil || res.ParentID.String() != ResourceContentID || !res.IsMenuVisible {
		t.Errorf("resource %q = %+v", res.Key, *res)
	}

	// Los tres permisos de evaluaciones del docente en el contrato y en teacher.
	wantPerms := []string{PermAssessmentsRead, PermAssessmentsReview, PermAssessmentsCreate}
	permSet := map[string]bool{}
	for _, p := range c.Permissions {
		permSet[p.Name] = true
	}
	teacherGrants := map[string]bool{}
	for _, g := range c.Grants {
		if g.RoleID.String() == RoleTeacherID {
			teacherGrants[g.Pattern] = true
		}
	}
	for _, perm := range wantPerms {
		if !permSet[perm] {
			t.Errorf("permission %q missing from contract", perm)
		}
		if !teacherGrants[perm] {
			t.Errorf("teacher missing grant %q", perm)
		}
	}

	// Las dos pantallas, sus permisos y su slot_data SDUI total.
	screens := map[string]entities.ScreenInstance{}
	for _, s := range c.Screens {
		screens[s.ScreenKey] = s
	}

	list, ok := screens[ScreenAssessmentsManagementListKey]
	if !ok {
		t.Fatalf("missing screen %q", ScreenAssessmentsManagementListKey)
	}
	if list.RequiredPermission == nil || *list.RequiredPermission != PermAssessmentsRead {
		t.Errorf("list required_permission = %v, want %s", list.RequiredPermission, PermAssessmentsRead)
	}
	var listSlot map[string]any
	if err := json.Unmarshal(list.SlotData, &listSlot); err != nil {
		t.Fatalf("list slot_data JSON: %v", err)
	}
	if listSlot["rendering"] != RenderingSDUI || listSlot["api_base_path"] != AssessmentsAPIBasePath ||
		listSlot["items_key"] != "assessments" || listSlot["total_key"] != "total" {
		t.Errorf("list slot_data = %v", listSlot)
	}
	actions, _ := listSlot["actions_added"].([]any)
	if len(actions) != 1 {
		t.Fatalf("list actions_added len = %d, want 1", len(actions))
	}
	act, _ := actions[0].(map[string]any)
	if act["id"] != "review-results" || act["scope"] != "row" || act["permission"] != PermAssessmentsReview ||
		act["opens"] != ScreenAssessmentReviewDashboardKey || act["title_from"] != "title" {
		t.Errorf("review-results action = %v", act)
	}

	child, ok := screens[ScreenAssessmentReviewDashboardKey]
	if !ok {
		t.Fatalf("missing screen %q", ScreenAssessmentReviewDashboardKey)
	}
	if child.RequiredPermission == nil || *child.RequiredPermission != PermAssessmentsReview {
		t.Errorf("child required_permission = %v, want %s", child.RequiredPermission, PermAssessmentsReview)
	}
	var childSlot map[string]any
	if err := json.Unmarshal(child.SlotData, &childSlot); err != nil {
		t.Fatalf("child slot_data JSON: %v", err)
	}
	if childSlot["rendering"] != RenderingSDUI || childSlot["api_base_path"] != AssessmentAttemptsAPIBasePath ||
		childSlot["pagination"] != "none" || childSlot["parent_param"] != "assessment_id" {
		t.Errorf("child slot_data = %v", childSlot)
	}
	if _, hasItems := childSlot["items_key"]; hasItems {
		t.Errorf("child slot_data must not declare items_key (root array)")
	}
	filters, _ := childSlot["filters"].([]any)
	if len(filters) != 3 {
		t.Fatalf("child filters len = %d, want 3", len(filters))
	}
	badges, _ := childSlot["row_badges"].([]any)
	if len(badges) != 1 {
		t.Fatalf("child row_badges len = %d, want 1", len(badges))
	}
}

// TestReviewAssessmentAndPendingAttempts fija los datos sembrados de la HU-02.5:
// una evaluación propia de prof.martinez asignada a 5.º A con 2 MC + 1 abierta
// + 1 corta, 2 alumnos de relleno inscritos en 5.º A sin login y 2 intentos
// `pending_review`.
func TestReviewAssessmentAndPendingAttempts(t *testing.T) {
	w := BuildWorld()

	// Los 2 usuarios de relleno son @edugo.test y están inscritos en OfferingMathID.
	users := map[string]entities.User{}
	for _, u := range w.Users {
		users[u.ID.String()] = u
	}
	for _, uid := range []string{FillerStudentMateoUserID, FillerStudentValentinaUserID} {
		u, ok := users[uid]
		if !ok {
			t.Fatalf("missing filler user %s", uid)
		}
		if !strings.HasSuffix(u.Email, "@edugo.test") {
			t.Errorf("filler user %s email = %q, must end with @edugo.test", uid, u.Email)
		}
	}

	enrolled := map[string]bool{}
	for _, e := range w.Enrollments {
		if e.OfferingID.String() == OfferingMathID {
			enrolled[e.StudentMembershipID.String()] = true
		}
	}
	for _, mid := range []string{MembershipFillerMateoID, MembershipFillerValentinaID} {
		if !enrolled[mid] {
			t.Errorf("filler membership %s not enrolled in OfferingMathID", mid)
		}
	}

	// La evaluación de revisión y sus 4 preguntas (2 MC, 1 abierta, 1 corta).
	var found *entities.Assessment
	for i := range w.Assessments {
		if w.Assessments[i].ID.String() == AssessmentReviewID {
			found = &w.Assessments[i]
		}
	}
	if found == nil {
		t.Fatalf("missing review assessment %s", AssessmentReviewID)
	}
	if found.Status != "published" || found.QuestionsCount != 4 ||
		found.CreatedByMembershipID.String() != MembershipTeacherFifthAID {
		t.Errorf("review assessment = %+v", *found)
	}

	types := questionTypesOf(w)
	wantTypes := "multiple_choice,multiple_choice,open_ended,short_answer"
	if got := strings.Join(types[AssessmentReviewID], ","); got != wantTypes {
		t.Errorf("review assessment question types = %s, want %s", got, wantTypes)
	}

	// Los 2 intentos `pending_review` de los alumnos de relleno.
	pendingCount := 0
	for _, a := range w.Attempts {
		if a.AssessmentID.String() != AssessmentReviewID {
			continue
		}
		if a.Status != "pending_review" {
			t.Errorf("attempt %s status = %q, want pending_review", a.ID, a.Status)
		}
		if a.CompletedAt == nil || a.TeacherFeedback != nil {
			t.Errorf("attempt %s completed_at=%v feedback=%v", a.ID, a.CompletedAt, a.TeacherFeedback)
		}
		pendingCount++
	}
	if pendingCount != 2 {
		t.Fatalf("pending_review attempts for review assessment = %d, want 2", pendingCount)
	}
}
