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
		listSlot["items_key"] != "assessments" || listSlot["total_key"] != "total" ||
		listSlot["empty_state_title"] != "Sin evaluaciones" ||
		listSlot["empty_state_description"] != "Todavía no tienes evaluaciones creadas." {
		t.Errorf("list slot_data = %v", listSlot)
	}
	pag, _ := listSlot["pagination"].(map[string]any)
	if pag["page_param"] != "page" || pag["size_param"] != "limit" || pag["size"] != float64(20) {
		t.Errorf("list pagination = %v, want page/limit size 20", pag)
	}
	// AR-06.25: la lista se busca en el servidor, por el parámetro que acepta learning.
	search, _ := listSlot["search"].(map[string]any)
	if len(search) != 2 || search["param"] != "search" || search["label"] != "Buscar por título" {
		t.Errorf("list search = %v, want {param: search, label: Buscar por título}", search)
	}
	assertColumnLabels(t, listSlot, "status", map[string]string{
		"draft":     "Borrador",
		"published": "Publicada",
		"archived":  "Archivada",
	})
	actions, _ := listSlot["actions_added"].([]any)
	if len(actions) != 1 {
		t.Fatalf("list actions_added len = %d, want 1", len(actions))
	}
	act, _ := actions[0].(map[string]any)
	if act["id"] != "review-results" || act["scope"] != "row" || act["permission"] != PermAssessmentsReview ||
		act["opens"] != ScreenAssessmentReviewDashboardKey || act["title_from"] != "title" {
		t.Errorf("review-results action = %v", act)
	}
	actParams, _ := act["params"].(map[string]any)
	if len(actParams) != 1 || actParams["assessment_id"] != "id" {
		t.Errorf("review-results params = %v, want {assessment_id: id}", actParams)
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
		childSlot["pagination"] != "none" || childSlot["parent_param"] != "assessment_id" ||
		childSlot["empty_state_title"] != "Sin intentos" ||
		childSlot["empty_state_description"] != "No hay intentos en este filtro." {
		t.Errorf("child slot_data = %v", childSlot)
	}
	if _, hasSearch := childSlot["search"]; hasSearch {
		t.Errorf("child slot_data must not declare search (AR-06.25: only the assessments list)")
	}
	if _, hasItems := childSlot["items_key"]; hasItems {
		t.Errorf("child slot_data must not declare items_key (root array)")
	}
	assertColumnLabels(t, childSlot, "status", map[string]string{
		"pending_review": "Por revisar",
		"completed":      "Calificado",
		"in_progress":    "En curso",
		"abandoned":      "Abandonado",
	})
	filters, _ := childSlot["filters"].([]any)
	if len(filters) != 3 {
		t.Fatalf("child filters len = %d, want 3", len(filters))
	}
	wantFilters := []struct {
		id, label, param, value string
		def                     bool
	}{
		{"pending_review", "Por revisar", "status", "pending_review", true},
		{"completed", "Calificados", "status", "completed", false},
		{"all", "Todos", "status", "", false},
	}
	for i, wf := range wantFilters {
		f, _ := filters[i].(map[string]any)
		if f["id"] != wf.id || f["label"] != wf.label || f["param"] != wf.param ||
			f["value"] != wf.value || f["default"] != wf.def {
			t.Errorf("child filter[%d] = %v, want %+v", i, f, wf)
		}
	}
	badges, _ := childSlot["row_badges"].([]any)
	if len(badges) != 1 {
		t.Fatalf("child row_badges len = %d, want 1", len(badges))
	}
}

func assertColumnLabels(t *testing.T, slot map[string]any, key string, want map[string]string) {
	t.Helper()
	cols, _ := slot["columns"].([]any)
	for _, raw := range cols {
		col, _ := raw.(map[string]any)
		if col["key"] != key {
			continue
		}
		got, _ := col["labels"].(map[string]any)
		if len(got) != len(want) {
			t.Errorf("column %q labels len = %d, want %d (%v)", key, len(got), len(want), got)
			return
		}
		for k, wv := range want {
			if got[k] != wv {
				t.Errorf("column %q labels[%q] = %v, want %q", key, k, got[k], wv)
			}
		}
		return
	}
	t.Errorf("column %q not found in slot_data", key)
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
			if e.EnrolledAt.IsZero() {
				t.Errorf("enrollment for %s has zero EnrolledAt", e.StudentMembershipID)
			}
		}
	}
	for _, mid := range []string{MembershipFillerMateoID, MembershipFillerValentinaID} {
		if !enrolled[mid] {
			t.Errorf("filler membership %s not enrolled in OfferingMathID", mid)
		}
	}
	for _, ur := range w.UserRoles {
		if ur.ID.String() == UserRoleFillerMateoID || ur.ID.String() == UserRoleFillerValentinaID {
			if ur.GrantedBy == nil || ur.GrantedBy.String() != SuperUserID || ur.GrantedAt.IsZero() {
				t.Errorf("filler user_role %s missing GrantedBy/GrantedAt: %+v", ur.ID, ur)
			}
		}
	}

	// La evaluación de revisión, su asignación a OfferingMathID y sus 5 preguntas
	// (4 de HU-02.5 + 1 abierta E4 de HU-02.6).
	var found *entities.Assessment
	for i := range w.Assessments {
		if w.Assessments[i].ID.String() == AssessmentReviewID {
			found = &w.Assessments[i]
		}
	}
	if found == nil {
		t.Fatalf("missing review assessment %s", AssessmentReviewID)
	}
	if found.Status != "published" || found.QuestionsCount != 5 ||
		found.CreatedByUserID.String() != TeacherUserID {
		t.Errorf("review assessment = %+v", *found)
	}
	var assignedToMath bool
	for _, aa := range w.AssessmentAssignments {
		if aa.AssessmentID.String() == AssessmentReviewID &&
			aa.SubjectOfferingID.String() == OfferingMathID &&
			aa.AssignedByMembershipID.String() == MembershipTeacherFifthAID {
			assignedToMath = true
		}
	}
	if !assignedToMath {
		t.Errorf("review assessment %s not assigned to OfferingMathID by prof.martinez", AssessmentReviewID)
	}

	reviewQuestionIDs := map[string]bool{}
	for _, q := range w.Questions {
		if q.AssessmentID.String() == AssessmentReviewID {
			reviewQuestionIDs[q.ID.String()] = true
		}
	}
	for _, opt := range w.QuestionOptions {
		if reviewQuestionIDs[opt.QuestionID.String()] && opt.UpdatedAt.IsZero() {
			t.Errorf("review question option %s has zero UpdatedAt", opt.ID)
		}
	}

	types := questionTypesOf(w)
	wantTypes := "multiple_choice,multiple_choice,open_ended,short_answer,open_ended"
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
