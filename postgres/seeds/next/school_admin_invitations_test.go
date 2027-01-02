package next

import (
	"encoding/json"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/EduGoGroup/edugo-infrastructure/postgres/entities"
)

// TestInvitationScreensContract fija las dos pantallas con su plantilla y su
// permiso, sus `resource_screens`, y que la ficha no reparte nada más: ningún
// permiso ni grant nuevo y el panel del directivo con sus cinco atajos.
func TestInvitationScreensContract(t *testing.T) {
	c := BuildContract()
	if err := Validate(c, BuildWorld()); err != nil {
		t.Fatalf("Validate() = %v", err)
	}
	for _, want := range []struct{ key, id, template string }{
		{"invitations-list", "5eed0006-0000-0000-0000-000000000032", TemplateListBasicID},
		{"invitation-form", "5eed0006-0000-0000-0000-000000000033", TemplateFormBasicID},
	} {
		s := screenByKey(t, want.key)
		if s.ID.String() != want.id || s.TemplateID.String() != want.template || s.Scope != "school" ||
			!s.IsActive || s.RequiredPermission == nil || *s.RequiredPermission != "academic.invitations.read" {
			t.Errorf("%s = %+v", want.key, s)
		}
	}

	byType := map[string]entities.ResourceScreen{}
	for _, rs := range c.ResourceScreens {
		if rs.ResourceKey == ResourceInvitationsKey {
			byType[rs.ScreenType] = rs
		}
	}
	list, form := byType["list"], byType["form"]
	if len(byType) != 2 ||
		list.ID.String() != "5eed0007-0000-0000-0000-000000000029" || list.ScreenKey != "invitations-list" || !list.IsDefault ||
		form.ID.String() != "5eed0007-0000-0000-0000-000000000030" || form.ScreenKey != "invitation-form" || form.IsDefault {
		t.Errorf("invitations resource_screens = %+v", byType)
	}

	// Eran 45/51 con esta historia; los otros 21 y 21 son de la AR-06.3, la AR-06.7, la AR-06.8, la AR-06.10, la AR-06.13b y la AR-06.14.
	if len(c.Permissions) != 66 || len(c.Grants) != 72 {
		t.Errorf("permissions/grants = %d/%d, want 66/72: this story adds none (the last 21 and 21 are from AR-06.3, AR-06.7, AR-06.8, AR-06.10, AR-06.13b and AR-06.14)", len(c.Permissions), len(c.Grants))
	}
	for _, g := range c.Grants {
		if strings.HasPrefix(g.Pattern, "academic.invitations.") && g.RoleID.String() != RoleSchoolAdminID {
			t.Errorf("role %s gained %q", g.RoleID, g.Pattern)
		}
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
	if len(shortcuts) != 5 || slices.Contains(shortcuts, "invitations-list") {
		t.Errorf("dashboard shortcuts = %v, want the five of before", shortcuts)
	}
}

// TestInvitationsListScreen fija la lista entera: sin paginar, sin editar ni
// borrar, y las siete columnas con el tipo por delante y el estado sin «Activa».
func TestInvitationsListScreen(t *testing.T) {
	expectSlot(t, "invitations-list", `{
		"rendering": "sdui", "title": "Invitaciones", "page_title": "Invitaciones",
		"api_prefix": "academic", "api_base_path": "/api/v1/schools/invitations",
		"pagination": "none", "items_key": "invitations",
		"empty_state_title": "Sin invitaciones",
		"empty_state_description": "Todavía no hay invitaciones en la escuela.",
		"actions_removed": ["edit", "delete"],
		"columns": [
			{"key": "invitation_type_label", "label": "Tipo"},
			{"key": "academic_unit_name", "label": "Unidad"},
			{"key": "label", "label": "Etiqueta"},
			{"key": "expires_at", "label": "Caduca"},
			{"key": "uses_count", "label": "Usos"},
			{"key": "max_uses", "label": "Usos permitidos"},
			{"key": "is_active", "label": "Estado", "labels": {"true": "Sin revocar", "false": "Revocada"}}
		]
	}`)
}

// TestInvitationFormScreen fija la configuración, los ocho campos con sus
// marcas («Tipo» con dos opciones exactas), los textos, los errores y «Revocar».
// El rótulo de `is_active` es fijo: vale con el interruptor encendido y apagado.
func TestInvitationFormScreen(t *testing.T) {
	slot := decodeSlotKeys(t, screenByKey(t, "invitation-form"))
	expectJSON(t, "actions_added", slot["actions_added"], `[{
		"id": "revoke", "scope": "form-action", "label": "Revocar",
		"permission": "academic.invitations.revoke", "condition": "edit-only", "style": "outlined", "order": 20,
		"request": {"method": "POST", "path": "/{id}/revoke"},
		"visible_when": {"field": "is_active", "equals": true},
		"confirm": {"title": "¿Revocar esta invitación?",
			"message": "Nadie más podrá usar su código. Las solicitudes que ya llegaron siguen pendientes.",
			"confirm_label": "Revocar", "cancel_label": "Cancelar", "destructive": true},
		"done_notice": "Invitación revocada",
		"errors": [{"code": "INVITATION_NOT_FOUND", "message": "La invitación ya no existe"}]
	}]`)
	expectJSON(t, "fields", slot["fields"], `[
		{"key": "code", "label": "Código", "type": "text", "read_only": true, "edit_only": true, "copyable": true},
		{"key": "invitation_type", "label": "Tipo", "type": "select", "required": true, "create_only": true,
			"options": [{"value": "teacher", "label": "Profesor"}, {"value": "student", "label": "Estudiante"}]},
		{"key": "academic_unit_id", "label": "Unidad", "type": "remote_select", "required": true, "create_only": true,
			"options_source": {"api_prefix": "academic", "path": "/api/v1/units", "items_key": "units", "value_key": "id",
				"label_key": "display_name", "params": {"is_active": "true"}, "limit": 100, "total_key": "total"}},
		{"key": "label", "label": "Etiqueta", "type": "text", "create_only": true},
		{"key": "expires_at", "label": "Caduca", "type": "datetime", "create_only": true},
		{"key": "max_uses", "label": "Usos permitidos (vacío: sin límite)", "type": "number", "integer": true, "min": 1, "create_only": true},
		{"key": "uses_count", "label": "Usos gastados", "type": "number", "integer": true, "read_only": true, "edit_only": true},
		{"key": "is_active", "label": "Estado (apagado: revocada)", "type": "toggle", "read_only": true, "edit_only": true}
	]`)
	expectJSON(t, "errors", slot["errors"], `[
		{"code": "UNIT_NOT_FOUND", "field": "academic_unit_id", "message": "Esa unidad ya no está en tu escuela"},
		{"code": "INVITATION_EXPIRY_IN_PAST", "field": "expires_at", "message": "La caducidad tiene que ser posterior a ahora"},
		{"code": "INVITATION_MAX_USES_INVALID", "field": "max_uses", "message": "Pon 1 o más, o déjalo vacío"},
		{"code": "INVALID_ROLE", "field": "invitation_type", "message": "Tipo no permitido"}
	]`)
	for _, key := range []string{"actions_added", "fields", "errors"} {
		delete(slot, key)
	}
	expectJSON(t, "the rest", slot, `{
		"rendering": "sdui", "title": "Nueva invitación", "page_title": "Invitación", "edit_title": "Invitación",
		"write_mode": "direct", "always_send": [], "after_create": "open_item",
		"api_prefix": "academic", "api_base_path": "/api/v1/schools/invitations", "item_path": "/{id}",
		"actions_removed": ["save", "delete"],
		"texts": {"loading": "Cargando la invitación…", "forbidden": "No puedes ver esta invitación",
			"not_found": "La invitación ya no existe"}
	}`)
}

// expectSlot exige que el slot_data de una pantalla sea want, clave a clave.
func expectSlot(t *testing.T, key, want string) {
	t.Helper()
	expectJSON(t, key, decodeSlotKeys(t, screenByKey(t, key)), want)
}

func expectJSON(t *testing.T, name string, got any, want string) {
	t.Helper()
	var wanted any
	if err := json.Unmarshal([]byte(want), &wanted); err != nil {
		t.Fatalf("%s: the expected JSON is broken: %v", name, err)
	}
	if !reflect.DeepEqual(got, wanted) {
		raw, _ := json.MarshalIndent(got, "", "  ")
		t.Errorf("%s = %s\nwant %s", name, raw, want)
	}
}
