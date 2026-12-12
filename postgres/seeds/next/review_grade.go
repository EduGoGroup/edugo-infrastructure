package next

import (
	"encoding/json"
	"time"

	"github.com/EduGoGroup/edugo-infrastructure/postgres/entities"
	"github.com/google/uuid"
)

// Clave y rutas explícitas de la revisión y calificación de un intento (HU-02.6).
const (
	ScreenAttemptReviewDetailKey = "attempt-review-detail"

	AttemptReviewDetailPath   = "/api/v1/attempts/{attempt_id}/review"
	AttemptReviewAnswerPath   = "/api/v1/attempts/{attempt_id}/answers/{answer_id}/review"
	AttemptReviewFinalizePath = "/api/v1/attempts/{attempt_id}/finalize"
)

// reviewV1Definition es la plantilla de la pantalla de revisión docente de un
// intento (patrón `review`, vía combinada). Sus dos acciones (`grade` y
// `finalize`) resuelven `$resource$` contra `content.assessments.review`
// (slot.permission, ADR 0003).
const reviewV1Definition = `{
  "navigation": {"topBar": {"title": "slot:page_title", "showBack": true}},
  "default_actions": [
    {"id": "grade",    "scope": "answer", "label": "Calificar",       "icon": "check",        "permission": "$resource$.review", "condition": "always", "event_id": "grade-answer",    "style": "filled", "order": 10},
    {"id": "finalize", "scope": "footer", "label": "Cerrar revisión", "icon": "check-square", "permission": "$resource$.review", "condition": "always", "event_id": "finalize-review", "style": "filled", "order": 20}
  ],
  "zones": [
    {"id": "review_content", "type": "container", "slots": []}
  ]
}`

// attemptReviewDetailSlotData es el contrato de `attempt-review-detail` por la
// vía combinada (HU-02.6, R-092 P4): prefijo, las tres rutas explícitas, los
// textos en español (§2 y §5) y las reglas de validación de campos.
const attemptReviewDetailSlotData = `{
  "rendering": "combined",
  "title": "Revisión",
  "page_title": "Revisión",
  "api_prefix": "learning",
  "detail_path": "` + AttemptReviewDetailPath + `",
  "review_answer_path": "` + AttemptReviewAnswerPath + `",
  "finalize_path": "` + AttemptReviewFinalizePath + `",
  "student_answer_label": "Respuesta del estudiante",
  "correct_answer_label": "Respuesta correcta",
  "points_label": "Puntos",
  "feedback_label": "Comentario a la respuesta",
  "grade_label": "Calificar",
  "teacher_feedback_label": "Comentario general",
  "finalize_label": "Cerrar revisión",
  "ai_in_progress_notice": "La IA está revisando este intento; tu calificación manda",
  "ai_proposal_label": "Propuesta de la IA",
  "cancelled_label": "Anulada: no cuenta para la nota",
  "confirm_finalize_text": "Hay {count} respuestas sin calificar: conservan su puntaje",
  "confirm_finalize_singular_text": "Hay 1 respuesta sin calificar: conserva su puntaje",
  "confirm_label": "Confirmar",
  "cancel_label": "Cancelar",
  "back_label": "Volver",
  "rules": {
    "points_awarded": { "required": true, "min": 0, "max_from": "max_points" },
    "feedback": { "max_length": 2000 },
    "teacher_feedback": { "max_length": 2000 }
  }
}`

// appendReviewGradeContract suma al contrato la plantilla `review-v1`, la
// pantalla combinada `attempt-review-detail` y su enlace `review` bajo
// Contenido › Evaluaciones (sin tocar `list` ni `child-list`).
func appendReviewGradeContract(c *Contract) {
	c.Templates = append(c.Templates, entities.ScreenTemplate{
		ID: id(TemplateReviewID), Pattern: "review", Name: "review-v1", Version: 1,
		Definition: json.RawMessage(reviewV1Definition), IsActive: true,
	})
	c.Screens = append(c.Screens, entities.ScreenInstance{
		ID: id(ScreenAttemptReviewDetailID), ScreenKey: ScreenAttemptReviewDetailKey,
		TemplateID: id(TemplateReviewID),
		Name:       "Revisión de intento", Description: ptr("Calificación de respuestas de un intento y cierre de revisión"),
		SlotData: json.RawMessage(attemptReviewDetailSlotData), Scope: "unit",
		RequiredPermission: ptr(PermAssessmentsReview), IsActive: true,
	})
	c.ResourceScreens = append(c.ResourceScreens, entities.ResourceScreen{
		ID: id(ResourceScreenAttemptReviewDetailID), ResourceID: id(ResourceAssessmentsID),
		ResourceKey: ResourceAssessmentsKey, ScreenKey: ScreenAttemptReviewDetailKey,
		ScreenType: "review", IsDefault: false, SortOrder: 2, IsActive: true,
	})
}

// buildReviewGradeWorld suma al mundo los datos propios de HU-02.6:
//   - prof.gonzalez (docente en San Ignacio · 5.º A sin titularidad de
//     OfferingMathID, propuesta 13 / ADR 0034);
//   - propuesta E4 (R-149): una 5.ª pregunta abierta en `AssessmentReviewID`
//     con su respuesta `cancelled` en `AttemptReviewMateoID` (intento
//     `pending_review` ya sembrado) y `pending` en `AttemptReviewValentinaID`,
//     recalculando el puntaje de ambos intentos con `attemptScore`.
func buildReviewGradeWorld(w *World) {
	sanIgnacio := id(SchoolSanIgnacioID)
	fifthA := id(UnitFifthAID)
	super := id(SuperUserID)
	nonOwner := id(NonOwnerTeacherUserID)
	enrolledAt := utc(2026, time.February, 10, 9)

	// Docente no titular de OfferingMathID (propuesta 13).
	w.Users = append(w.Users, entities.User{
		ID: nonOwner, Email: NonOwnerTeacherEmail, FirstName: "Pedro", LastName: "Gonzalez", IsActive: true,
	})
	w.Memberships = append(w.Memberships, entities.Membership{
		ID: id(MembershipNonOwnerTeacherFifthAID), UserID: nonOwner, SchoolID: sanIgnacio, AcademicUnitID: &fifthA,
		InvitationTypeID: id(InvitationTypeTeacherID), Metadata: json.RawMessage(`{}`),
		Status: "active", EnrolledAt: enrolledAt,
	})
	w.UserRoles = append(w.UserRoles, entities.UserRole{
		ID: id(UserRoleNonOwnerTeacherIgnacioID), UserID: nonOwner, RoleID: id(RoleTeacherID),
		SchoolID: &sanIgnacio, IsActive: true, GrantedBy: &super, GrantedAt: enrolledAt,
	})

	// Propuesta E4: 5.ª pregunta abierta en Evaluación de geometría y su
	// respuesta `cancelled` en el intento pending_review de Mateo.
	created := utc(2026, time.March, 15, 9)
	assessmentID := id(AssessmentReviewID)
	qID := id(QuestionReviewCancelledID)

	for i := range w.Assessments {
		if w.Assessments[i].ID == assessmentID {
			w.Assessments[i].QuestionsCount = 5
		}
	}
	w.Questions = append(w.Questions, entities.Question{
		ID: qID, AssessmentID: assessmentID, SortOrder: 5,
		QuestionText: "Describe un objeto de tu casa que tenga forma rectangular y cómo medirías su perímetro.",
		QuestionType: qOpenEnded, Points: 2, LLMPrepStatus: "none",
		CreatedAt: created, UpdatedAt: created,
	})

	mateoID := id(AttemptReviewMateoID)
	valentinaID := id(AttemptReviewValentinaID)
	mateoCompleted := utc(2026, time.March, 18, 10).Add(540 * time.Second)
	valentinaCompleted := utc(2026, time.March, 18, 11).Add(610 * time.Second)

	w.AttemptAnswers = append(w.AttemptAnswers,
		entities.AssessmentAttemptAnswer{
			ID: id(AttemptAnswerMateoCancelledID), AttemptID: mateoID, QuestionIndex: 4,
			QuestionID: ptr(qID), StudentAnswer: ptr("La mesa del comedor."),
			ReviewStatus: "cancelled", IsCorrect: nil,
			PointsEarned: ptr(0.0), MaxPoints: ptr(2.0),
			CreatedAt: mateoCompleted, UpdatedAt: mateoCompleted,
		},
		entities.AssessmentAttemptAnswer{
			ID: id(AttemptAnswerValentinaExtraOpenID), AttemptID: valentinaID, QuestionIndex: 4,
			QuestionID: ptr(qID), StudentAnswer: ptr("Una puerta tiene forma rectangular y mediría sus cuatro bordes con una cinta."),
			ReviewStatus: "pending", IsCorrect: nil,
			PointsEarned: ptr(0.0), MaxPoints: ptr(2.0),
			CreatedAt: valentinaCompleted, UpdatedAt: valentinaCompleted,
		},
	)

	recomputeAttemptScores(w, mateoID, valentinaID)
}

func recomputeAttemptScores(w *World, attemptIDs ...uuid.UUID) {
	targets := map[uuid.UUID]bool{}
	for _, aid := range attemptIDs {
		targets[aid] = true
	}
	byAttempt := map[uuid.UUID][]entities.AssessmentAttemptAnswer{}
	for _, ans := range w.AttemptAnswers {
		if targets[ans.AttemptID] {
			byAttempt[ans.AttemptID] = append(byAttempt[ans.AttemptID], ans)
		}
	}
	for i := range w.Attempts {
		aid := w.Attempts[i].ID
		if !targets[aid] {
			continue
		}
		score, maxScore, pct := attemptScore(byAttempt[aid])
		w.Attempts[i].Score = ptr(score)
		w.Attempts[i].MaxScore = ptr(maxScore)
		w.Attempts[i].Percentage = ptr(pct)
	}
}
