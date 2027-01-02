package next

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/EduGoGroup/edugo-infrastructure/postgres/entities"
)

// TestJoinRequestScreensContract fija las dos pantallas con su plantilla y su
// permiso, sus `resource_screens`, y que la ficha no reparte nada más: ningún
// permiso ni grant nuevo y el panel del directivo con sus cinco atajos.
func TestJoinRequestScreensContract(t *testing.T) {
	c := BuildContract()
	if err := Validate(c, BuildWorld()); err != nil {
		t.Fatalf("Validate() = %v", err)
	}
	for _, want := range []struct{ key, id, template string }{
		{"join-requests-list", "5eed0006-0000-0000-0000-000000000034", TemplateListReadID},
		{"join-request-form", "5eed0006-0000-0000-0000-000000000035", TemplateFormBasicID},
	} {
		s := screenByKey(t, want.key)
		if s.ID.String() != want.id || s.TemplateID.String() != want.template || s.Scope != "school" ||
			!s.IsActive || s.RequiredPermission == nil || *s.RequiredPermission != "academic.join_requests.read" {
			t.Errorf("%s = %+v", want.key, s)
		}
	}

	byType := map[string]entities.ResourceScreen{}
	for _, rs := range c.ResourceScreens {
		if rs.ResourceKey == ResourceJoinRequestsKey {
			byType[rs.ScreenType] = rs
		}
	}
	list, form := byType["list"], byType["form"]
	if len(byType) != 2 ||
		list.ID.String() != "5eed0007-0000-0000-0000-000000000031" || list.ScreenKey != "join-requests-list" || !list.IsDefault ||
		form.ID.String() != "5eed0007-0000-0000-0000-000000000032" || form.ScreenKey != "join-request-form" || form.IsDefault {
		t.Errorf("join_requests resource_screens = %+v", byType)
	}

	// Eran 45/51 con esta historia; los otros 21 y 21 son de la AR-06.3, la AR-06.7, la AR-06.8, la AR-06.10, la AR-06.13b y la AR-06.14.
	if len(c.Permissions) != 66 || len(c.Grants) != 72 {
		t.Errorf("permissions/grants = %d/%d, want 66/72: this story adds none (the last 21 and 21 are from AR-06.3, AR-06.7, AR-06.8, AR-06.10, AR-06.13b and AR-06.14)", len(c.Permissions), len(c.Grants))
	}
	var dash struct {
		ActionsAdded []struct{ Scope, Opens string } `json:"actions_added"`
	}
	if err := json.Unmarshal(screenByKey(t, ScreenSchoolAdminDashboardKey).SlotData, &dash); err != nil {
		t.Fatalf("dashboard slot_data: %v", err)
	}
	var shortcuts []string
	for _, a := range dash.ActionsAdded {
		if a.Scope == "shortcut" {
			shortcuts = append(shortcuts, a.Opens)
		}
	}
	if len(shortcuts) != 5 || slices.Contains(shortcuts, "join-requests-list") {
		t.Errorf("dashboard shortcuts = %v, want the five of before", shortcuts)
	}
}

// TestOnlyTheSchoolAdminApproves es la guarda de la C14 (HU-05.3). Quien aprueba
// con unidad en el token firma un solo sello, recibe 200 y la solicitud sigue
// `pending`, pero el cliente diría «Solicitud aprobada». Hoy no pasa porque solo
// aprueba el directivo, que no trae unidad. Si esta prueba se pone roja, un papel
// con unidad ha ganado un permiso de aprobar: antes hay que resolver ese 200.
func TestOnlyTheSchoolAdminApproves(t *testing.T) {
	seals := 0
	for _, g := range BuildContract().Grants {
		// Un patrón con comodín también alcanza los permisos de aprobar.
		prefix, _, wildcard := strings.Cut(g.Pattern, "*")
		reaches := strings.HasPrefix(g.Pattern, "academic.join_request_approvals.") ||
			(wildcard && strings.HasPrefix("academic.join_request_approvals.", prefix))
		if !reaches || g.Effect != "allow" {
			continue
		}
		if g.Pattern == "*" && g.RoleID.String() == RoleSuperAdminID {
			continue // el rol de sistema, sin membresía ni unidad
		}
		seals++
		if g.RoleID.String() != RoleSchoolAdminID {
			t.Errorf("role %s may approve with %q: see the C14 before granting it", g.RoleID, g.Pattern)
		}
	}
	if seals != 4 {
		t.Errorf("approval grants = %d, want the 4 of the school admin", seals)
	}
}

// TestJoinRequestsListScreen fija la lista entera: la bandeja de la escuela, sin
// paginar y sin ninguna acción, con sus cinco columnas.
func TestJoinRequestsListScreen(t *testing.T) {
	expectSlot(t, "join-requests-list", `{
		"rendering": "sdui", "title": "Solicitudes", "page_title": "Solicitudes",
		"api_prefix": "academic", "api_base_path": "/api/v1/schools/join-requests/pending",
		"pagination": "none", "items_key": "requests",
		"empty_state_title": "Sin solicitudes",
		"empty_state_description": "No hay solicitudes pendientes en la escuela.",
		"columns": [
			{"key": "applicant_name", "label": "Nombre"},
			{"key": "applicant_email", "label": "Correo"},
			{"key": "invitation_type_label", "label": "Pide entrar como"},
			{"key": "academic_unit_name", "label": "Unidad"},
			{"key": "requested_at", "label": "Fecha"}
		]
	}`)
}

// TestJoinRequestFormScreen fija la configuración, los seis campos (todos de solo
// lectura) y los textos.
func TestJoinRequestFormScreen(t *testing.T) {
	slot := decodeSlotKeys(t, screenByKey(t, "join-request-form"))
	delete(slot, "actions_added") // TestJoinRequestActions
	expectJSON(t, "join-request-form", slot, `{
		"rendering": "sdui", "title": "Solicitud", "page_title": "Solicitud", "edit_title": "Solicitud",
		"write_mode": "direct", "always_send": [],
		"api_prefix": "academic", "api_base_path": "/api/v1/schools/join-requests", "item_path": "/{id}",
		"actions_removed": ["save_new", "save", "delete"],
		"fields": [
			{"key": "applicant_name", "label": "Nombre", "type": "text", "read_only": true},
			{"key": "applicant_email", "label": "Correo", "type": "text", "read_only": true},
			{"key": "invitation_type_label", "label": "Pide entrar como", "type": "text", "read_only": true},
			{"key": "academic_unit_name", "label": "Unidad", "type": "text", "read_only": true},
			{"key": "requested_at", "label": "Fecha", "type": "datetime", "read_only": true},
			{"key": "status", "label": "Estado", "type": "select", "read_only": true, "options": [
				{"value": "pending", "label": "Pendiente"},
				{"value": "approved", "label": "Aprobada"},
				{"value": "rejected", "label": "Rechazada"}
			]}
		],
		"texts": {"loading": "Cargando la solicitud…", "forbidden": "No puedes ver esta solicitud",
			"not_found": "La solicitud ya no existe"}
	}`)
}

// TestJoinRequestActions fija las tres acciones enteras, con ids distintos; en
// cada una de aprobar casan el id, el tipo que la enseña y su permiso.
func TestJoinRequestActions(t *testing.T) {
	const resolved = `{"code": "JOIN_REQUEST_NOT_PENDING", "message": "Esta solicitud ya se resolvió: vuelve a la lista"},
		{"code": "JOIN_REQUEST_NOT_FOUND", "message": "La solicitud ya no existe"}`
	approve := func(kind, order, as string) string {
		return `{"id": "approve-` + kind + `", "scope": "form-action", "label": "Aprobar",
			"permission": "academic.join_request_approvals.school.` + kind + `",
			"condition": "edit-only", "style": "outlined", "order": ` + order + `,
			"request": {"method": "POST", "path": "/{id}/approve"},
			"visible_when": {"field": "invitation_type", "equals": "` + kind + `"},
			"confirm": {"title": "¿Aprobar esta solicitud?",
				"message": "Entrará a tu escuela como ` + as + `, en la unidad de la solicitud.",
				"confirm_label": "Aprobar", "cancel_label": "Cancelar", "destructive": false},
			"done_notice": "Solicitud aprobada",
			"errors": [` + resolved + `,
				{"code": "UNIT_NOT_FOUND", "message": "La unidad de esta solicitud ya no está en tu escuela: recházala y crea otra invitación"},
				{"code": "APPROVAL_FORBIDDEN", "message": "No puedes aprobar esta solicitud"},
				{"code": "INVITATION_TYPE_NOT_CONFIGURED", "message": "Tu escuela no tiene configurado este tipo de invitación"}]}`
	}
	slot := decodeSlotKeys(t, screenByKey(t, "join-request-form"))
	expectJSON(t, "actions_added", slot["actions_added"], `[`+
		approve("teacher", "20", "docente")+`,`+approve("student", "21", "estudiante")+`,
		{"id": "reject", "scope": "form-action", "label": "Rechazar",
			"permission": "academic.join_requests.reject", "condition": "edit-only", "style": "outlined", "order": 30,
			"request": {"method": "POST", "path": "/{id}/reject"},
			"visible_when": {"field": "status", "equals": "pending"},
			"confirm": {"title": "¿Rechazar esta solicitud?",
				"message": "No entrará a tu escuela. Podrá volver a pedirlo con un código.",
				"confirm_label": "Rechazar", "cancel_label": "Cancelar", "destructive": true},
			"done_notice": "Solicitud rechazada", "errors": [`+resolved+`]}
	]`)
}
