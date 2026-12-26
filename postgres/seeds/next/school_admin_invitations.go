package next

import (
	"encoding/json"

	"github.com/EduGoGroup/edugo-infrastructure/postgres/entities"
)

// Claves y ruta de las invitaciones del directivo (HU-05.1). El recurso, sus
// tres permisos y sus grants nacen en school_admin_admissions.go (AR-05.1).
const (
	ScreenInvitationsListKey = "invitations-list"
	ScreenInvitationFormKey  = "invitation-form"

	InvitationsAPIBasePath = "/api/v1/schools/invitations"
)

// invitationsListSlotData declara las invitaciones de la escuela, sin paginar
// (`GET` devuelve `{"invitations":[…]}` por creación descendente, también las
// revocadas). `is_active` solo cambia al revocar: una caducada o agotada sigue
// en `true`, así que el estado dice «Sin revocar», nunca «Activa».
const invitationsListSlotData = `{
  "rendering": "sdui",
  "title": "Invitaciones",
  "page_title": "Invitaciones",
  "api_prefix": "academic",
  "api_base_path": "` + InvitationsAPIBasePath + `",
  "pagination": "none",
  "items_key": "invitations",
  "empty_state_title": "Sin invitaciones",
  "empty_state_description": "Todavía no hay invitaciones en la escuela.",
  "actions_removed": ["edit", "delete"],
  "columns": [
    { "key": "invitation_type_label", "label": "Tipo" },
    { "key": "academic_unit_name", "label": "Unidad" },
    { "key": "label", "label": "Etiqueta" },
    { "key": "expires_at", "label": "Caduca" },
    { "key": "uses_count", "label": "Usos" },
    { "key": "max_uses", "label": "Usos permitidos" },
    { "key": "is_active", "label": "Estado", "labels": { "true": "Sin revocar", "false": "Revocada" } }
  ]
}`

// invitationFormSlotData declara el formulario que crea una invitación y la
// abre al guardar, con su código. Va en directo (ADR 0055): el código lo genera
// el servidor y revocar cierra una puerta en el acto. `save` y `delete` se
// quitan porque sus permisos no existen: una invitación no se edita ni se borra.
const invitationFormSlotData = `{
  "rendering": "sdui",
  "title": "Nueva invitación",
  "page_title": "Invitación",
  "edit_title": "Invitación",
  "write_mode": "direct",
  "always_send": [],
  "after_create": "open_item",
  "api_prefix": "academic",
  "api_base_path": "` + InvitationsAPIBasePath + `",
  "item_path": "/{id}",
  "actions_removed": ["save", "delete"],
  "fields": [
    { "key": "code", "label": "Código", "type": "text", "read_only": true, "edit_only": true, "copyable": true },
    { "key": "invitation_type", "label": "Tipo", "type": "select", "required": true, "create_only": true, "options": [
      { "value": "teacher", "label": "Profesor" },
      { "value": "student", "label": "Estudiante" }
    ] },
    { "key": "academic_unit_id", "label": "Unidad", "type": "remote_select", "required": true, "create_only": true,
      "options_source": { "api_prefix": "academic", "path": "` + UnitsAPIBasePath + `", "items_key": "units",
        "value_key": "id", "label_key": "display_name", "params": { "is_active": "true" },
        "limit": 100, "total_key": "total" } },
    { "key": "label", "label": "Etiqueta", "type": "text", "create_only": true },
    { "key": "expires_at", "label": "Caduca", "type": "datetime", "create_only": true },
    { "key": "max_uses", "label": "Usos permitidos (vacío: sin límite)", "type": "number", "integer": true, "min": 1,
      "create_only": true },
    { "key": "uses_count", "label": "Usos gastados", "type": "number", "integer": true, "read_only": true, "edit_only": true },
    { "key": "is_active", "label": "Estado (apagado: revocada)", "type": "toggle", "read_only": true, "edit_only": true }
  ],
  "texts": {
    "loading": "Cargando la invitación…",
    "forbidden": "No puedes ver esta invitación",
    "not_found": "La invitación ya no existe"
  },
  "errors": [
    { "code": "UNIT_NOT_FOUND", "field": "academic_unit_id", "message": "Esa unidad ya no está en tu escuela" },
    { "code": "INVITATION_EXPIRY_IN_PAST", "field": "expires_at", "message": "La caducidad tiene que ser posterior a ahora" },
    { "code": "INVITATION_MAX_USES_INVALID", "field": "max_uses", "message": "Pon 1 o más, o déjalo vacío" },
    { "code": "INVALID_ROLE", "field": "invitation_type", "message": "Tipo no permitido" }
  ],
  "actions_added": [
    { "id": "revoke", "scope": "form-action", "label": "Revocar",
      "permission": "` + PermInvitationsRevoke + `", "condition": "edit-only", "style": "outlined", "order": 20,
      "request": { "method": "POST", "path": "/{id}/revoke" },
      "visible_when": { "field": "is_active", "equals": true },
      "confirm": { "title": "¿Revocar esta invitación?",
        "message": "Nadie más podrá usar su código. Las solicitudes que ya llegaron siguen pendientes.",
        "confirm_label": "Revocar", "cancel_label": "Cancelar", "destructive": true },
      "done_notice": "Invitación revocada",
      "errors": [
        { "code": "INVITATION_NOT_FOUND", "message": "La invitación ya no existe" }
      ] }
  ]
}`

// appendInvitationScreens suma las dos pantallas y sus `resource_screens`: con
// ellas platform deja de podar «Invitaciones» del menú (HU-05.1). Ni permisos
// ni grants nuevos.
func appendInvitationScreens(c *Contract) {
	c.Screens = append(c.Screens,
		entities.ScreenInstance{
			ID: id(ScreenInvitationsListID), ScreenKey: ScreenInvitationsListKey,
			TemplateID: id(TemplateListBasicID),
			Name:       "Lista de invitaciones", Description: ptr("Invitaciones de la escuela"),
			SlotData: json.RawMessage(invitationsListSlotData), Scope: "school",
			RequiredPermission: ptr(PermInvitationsRead), IsActive: true,
		},
		entities.ScreenInstance{
			ID: id(ScreenInvitationFormID), ScreenKey: ScreenInvitationFormKey,
			TemplateID: id(TemplateFormBasicID),
			Name:       "Formulario de invitación", Description: ptr("Crear una invitación, ver su código y revocarla"),
			SlotData: json.RawMessage(invitationFormSlotData), Scope: "school",
			RequiredPermission: ptr(PermInvitationsRead), IsActive: true,
		},
	)
	c.ResourceScreens = append(c.ResourceScreens,
		entities.ResourceScreen{
			ID: id(ResourceScreenInvitationsListID), ResourceID: id(ResourceInvitationsID),
			ResourceKey: ResourceInvitationsKey, ScreenKey: ScreenInvitationsListKey,
			ScreenType: "list", IsDefault: true, SortOrder: 0, IsActive: true,
		},
		entities.ResourceScreen{
			ID: id(ResourceScreenInvitationsFormID), ResourceID: id(ResourceInvitationsID),
			ResourceKey: ResourceInvitationsKey, ScreenKey: ScreenInvitationFormKey,
			ScreenType: "form", IsDefault: false, SortOrder: 1, IsActive: true,
		},
	)
}
