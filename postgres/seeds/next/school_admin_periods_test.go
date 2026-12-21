package next

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/EduGoGroup/edugo-infrastructure/postgres/entities"
)

// schoolAdminPeriodPermissionKeys lista los cuatro permisos de períodos del
// directivo (HU-04.3). Se comparte con TestContractPermissionKeys (next_test.go)
// para mantener ese fichero bajo las 600 líneas.
var schoolAdminPeriodPermissionKeys = []string{
	"academic.periods.activate",
	"academic.periods.create",
	"academic.periods.read",
	"academic.periods.update",
}

// TestSchoolAdminPeriodsContract afirma los cuatro permisos y cuatro grants de
// períodos (solo del directivo, sin `.delete`), el recurso `periods` bajo
// `academic` entre `units` y `announcements`, las dos pantallas con su
// `slot_data` válido y `actions_removed`, sus `resource_screens` y el atajo
// `open-periods` del panel (HU-04.3).
func TestSchoolAdminPeriodsContract(t *testing.T) {
	c := BuildContract()
	if err := Validate(c, BuildWorld()); err != nil {
		t.Fatalf("Validate() = %v", err)
	}

	resourcesByKey := map[string]entities.Resource{}
	for _, r := range c.Resources {
		resourcesByKey[r.Key] = r
	}
	academic, ok := resourcesByKey[ResourceAcademicKey]
	if !ok {
		t.Fatal("missing resource academic")
	}
	units, ok := resourcesByKey[ResourceUnitsKey]
	if !ok {
		t.Fatal("missing resource units")
	}
	announcements, ok := resourcesByKey[ResourceAnnouncementsKey]
	if !ok {
		t.Fatal("missing resource announcements")
	}
	periods, ok := resourcesByKey[ResourcePeriodsKey]
	if !ok {
		t.Fatalf("missing resource %q", ResourcePeriodsKey)
	}
	if periods.ID.String() != ResourcePeriodsID || periods.DisplayName != "Períodos" ||
		periods.Icon == nil || *periods.Icon != "calendar-range" ||
		periods.ParentID == nil || *periods.ParentID != academic.ID ||
		!periods.IsMenuVisible || periods.Scope != "school" || !periods.IsActive {
		t.Errorf("periods resource = %+v", periods)
	}
	if units.SortOrder >= periods.SortOrder || periods.SortOrder >= announcements.SortOrder {
		t.Errorf("menu order under academic must be units (%d) < periods (%d) < announcements (%d)",
			units.SortOrder, periods.SortOrder, announcements.SortOrder)
	}

	permsByName := map[string]entities.Permission{}
	for _, p := range c.Permissions {
		permsByName[p.Name] = p
	}
	for _, key := range schoolAdminPeriodPermissionKeys {
		p, ok := permsByName[key]
		if !ok {
			t.Fatalf("missing permission %q", key)
		}
		if p.ResourceID != periods.ID || p.Scope != "school" || !p.IsActive || !p.IsSystem {
			t.Errorf("permission %q = %+v", key, p)
		}
	}
	if _, hasDelete := permsByName["academic.periods.delete"]; hasDelete {
		t.Errorf("contract must not seed academic.periods.delete")
	}

	roleByID := map[string]string{}
	for _, r := range c.Roles {
		roleByID[r.ID.String()] = r.Name
	}
	var adminPeriodGrants []string
	for _, g := range c.Grants {
		if !strings.HasPrefix(g.Pattern, "academic.periods.") {
			continue
		}
		if roleByID[g.RoleID.String()] != RoleSchoolAdmin {
			t.Errorf("role %q must not receive period grant %q", roleByID[g.RoleID.String()], g.Pattern)
		}
		if g.Effect != "allow" {
			t.Errorf("period grant %q has effect %q", g.Pattern, g.Effect)
		}
		adminPeriodGrants = append(adminPeriodGrants, g.Pattern)
	}
	slices.Sort(adminPeriodGrants)
	if !slices.Equal(adminPeriodGrants, schoolAdminPeriodPermissionKeys) {
		t.Errorf("school_admin period grants = %v, want %v", adminPeriodGrants, schoolAdminPeriodPermissionKeys)
	}

	screensByKey := map[string]entities.ScreenInstance{}
	for _, s := range c.Screens {
		screensByKey[s.ScreenKey] = s
	}

	assertPeriodsListScreen(t, screensByKey[ScreenPeriodsListKey])
	assertPeriodFormScreen(t, screensByKey[ScreenPeriodFormKey])

	var foundListRS, foundFormRS bool
	for _, rs := range c.ResourceScreens {
		if rs.ResourceKey == ResourcePeriodsKey && rs.ScreenKey == ScreenPeriodsListKey {
			foundListRS = true
			if rs.ScreenType != "list" || !rs.IsDefault || !rs.IsActive {
				t.Errorf("periods-list resource_screen = %+v", rs)
			}
		}
		if rs.ResourceKey == ResourcePeriodsKey && rs.ScreenKey == ScreenPeriodFormKey {
			foundFormRS = true
			if rs.ScreenType != "form" || rs.IsDefault || !rs.IsActive {
				t.Errorf("period-form resource_screen = %+v", rs)
			}
		}
	}
	if !foundListRS || !foundFormRS {
		t.Errorf("resource_screens: list=%v form=%v", foundListRS, foundFormRS)
	}

	dashScreen, ok := screensByKey[ScreenSchoolAdminDashboardKey]
	if !ok {
		t.Fatalf("missing screen %q", ScreenSchoolAdminDashboardKey)
	}
	var dashSlot struct {
		ActionsAdded []struct {
			ID         string `json:"id"`
			Scope      string `json:"scope"`
			Label      string `json:"label"`
			Opens      string `json:"opens"`
			Permission string `json:"permission"`
		} `json:"actions_added"`
	}
	if err := json.Unmarshal(dashScreen.SlotData, &dashSlot); err != nil {
		t.Fatalf("dashboard slot_data: %v", err)
	}
	var foundShortcut bool
	for _, a := range dashSlot.ActionsAdded {
		if a.ID == "open-periods" && a.Scope == "shortcut" && a.Label == "Períodos" &&
			a.Opens == ScreenPeriodsListKey && a.Permission == PermPeriodsRead {
			foundShortcut = true
		}
	}
	if !foundShortcut {
		t.Errorf("dashboard missing open-periods shortcut, got %+v", dashSlot.ActionsAdded)
	}
}

func assertPeriodsListScreen(t *testing.T, s entities.ScreenInstance) {
	t.Helper()
	if s.ScreenKey != ScreenPeriodsListKey || s.ID.String() != ScreenPeriodsListID ||
		s.TemplateID.String() != TemplateListBasicID || s.Scope != "school" ||
		s.RequiredPermission == nil || *s.RequiredPermission != PermPeriodsRead {
		t.Fatalf("periods-list = %+v", s)
	}
	if err := validateSlotDataForTemplate(s.ScreenKey, "list-basic-v1", s.SlotData); err != nil {
		t.Errorf("periods-list slot_data invalid: %v", err)
	}
	var slot struct {
		Rendering      string   `json:"rendering"`
		APIPrefix      string   `json:"api_prefix"`
		BasePath       string   `json:"api_base_path"`
		Pagination     string   `json:"pagination"`
		ItemsKey       string   `json:"items_key"`
		TotalKey       string   `json:"total_key"`
		EmptyTitle     string   `json:"empty_state_title"`
		ActionsRemoved []string `json:"actions_removed"`
		Columns        []struct {
			Key    string            `json:"key"`
			Label  string            `json:"label"`
			Labels map[string]string `json:"labels"`
		} `json:"columns"`
	}
	if err := json.Unmarshal(s.SlotData, &slot); err != nil {
		t.Fatalf("periods-list json: %v", err)
	}
	if slot.Rendering != RenderingSDUI || slot.APIPrefix != "academic" ||
		slot.BasePath != PeriodsAPIBasePath || slot.Pagination != "none" ||
		slot.ItemsKey != "periods" || slot.TotalKey != "" ||
		slot.EmptyTitle != "Sin períodos" || !slices.Equal(slot.ActionsRemoved, []string{"delete"}) {
		t.Errorf("periods-list slot = %+v", slot)
	}
	wantColKeys := []string{"name", "type", "academic_year", "start_date", "end_date", "academic_unit_name", "is_active"}
	if len(slot.Columns) != len(wantColKeys) {
		t.Fatalf("periods-list columns len = %d, want %d (%+v)", len(slot.Columns), len(wantColKeys), slot.Columns)
	}
	for i, key := range wantColKeys {
		if slot.Columns[i].Key != key {
			t.Errorf("periods-list column[%d].key = %q, want %q", i, slot.Columns[i].Key, key)
		}
	}
	if len(slot.Columns[1].Labels) != 4 || slot.Columns[1].Labels["quarter"] != "Cuatrimestre" {
		t.Errorf("periods-list type labels = %v", slot.Columns[1].Labels)
	}
	if slot.Columns[6].Labels["true"] != "Activo" || slot.Columns[6].Labels["false"] != "—" {
		t.Errorf("periods-list is_active labels = %v", slot.Columns[6].Labels)
	}
}

func assertPeriodFormScreen(t *testing.T, s entities.ScreenInstance) {
	t.Helper()
	if s.ScreenKey != ScreenPeriodFormKey || s.ID.String() != ScreenPeriodFormID ||
		s.TemplateID.String() != TemplateFormBasicID || s.Scope != "school" ||
		s.RequiredPermission == nil || *s.RequiredPermission != PermPeriodsRead {
		t.Fatalf("period-form = %+v", s)
	}
	if err := validateSlotDataForTemplate(s.ScreenKey, TemplateFormBasicName, s.SlotData); err != nil {
		t.Errorf("period-form slot_data invalid: %v", err)
	}
	var slot struct {
		Rendering      string   `json:"rendering"`
		WriteMode      string   `json:"write_mode"`
		APIPrefix      string   `json:"api_prefix"`
		BasePath       string   `json:"api_base_path"`
		ItemPath       string   `json:"item_path"`
		ActionsRemoved []string `json:"actions_removed"`
		Fields         []struct {
			Key           string         `json:"key"`
			Type          string         `json:"type"`
			Required      bool           `json:"required"`
			CreateOnly    *bool          `json:"create_only"`
			Integer       bool           `json:"integer"`
			Min           *float64       `json:"min"`
			Max           *float64       `json:"max"`
			Options       []any          `json:"options"`
			OptionsSource map[string]any `json:"options_source"`
		} `json:"fields"`
		Texts  map[string]string `json:"texts"`
		Errors []struct {
			Code    string `json:"code"`
			Field   string `json:"field"`
			Message string `json:"message"`
		} `json:"errors"`
		ActionsAdded []struct {
			ID         string `json:"id"`
			Scope      string `json:"scope"`
			Label      string `json:"label"`
			Permission string `json:"permission"`
			Condition  string `json:"condition"`
			DoneNotice string `json:"done_notice"`
			Request    struct {
				Method string `json:"method"`
				Path   string `json:"path"`
			} `json:"request"`
			VisibleWhen struct {
				Field  string `json:"field"`
				Equals any    `json:"equals"`
			} `json:"visible_when"`
			Confirm struct {
				Title        string `json:"title"`
				Message      string `json:"message"`
				ConfirmLabel string `json:"confirm_label"`
				CancelLabel  string `json:"cancel_label"`
				Destructive  bool   `json:"destructive"`
			} `json:"confirm"`
			Errors []struct {
				Code    string `json:"code"`
				Message string `json:"message"`
			} `json:"errors"`
		} `json:"actions_added"`
	}
	if err := json.Unmarshal(s.SlotData, &slot); err != nil {
		t.Fatalf("period-form json: %v", err)
	}
	if slot.Rendering != RenderingSDUI || slot.WriteMode != "direct" ||
		slot.APIPrefix != "academic" || slot.BasePath != PeriodsAPIBasePath ||
		slot.ItemPath != "/{id}" || !slices.Equal(slot.ActionsRemoved, []string{"delete"}) {
		t.Errorf("period-form slot = %+v", slot)
	}
	wantFields := []struct{ key, typ string }{
		{"academic_unit_id", "remote_select"},
		{"name", "text"},
		{"type", "select"},
		{"academic_year", "number"},
		{"start_date", "date"},
		{"end_date", "date"},
	}
	if len(slot.Fields) != len(wantFields) {
		t.Fatalf("period-form fields len = %d, want %d", len(slot.Fields), len(wantFields))
	}
	fieldKeys := map[string]bool{}
	for i, wf := range wantFields {
		f := slot.Fields[i]
		fieldKeys[f.Key] = true
		if f.Key != wf.key || f.Type != wf.typ || !f.Required {
			t.Errorf("field[%d] = %+v, want key=%s type=%s required=true", i, f, wf.key, wf.typ)
		}
	}
	unitField := slot.Fields[0]
	if unitField.CreateOnly == nil || !*unitField.CreateOnly {
		t.Errorf("academic_unit_id create_only = %v, want true", unitField.CreateOnly)
	}
	preselect, _ := unitField.OptionsSource["preselect"].(map[string]any)
	params, _ := unitField.OptionsSource["params"].(map[string]any)
	if preselect["missing"] != "parent_unit_id" || params["is_active"] != "true" ||
		unitField.OptionsSource["limit"] != float64(100) || unitField.OptionsSource["total_key"] != "total" {
		t.Errorf("academic_unit_id options_source = %+v", unitField.OptionsSource)
	}
	if len(slot.Fields[2].Options) != 4 {
		t.Errorf("type options len = %d, want 4", len(slot.Fields[2].Options))
	}
	yearField := slot.Fields[3]
	if !yearField.Integer || yearField.Min == nil || *yearField.Min != 1900 || yearField.Max == nil || *yearField.Max != 2100 {
		t.Errorf("academic_year = %+v, want integer min=1900 max=2100", yearField)
	}
	if len(slot.Texts) != 3 || slot.Texts["loading"] != "Cargando el período…" ||
		slot.Texts["forbidden"] != "No puedes editar este período" ||
		slot.Texts["not_found"] != "El período ya no existe" {
		t.Errorf("period-form texts = %v", slot.Texts)
	}
	if _, hasConfirmDelete := slot.Texts["confirm_delete"]; hasConfirmDelete {
		t.Errorf("period-form must not declare confirm_delete")
	}
	wantErrors := map[string]string{
		"INVALID_DATE_RANGE":     "end_date",
		"INVALID_PERIOD_TYPE":    "type",
		"ACADEMIC_UNIT_REQUIRED": "academic_unit_id",
		"UNIT_NOT_FOUND":         "academic_unit_id",
	}
	if len(slot.Errors) != len(wantErrors) {
		t.Fatalf("period-form errors len = %d, want %d", len(slot.Errors), len(wantErrors))
	}
	for _, e := range slot.Errors {
		if wantField, ok := wantErrors[e.Code]; !ok || e.Field != wantField || e.Message == "" || !fieldKeys[e.Field] {
			t.Errorf("period-form error = %+v, want field %q", e, wantField)
		}
	}
	if len(slot.ActionsAdded) != 1 {
		t.Fatalf("period-form actions_added len = %d, want 1", len(slot.ActionsAdded))
	}
	act := slot.ActionsAdded[0]
	if act.ID != "activate" || act.Scope != "form-action" || act.Label != "Activar período" ||
		act.Permission != PermPeriodsActivate || act.Condition != "edit-only" ||
		act.Request.Method != "POST" || act.Request.Path != "/{id}/activate" ||
		act.VisibleWhen.Field != "is_active" || act.VisibleWhen.Equals != false ||
		act.Confirm.Title != "¿Activar este período?" ||
		act.Confirm.Message != "El período que está activo en su unidad deja de estarlo." ||
		act.Confirm.ConfirmLabel != "Activar" || act.Confirm.CancelLabel != "Cancelar" || act.Confirm.Destructive ||
		act.DoneNotice != "Período activado" ||
		len(act.Errors) != 1 || act.Errors[0].Code != "PERIOD_ALREADY_ACTIVE" ||
		act.Errors[0].Message != "Este período ya es el activo" {
		t.Errorf("activate action = %+v", act)
	}
}

// TestValidateActionsRemoved afirma que `Validate` respeta `actions_removed`:
// una pantalla que quita `delete` valida sin `.delete` en el contrato; una que
// no lo quita falla; quitar un id que la plantilla no declara es error.
func TestValidateActionsRemoved(t *testing.T) {
	t.Run("screen removing delete passes without .delete in contract", func(t *testing.T) {
		if err := Validate(BuildContract(), BuildWorld()); err != nil {
			t.Fatalf("Validate() = %v", err)
		}
	})

	for _, screenKey := range []string{ScreenPeriodsListKey, ScreenPeriodFormKey} {
		t.Run(screenKey+" without actions_removed fails for missing .delete", func(t *testing.T) {
			c, w := BuildContract(), BuildWorld()
			var mutated bool
			for i := range c.Screens {
				if c.Screens[i].ScreenKey != screenKey {
					continue
				}
				var slot map[string]any
				if err := json.Unmarshal(c.Screens[i].SlotData, &slot); err != nil {
					t.Fatalf("unmarshal %s: %v", screenKey, err)
				}
				delete(slot, "actions_removed")
				raw, err := json.Marshal(slot)
				if err != nil {
					t.Fatalf("marshal %s: %v", screenKey, err)
				}
				c.Screens[i].SlotData = raw
				mutated = true
				break
			}
			if !mutated {
				t.Fatalf("screen %q not found", screenKey)
			}
			err := Validate(c, w)
			if err == nil || !strings.Contains(err.Error(), "academic.periods.delete") {
				t.Fatalf("Validate() = %v, want error naming academic.periods.delete", err)
			}
			t.Logf("rojo, como debe: %v", err)
		})
	}

	t.Run("removing an id not declared by the template fails", func(t *testing.T) {
		c, w := BuildContract(), BuildWorld()
		for i := range c.Screens {
			if c.Screens[i].ScreenKey == ScreenPeriodFormKey {
				var slot map[string]any
				if err := json.Unmarshal(c.Screens[i].SlotData, &slot); err != nil {
					t.Fatalf("unmarshal: %v", err)
				}
				slot["actions_removed"] = []string{"delete", "archive"}
				raw, err := json.Marshal(slot)
				if err != nil {
					t.Fatalf("marshal: %v", err)
				}
				c.Screens[i].SlotData = raw
				break
			}
		}
		err := Validate(c, w)
		if err == nil || !strings.Contains(err.Error(), "archive") || !strings.Contains(err.Error(), ScreenPeriodFormKey) {
			t.Fatalf("Validate() = %v, want error naming %q and %q", err, ScreenPeriodFormKey, "archive")
		}
		t.Logf("rojo, como debe: %v", err)
	})

	t.Run("removing an id on a template without default_actions fails", func(t *testing.T) {
		c, w := BuildContract(), BuildWorld()
		for i := range c.Screens {
			if c.Screens[i].ScreenKey == ScreenMyMaterialsListKey {
				var slot map[string]any
				if err := json.Unmarshal(c.Screens[i].SlotData, &slot); err != nil {
					t.Fatalf("unmarshal: %v", err)
				}
				slot["actions_removed"] = []string{"delete"}
				raw, err := json.Marshal(slot)
				if err != nil {
					t.Fatalf("marshal: %v", err)
				}
				c.Screens[i].SlotData = raw
				break
			}
		}
		err := Validate(c, w)
		if err == nil || !strings.Contains(err.Error(), "delete") || !strings.Contains(err.Error(), ScreenMyMaterialsListKey) {
			t.Fatalf("Validate() = %v, want error naming %q and %q", err, ScreenMyMaterialsListKey, "delete")
		}
		t.Logf("rojo, como debe: %v", err)
	})
}

// TestValidateCreateOnlyPreselectAndErrors afirma las reglas de `create_only`,
// `preselect` y `errors` en `form_fields.go` (HU-04.3, §3 y caso rojo e).
func TestValidateCreateOnlyPreselectAndErrors(t *testing.T) {
	cases := []struct {
		name string
		raw  string
		want string // vacío: pasa
	}{
		{
			name: "valid create_only and preselect inside remote_select options_source",
			raw: `{"rendering":"sdui","api_base_path":"/api/v1/periods","write_mode":"direct","always_send":[],"fields":[` +
				`{"key":"academic_unit_id","type":"remote_select","create_only":true,"options_source":{` +
				`"api_prefix":"academic","path":"/api/v1/units","value_key":"id","label_key":"display_name",` +
				`"preselect":{"missing":"parent_unit_id"}}},` +
				`{"key":"name","type":"text","create_only":false}],` +
				`"errors":[{"code":"UNIT_NOT_FOUND","field":"academic_unit_id","message":"No existe"}]}`,
		},
		{
			name: "preselect without missing is rejected",
			raw: `{"rendering":"sdui","api_base_path":"/api/v1/periods","write_mode":"direct","always_send":[],"fields":[` +
				`{"key":"academic_unit_id","type":"remote_select","options_source":{` +
				`"api_prefix":"academic","path":"/api/v1/units","value_key":"id","label_key":"display_name","preselect":{}}}]}`,
			want: `pantalla "p": el campo "academic_unit_id" tiene options_source.preselect sin missing`,
		},
		{
			name: "preselect with blank missing is rejected",
			raw: `{"rendering":"sdui","api_base_path":"/api/v1/periods","write_mode":"direct","always_send":[],"fields":[` +
				`{"key":"academic_unit_id","type":"remote_select","options_source":{` +
				`"api_prefix":"academic","path":"/api/v1/units","value_key":"id","label_key":"display_name","preselect":{"missing":"   "}}}]}`,
			want: `pantalla "p": el campo "academic_unit_id" tiene options_source.preselect sin missing`,
		},
		{
			name: "preselect with unknown key is rejected",
			raw: `{"rendering":"sdui","api_base_path":"/api/v1/periods","write_mode":"direct","always_send":[],"fields":[` +
				`{"key":"academic_unit_id","type":"remote_select","options_source":{` +
				`"api_prefix":"academic","path":"/api/v1/units","value_key":"id","label_key":"display_name",` +
				`"preselect":{"missing":"parent_unit_id","extra":"x"}}}]}`,
			want: `preselect`,
		},
		{
			name: "preselect outside remote_select on text field is rejected",
			raw: `{"rendering":"sdui","api_base_path":"/api/v1/periods","write_mode":"direct","always_send":[],"fields":[` +
				`{"key":"name","type":"text","preselect":{"missing":"parent_unit_id"}}]}`,
			want: `pantalla "p": el campo "name" declara preselect`,
		},
		{
			name: "preselect at top level of remote_select outside options_source is rejected",
			raw: `{"rendering":"sdui","api_base_path":"/api/v1/periods","write_mode":"direct","always_send":[],"fields":[` +
				`{"key":"academic_unit_id","type":"remote_select","preselect":{"missing":"parent_unit_id"},` +
				`"options_source":{"api_prefix":"academic","path":"/api/v1/units","value_key":"id","label_key":"display_name"}}]}`,
			want: `pantalla "p": el campo "academic_unit_id" declara preselect`,
		},
		{
			name: "non-boolean create_only is rejected",
			raw: `{"rendering":"sdui","api_base_path":"/api/v1/periods","write_mode":"direct","always_send":[],"fields":[` +
				`{"key":"name","type":"text","create_only":"yes"}]}`,
			want: `pantalla "p": fields no es una lista de campos`,
		},
		{
			name: "errors with unknown field is rejected (red case e)",
			raw: `{"rendering":"sdui","api_base_path":"/api/v1/periods","write_mode":"direct","always_send":[],"fields":[` +
				`{"key":"name","type":"text"}],` +
				`"errors":[{"code":"INVALID_DATE_RANGE","field":"ghost_field","message":"Mal"}]}`,
			want: `pantalla "p": el error "INVALID_DATE_RANGE" apunta al campo "ghost_field", que no está en fields`,
		},
		{
			name: "errors without field (above form) passes",
			raw: `{"rendering":"sdui","api_base_path":"/api/v1/periods","write_mode":"direct","always_send":[],"fields":[` +
				`{"key":"name","type":"text"}],` +
				`"errors":[{"code":"PERIOD_LOCKED","message":"No se puede modificar"}]}`,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := validateSlotDataForTemplate("p", TemplateFormBasicName, json.RawMessage(tc.raw))
			switch {
			case tc.want == "" && err != nil:
				t.Fatalf("validateSlotDataForTemplate() = %v, want nil", err)
			case tc.want != "" && err == nil:
				t.Fatalf("validateSlotDataForTemplate() = nil, want %q", tc.want)
			case tc.want != "" && !strings.Contains(err.Error(), tc.want):
				t.Fatalf("validateSlotDataForTemplate() = %q, want it to contain %q", err, tc.want)
			}
		})
	}
}
