package next

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/EduGoGroup/edugo-infrastructure/postgres/entities"
)

// schoolAdminUnitPermissionKeys lista los cuatro permisos de unidades del
// directivo (HU-04.2). Se comparte con TestContractPermissionKeys (next_test.go)
// para mantener ese fichero bajo las 600 líneas.
var schoolAdminUnitPermissionKeys = []string{
	"academic.units.create",
	"academic.units.delete",
	"academic.units.read",
	"academic.units.update",
}

// TestSchoolAdminUnitsContract afirma los cuatro permisos y cuatro grants de
// unidades (solo del directivo), el recurso `units` bajo `academic` delante de
// `announcements`, las dos pantallas con su `slot_data` válido, sus
// `resource_screens` y el atajo `open-units` del panel (HU-04.2).
func TestSchoolAdminUnitsContract(t *testing.T) {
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
	announcements, ok := resourcesByKey[ResourceAnnouncementsKey]
	if !ok {
		t.Fatal("missing resource announcements")
	}
	units, ok := resourcesByKey[ResourceUnitsKey]
	if !ok {
		t.Fatalf("missing resource %q", ResourceUnitsKey)
	}
	if units.ID.String() != ResourceUnitsID || units.DisplayName != "Unidades" ||
		units.ParentID == nil || *units.ParentID != academic.ID ||
		!units.IsMenuVisible || units.Scope != "school" || !units.IsActive {
		t.Errorf("units resource = %+v", units)
	}
	if units.SortOrder >= announcements.SortOrder {
		t.Errorf("units SortOrder (%d) must be less than announcements SortOrder (%d)",
			units.SortOrder, announcements.SortOrder)
	}

	permsByName := map[string]entities.Permission{}
	for _, p := range c.Permissions {
		permsByName[p.Name] = p
	}
	for _, key := range schoolAdminUnitPermissionKeys {
		p, ok := permsByName[key]
		if !ok {
			t.Fatalf("missing permission %q", key)
		}
		if p.ResourceID != units.ID || p.Scope != "school" || !p.IsActive || !p.IsSystem {
			t.Errorf("permission %q = %+v", key, p)
		}
	}

	roleByID := map[string]string{}
	for _, r := range c.Roles {
		roleByID[r.ID.String()] = r.Name
	}
	var adminUnitGrants []string
	for _, g := range c.Grants {
		if !strings.HasPrefix(g.Pattern, "academic.units.") {
			continue
		}
		if roleByID[g.RoleID.String()] != RoleSchoolAdmin {
			t.Errorf("role %q must not receive unit grant %q", roleByID[g.RoleID.String()], g.Pattern)
		}
		if g.Effect != "allow" {
			t.Errorf("unit grant %q has effect %q", g.Pattern, g.Effect)
		}
		adminUnitGrants = append(adminUnitGrants, g.Pattern)
	}
	slices.Sort(adminUnitGrants)
	if !slices.Equal(adminUnitGrants, schoolAdminUnitPermissionKeys) {
		t.Errorf("school_admin unit grants = %v, want %v", adminUnitGrants, schoolAdminUnitPermissionKeys)
	}

	screensByKey := map[string]entities.ScreenInstance{}
	for _, s := range c.Screens {
		screensByKey[s.ScreenKey] = s
	}

	listScreen, ok := screensByKey[ScreenUnitsListKey]
	if !ok {
		t.Fatalf("missing screen %q", ScreenUnitsListKey)
	}
	if listScreen.ID.String() != ScreenUnitsListID ||
		listScreen.TemplateID.String() != TemplateListBasicID ||
		listScreen.Scope != "school" ||
		listScreen.RequiredPermission == nil || *listScreen.RequiredPermission != PermUnitsRead {
		t.Errorf("units-list = %+v", listScreen)
	}
	if err := validateSlotDataForTemplate(listScreen.ScreenKey, "", listScreen.SlotData); err != nil {
		t.Errorf("units-list slot_data invalid: %v", err)
	}
	var listSlot struct {
		Rendering  string `json:"rendering"`
		APIPrefix  string `json:"api_prefix"`
		BasePath   string `json:"api_base_path"`
		ItemsKey   string `json:"items_key"`
		TotalKey   string `json:"total_key"`
		Pagination struct {
			PageParam string `json:"page_param"`
			SizeParam string `json:"size_param"`
			Size      int    `json:"size"`
		} `json:"pagination"`
		Columns []struct {
			Key    string            `json:"key"`
			Label  string            `json:"label"`
			Labels map[string]string `json:"labels"`
		} `json:"columns"`
	}
	if err := json.Unmarshal(listScreen.SlotData, &listSlot); err != nil {
		t.Fatalf("units-list json: %v", err)
	}
	if listSlot.Rendering != RenderingSDUI || listSlot.APIPrefix != "academic" ||
		listSlot.BasePath != UnitsAPIBasePath || listSlot.ItemsKey != "units" ||
		listSlot.TotalKey != "total" || listSlot.Pagination.PageParam != "page" ||
		listSlot.Pagination.SizeParam != "limit" || listSlot.Pagination.Size != 20 {
		t.Errorf("units-list slot = %+v", listSlot)
	}
	if len(listSlot.Columns) != 4 || listSlot.Columns[1].Key != "type" || len(listSlot.Columns[1].Labels) != 6 ||
		listSlot.Columns[3].Key != "parent_unit_name" {
		t.Errorf("units-list columns = %+v", listSlot.Columns)
	}

	formScreen, ok := screensByKey[ScreenUnitsFormKey]
	if !ok {
		t.Fatalf("missing screen %q", ScreenUnitsFormKey)
	}
	if formScreen.ID.String() != ScreenUnitsFormID ||
		formScreen.TemplateID.String() != TemplateFormBasicID ||
		formScreen.Scope != "school" ||
		formScreen.RequiredPermission == nil || *formScreen.RequiredPermission != PermUnitsRead {
		t.Errorf("units-form = %+v", formScreen)
	}
	if err := validateSlotDataForTemplate(formScreen.ScreenKey, TemplateFormBasicName, formScreen.SlotData); err != nil {
		t.Errorf("units-form slot_data invalid: %v", err)
	}
	var formSlot struct {
		Rendering  string   `json:"rendering"`
		WriteMode  string   `json:"write_mode"`
		APIPrefix  string   `json:"api_prefix"`
		BasePath   string   `json:"api_base_path"`
		ItemPath   string   `json:"item_path"`
		AlwaysSend []string `json:"always_send"`
		Fields     []struct {
			Key           string         `json:"key"`
			Type          string         `json:"type"`
			Required      bool           `json:"required"`
			Clearable     *bool          `json:"clearable"`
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
			Label      string `json:"label"`
			Permission string `json:"permission"`
			Condition  string `json:"condition"`
		} `json:"actions_added"`
	}
	if err := json.Unmarshal(formScreen.SlotData, &formSlot); err != nil {
		t.Fatalf("units-form json: %v", err)
	}
	if formSlot.Rendering != RenderingSDUI || formSlot.WriteMode != "direct" ||
		formSlot.APIPrefix != "academic" || formSlot.BasePath != UnitsAPIBasePath ||
		formSlot.ItemPath != "/{id}" || !slices.Equal(formSlot.AlwaysSend, []string{"parent_unit_id"}) {
		t.Errorf("units-form slot = %+v", formSlot)
	}
	fieldKeys := map[string]bool{}
	for _, f := range formSlot.Fields {
		fieldKeys[f.Key] = true
		if f.Key == "parent_unit_id" {
			if f.Type != "remote_select" || f.Clearable == nil || *f.Clearable {
				t.Errorf("parent_unit_id = %+v, want remote_select with clearable=false", f)
			}
			if f.OptionsSource["exclude_self"] != true || f.OptionsSource["limit"] != float64(100) {
				t.Errorf("parent_unit_id options_source = %+v", f.OptionsSource)
			}
		}
		if f.Key == "type" && len(f.Options) != 6 {
			t.Errorf("type options len = %d, want 6", len(f.Options))
		}
		if f.Key == "code" && !f.Required {
			t.Errorf("code field must be required")
		}
	}
	if len(formSlot.Texts) != 4 {
		t.Errorf("units-form texts = %v, want 4", formSlot.Texts)
	}
	if len(formSlot.Errors) != 6 {
		t.Errorf("units-form errors len = %d, want 6 (academic no longer emits UNIT_PARENT_DIFFERENT_SCHOOL)", len(formSlot.Errors))
	}
	// The two 409 of delete are shown above the form: they carry no field.
	aboveForm := map[string]bool{"UNIT_HAS_ACTIVE_CHILDREN": false, "UNIT_HAS_ACTIVE_MEMBERSHIPS": false}
	for _, e := range formSlot.Errors {
		if e.Code == "UNIT_PARENT_DIFFERENT_SCHOOL" {
			t.Errorf("units-form must not declare UNIT_PARENT_DIFFERENT_SCHOOL: academic no longer emits it")
		}
		if _, ok := aboveForm[e.Code]; ok {
			aboveForm[e.Code] = true
			if e.Field != "" {
				t.Errorf("error %q must not point to a field, got %q", e.Code, e.Field)
			}
		}
		if e.Message == "" {
			t.Errorf("error %q has empty message", e.Code)
		}
		if e.Field != "" && !fieldKeys[e.Field] {
			t.Errorf("error %q points to unknown field %q", e.Code, e.Field)
		}
	}
	for code, found := range aboveForm {
		if !found {
			t.Errorf("units-form does not declare %q", code)
		}
	}
	if len(formSlot.ActionsAdded) != 2 ||
		formSlot.ActionsAdded[0].ID != "save_new" || formSlot.ActionsAdded[0].Label != "Crear" ||
		formSlot.ActionsAdded[0].Permission != PermUnitsCreate ||
		formSlot.ActionsAdded[1].ID != "delete" || formSlot.ActionsAdded[1].Label != "Retirar" ||
		formSlot.ActionsAdded[1].Permission != PermUnitsDelete {
		t.Errorf("units-form actions_added = %+v", formSlot.ActionsAdded)
	}

	var foundListRS, foundFormRS bool
	for _, rs := range c.ResourceScreens {
		if rs.ResourceKey == ResourceUnitsKey && rs.ScreenKey == ScreenUnitsListKey {
			foundListRS = true
			if rs.ScreenType != "list" || !rs.IsDefault || !rs.IsActive {
				t.Errorf("units-list resource_screen = %+v", rs)
			}
		}
		if rs.ResourceKey == ResourceUnitsKey && rs.ScreenKey == ScreenUnitsFormKey {
			foundFormRS = true
			if rs.ScreenType != "form" || rs.IsDefault || !rs.IsActive {
				t.Errorf("units-form resource_screen = %+v", rs)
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
		if a.ID == "open-units" && a.Scope == "shortcut" && a.Label == "Unidades" &&
			a.Opens == ScreenUnitsListKey && a.Permission == PermUnitsRead {
			foundShortcut = true
		}
	}
	if !foundShortcut {
		t.Errorf("dashboard missing open-units shortcut, got %+v", dashSlot.ActionsAdded)
	}
}
