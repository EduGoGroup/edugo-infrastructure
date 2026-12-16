package next

import (
	"encoding/json"

	"github.com/EduGoGroup/edugo-infrastructure/postgres/entities"
)

// Claves, iconos y rutas de las pantallas del representante (HU-03.3).
const (
	ScreenWardGradesListKey     = "ward-grades-list"
	ScreenWardAttendanceListKey = "ward-attendance-list"

	WardGradesAPIBasePath     = "/api/v1/me/wards/grades"
	WardAttendanceAPIBasePath = "/api/v1/me/wards/attendance"

	iconWardGrades     = "award"
	iconWardAttendance = "check-square"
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
