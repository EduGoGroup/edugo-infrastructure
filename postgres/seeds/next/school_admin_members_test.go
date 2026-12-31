package next

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/EduGoGroup/edugo-infrastructure/postgres/entities"
)

// schoolAdminMemberPermissionKeys lista el permiso que estrena la HU-04.5: el
// `.read` ya venía con las sesiones (HU-04.4). Se comparte con
// TestContractPermissionKeys (next_contract_test.go).
var schoolAdminMemberPermissionKeys = []string{"academic.memberships.update"}

// decodeSlotKeys devuelve el slot_data de una pantalla como mapa, para afirmar
// también las claves que no debe llevar.
func decodeSlotKeys(t *testing.T, s entities.ScreenInstance) map[string]any {
	t.Helper()
	var slot map[string]any
	if err := json.Unmarshal(s.SlotData, &slot); err != nil {
		t.Fatalf("%s slot_data: %v", s.ScreenKey, err)
	}
	return slot
}

// TestSchoolAdminMembersContract afirma el recurso `memberships` en el menú
// tras las materias, el permiso `.update` solo en el directivo, los dos
// resource_screens y el atajo `open-memberships` del panel (HU-04.5).
func TestSchoolAdminMembersContract(t *testing.T) {
	c := BuildContract()
	if err := Validate(c, BuildWorld()); err != nil {
		t.Fatalf("Validate() = %v", err)
	}

	resources := map[string]entities.Resource{}
	for _, r := range c.Resources {
		resources[r.Key] = r
	}
	members, ok := resources[ResourceMembershipsKey]
	if !ok || members.ID.String() != ResourceMembershipsID || members.DisplayName != "Miembros" ||
		members.ParentID == nil || *members.ParentID != resources[ResourceAcademicKey].ID ||
		!members.IsMenuVisible || members.Scope != "school" || !members.IsActive {
		t.Errorf("memberships resource = %+v (ok=%v)", members, ok)
	}
	if resources[ResourceSubjectsKey].SortOrder >= members.SortOrder ||
		members.SortOrder >= resources[ResourceAnnouncementsKey].SortOrder {
		t.Errorf("menu order must be subjects (%d) < memberships (%d) < announcements (%d)",
			resources[ResourceSubjectsKey].SortOrder, members.SortOrder, resources[ResourceAnnouncementsKey].SortOrder)
	}

	var update *entities.Permission
	for i, p := range c.Permissions {
		if p.ResourceID != members.ID {
			continue
		}
		if p.Name != PermMembershipsRead && p.Name != PermMembershipsUpdate {
			t.Errorf("memberships must only carry .read and .update, got %q", p.Name)
		}
		if p.Name == PermMembershipsUpdate {
			update = &c.Permissions[i]
		}
	}
	if update == nil || update.ID.String() != PermMembershipsUpdateID || update.Action != "update" ||
		update.Scope != "school" || !update.IsActive || !update.IsSystem {
		t.Errorf("%s = %+v", PermMembershipsUpdate, update)
	}
	var grants int
	for _, g := range c.Grants {
		if g.Pattern != PermMembershipsUpdate {
			continue
		}
		grants++
		if g.RoleID.String() != RoleSchoolAdminID || g.Effect != "allow" {
			t.Errorf("unexpected grant %+v", g)
		}
	}
	if grants != 1 {
		t.Errorf("grants of %s = %d, want 1", PermMembershipsUpdate, grants)
	}

	byType := map[string]entities.ResourceScreen{}
	for _, rs := range c.ResourceScreens {
		if rs.ResourceKey == ResourceMembershipsKey {
			byType[rs.ScreenType] = rs
		}
	}
	if len(byType) != 2 ||
		byType["list"].ScreenKey != ScreenMembershipsListKey || !byType["list"].IsDefault ||
		byType["form"].ScreenKey != ScreenMembershipsFormKey || byType["form"].IsDefault {
		t.Errorf("memberships resource_screens = %+v", byType)
	}

	var dash subjectListSlotView
	for _, s := range c.Screens {
		if s.ScreenKey == ScreenSchoolAdminDashboardKey {
			if err := json.Unmarshal(s.SlotData, &dash); err != nil {
				t.Fatalf("dashboard slot_data: %v", err)
			}
		}
	}
	last := dash.ActionsAdded[len(dash.ActionsAdded)-1]
	if last.ID != "open-memberships" || last.Scope != "shortcut" || last.Label != "Miembros" ||
		last.Opens != ScreenMembershipsListKey || last.Permission != PermMembershipsRead {
		t.Errorf("open-memberships shortcut = %+v", last)
	}
}

// TestMembershipsListScreen afirma la tabla limpia: tres columnas, el filtro
// de unidad y ni fichas de estado, ni acciones, ni alta, ni borrado.
func TestMembershipsListScreen(t *testing.T) {
	s := screenByKey(t, ScreenMembershipsListKey)
	if s.ID.String() != ScreenMembershipsListID || s.TemplateID.String() != TemplateListBasicID ||
		s.Scope != "school" || s.RequiredPermission == nil || *s.RequiredPermission != PermMembershipsRead {
		t.Fatalf("memberships-list = %+v", s)
	}
	var slot subjectListSlotView
	if err := json.Unmarshal(s.SlotData, &slot); err != nil {
		t.Fatalf("memberships-list json: %v", err)
	}
	if slot.Rendering != RenderingSDUI || slot.APIPrefix != "academic" || slot.BasePath != MembershipsAPIBasePath ||
		slot.Pagination.PageParam != "page" || slot.Pagination.SizeParam != "limit" || slot.Pagination.Size != 20 ||
		slot.ItemsKey != "memberships" || slot.TotalKey != "total" ||
		!slices.Equal(slot.ActionsRemoved, []string{"create", "delete"}) {
		t.Errorf("memberships-list slot = %+v", slot)
	}
	var columns []string
	for _, col := range slot.Columns {
		columns = append(columns, col.Key)
	}
	if !slices.Equal(columns, []string{"full_name", "display_name", "academic_unit_name"}) {
		t.Errorf("memberships-list columns = %v", columns)
	}
	uf := slot.UnitFilter
	params, _ := uf.OptionsSource["params"].(map[string]any)
	if uf.Param != "academic_unit_id" || uf.Label != "Unidad" || uf.AllLabel != "Toda la escuela" ||
		uf.Permission != PermContextBrowseUnits || uf.OptionsSource["path"] != UnitsAPIBasePath ||
		uf.OptionsSource["items_key"] != "units" || uf.OptionsSource["value_key"] != "id" ||
		uf.OptionsSource["label_key"] != "display_name" || params["is_active"] != "true" ||
		uf.OptionsSource["limit"] != float64(100) || uf.OptionsSource["total_key"] != "total" {
		t.Errorf("memberships-list unit_filter = %+v", uf)
	}
	keys := decodeSlotKeys(t, s)
	for _, forbidden := range []string{"filters", "actions_added", "row_badges", "labels", "form"} {
		if _, exists := keys[forbidden]; exists {
			t.Errorf("memberships-list must not declare %q", forbidden)
		}
	}
}

// TestMembershipsFormScreen afirma los tres campos exactos: nombre y rol en
// `read_only` y la unidad obligatoria. Ni `role_key` ni `is_active`, que el
// `PUT` aceptaría (CA-04.5.rol, caso rojo a).
func TestMembershipsFormScreen(t *testing.T) {
	s := screenByKey(t, ScreenMembershipsFormKey)
	if s.ID.String() != ScreenMembershipsFormID || s.TemplateID.String() != TemplateFormBasicID ||
		s.Scope != "school" || s.RequiredPermission == nil || *s.RequiredPermission != PermMembershipsRead {
		t.Fatalf("memberships-form = %+v", s)
	}
	var slot subjectFormSlotView
	if err := json.Unmarshal(s.SlotData, &slot); err != nil {
		t.Fatalf("memberships-form json: %v", err)
	}
	if slot.Rendering != RenderingSDUI || slot.WriteMode != "direct" ||
		slot.AlwaysSend == nil || len(slot.AlwaysSend) != 0 ||
		slot.APIPrefix != "academic" || slot.BasePath != MembershipsAPIBasePath || slot.ItemPath != "/{id}" ||
		!slices.Equal(slot.ActionsRemoved, []string{"save_new", "delete"}) {
		t.Errorf("memberships-form slot = %+v", slot)
	}
	keys := decodeSlotKeys(t, s)
	if _, exists := keys["actions_added"]; exists {
		t.Error("memberships-form must not declare actions_added")
	}
	fields, _ := keys["fields"].([]any)
	type field struct {
		key, typ           string
		required, readOnly bool
	}
	var got []field
	for _, raw := range fields {
		f, _ := raw.(map[string]any)
		key, _ := f["key"].(string)
		typ, _ := f["type"].(string)
		required, _ := f["required"].(bool)
		readOnly, _ := f["read_only"].(bool)
		got = append(got, field{key, typ, required, readOnly})
	}
	want := []field{
		{"full_name", "text", false, true},
		{"display_name", "text", false, true},
		{"academic_unit_id", "remote_select", true, false},
	}
	if !slices.Equal(got, want) {
		t.Fatalf("memberships-form fields = %+v, want %+v", got, want)
	}
	source := slot.Fields[2].OptionsSource
	params, _ := source["params"].(map[string]any)
	search, _ := source["search"].(map[string]any)
	if len(search) != 2 || search["param"] != "search" || search["min_chars"] != float64(2) ||
		source["selected_label_key"] != "academic_unit_name" {
		t.Errorf("academic_unit_id search = %+v, selected_label_key = %v", search, source["selected_label_key"])
	}
	if source["path"] != UnitsAPIBasePath || source["items_key"] != "units" || source["value_key"] != "id" ||
		source["label_key"] != "display_name" || params["is_active"] != "true" ||
		source["limit"] != float64(20) || source["total_key"] != "total" {
		t.Errorf("academic_unit_id options_source = %+v", source)
	}
	if slot.Texts["loading"] != "Cargando el miembro…" || slot.Texts["forbidden"] != "No puedes editar este miembro" ||
		slot.Texts["not_found"] != "El miembro ya no existe" {
		t.Errorf("memberships-form texts = %v", slot.Texts)
	}
	wantErrors := map[string]string{
		"UNIT_NOT_FOUND":      "Esa unidad ya no está en tu escuela",
		"MEMBERSHIP_IS_YOURS": "Tu propia membresía no se edita aquí",
	}
	if len(slot.Errors) != len(wantErrors) {
		t.Fatalf("memberships-form errors = %+v", slot.Errors)
	}
	for _, e := range slot.Errors {
		if e.Field != "academic_unit_id" || e.Message != wantErrors[e.Code] {
			t.Errorf("memberships-form error = %+v, want message %q", e, wantErrors[e.Code])
		}
	}
}

// TestValidateReadOnly afirma la regla de `read_only` de form_fields.go: vale
// solo, y se rechaza junto a `required` o `create_only` (caso rojo b).
func TestValidateReadOnly(t *testing.T) {
	cases := []struct{ name, field, want string }{
		{"read_only alone passes", `"read_only":true`, ""},
		{"read_only false with required passes", `"read_only":false,"required":true`, ""},
		{"read_only with required false passes", `"read_only":true,"required":false`, ""},
		{"read_only with required is rejected", `"read_only":true,"required":true`, `el campo "name" es read_only`},
		{"read_only with create_only is rejected", `"read_only":true,"create_only":true`, `el campo "name" es read_only`},
		{"non-boolean read_only is rejected", `"read_only":"yes"`, "fields no es una lista de campos"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			raw := `{"rendering":"sdui","api_base_path":"/api/v1/memberships","write_mode":"direct","always_send":[],` +
				`"fields":[{"key":"name","type":"text",` + tc.field + `}]}`
			err := validateSlotDataForTemplate("p", TemplateFormBasicName, json.RawMessage(raw))
			switch {
			case tc.want == "" && err != nil:
				t.Fatalf("validateSlotDataForTemplate() = %v, want nil", err)
			case tc.want != "" && (err == nil || !strings.Contains(err.Error(), tc.want)):
				t.Fatalf("validateSlotDataForTemplate() = %v, want it to contain %q", err, tc.want)
			}
		})
	}
}

func screenByKey(t *testing.T, key string) entities.ScreenInstance {
	t.Helper()
	for _, s := range BuildContract().Screens {
		if s.ScreenKey == key {
			return s
		}
	}
	t.Fatalf("screen %q not found", key)
	return entities.ScreenInstance{}
}
