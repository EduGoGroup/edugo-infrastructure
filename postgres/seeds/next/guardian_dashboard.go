package next

import (
	"encoding/json"

	"github.com/EduGoGroup/edugo-infrastructure/postgres/entities"
)

// Claves y ruta del panel de inicio del representante (HU-03.5).
const (
	TemplateDashboardKey       = "dashboard-v1"
	ScreenGuardianDashboardKey = "dashboard-guardian"
	GuardianStatsAPIPath       = "/api/v1/guardians/me/stats"

	iconDashboard = "dashboard"
)

// dashboardV1Definition es la plantilla combinada del tablero de inicio (HU-03.5).
const dashboardV1Definition = `{
  "navigation": {"topBar": {"title": "slot:page_title", "showBack": false}},
  "default_actions": [],
  "zones": [
    {"id": "dashboard_content", "type": "container", "slots": []}
  ]
}`

// guardianDashboardSlotData declara las tres métricas, los cinco atajos y los
// textos del panel del representante (HU-03.5, propuesta 8).
const guardianDashboardSlotData = `{
  "rendering": "combined",
  "title": "Inicio",
  "page_title": "Inicio",
  "api_prefix": "academic",
  "stats_path": "` + GuardianStatsAPIPath + `",
  "metrics": [
    { "key": "avg_grade", "label": "Promedio", "format": "decimal", "count_key": "grades_count", "empty_label": "Sin notas" },
    { "key": "attendance_rate", "label": "Asistencia", "format": "percent", "count_key": "attendance_count", "empty_label": "Sin registros" },
    { "key": "total_subjects", "label": "Materias", "format": "integer" }
  ],
  "shortcuts_label": "Ver",
  "actions_added": [
    { "id": "open-grades", "scope": "shortcut", "label": "Notas", "opens": "` + ScreenWardGradesListKey + `", "permission": "` + PermMyWardsGradesReadOwn + `" },
    { "id": "open-attendance", "scope": "shortcut", "label": "Asistencia", "opens": "` + ScreenWardAttendanceListKey + `", "permission": "` + PermMyWardsAttendanceReadOwn + `" },
    { "id": "open-assessments", "scope": "shortcut", "label": "Evaluaciones", "opens": "` + ScreenWardAssessmentsListKey + `", "permission": "` + PermMyWardsAssessmentsReadOwn + `" },
    { "id": "open-materials", "scope": "shortcut", "label": "Materiales", "opens": "` + ScreenWardMaterialsListKey + `", "permission": "` + PermMyWardsMaterialsReadOwn + `" },
    { "id": "open-announcements", "scope": "shortcut", "label": "Anuncios", "opens": "` + ScreenAnnouncementsListKey + `", "permission": "` + PermAnnouncementsRead + `" }
  ],
  "error_title": "No se pudo cargar el resumen",
  "retry_label": "Reintentar"
}`

// appendGuardianDashboardContract suma el recurso `dashboard` («Inicio»), el
// permiso `dashboard.view`, la plantilla `dashboard-v1`, la pantalla combinada
// `dashboard-guardian` y su enlace al recurso al final del contrato (HU-03.5).
func appendGuardianDashboardContract(c *Contract) {
	c.Resources = append(c.Resources, entities.Resource{
		ID: id(ResourceDashboardID), Key: ResourceDashboardKey, DisplayName: "Inicio",
		Description: ptr("Panel de inicio del representante"), Icon: ptr(iconDashboard),
		SortOrder: 1, IsMenuVisible: true, Scope: "unit", IsActive: true,
	})
	c.Permissions = append(c.Permissions, entities.Permission{
		ID: id(PermDashboardViewID), Name: PermDashboardView, DisplayName: "Ver Panel de Inicio",
		ResourceID: id(ResourceDashboardID), Action: "view",
		Scope: "unit", IsActive: true, IsSystem: true,
	})
	c.Templates = append(c.Templates, entities.ScreenTemplate{
		ID: id(TemplateDashboardID), Pattern: "dashboard", Name: TemplateDashboardKey, Version: 1,
		Definition: json.RawMessage(dashboardV1Definition), IsActive: true,
	})
	c.Screens = append(c.Screens, entities.ScreenInstance{
		ID: id(ScreenGuardianDashboardID), ScreenKey: ScreenGuardianDashboardKey,
		TemplateID: id(TemplateDashboardID),
		Name:       "Panel del representante", Description: ptr("Panel de inicio con el resumen del acudido"),
		SlotData: json.RawMessage(guardianDashboardSlotData), Scope: "unit",
		RequiredPermission: ptr(PermDashboardView), IsActive: true,
	})
	c.ResourceScreens = append(c.ResourceScreens, entities.ResourceScreen{
		ID: id(ResourceScreenGuardianDashboardID), ResourceID: id(ResourceDashboardID),
		ResourceKey: ResourceDashboardKey, ScreenKey: ScreenGuardianDashboardKey,
		ScreenType: "dashboard", IsDefault: true, SortOrder: 0, IsActive: true,
	})
}
