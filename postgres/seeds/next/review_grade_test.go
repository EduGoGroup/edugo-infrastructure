package next

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/EduGoGroup/edugo-infrastructure/postgres/entities"
)

// TestReviewGradeScreenContract fija el contrato de la HU-02.6: la plantilla
// `review-v1`, la pantalla combinada `attempt-review-detail` con sus tres rutas,
// textos y reglas de campos, su enlace `review` bajo Contenido › Evaluaciones
// (sin alterar `list` ni `child-list`) y la acción de fila `open-attempt` en
// `assessment-review-dashboard`.
func TestReviewGradeScreenContract(t *testing.T) {
	c := BuildContract()
	if err := Validate(c, BuildWorld()); err != nil {
		t.Fatalf("Validate() = %v", err)
	}

	// Plantilla review-v1 con patrón `review` y acciones con `$resource$.review`.
	var tpl *entities.ScreenTemplate
	for i := range c.Templates {
		if c.Templates[i].Name == "review-v1" {
			tpl = &c.Templates[i]
		}
	}
	if tpl == nil {
		t.Fatal("missing template review-v1")
	}
	if tpl.ID.String() != TemplateReviewID || tpl.Pattern != "review" {
		t.Errorf("review-v1 = %+v", *tpl)
	}
	actions, err := templateActionPermissions(tpl.Definition)
	if err != nil || strings.Join(actions, ",") != "$resource$.review,$resource$.review" {
		t.Errorf("review-v1 actions = %v (%v)", actions, err)
	}
	var tplDef struct {
		DefaultActions []struct {
			ID         string `json:"id"`
			Label      string `json:"label"`
			Permission string `json:"permission"`
		} `json:"default_actions"`
	}
	if err := json.Unmarshal(tpl.Definition, &tplDef); err != nil {
		t.Fatalf("review-v1 definition: %v", err)
	}
	wantActionLabels := map[string]string{
		"grade":    "Calificar",
		"finalize": "Cerrar revisión",
	}
	if len(tplDef.DefaultActions) != len(wantActionLabels) {
		t.Fatalf("review-v1 default_actions len = %d, want %d", len(tplDef.DefaultActions), len(wantActionLabels))
	}
	for _, a := range tplDef.DefaultActions {
		if want, ok := wantActionLabels[a.ID]; !ok || a.Label != want || a.Permission != "$resource$.review" {
			t.Errorf("review-v1 default_action = %+v, want label %q with $resource$.review", a, want)
		}
	}

	// Pantalla combinada `attempt-review-detail`.
	screens := map[string]entities.ScreenInstance{}
	for _, s := range c.Screens {
		screens[s.ScreenKey] = s
	}
	rev, ok := screens[ScreenAttemptReviewDetailKey]
	if !ok {
		t.Fatalf("missing screen %q", ScreenAttemptReviewDetailKey)
	}
	if rev.ID.String() != ScreenAttemptReviewDetailID || rev.TemplateID.String() != TemplateReviewID ||
		rev.RequiredPermission == nil || *rev.RequiredPermission != PermAssessmentsReview {
		t.Errorf("attempt-review-detail = %+v", rev)
	}
	var slot map[string]any
	if err := json.Unmarshal(rev.SlotData, &slot); err != nil {
		t.Fatalf("attempt-review-detail slot_data: %v", err)
	}
	for k, want := range map[string]string{
		"rendering":                      RenderingCombined,
		"title":                          "Revisión",
		"page_title":                     "Revisión",
		"api_prefix":                     "learning",
		"detail_path":                    AttemptReviewDetailPath,
		"review_answer_path":             AttemptReviewAnswerPath,
		"finalize_path":                  AttemptReviewFinalizePath,
		"points_label":                   "Puntos",
		"feedback_label":                 "Comentario a la respuesta",
		"teacher_feedback_label":         "Comentario general",
		"ai_in_progress_notice":          "La IA está revisando este intento; tu calificación manda",
		"ai_proposal_label":              "Propuesta de la IA",
		"cancelled_label":                "Anulada: no cuenta para la nota",
		"confirm_finalize_text":          "Hay {count} respuestas sin calificar. Las que no tienen puntos cuentan cero.",
		"confirm_finalize_singular_text": "Hay 1 respuesta sin calificar. Si no tiene puntos, cuenta cero.",
		"confirm_label":                  "Confirmar",
		"cancel_label":                   "Cancelar",
		"back_label":                     "Volver",
	} {
		if slot[k] != want {
			t.Errorf("attempt-review-detail slot_data[%q] = %v, want %q", k, slot[k], want)
		}
	}
	if _, hasBase := slot["api_base_path"]; hasBase {
		t.Errorf("attempt-review-detail combined screen must not set api_base_path")
	}
	for _, dup := range []string{"grade_label", "finalize_label"} {
		if _, exists := slot[dup]; exists {
			t.Errorf("attempt-review-detail slot_data must not duplicate %q (single source in review-v1 default_actions)", dup)
		}
	}

	rules, _ := slot["rules"].(map[string]any)
	pts, _ := rules["points_awarded"].(map[string]any)
	fb, _ := rules["feedback"].(map[string]any)
	tfb, _ := rules["teacher_feedback"].(map[string]any)
	if pts["required"] != true || pts["min"] != float64(0) || pts["max_from"] != "max_points" {
		t.Errorf("rules.points_awarded = %v", pts)
	}
	if fb["max_length"] != float64(2000) || tfb["max_length"] != float64(2000) {
		t.Errorf("rules feedback/teacher_feedback = %v / %v", fb, tfb)
	}

	// Enlaces bajo `assessments`: list, child-list y review.
	resTypes := map[string]string{}
	for _, rs := range c.ResourceScreens {
		if rs.ResourceKey == ResourceAssessmentsKey {
			resTypes[rs.ScreenType] = rs.ScreenKey
		}
	}
	if len(resTypes) != 3 ||
		resTypes["list"] != ScreenAssessmentsManagementListKey ||
		resTypes["child-list"] != ScreenAssessmentReviewDashboardKey ||
		resTypes["review"] != ScreenAttemptReviewDetailKey {
		t.Errorf("assessments resource_screens = %v", resTypes)
	}

	// Acción de fila `open-attempt` en `assessment-review-dashboard`.
	dash, ok := screens[ScreenAssessmentReviewDashboardKey]
	if !ok {
		t.Fatalf("missing screen %q", ScreenAssessmentReviewDashboardKey)
	}
	var dashSlot map[string]any
	if err := json.Unmarshal(dash.SlotData, &dashSlot); err != nil {
		t.Fatalf("dashboard slot_data: %v", err)
	}
	added, _ := dashSlot["actions_added"].([]any)
	if len(added) != 1 {
		t.Fatalf("dashboard actions_added len = %d, want 1", len(added))
	}
	act, _ := added[0].(map[string]any)
	if act["id"] != "open-attempt" || act["scope"] != "row" ||
		act["permission"] != PermAssessmentsReview ||
		act["opens"] != ScreenAttemptReviewDetailKey ||
		act["title_from"] != "student_name" {
		t.Errorf("open-attempt action = %v", act)
	}
	params, _ := act["params"].(map[string]any)
	if len(params) != 1 || params["attempt_id"] != "id" {
		t.Errorf("open-attempt params = %v, want {attempt_id: id}", params)
	}
}

// TestNonOwnerTeacherAndCancelledAnswerE4 fija el docente no titular
// (`prof.gonzalez`, propuesta 13) y la respuesta abierta `cancelled` en el
// intento `pending_review` de Mateo (propuesta E4, R-149).
func TestNonOwnerTeacherAndCancelledAnswerE4(t *testing.T) {
	w := BuildWorld()

	// prof.gonzalez: usuario con `sub` de identity-core, membresía docente activa
	// en San Ignacio · 5.º A y rol teacher, pero NO titular de OfferingMathID.
	var foundUser bool
	for _, u := range w.Users {
		if u.ID.String() == NonOwnerTeacherUserID && u.Email == NonOwnerTeacherEmail &&
			u.FirstName == "Pedro" && u.LastName == "Gonzalez" && u.IsActive {
			foundUser = true
		}
	}
	if !foundUser {
		t.Fatalf("missing non-owner teacher user %s (%s)", NonOwnerTeacherUserID, NonOwnerTeacherEmail)
	}

	var foundMembership bool
	for _, m := range w.Memberships {
		if m.ID.String() == MembershipNonOwnerTeacherFifthAID &&
			m.UserID.String() == NonOwnerTeacherUserID &&
			m.SchoolID.String() == SchoolSanIgnacioID &&
			m.AcademicUnitID != nil && m.AcademicUnitID.String() == UnitFifthAID &&
			m.InvitationTypeID.String() == InvitationTypeTeacherID &&
			m.Status == "active" {
			foundMembership = true
		}
	}
	if !foundMembership {
		t.Fatalf("missing active teacher membership %s in San Ignacio 5to A", MembershipNonOwnerTeacherFifthAID)
	}

	var foundRole bool
	for _, ur := range w.UserRoles {
		if ur.ID.String() == UserRoleNonOwnerTeacherIgnacioID &&
			ur.UserID.String() == NonOwnerTeacherUserID &&
			ur.RoleID.String() == RoleTeacherID &&
			ur.SchoolID != nil && ur.SchoolID.String() == SchoolSanIgnacioID &&
			ur.IsActive {
			foundRole = true
		}
	}
	if !foundRole {
		t.Fatalf("missing teacher user_role %s in San Ignacio", UserRoleNonOwnerTeacherIgnacioID)
	}

	for _, o := range w.Offerings {
		if o.TeacherMembershipID != nil && o.TeacherMembershipID.String() == MembershipNonOwnerTeacherFifthAID {
			t.Errorf("non-owner teacher %s must not own offering %s", MembershipNonOwnerTeacherFifthAID, o.ID)
		}
	}

	// Propuesta E4: 5.ª pregunta abierta en AssessmentReviewID y respuesta
	// `cancelled` en AttemptReviewMateoID (sin sumar ni puntos ni máximo).
	var foundQ bool
	for _, q := range w.Questions {
		if q.ID.String() == QuestionReviewCancelledID &&
			q.AssessmentID.String() == AssessmentReviewID &&
			q.QuestionType == qOpenEnded && q.SortOrder == 5 && q.Points == 2 {
			foundQ = true
		}
	}
	if !foundQ {
		t.Fatalf("missing E4 open_ended 5th question %s", QuestionReviewCancelledID)
	}

	var foundCancelled bool
	for _, ans := range w.AttemptAnswers {
		if ans.ID.String() == AttemptAnswerMateoCancelledID &&
			ans.AttemptID.String() == AttemptReviewMateoID &&
			ans.QuestionIndex == 4 &&
			ans.QuestionID != nil && ans.QuestionID.String() == QuestionReviewCancelledID &&
			ans.ReviewStatus == "cancelled" &&
			ans.PointsEarned != nil && *ans.PointsEarned == 0 &&
			ans.MaxPoints != nil && *ans.MaxPoints == 2 {
			foundCancelled = true
		}
	}
	if !foundCancelled {
		t.Fatalf("missing E4 cancelled answer %s in AttemptReviewMateoID", AttemptAnswerMateoCancelledID)
	}

	// Mateo: 4 de 10 (40 %), la 5.ª pregunta (2 pts) cancelada no cuenta.
	// Valentina: 5 de 12 (41.67 %), su 5.ª pregunta queda pending.
	for _, a := range w.Attempts {
		switch a.ID.String() {
		case AttemptReviewMateoID:
			if a.Status != "pending_review" || *a.Score != 4 || *a.MaxScore != 10 || *a.Percentage != 40 {
				t.Errorf("Mateo attempt = status=%s score=%v/%v (%v%%), want pending_review 4/10 (40%%)",
					a.Status, *a.Score, *a.MaxScore, *a.Percentage)
			}
		case AttemptReviewValentinaID:
			if a.Status != "pending_review" || *a.Score != 5 || *a.MaxScore != 12 || *a.Percentage != 41.67 {
				t.Errorf("Valentina attempt = status=%s score=%v/%v (%v%%), want pending_review 5/12 (41.67%%)",
					a.Status, *a.Score, *a.MaxScore, *a.Percentage)
			}
		}
	}
}
