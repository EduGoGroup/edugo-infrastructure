package next

import (
	"encoding/json"

	"github.com/EduGoGroup/edugo-infrastructure/postgres/entities"
)

// Claves de las pantallas e icono del recurso de unidades del directivo (HU-04.2).
const (
	ScreenUnitsListKey = "units-list"
	ScreenUnitsFormKey = "units-form"

	iconUnits = "layers"
)

// unitsListSlotData declara la lista de unidades del directivo (HU-04.2, P8).
const unitsListSlotData = `{
  "rendering": "sdui",
  "title": "Unidades",
  "page_title": "Unidades",
  "api_prefix": "academic",
  "api_base_path": "` + UnitsAPIBasePath + `",
  "items_key": "units",
  "total_key": "total",
  "pagination": { "page_param": "page", "size_param": "limit", "size": 20 },
  "columns": [
    { "key": "display_name", "label": "Nombre" },
    { "key": "type", "label": "Tipo", "labels": { "school": "Escuela", "grade": "Grado", "class": "Aula", "section": "Sección", "club": "Club", "department": "Departamento" } },
    { "key": "code", "label": "Código" },
    { "key": "parent_unit_name", "label": "Pertenece a" }
  ]
}`

// unitsFormSlotData declara el formulario de unidades con escritura directa
// (`write_mode: "direct"`), `parent_unit_id` en `always_send` con
// `clearable: false` y los seis códigos de error que academic emite hoy
// (HU-04.2; sin UNIT_PARENT_DIFFERENT_SCHOOL, que academic dejó de emitir con
// la AR-04.4b: un padre de otra escuela es un 404).
const unitsFormSlotData = `{
  "rendering": "sdui",
  "title": "Nueva unidad",
  "page_title": "Unidad",
  "edit_title": "Editar unidad",
  "write_mode": "direct",
  "api_prefix": "academic",
  "api_base_path": "` + UnitsAPIBasePath + `",
  "item_path": "/{id}",
  "always_send": ["parent_unit_id"],
  "fields": [
    { "key": "display_name", "label": "Nombre", "type": "text", "required": true },
    { "key": "code", "label": "Código", "type": "text", "required": true },
    { "key": "type", "label": "Tipo", "type": "select", "required": true, "options": [
      { "label": "Grado", "value": "grade" },
      { "label": "Aula", "value": "class" },
      { "label": "Sección", "value": "section" },
      { "label": "Club", "value": "club" },
      { "label": "Departamento", "value": "department" },
      { "label": "Escuela", "value": "school" }
    ] },
    { "key": "parent_unit_id", "label": "Pertenece a", "type": "remote_select", "clearable": false,
      "options_source": { "api_prefix": "academic", "path": "` + UnitsAPIBasePath + `", "items_key": "units",
        "value_key": "id", "label_key": "display_name", "limit": 100, "total_key": "total",
        "exclude_self": true } },
    { "key": "description", "label": "Descripción", "type": "textarea" }
  ],
  "texts": {
    "loading": "Cargando la unidad…",
    "forbidden": "No puedes editar esta unidad",
    "not_found": "La unidad ya no existe",
    "confirm_delete": "¿Retirar esta unidad? Deja de verse en las listas."
  },
  "errors": [
    { "code": "UNIT_CODE_EXISTS", "field": "code", "message": "Ya hay una unidad con ese código" },
    { "code": "UNIT_NAME_EXISTS", "field": "display_name", "message": "Ya hay una unidad con ese nombre ahí" },
    { "code": "UNIT_INVALID_TYPE", "field": "type", "message": "Tipo no permitido" },
    { "code": "UNIT_HIERARCHY_CYCLE", "field": "parent_unit_id", "message": "No puede pertenecer a una unidad suya" },
    { "code": "UNIT_HAS_ACTIVE_CHILDREN", "message": "Tiene unidades dentro: retíralas o muévelas antes" },
    { "code": "UNIT_HAS_ACTIVE_MEMBERSHIPS", "message": "Tiene personas dentro: muévelas o dales de baja antes" }
  ],
  "actions_added": [
    { "id": "save_new", "scope": "form-submit", "label": "Crear", "permission": "` + PermUnitsCreate + `", "condition": "create-only", "event_id": "submit-form", "style": "filled", "order": 10 },
    { "id": "delete", "scope": "form-submit", "label": "Retirar", "permission": "` + PermUnitsDelete + `", "condition": "edit-only", "event_id": "delete", "style": "destructive", "order": 20 }
  ]
}`

// appendSchoolAdminUnitsContract suma el recurso `units` bajo `academic`
// (delante de `periods` -3 y `announcements` 0, con SortOrder -4), los cuatro
// permisos `academic.units.*` (scope `school`), las pantallas `units-list` y
// `units-form` y sus `resource_screens` (HU-04.2).
func appendSchoolAdminUnitsContract(c *Contract) {
	c.Resources = append(c.Resources, entities.Resource{
		ID: id(ResourceUnitsID), Key: ResourceUnitsKey, DisplayName: "Unidades",
		Description: ptr("Grados, aulas y secciones de la escuela"), Icon: ptr(iconUnits),
		ParentID:  ptr(id(ResourceAcademicID)),
		SortOrder: -4, IsMenuVisible: true, Scope: "school", IsActive: true,
	})
	c.Permissions = append(c.Permissions,
		entities.Permission{
			ID: id(PermUnitsReadID), Name: PermUnitsRead, DisplayName: "Ver Unidades",
			ResourceID: id(ResourceUnitsID), Action: "read",
			Scope: "school", IsActive: true, IsSystem: true,
		},
		entities.Permission{
			ID: id(PermUnitsCreateID), Name: PermUnitsCreate, DisplayName: "Crear Unidades",
			ResourceID: id(ResourceUnitsID), Action: "create",
			Scope: "school", IsActive: true, IsSystem: true,
		},
		entities.Permission{
			ID: id(PermUnitsUpdateID), Name: PermUnitsUpdate, DisplayName: "Editar Unidades",
			ResourceID: id(ResourceUnitsID), Action: "update",
			Scope: "school", IsActive: true, IsSystem: true,
		},
		entities.Permission{
			ID: id(PermUnitsDeleteID), Name: PermUnitsDelete, DisplayName: "Retirar Unidades",
			ResourceID: id(ResourceUnitsID), Action: "delete",
			Scope: "school", IsActive: true, IsSystem: true,
		},
	)
	c.Screens = append(c.Screens,
		entities.ScreenInstance{
			ID: id(ScreenUnitsListID), ScreenKey: ScreenUnitsListKey,
			TemplateID: id(TemplateListBasicID),
			Name:       "Lista de unidades", Description: ptr("Unidades académicas de la escuela"),
			SlotData: json.RawMessage(unitsListSlotData), Scope: "school",
			RequiredPermission: ptr(PermUnitsRead), IsActive: true,
		},
		entities.ScreenInstance{
			ID: id(ScreenUnitsFormID), ScreenKey: ScreenUnitsFormKey,
			TemplateID: id(TemplateFormBasicID),
			Name:       "Formulario de unidad", Description: ptr("Crear, editar y retirar una unidad"),
			SlotData: json.RawMessage(unitsFormSlotData), Scope: "school",
			RequiredPermission: ptr(PermUnitsRead), IsActive: true,
		},
	)
	c.ResourceScreens = append(c.ResourceScreens,
		entities.ResourceScreen{
			ID: id(ResourceScreenUnitsListID), ResourceID: id(ResourceUnitsID),
			ResourceKey: ResourceUnitsKey, ScreenKey: ScreenUnitsListKey,
			ScreenType: "list", IsDefault: true, SortOrder: 0, IsActive: true,
		},
		entities.ResourceScreen{
			ID: id(ResourceScreenUnitsFormID), ResourceID: id(ResourceUnitsID),
			ResourceKey: ResourceUnitsKey, ScreenKey: ScreenUnitsFormKey,
			ScreenType: "form", IsDefault: false, SortOrder: 1, IsActive: true,
		},
	)
}
