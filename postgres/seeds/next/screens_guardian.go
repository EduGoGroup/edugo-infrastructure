package next

import (
	"encoding/json"

	"github.com/EduGoGroup/edugo-infrastructure/postgres/entities"
)

// Claves, iconos y rutas de las pantallas del representante (HU-03.3, HU-03.4).
const (
	ScreenWardGradesListKey       = "ward-grades-list"
	ScreenWardAttendanceListKey   = "ward-attendance-list"
	ScreenWardAssessmentsListKey  = "ward-assessments-list"
	ScreenWardMaterialsListKey    = "ward-materials-list"
	ScreenWardMaterialDetailKey   = "ward-material-detail"
	ScreenWardAssessmentResultKey = "ward-assessment-result"
	ScreenAnnouncementDetailKey   = "announcement-detail"
	TemplateDetailTextKey         = "detail-text-v1"

	WardGradesAPIBasePath      = "/api/v1/me/wards/grades"
	WardAttendanceAPIBasePath  = "/api/v1/me/wards/attendance"
	WardAssessmentsAPIBasePath = "/api/v1/me/wards/assessments"
	WardMaterialsAPIBasePath   = "/api/v1/me/wards/materials"

	iconWardGrades      = "award"
	iconWardAttendance  = "check-square"
	iconWardAssessments = "clipboard"
	iconWardMaterials   = "book"
)

// wardGradesListSlotData es la lista de notas del hijo (SDUI total):
// paginada (`page`/`limit` de 20) y sin crear, editar ni borrar.
const wardGradesListSlotData = `{
  "rendering": "sdui",
  "title": "Notas",
  "page_title": "Notas",
  "columns": [
    { "key": "subject_name", "label": "Materia" },
    { "key": "grade_value", "label": "Nota" },
    { "key": "grade_letter", "label": "Letra" },
    { "key": "notes", "label": "Comentario" },
    { "key": "finalized_at", "label": "Cerrada" }
  ],
  "empty_state_title": "Sin notas",
  "empty_state_description": "Todavía no hay notas en esta aula.",
  "api_prefix": "academic",
  "api_base_path": "` + WardGradesAPIBasePath + `",
  "pagination": { "page_param": "page", "size_param": "limit", "size": 20 },
  "items_key": "grades",
  "total_key": "total"
}`

// wardAttendanceListSlotData es la lista de asistencia del hijo (SDUI total):
// paginada (`page`/`limit` de 20), sin detalle y con etiquetas para `status`.
const wardAttendanceListSlotData = `{
  "rendering": "sdui",
  "title": "Asistencia",
  "page_title": "Asistencia",
  "columns": [
    { "key": "date", "label": "Fecha" },
    {
      "key": "status",
      "label": "Estado",
      "labels": {
        "present": "Presente",
        "absent": "Ausente",
        "late": "Tarde",
        "excused": "Justificada",
        "remote": "Remota"
      }
    },
    { "key": "notes", "label": "Observación" }
  ],
  "empty_state_title": "Sin asistencia",
  "empty_state_description": "Todavía no hay asistencia registrada en esta aula.",
  "api_prefix": "academic",
  "api_base_path": "` + WardAttendanceAPIBasePath + `",
  "pagination": { "page_param": "page", "size_param": "limit", "size": 20 },
  "items_key": "records",
  "total_key": "total"
}`

// wardAssessmentsListSlotData es la lista de evaluaciones del hijo (SDUI total):
// sin paginar (`learning` no pagina esta ruta) y con filas anidadas.
const wardAssessmentsListSlotData = `{
  "rendering": "sdui",
  "title": "Evaluaciones",
  "page_title": "Evaluaciones",
  "columns": [
    { "key": "assessment.title", "label": "Evaluación" },
    { "key": "assessment.subject_name", "label": "Materia" },
    { "key": "due_date", "label": "Vence" }
  ],
  "empty_state_title": "Sin evaluaciones",
  "empty_state_description": "Todavía no hay evaluaciones asignadas en esta aula.",
  "api_prefix": "learning",
  "api_base_path": "` + WardAssessmentsAPIBasePath + `",
  "pagination": "none",
  "items_key": "assessments",
  "total_key": "total",
  "row_id_key": "assessment.id"
}`

// wardMaterialsListSlotData es la lista de materiales asignados al hijo (SDUI total):
// paginada (`page`/`limit` de 20) y sin contar secciones (deuda 377). La sirve
// learning desde la AR-06.15; antes, academic.
const wardMaterialsListSlotData = `{
  "rendering": "sdui",
  "title": "Materiales",
  "page_title": "Materiales",
  "columns": [
    { "key": "title", "label": "Título" },
    { "key": "subject_name", "label": "Materia" },
    { "key": "created_at", "label": "Publicado" }
  ],
  "empty_state_title": "Sin materiales",
  "empty_state_description": "Todavía no hay materiales asignados en esta aula.",
  "api_prefix": "learning",
  "api_base_path": "` + WardMaterialsAPIBasePath + `",
  "pagination": { "page_param": "page", "size_param": "limit", "size": 20 },
  "items_key": "materials",
  "total_key": "total"
}`

// detailTextV1Definition es el detalle genérico sin archivos ni acciones:
// con `open_file`, Validate exigiría `academic.announcements.download`.
const detailTextV1Definition = `{
  "navigation": {"topBar": {"title": "slot:page_title", "showBack": true}},
  "zones": [
    {"id": "detail_sections", "type": "detail-section", "slots": []}
  ]
}`

// announcementDetailSlotData es la lectura de un anuncio (SDUI total, sin edición).
const announcementDetailSlotData = `{
  "rendering": "sdui",
  "title": "Anuncio",
  "page_title": "Anuncio",
  "api_prefix": "platform",
  "api_base_path": "` + AnnouncementsAPIBasePath + `",
  "item_path": "/{id}",
  "title_key": "title",
  "sections": [
    { "key": "body", "label": "Mensaje" },
    { "key": "published_at", "label": "Publicado", "fallback_key": "created_at" },
    { "key": "expires_at", "label": "Vigente hasta" }
  ]
}`

func buildGuardianScreens() ([]entities.ScreenInstance, []entities.ResourceScreen) {
	screens := []entities.ScreenInstance{
		{
			ID: id(ScreenWardGradesListID), ScreenKey: ScreenWardGradesListKey,
			TemplateID: id(TemplateListReadID),
			Name:       "Notas del acudido", Description: ptr("Listado de notas del estudiante a cargo del representante"),
			SlotData: json.RawMessage(wardGradesListSlotData), Scope: "unit",
			RequiredPermission: ptr(PermMyWardsGradesReadOwn), IsActive: true,
		},
		{
			ID: id(ScreenWardAttendanceListID), ScreenKey: ScreenWardAttendanceListKey,
			TemplateID: id(TemplateListReadID),
			Name:       "Asistencia del acudido", Description: ptr("Listado de asistencia del estudiante a cargo del representante"),
			SlotData: json.RawMessage(wardAttendanceListSlotData), Scope: "unit",
			RequiredPermission: ptr(PermMyWardsAttendanceReadOwn), IsActive: true,
		},
	}

	resourceScreens := []entities.ResourceScreen{
		{
			ID: id(ResourceScreenWardGradesListID), ResourceID: id(ResourceMyWardsGradesID),
			ResourceKey: ResourceMyWardsGradesKey, ScreenKey: ScreenWardGradesListKey,
			ScreenType: "list", IsDefault: true, SortOrder: 0, IsActive: true,
		},
		{
			ID: id(ResourceScreenWardAttendanceListID), ResourceID: id(ResourceMyWardsAttendanceID),
			ResourceKey: ResourceMyWardsAttendanceKey, ScreenKey: ScreenWardAttendanceListKey,
			ScreenType: "list", IsDefault: true, SortOrder: 0, IsActive: true,
		},
	}

	return screens, resourceScreens
}

// appendGuardianReadingContract suma las listas de evaluaciones y materiales del
// representante, la plantilla `detail-text-v1` y la lectura `announcement-detail` (HU-03.4).
func appendGuardianReadingContract(c *Contract) {
	c.Templates = append(c.Templates, entities.ScreenTemplate{
		ID: id(TemplateDetailTextID), Pattern: "detail", Name: TemplateDetailTextKey, Version: 1,
		Definition: json.RawMessage(detailTextV1Definition), IsActive: true,
	})
	c.Screens = append(c.Screens,
		entities.ScreenInstance{
			ID: id(ScreenWardAssessmentsListID), ScreenKey: ScreenWardAssessmentsListKey,
			TemplateID: id(TemplateListReadID),
			Name:       "Evaluaciones del acudido", Description: ptr("Listado de evaluaciones asignadas al estudiante a cargo del representante"),
			SlotData: json.RawMessage(wardAssessmentsListSlotData), Scope: "unit",
			RequiredPermission: ptr(PermMyWardsAssessmentsReadOwn), IsActive: true,
		},
		entities.ScreenInstance{
			ID: id(ScreenWardMaterialsListID), ScreenKey: ScreenWardMaterialsListKey,
			TemplateID: id(TemplateListReadID),
			Name:       "Materiales del acudido", Description: ptr("Listado de materiales asignados al estudiante a cargo del representante"),
			SlotData: json.RawMessage(wardMaterialsListSlotData), Scope: "unit",
			RequiredPermission: ptr(PermMyWardsMaterialsReadOwn), IsActive: true,
		},
		entities.ScreenInstance{
			ID: id(ScreenAnnouncementDetailID), ScreenKey: ScreenAnnouncementDetailKey,
			TemplateID: id(TemplateDetailTextID),
			Name:       "Lectura de anuncio", Description: ptr("Vista de solo lectura de un anuncio institucional"),
			SlotData: json.RawMessage(announcementDetailSlotData), Scope: "school",
			RequiredPermission: ptr(PermAnnouncementsRead), IsActive: true,
		},
	)
	c.ResourceScreens = append(c.ResourceScreens,
		entities.ResourceScreen{
			ID: id(ResourceScreenWardAssessmentsListID), ResourceID: id(ResourceMyWardsAssessmentsID),
			ResourceKey: ResourceMyWardsAssessmentsKey, ScreenKey: ScreenWardAssessmentsListKey,
			ScreenType: "list", IsDefault: true, SortOrder: 0, IsActive: true,
		},
		entities.ResourceScreen{
			ID: id(ResourceScreenWardMaterialsListID), ResourceID: id(ResourceMyWardsMaterialsID),
			ResourceKey: ResourceMyWardsMaterialsKey, ScreenKey: ScreenWardMaterialsListKey,
			ScreenType: "list", IsDefault: true, SortOrder: 0, IsActive: true,
		},
		entities.ResourceScreen{
			ID: id(ResourceScreenAnnouncementsDetailID), ResourceID: id(ResourceAnnouncementsID),
			ResourceKey: ResourceAnnouncementsKey, ScreenKey: ScreenAnnouncementDetailKey,
			ScreenType: "detail", IsDefault: false, SortOrder: 2, IsActive: true,
		},
	)
}

const wardMaterialDetailSlotData = `{
  "rendering": "sdui",
  "title": "Material",
  "page_title": "Material",
  "api_prefix": "learning",
  "api_base_path": "` + WardMaterialsAPIBasePath + `",
  "item_path": "/{id}",
  "title_key": "title",
  "sections": [
    { "key": "subject_name", "label": "Materia" },
    { "key": "description", "label": "Descripción" }
  ],
  "files": {
    "label": "Secciones",
    "items_key": "sections",
    "id_key": "id",
    "name_key": "name",
    "size_key": "file_size_bytes",
    "type_key": "media_type",
    "page_from_key": "page_from",
    "page_to_key": "page_to",
    "author_key": "author_name",
    "download_path": "/{id}/sections/{file_id}/download-url"
  }
}`

const wardAssessmentResultSlotData = `{
  "rendering": "sdui",
  "title": "Resultado",
  "page_title": "Resultado",
  "api_prefix": "learning",
  "api_base_path": "` + WardAssessmentsAPIBasePath + `",
  "item_path": "/{id}/result",
  "sections": [],
  "result": {
    "header": [
      { "key": "score", "label": "Puntaje" },
      { "key": "percentage", "label": "Porcentaje" },
      { "key": "teacher_feedback", "label": "Comentario de la docente" }
    ],
    "answers_label": "Respuestas",
    "your_answer_label": "Su respuesta",
    "correct_answer_label": "Respuesta correcta",
    "feedback_label": "Comentario de la docente",
    "points_label": "Puntos"
  }
}`

// appendGuardianDetailContract suma el detalle del material y el resultado de
// evaluación del acudido (HU-03.6).
func appendGuardianDetailContract(c *Contract) {
	c.Screens = append(c.Screens,
		entities.ScreenInstance{
			ID: id(ScreenWardMaterialDetailID), ScreenKey: ScreenWardMaterialDetailKey,
			TemplateID: id(TemplateDetailID),
			Name:       "Detalle de material del acudido", Description: ptr("Vista de solo lectura de un material asignado al estudiante a cargo"),
			SlotData: json.RawMessage(wardMaterialDetailSlotData), Scope: "unit",
			RequiredPermission: ptr(PermMyWardsMaterialsReadOwn), IsActive: true,
		},
		entities.ScreenInstance{
			ID: id(ScreenWardAssessmentResultID), ScreenKey: ScreenWardAssessmentResultKey,
			TemplateID: id(TemplateDetailResultID),
			Name:       "Resultado de evaluación del acudido", Description: ptr("Vista de solo lectura del resultado del último intento cerrado del acudido"),
			SlotData: json.RawMessage(wardAssessmentResultSlotData), Scope: "unit",
			RequiredPermission: ptr(PermMyWardsAssessmentsReadOwn), IsActive: true,
		},
	)
	c.ResourceScreens = append(c.ResourceScreens,
		entities.ResourceScreen{
			ID: id(ResourceScreenWardMaterialsDetailID), ResourceID: id(ResourceMyWardsMaterialsID),
			ResourceKey: ResourceMyWardsMaterialsKey, ScreenKey: ScreenWardMaterialDetailKey,
			ScreenType: "detail", IsDefault: false, SortOrder: 1, IsActive: true,
		},
		entities.ResourceScreen{
			ID: id(ResourceScreenWardAssessmentsResultID), ResourceID: id(ResourceMyWardsAssessmentsID),
			ResourceKey: ResourceMyWardsAssessmentsKey, ScreenKey: ScreenWardAssessmentResultKey,
			ScreenType: "detail", IsDefault: false, SortOrder: 1, IsActive: true,
		},
	)
}
