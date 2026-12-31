package next

import (
	"encoding/json"

	"github.com/EduGoGroup/edugo-infrastructure/postgres/entities"
)

// Claves y rutas de los miembros del directivo (HU-04.5). El recurso
// `memberships` y su permiso `.read` nacen en school_admin_subjects.go. Dar de
// baja, reactivar y cambiar el rol piden `.revoke`, `.activate` y `.assign`, que
// esta línea no concede a nadie (R-182, R-183): entran con la ficha que los use.
const (
	PermMembershipsUpdate = "academic.memberships.update"

	ScreenMembershipsListKey = "memberships-list"
	ScreenMembershipsFormKey = "memberships-form"

	MembershipsAPIBasePath = "/api/v1/memberships"
)

// membershipsListSlotData declara la lista de miembros de la escuela: nombre,
// rol y unidad, con el filtro de unidad de la AR-04.6. No da de alta, de baja
// ni borra: eso es del MVP de Admisiones (HU-04.5, camino c).
const membershipsListSlotData = `{
  "rendering": "sdui",
  "title": "Miembros",
  "page_title": "Miembros",
  "api_prefix": "academic",
  "api_base_path": "` + MembershipsAPIBasePath + `",
  "pagination": { "page_param": "page", "size_param": "limit", "size": 20 },
  "items_key": "memberships",
  "total_key": "total",
  "empty_state_title": "Sin miembros",
  "empty_state_description": "No hay miembros en esta unidad.",
  "actions_removed": ["create", "delete"],
  "columns": [
    { "key": "full_name", "label": "Nombre" },
    { "key": "display_name", "label": "Rol" },
    { "key": "academic_unit_name", "label": "Unidad" }
  ],
  "unit_filter": {
    "param": "academic_unit_id",
    "label": "Unidad",
    "all_label": "Toda la escuela",
    "permission": "` + PermContextBrowseUnits + `",
    "options_source": {
      "api_prefix": "academic",
      "path": "` + UnitsAPIBasePath + `",
      "items_key": "units",
      "value_key": "id",
      "label_key": "display_name",
      "params": { "is_active": "true" },
      "limit": 100,
      "total_key": "total"
    }
  }
}`

// membershipsFormSlotData declara el formulario de un miembro: solo mueve de
// unidad. El nombre y el rol se enseñan con `read_only` y nunca viajan; el
// `PUT` acepta `role_key` e `is_active`, así que ninguno se declara aquí
// (CA-04.5.rol). La unidad se elige buscando (AR-06.26).
const membershipsFormSlotData = `{
  "rendering": "sdui",
  "title": "Miembro",
  "page_title": "Miembro",
  "edit_title": "Editar miembro",
  "write_mode": "direct",
  "always_send": [],
  "api_prefix": "academic",
  "api_base_path": "` + MembershipsAPIBasePath + `",
  "item_path": "/{id}",
  "actions_removed": ["save_new", "delete"],
  "fields": [
    { "key": "full_name", "label": "Nombre", "type": "text", "read_only": true },
    { "key": "display_name", "label": "Rol", "type": "text", "read_only": true },
    { "key": "academic_unit_id", "label": "Unidad", "type": "remote_select", "required": true,
      "options_source": { "api_prefix": "academic", "path": "` + UnitsAPIBasePath + `", "items_key": "units",
        "value_key": "id", "label_key": "display_name", "params": { "is_active": "true" },
        "limit": 20, "total_key": "total",
        "search": { "param": "search", "min_chars": 2 },
        "selected_label_key": "academic_unit_name" } }
  ],
  "texts": {
    "loading": "Cargando el miembro…",
    "forbidden": "No puedes editar este miembro",
    "not_found": "El miembro ya no existe"
  },
  "errors": [
    { "code": "UNIT_NOT_FOUND", "field": "academic_unit_id", "message": "Esa unidad ya no está en tu escuela" },
    { "code": "MEMBERSHIP_IS_YOURS", "field": "academic_unit_id", "message": "Tu propia membresía no se edita aquí" }
  ]
}`

// appendMembersContract suma el permiso de mover a un miembro, su grant al
// directivo (ordinal 41), las dos pantallas y sus `resource_screens` (HU-04.5).
func appendMembersContract(c *Contract) {
	c.Permissions = append(c.Permissions, entities.Permission{
		ID: id(PermMembershipsUpdateID), Name: PermMembershipsUpdate, DisplayName: "Editar Miembros",
		ResourceID: id(ResourceMembershipsID), Action: "update",
		Scope: "school", IsActive: true, IsSystem: true,
	})
	c.Grants = append(c.Grants, entities.RoleGrant{
		ID:      derivedID(domRoleGrant, len(c.Grants)+1),
		RoleID:  id(RoleSchoolAdminID),
		Pattern: PermMembershipsUpdate,
		Effect:  "allow",
	})
	c.Screens = append(c.Screens,
		entities.ScreenInstance{
			ID: id(ScreenMembershipsListID), ScreenKey: ScreenMembershipsListKey,
			TemplateID: id(TemplateListBasicID),
			Name:       "Lista de miembros", Description: ptr("Miembros de la escuela con filtro de unidad"),
			SlotData: json.RawMessage(membershipsListSlotData), Scope: "school",
			RequiredPermission: ptr(PermMembershipsRead), IsActive: true,
		},
		entities.ScreenInstance{
			ID: id(ScreenMembershipsFormID), ScreenKey: ScreenMembershipsFormKey,
			TemplateID: id(TemplateFormBasicID),
			Name:       "Formulario de miembro", Description: ptr("Mover un miembro de unidad"),
			SlotData: json.RawMessage(membershipsFormSlotData), Scope: "school",
			RequiredPermission: ptr(PermMembershipsRead), IsActive: true,
		},
	)
	c.ResourceScreens = append(c.ResourceScreens,
		entities.ResourceScreen{
			ID: id(ResourceScreenMembershipsListID), ResourceID: id(ResourceMembershipsID),
			ResourceKey: ResourceMembershipsKey, ScreenKey: ScreenMembershipsListKey,
			ScreenType: "list", IsDefault: true, SortOrder: 0, IsActive: true,
		},
		entities.ResourceScreen{
			ID: id(ResourceScreenMembershipsFormID), ResourceID: id(ResourceMembershipsID),
			ResourceKey: ResourceMembershipsKey, ScreenKey: ScreenMembershipsFormKey,
			ScreenType: "form", IsDefault: false, SortOrder: 1, IsActive: true,
		},
	)
}
