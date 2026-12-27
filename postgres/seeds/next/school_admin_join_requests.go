package next

import (
	"encoding/json"

	"github.com/EduGoGroup/edugo-infrastructure/postgres/entities"
)

// Claves y rutas de las solicitudes de ingreso (HU-05.3). El recurso, sus
// permisos y sus grants nacen en school_admin_admissions.go (AR-05.1).
const (
	ScreenJoinRequestsListKey = "join-requests-list"
	ScreenJoinRequestFormKey  = "join-request-form"

	JoinRequestsAPIBasePath        = "/api/v1/schools/join-requests"
	JoinRequestsPendingAPIBasePath = JoinRequestsAPIBasePath + "/pending"
)

// joinRequestsListSlotData declara las solicitudes pendientes de la escuela del
// token, de todas sus aulas y sin paginar (`{"requests":[…]}`). La plantilla de
// solo lectura no hereda ninguna acción: tocar la fila abre la solicitud.
const joinRequestsListSlotData = `{
  "rendering": "sdui",
  "title": "Solicitudes",
  "page_title": "Solicitudes",
  "api_prefix": "academic",
  "api_base_path": "` + JoinRequestsPendingAPIBasePath + `",
  "pagination": "none",
  "items_key": "requests",
  "empty_state_title": "Sin solicitudes",
  "empty_state_description": "No hay solicitudes pendientes en la escuela.",
  "columns": [
    { "key": "applicant_name", "label": "Nombre" },
    { "key": "applicant_email", "label": "Correo" },
    { "key": "invitation_type_label", "label": "Pide entrar como" },
    { "key": "academic_unit_name", "label": "Unidad" },
    { "key": "requested_at", "label": "Fecha" }
  ]
}`

// approveTeacherAction y approveStudentAction son el mismo «Aprobar» con dos
// permisos: una acción declara uno (ADR 0003), así que hay una por tipo y su
// `visible_when` deja ver solo la de la solicitud abierta. El permiso es el
// sello de escuela; el de unidad lo mira el servidor.
const (
	approveTeacherAction = `{ "id": "approve-teacher", "scope": "form-action", "label": "Aprobar",
      "permission": "` + PermApproveSchoolTeacher + `", "condition": "edit-only", "style": "outlined", "order": 20,
      "request": { "method": "POST", "path": "/{id}/approve" },
      "visible_when": { "field": "invitation_type", "equals": "teacher" },
      "confirm": { "title": "¿Aprobar esta solicitud?",
        "message": "Entrará a tu escuela como docente, en la unidad de la solicitud.",
        "confirm_label": "Aprobar", "cancel_label": "Cancelar", "destructive": false },
      "done_notice": "Solicitud aprobada",
      "errors": ` + approveErrors + ` }`

	approveStudentAction = `{ "id": "approve-student", "scope": "form-action", "label": "Aprobar",
      "permission": "` + PermApproveSchoolStudent + `", "condition": "edit-only", "style": "outlined", "order": 21,
      "request": { "method": "POST", "path": "/{id}/approve" },
      "visible_when": { "field": "invitation_type", "equals": "student" },
      "confirm": { "title": "¿Aprobar esta solicitud?",
        "message": "Entrará a tu escuela como estudiante, en la unidad de la solicitud.",
        "confirm_label": "Aprobar", "cancel_label": "Cancelar", "destructive": false },
      "done_notice": "Solicitud aprobada",
      "errors": ` + approveErrors + ` }`

	approveErrors = `[
        { "code": "JOIN_REQUEST_NOT_PENDING", "message": "Esta solicitud ya se resolvió: vuelve a la lista" },
        { "code": "JOIN_REQUEST_NOT_FOUND", "message": "La solicitud ya no existe" },
        { "code": "UNIT_NOT_FOUND", "message": "La unidad de esta solicitud ya no está en tu escuela: recházala y crea otra invitación" },
        { "code": "APPROVAL_FORBIDDEN", "message": "No puedes aprobar esta solicitud" },
        { "code": "INVITATION_TYPE_NOT_CONFIGURED", "message": "Tu escuela no tiene configurado este tipo de invitación" }
      ]`
)

// joinRequestFormSlotData declara la solicitud, de solo lectura, con sus tres
// acciones. Va en directo (ADR 0055): aprobar da acceso a otra persona en el
// acto. Las tres acciones de la plantilla se quitan porque sus permisos no
// existen. El estado se enseña porque se puede abrir desde una lista vieja.
const joinRequestFormSlotData = `{
  "rendering": "sdui",
  "title": "Solicitud",
  "page_title": "Solicitud",
  "edit_title": "Solicitud",
  "write_mode": "direct",
  "always_send": [],
  "api_prefix": "academic",
  "api_base_path": "` + JoinRequestsAPIBasePath + `",
  "item_path": "/{id}",
  "actions_removed": ["save_new", "save", "delete"],
  "fields": [
    { "key": "applicant_name", "label": "Nombre", "type": "text", "read_only": true },
    { "key": "applicant_email", "label": "Correo", "type": "text", "read_only": true },
    { "key": "invitation_type_label", "label": "Pide entrar como", "type": "text", "read_only": true },
    { "key": "academic_unit_name", "label": "Unidad", "type": "text", "read_only": true },
    { "key": "requested_at", "label": "Fecha", "type": "datetime", "read_only": true },
    { "key": "status", "label": "Estado", "type": "select", "read_only": true, "options": [
      { "value": "pending", "label": "Pendiente" },
      { "value": "approved", "label": "Aprobada" },
      { "value": "rejected", "label": "Rechazada" }
    ] }
  ],
  "texts": {
    "loading": "Cargando la solicitud…",
    "forbidden": "No puedes ver esta solicitud",
    "not_found": "La solicitud ya no existe"
  },
  "actions_added": [
    ` + approveTeacherAction + `,
    ` + approveStudentAction + `,
    { "id": "reject", "scope": "form-action", "label": "Rechazar",
      "permission": "` + PermJoinRequestsReject + `", "condition": "edit-only", "style": "outlined", "order": 30,
      "request": { "method": "POST", "path": "/{id}/reject" },
      "visible_when": { "field": "status", "equals": "pending" },
      "confirm": { "title": "¿Rechazar esta solicitud?",
        "message": "No entrará a tu escuela. Podrá volver a pedirlo con un código.",
        "confirm_label": "Rechazar", "cancel_label": "Cancelar", "destructive": true },
      "done_notice": "Solicitud rechazada",
      "errors": [
        { "code": "JOIN_REQUEST_NOT_PENDING", "message": "Esta solicitud ya se resolvió: vuelve a la lista" },
        { "code": "JOIN_REQUEST_NOT_FOUND", "message": "La solicitud ya no existe" }
      ] }
  ]
}`

// appendJoinRequestScreens suma las dos pantallas y sus `resource_screens`: con
// ellas platform deja de podar «Solicitudes» del menú (HU-05.3). Ni permisos ni
// grants nuevos.
func appendJoinRequestScreens(c *Contract) {
	c.Screens = append(c.Screens,
		entities.ScreenInstance{
			ID: id(ScreenJoinRequestsListID), ScreenKey: ScreenJoinRequestsListKey,
			TemplateID: id(TemplateListReadID),
			Name:       "Lista de solicitudes", Description: ptr("Solicitudes pendientes de la escuela"),
			SlotData: json.RawMessage(joinRequestsListSlotData), Scope: "school",
			RequiredPermission: ptr(PermJoinRequestsRead), IsActive: true,
		},
		entities.ScreenInstance{
			ID: id(ScreenJoinRequestFormID), ScreenKey: ScreenJoinRequestFormKey,
			TemplateID: id(TemplateFormBasicID),
			Name:       "Formulario de solicitud", Description: ptr("Ver una solicitud y aprobarla o rechazarla"),
			SlotData: json.RawMessage(joinRequestFormSlotData), Scope: "school",
			RequiredPermission: ptr(PermJoinRequestsRead), IsActive: true,
		},
	)
	c.ResourceScreens = append(c.ResourceScreens,
		entities.ResourceScreen{
			ID: id(ResourceScreenJoinRequestsListID), ResourceID: id(ResourceJoinRequestsID),
			ResourceKey: ResourceJoinRequestsKey, ScreenKey: ScreenJoinRequestsListKey,
			ScreenType: "list", IsDefault: true, SortOrder: 0, IsActive: true,
		},
		entities.ResourceScreen{
			ID: id(ResourceScreenJoinRequestsFormID), ResourceID: id(ResourceJoinRequestsID),
			ResourceKey: ResourceJoinRequestsKey, ScreenKey: ScreenJoinRequestFormKey,
			ScreenType: "form", IsDefault: false, SortOrder: 1, IsActive: true,
		},
	)
}
