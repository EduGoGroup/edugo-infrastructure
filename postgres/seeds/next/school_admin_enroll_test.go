package next

import (
	"encoding/json"
	"reflect"
	"slices"
	"testing"

	"github.com/EduGoGroup/edugo-infrastructure/postgres/entities"
)

// slotAction es lo que estas pruebas miran de una acción añadida.
type slotAction struct {
	ID         string            `json:"id"`
	Scope      string            `json:"scope"`
	Label      string            `json:"label"`
	Permission string            `json:"permission"`
	Condition  string            `json:"condition"`
	Opens      string            `json:"opens"`
	Params     map[string]string `json:"params"`
}

func addedActions(t *testing.T, s entities.ScreenInstance) []slotAction {
	t.Helper()
	var slot struct {
		ActionsAdded []slotAction `json:"actions_added"`
	}
	if err := json.Unmarshal(s.SlotData, &slot); err != nil {
		t.Fatalf("%s slot_data: %v", s.ScreenKey, err)
	}
	return slot.ActionsAdded
}

// TestSchoolAdminEnrollContract afirma el permiso `.enroll` en las sesiones,
// su grant solo en el directivo, la acción «Alumnos» con el permiso de lectura
// (caso rojo d: con `.enroll`, quien solo lee no vería el roster) y que las dos
// pantallas no llevan `resource_screens` (HU-04.6).
func TestSchoolAdminEnrollContract(t *testing.T) {
	c := BuildContract()
	if err := Validate(c, BuildWorld()); err != nil {
		t.Fatalf("Validate() = %v", err)
	}

	var enroll *entities.Permission
	for i, p := range c.Permissions {
		if p.Name == PermSubjectOfferingsEnroll {
			enroll = &c.Permissions[i]
		}
	}
	if enroll == nil || enroll.ID.String() != PermSubjectOfferingsEnrollID || enroll.Action != "enroll" ||
		enroll.ResourceID.String() != ResourceSubjectOfferingsID ||
		enroll.Scope != "school" || !enroll.IsActive || !enroll.IsSystem {
		t.Errorf("%s = %+v", PermSubjectOfferingsEnroll, enroll)
	}

	var grants int
	for _, g := range c.Grants {
		if g.Pattern != PermSubjectOfferingsEnroll {
			continue
		}
		grants++
		if g.RoleID.String() != RoleSchoolAdminID || g.Effect != "allow" {
			t.Errorf("unexpected grant %+v", g)
		}
	}
	if grants != 1 {
		t.Errorf("grants of %s = %d, want 1", PermSubjectOfferingsEnroll, grants)
	}

	want := slotAction{
		ID: "roster", Scope: "row", Label: "Alumnos", Permission: PermMembershipsRead, Condition: "always",
		Opens:  ScreenOfferingRosterListKey,
		Params: map[string]string{"offering_id": "id", "academic_unit_id": "academic_unit_id"},
	}
	added := addedActions(t, screenByKey(t, ScreenSubjectOfferingsListKey))
	i := slices.IndexFunc(added, func(a slotAction) bool { return a.ID == want.ID })
	if i < 0 || !reflect.DeepEqual(added[i], want) {
		t.Errorf("subject-offerings-list actions_added = %+v, want %+v", added, want)
	}

	for _, rs := range c.ResourceScreens {
		if rs.ScreenKey == ScreenOfferingRosterListKey || rs.ScreenKey == ScreenOfferingEnrollFormKey {
			t.Errorf("%s must not be in resource_screens: %+v", rs.ScreenKey, rs)
		}
	}
}

// TestOfferingRosterListScreen afirma la lista de alumnos: la ruta con la
// sesión, sin paginar, dos columnas y solo «Nuevo», con `.enroll`.
func TestOfferingRosterListScreen(t *testing.T) {
	s := screenByKey(t, ScreenOfferingRosterListKey)
	if s.ID.String() != ScreenOfferingRosterListID || s.TemplateID.String() != TemplateListBasicID ||
		s.Scope != "school" || s.RequiredPermission == nil || *s.RequiredPermission != PermMembershipsRead {
		t.Fatalf("offering-roster-list = %+v", s)
	}
	slot := decodeSlotKeys(t, s)
	for key, want := range map[string]any{
		"rendering": RenderingSDUI, "form": ScreenOfferingEnrollFormKey, "parent_param": "offering_id",
		"api_prefix": "academic", "api_base_path": "/api/v1/subject-offerings/{offering_id}/enrollments",
		"pagination": "none", "items_key": "memberships", "total_key": "total",
		"actions_removed": []any{"create", "edit", "delete"},
		"columns": []any{
			map[string]any{"key": "full_name", "label": "Alumno"},
			map[string]any{"key": "is_active", "label": "Estado",
				"labels": map[string]any{"true": "Activo", "false": "Dado de baja"}},
		},
	} {
		if !reflect.DeepEqual(slot[key], want) {
			t.Errorf("offering-roster-list %s = %v, want %v", key, slot[key], want)
		}
	}
	want := []slotAction{{
		ID: "create", Scope: "header", Label: "Nuevo", Permission: PermSubjectOfferingsEnroll, Condition: "always",
	}}
	if got := addedActions(t, s); !reflect.DeepEqual(got, want) {
		t.Errorf("offering-roster-list actions_added = %+v, want %+v", got, want)
	}
}

// TestOfferingEnrollFormScreen afirma el formulario de solo alta: su único
// campo entero (caso rojo: sin `role_key` la lista ofrecería docentes), los
// textos y códigos, y las cinco claves de `create_outcome`.
func TestOfferingEnrollFormScreen(t *testing.T) {
	s := screenByKey(t, ScreenOfferingEnrollFormKey)
	if s.ID.String() != ScreenOfferingEnrollFormID || s.TemplateID.String() != TemplateFormBasicID ||
		s.Scope != "school" || s.RequiredPermission == nil || *s.RequiredPermission != PermSubjectOfferingsEnroll {
		t.Fatalf("offering-enroll-form = %+v", s)
	}
	slot := decodeSlotKeys(t, s)
	for key, want := range map[string]any{
		"rendering": RenderingSDUI, "write_mode": "direct", "always_send": []any{}, "item_path": "/{id}",
		"api_prefix": "academic", "api_base_path": "/api/v1/subject-offerings/{offering_id}/enroll",
		"actions_removed": []any{"save_new", "save", "delete"},
		"fields": []any{map[string]any{
			"key": "student_membership_ids", "label": "Alumno", "type": "remote_select",
			"required": true, "as_list": true,
			"options_source": map[string]any{
				"api_prefix": "academic", "path": MembershipsByRoleAPIPath, "items_key": "memberships",
				"value_key": "id", "label_key": "full_name",
				"params":      map[string]any{"role_key": "student", "is_active": "true"},
				"params_from": map[string]any{"academic_unit_id": "academic_unit_id"},
				"limit":       float64(100), "total_key": "total",
				"empty_label": "No hay alumnos activos en la unidad de esta sesión",
			},
		}},
		"texts": map[string]any{
			"loading": "Cargando…", "forbidden": "No puedes inscribir en esta sesión",
			"not_found": "La sesión ya no existe",
		},
		"errors": []any{
			map[string]any{"code": "OFFERING_HAS_NO_TEACHER",
				"message": "Esta sesión no tiene docente: asígnale uno antes de inscribir"},
			map[string]any{"code": "OFFERING_INACTIVE", "message": "Esta sesión está inactiva"},
			map[string]any{"code": "SUBJECT_OFFERING_INVALID_INPUT", "field": "student_membership_ids",
				"message": "Ese alumno no es de tu escuela"},
		},
		"create_outcome": map[string]any{
			"rejected_key": "rejected", "done_key": "enrolled",
			"rejected_message": "Ya cursa esta materia en otra sesión de este período",
			"done_notice":      "Alumno inscrito",
			"noop_notice":      "Ya estaba inscrito en esta sesión",
		},
	} {
		if !reflect.DeepEqual(slot[key], want) {
			t.Errorf("offering-enroll-form %s = %v, want %v", key, slot[key], want)
		}
	}
	want := []slotAction{{
		ID: "save_new", Scope: "form-submit", Label: "Inscribir",
		Permission: PermSubjectOfferingsEnroll, Condition: "create-only",
	}}
	if got := addedActions(t, s); !reflect.DeepEqual(got, want) {
		t.Errorf("offering-enroll-form actions_added = %+v, want %+v", got, want)
	}
}
