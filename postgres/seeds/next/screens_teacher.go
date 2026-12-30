package next

import (
	"encoding/json"

	"github.com/EduGoGroup/edugo-infrastructure/postgres/entities"
)

// Claves y rutas de las pantallas docentes de revisión (HU-02.5).
const (
	ScreenAssessmentsManagementListKey = "assessments-management-list"
	ScreenAssessmentReviewDashboardKey = "assessment-review-dashboard"

	AssessmentsAPIBasePath        = "/api/v1/assessments"
	AssessmentAttemptsAPIBasePath = "/api/v1/assessments/{assessment_id}/attempts"
)

// assessmentsManagementListSlotData es la lista de evaluaciones del docente
// (SDUI total): paginada (`page`/`limit` de 20), con búsqueda por título en el
// servidor (AR-06.25), sin crear/editar/borrar, y con la acción de fila
// `review-results` que abre `assessment-review-dashboard` pasando `assessment_id` y el título de la fila (propuestas 4 y 7).
const assessmentsManagementListSlotData = `{
  "rendering": "sdui",
  "title": "Evaluaciones",
  "page_title": "Evaluaciones",
  "columns": [
    { "key": "title", "label": "Evaluación" },
    { "key": "subject_name", "label": "Materia" },
    { "key": "questions_count", "label": "Preguntas" },
    {
      "key": "status",
      "label": "Estado",
      "labels": {
        "draft": "Borrador",
        "published": "Publicada",
        "archived": "Archivada"
      }
    }
  ],
  "empty_state_title": "Sin evaluaciones",
  "empty_state_description": "Todavía no tienes evaluaciones creadas.",
  "actions_added": [
    {
      "id": "review-results",
      "scope": "row",
      "label": "Revisar intentos",
      "icon": "clipboard",
      "permission": "content.assessments.review",
      "condition": "always",
      "event_id": "review-results",
      "style": "text",
      "order": 10,
      "opens": "` + ScreenAssessmentReviewDashboardKey + `",
      "params": { "assessment_id": "id" },
      "title_from": "title"
    }
  ],
  "api_prefix": "learning",
  "api_base_path": "` + AssessmentsAPIBasePath + `",
  "pagination": { "page_param": "page", "size_param": "limit", "size": 20 },
  "search": { "param": "search", "label": "Buscar por título" },
  "items_key": "assessments",
  "total_key": "total"
}`

// assessmentReviewDashboardSlotData es la lista hija de intentos de una
// evaluación (SDUI total): sin paginación y con array en la raíz (propuesta 3),
// tres filtros declarados (propuesta 5), etiquetas de estado (incluyendo
// `in_progress` y `abandoned`) y la marca «Propuesta de la IA» solo en
// `pending_review` (bug 0198).
const assessmentReviewDashboardSlotData = `{
  "rendering": "sdui",
  "title": "Revisión",
  "page_title": "Revisión",
  "parent_param": "assessment_id",
  "columns": [
    { "key": "student_name", "label": "Estudiante" },
    { "key": "completed_at", "label": "Entregado" },
    {
      "key": "status",
      "label": "Estado",
      "labels": {
        "pending_review": "Por revisar",
        "completed": "Calificado",
        "in_progress": "En curso",
        "abandoned": "Abandonado"
      }
    }
  ],
  "row_badges": [
    {
      "field": "review_stage",
      "equals": "ai_reviewed",
      "label": "Propuesta de la IA",
      "when_field": "status",
      "when_equals": "pending_review"
    }
  ],
  "filters": [
    { "id": "pending_review", "label": "Por revisar", "param": "status", "value": "pending_review", "default": true },
    { "id": "completed", "label": "Calificados", "param": "status", "value": "completed", "default": false },
    { "id": "all", "label": "Todos", "param": "status", "value": "", "default": false }
  ],
  "empty_state_title": "Sin intentos",
  "empty_state_description": "No hay intentos en este filtro.",
  "actions_added": [
    {
      "id": "open-attempt",
      "scope": "row",
      "label": "Revisar",
      "icon": "clipboard",
      "permission": "content.assessments.review",
      "condition": "always",
      "event_id": "open-attempt",
      "style": "text",
      "order": 10,
      "opens": "` + ScreenAttemptReviewDetailKey + `",
      "params": { "attempt_id": "id" },
      "title_from": "student_name"
    }
  ],
  "api_prefix": "learning",
  "api_base_path": "` + AssessmentAttemptsAPIBasePath + `",
  "pagination": "none"
}`

func buildTeacherScreens() ([]entities.ScreenInstance, []entities.ResourceScreen) {
	screens := []entities.ScreenInstance{
		{
			ID: id(ScreenAssessmentsManagementListID), ScreenKey: ScreenAssessmentsManagementListKey,
			TemplateID: id(TemplateListReadID),
			Name:       "Evaluaciones — Listado docente", Description: ptr("Evaluaciones creadas por el docente"),
			SlotData: json.RawMessage(assessmentsManagementListSlotData), Scope: "unit",
			RequiredPermission: ptr(PermAssessmentsRead), IsActive: true,
		},
		{
			ID: id(ScreenAssessmentReviewDashboardID), ScreenKey: ScreenAssessmentReviewDashboardKey,
			TemplateID: id(TemplateListReadID),
			Name:       "Intentos por revisar", Description: ptr("Intentos de una evaluación que esperan revisión"),
			SlotData: json.RawMessage(assessmentReviewDashboardSlotData), Scope: "unit",
			RequiredPermission: ptr(PermAssessmentsReview), IsActive: true,
		},
	}

	resourceScreens := []entities.ResourceScreen{
		{
			ID: id(ResourceScreenAssessmentsManagementListID), ResourceID: id(ResourceAssessmentsID),
			ResourceKey: ResourceAssessmentsKey, ScreenKey: ScreenAssessmentsManagementListKey,
			ScreenType: "list", IsDefault: true, SortOrder: 0, IsActive: true,
		},
		{
			ID: id(ResourceScreenAssessmentReviewDashboardID), ResourceID: id(ResourceAssessmentsID),
			ResourceKey: ResourceAssessmentsKey, ScreenKey: ScreenAssessmentReviewDashboardKey,
			ScreenType: "child-list", IsDefault: false, SortOrder: 1, IsActive: true,
		},
	}

	return screens, resourceScreens
}
