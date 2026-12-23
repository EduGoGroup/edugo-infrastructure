package next

import (
	"encoding/json"

	"github.com/EduGoGroup/edugo-infrastructure/postgres/entities"
)

// Claves de recurso, permisos, pantallas y ruta de los períodos del directivo (HU-04.3).
const (
	ResourcePeriodsKey = "periods"

	PermPeriodsRead     = "academic.periods.read"
	PermPeriodsCreate   = "academic.periods.create"
	PermPeriodsUpdate   = "academic.periods.update"
	PermPeriodsActivate = "academic.periods.activate"

	ScreenPeriodsListKey = "periods-list"
	ScreenPeriodFormKey  = "period-form"

	PeriodsAPIBasePath = "/api/v1/periods"

	iconPeriods = "calendar-range"
)

// periodsListSlotData declara la lista de períodos de la escuela (HU-04.3):
// sin paginar (`GET /api/v1/periods` devuelve `{"periods":[…]}` sin total),
// sin acción de borrar (`actions_removed: ["delete"]`) y con las siete columnas
// de la ficha (incluyendo `academic_unit_name` e `is_active` rotulado).
const periodsListSlotData = `{
  "rendering": "sdui",
  "title": "Períodos",
  "page_title": "Períodos",
  "api_prefix": "academic",
  "api_base_path": "` + PeriodsAPIBasePath + `",
  "pagination": "none",
  "items_key": "periods",
  "empty_state_title": "Sin períodos",
  "empty_state_description": "Todavía no hay períodos registrados en la escuela.",
  "actions_removed": ["delete"],
  "columns": [
    { "key": "name", "label": "Nombre" },
    { "key": "type", "label": "Tipo", "labels": { "semester": "Semestre", "trimester": "Trimestre", "bimester": "Bimestre", "quarter": "Cuatrimestre" } },
    { "key": "academic_year", "label": "Año" },
    { "key": "start_date", "label": "Inicio" },
    { "key": "end_date", "label": "Fin" },
    { "key": "academic_unit_name", "label": "Unidad" },
    { "key": "is_active", "label": "Estado", "labels": { "true": "Activo", "false": "Inactivo" } }
  ]
}`

// periodFormSlotData declara el formulario directo de períodos (HU-04.3):
// estrena `number`, `date`, `remote_select` con `create_only` y `preselect` de
// la unidad raíz, sin borrar (`actions_removed: ["delete"]`) y con la acción
// con nombre `activate` (AR-04.3).
const periodFormSlotData = `{
  "rendering": "sdui",
  "title": "Nuevo período",
  "page_title": "Período",
  "edit_title": "Editar período",
  "write_mode": "direct",
  "always_send": [],
  "api_prefix": "academic",
  "api_base_path": "` + PeriodsAPIBasePath + `",
  "item_path": "/{id}",
  "actions_removed": ["delete"],
  "fields": [
    { "key": "academic_unit_id", "label": "Unidad", "type": "remote_select", "required": true, "create_only": true,
      "options_source": { "api_prefix": "academic", "path": "` + UnitsAPIBasePath + `", "items_key": "units",
        "value_key": "id", "label_key": "display_name", "params": { "is_active": "true" },
        "limit": 100, "total_key": "total", "preselect": { "missing": "parent_unit_id" } } },
    { "key": "name", "label": "Nombre", "type": "text", "required": true },
    { "key": "type", "label": "Tipo", "type": "select", "required": true, "options": [
      { "value": "semester", "label": "Semestre" },
      { "value": "trimester", "label": "Trimestre" },
      { "value": "bimester", "label": "Bimestre" },
      { "value": "quarter", "label": "Cuatrimestre" }
    ] },
    { "key": "academic_year", "label": "Año", "type": "number", "required": true,
      "integer": true, "min": 1900, "max": 2100 },
    { "key": "start_date", "label": "Inicio", "type": "date", "required": true },
    { "key": "end_date", "label": "Fin", "type": "date", "required": true }
  ],
  "texts": {
    "loading": "Cargando el período…",
    "forbidden": "No puedes editar este período",
    "not_found": "El período ya no existe"
  },
  "errors": [
    { "code": "INVALID_DATE_RANGE", "field": "end_date", "message": "El fin va después del inicio" },
    { "code": "INVALID_PERIOD_TYPE", "field": "type", "message": "Tipo no permitido" },
    { "code": "ACADEMIC_UNIT_REQUIRED", "field": "academic_unit_id", "message": "Elige la unidad del período" },
    { "code": "UNIT_NOT_FOUND", "field": "academic_unit_id", "message": "Esa unidad ya no existe" }
  ],
  "actions_added": [
    { "id": "activate", "scope": "form-action", "label": "Activar período",
      "permission": "` + PermPeriodsActivate + `", "condition": "edit-only", "style": "outlined", "order": 20,
      "request": { "method": "POST", "path": "/{id}/activate" },
      "visible_when": { "field": "is_active", "equals": false },
      "confirm": { "title": "¿Activar este período?", "message": "El período que está activo en su unidad deja de estarlo.",
        "confirm_label": "Activar", "cancel_label": "Cancelar", "destructive": false },
      "done_notice": "Período activado",
      "errors": [
        { "code": "PERIOD_ALREADY_ACTIVE", "message": "Este período ya es el activo" }
      ] }
  ]
}`

// appendPeriodsContract suma el recurso `periods` bajo `academic` (entre
// `units` -4 y `announcements` 0, con SortOrder -3), los cuatro permisos
// `academic.periods.{read,create,update,activate}`, sus cuatro grants para el
// directivo (ordinales siguientes a los de la HU-04.2), las pantallas
// `periods-list` y `period-form` y sus `resource_screens` (HU-04.3).
func appendPeriodsContract(c *Contract) {
	c.Resources = append(c.Resources, entities.Resource{
		ID: id(ResourcePeriodsID), Key: ResourcePeriodsKey, DisplayName: "Períodos",
		Description: ptr("Períodos académicos de la escuela"), Icon: ptr(iconPeriods),
		ParentID:  ptr(id(ResourceAcademicID)),
		SortOrder: -3, IsMenuVisible: true, Scope: "school", IsActive: true,
	})
	c.Permissions = append(c.Permissions,
		entities.Permission{
			ID: id(PermPeriodsReadID), Name: PermPeriodsRead, DisplayName: "Ver Períodos",
			ResourceID: id(ResourcePeriodsID), Action: "read",
			Scope: "school", IsActive: true, IsSystem: true,
		},
		entities.Permission{
			ID: id(PermPeriodsCreateID), Name: PermPeriodsCreate, DisplayName: "Crear Períodos",
			ResourceID: id(ResourcePeriodsID), Action: "create",
			Scope: "school", IsActive: true, IsSystem: true,
		},
		entities.Permission{
			ID: id(PermPeriodsUpdateID), Name: PermPeriodsUpdate, DisplayName: "Editar Períodos",
			ResourceID: id(ResourcePeriodsID), Action: "update",
			Scope: "school", IsActive: true, IsSystem: true,
		},
		entities.Permission{
			ID: id(PermPeriodsActivateID), Name: PermPeriodsActivate, DisplayName: "Activar Períodos",
			ResourceID: id(ResourcePeriodsID), Action: "activate",
			Scope: "school", IsActive: true, IsSystem: true,
		},
	)
	for _, pattern := range []string{
		PermPeriodsRead,
		PermPeriodsCreate,
		PermPeriodsUpdate,
		PermPeriodsActivate,
	} {
		c.Grants = append(c.Grants, entities.RoleGrant{
			ID:      derivedID(domRoleGrant, len(c.Grants)+1),
			RoleID:  id(RoleSchoolAdminID),
			Pattern: pattern,
			Effect:  "allow",
		})
	}
	c.Screens = append(c.Screens,
		entities.ScreenInstance{
			ID: id(ScreenPeriodsListID), ScreenKey: ScreenPeriodsListKey,
			TemplateID: id(TemplateListBasicID),
			Name:       "Lista de períodos", Description: ptr("Períodos académicos de la escuela"),
			SlotData: json.RawMessage(periodsListSlotData), Scope: "school",
			RequiredPermission: ptr(PermPeriodsRead), IsActive: true,
		},
		entities.ScreenInstance{
			ID: id(ScreenPeriodFormID), ScreenKey: ScreenPeriodFormKey,
			TemplateID: id(TemplateFormBasicID),
			Name:       "Formulario de período", Description: ptr("Crear, editar y activar un período"),
			SlotData: json.RawMessage(periodFormSlotData), Scope: "school",
			RequiredPermission: ptr(PermPeriodsRead), IsActive: true,
		},
	)
	c.ResourceScreens = append(c.ResourceScreens,
		entities.ResourceScreen{
			ID: id(ResourceScreenPeriodsListID), ResourceID: id(ResourcePeriodsID),
			ResourceKey: ResourcePeriodsKey, ScreenKey: ScreenPeriodsListKey,
			ScreenType: "list", IsDefault: true, SortOrder: 0, IsActive: true,
		},
		entities.ResourceScreen{
			ID: id(ResourceScreenPeriodsFormID), ResourceID: id(ResourcePeriodsID),
			ResourceKey: ResourcePeriodsKey, ScreenKey: ScreenPeriodFormKey,
			ScreenType: "form", IsDefault: false, SortOrder: 1, IsActive: true,
		},
	)
}
