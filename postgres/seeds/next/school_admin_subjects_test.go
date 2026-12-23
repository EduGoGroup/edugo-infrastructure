package next

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/EduGoGroup/edugo-infrastructure/postgres/entities"
)

// schoolAdminSubjectPermissionKeys lista los siete permisos del directivo para
// materias, sesiones y la lista de docentes (HU-04.4). Se comparte con
// TestContractPermissionKeys (next_contract_test.go).
var schoolAdminSubjectPermissionKeys = []string{
	"academic.memberships.read",
	"academic.subject_offerings.create",
	"academic.subject_offerings.read",
	"academic.subject_offerings.update",
	"academic.subjects.create",
	"academic.subjects.read",
	"academic.subjects.update",
}

type subjectFormSlotView struct {
	Rendering      string            `json:"rendering"`
	Title          string            `json:"title"`
	EditTitle      string            `json:"edit_title"`
	WriteMode      string            `json:"write_mode"`
	AlwaysSend     []string          `json:"always_send"`
	APIPrefix      string            `json:"api_prefix"`
	BasePath       string            `json:"api_base_path"`
	ItemPath       string            `json:"item_path"`
	ParentBody     map[string]string `json:"parent_body"`
	ActionsRemoved []string          `json:"actions_removed"`
	Fields         []struct {
		Key           string         `json:"key"`
		Type          string         `json:"type"`
		Required      bool           `json:"required"`
		CreateOnly    *bool          `json:"create_only"`
		OptionsSource map[string]any `json:"options_source"`
	} `json:"fields"`
	Texts  map[string]string `json:"texts"`
	Errors []struct {
		Code    string `json:"code"`
		Field   string `json:"field"`
		Message string `json:"message"`
	} `json:"errors"`
}

type subjectListSlotView struct {
	Rendering   string `json:"rendering"`
	Form        string `json:"form"`
	ParentParam string `json:"parent_param"`
	APIPrefix   string `json:"api_prefix"`
	BasePath    string `json:"api_base_path"`
	Pagination  struct {
		PageParam string `json:"page_param"`
		SizeParam string `json:"size_param"`
		Size      int    `json:"size"`
	} `json:"pagination"`
	ItemsKey       string   `json:"items_key"`
	TotalKey       string   `json:"total_key"`
	ActionsRemoved []string `json:"actions_removed"`
	Columns        []struct {
		Key string `json:"key"`
	} `json:"columns"`
	UnitFilter struct {
		Param         string         `json:"param"`
		Label         string         `json:"label"`
		AllLabel      string         `json:"all_label"`
		Permission    string         `json:"permission"`
		OptionsSource map[string]any `json:"options_source"`
	} `json:"unit_filter"`
	ActionsAdded []struct {
		ID         string            `json:"id"`
		Scope      string            `json:"scope"`
		Label      string            `json:"label"`
		Permission string            `json:"permission"`
		Opens      string            `json:"opens"`
		Params     map[string]string `json:"params"`
		TitleFrom  string            `json:"title_from"`
	} `json:"actions_added"`
}

// TestSchoolAdminSubjectsContract afirma los siete permisos y sus grants (solo
// al directivo, sin .delete), los tres recursos (`subjects` en el menú tras
// los períodos; `subject_offerings` fuera; `memberships`, en school_admin_members_test.go), las cuatro
// pantallas con su slot_data, los tres resource_screens (sin
// `subject-offering-form`) y el atajo `open-subjects` del panel (HU-04.4).
func TestSchoolAdminSubjectsContract(t *testing.T) {
	c := BuildContract()
	if err := Validate(c, BuildWorld()); err != nil {
		t.Fatalf("Validate() = %v", err)
	}

	resourcesByKey := map[string]entities.Resource{}
	for _, r := range c.Resources {
		resourcesByKey[r.Key] = r
	}
	academic := resourcesByKey[ResourceAcademicKey]
	periods := resourcesByKey[ResourcePeriodsKey]
	announcements := resourcesByKey[ResourceAnnouncementsKey]

	subjects, ok := resourcesByKey[ResourceSubjectsKey]
	if !ok || subjects.ID.String() != ResourceSubjectsID || subjects.DisplayName != "Materias" ||
		subjects.Icon == nil || *subjects.Icon != "book" ||
		subjects.ParentID == nil || *subjects.ParentID != academic.ID ||
		!subjects.IsMenuVisible || subjects.Scope != "school" || !subjects.IsActive {
		t.Errorf("subjects resource = %+v (ok=%v)", subjects, ok)
	}
	if periods.SortOrder >= subjects.SortOrder || subjects.SortOrder >= announcements.SortOrder {
		t.Errorf("menu order under academic must be periods (%d) < subjects (%d) < announcements (%d)",
			periods.SortOrder, subjects.SortOrder, announcements.SortOrder)
	}

	offeringsRes, ok := resourcesByKey[ResourceSubjectOfferingsKey]
	if !ok || offeringsRes.ID.String() != ResourceSubjectOfferingsID ||
		offeringsRes.IsMenuVisible || offeringsRes.Scope != "school" || !offeringsRes.IsActive {
		t.Errorf("subject_offerings resource = %+v (ok=%v)", offeringsRes, ok)
	}
	membershipsRes, ok := resourcesByKey[ResourceMembershipsKey]
	if !ok || membershipsRes.ID.String() != ResourceMembershipsID ||
		membershipsRes.Scope != "school" || !membershipsRes.IsActive {
		t.Errorf("memberships resource = %+v (ok=%v)", membershipsRes, ok)
	}

	permsByName := map[string]entities.Permission{}
	for _, p := range c.Permissions {
		permsByName[p.Name] = p
	}
	wantPermResource := map[string]string{
		PermSubjectsRead:           ResourceSubjectsID,
		PermSubjectsCreate:         ResourceSubjectsID,
		PermSubjectsUpdate:         ResourceSubjectsID,
		PermSubjectOfferingsRead:   ResourceSubjectOfferingsID,
		PermSubjectOfferingsCreate: ResourceSubjectOfferingsID,
		PermSubjectOfferingsUpdate: ResourceSubjectOfferingsID,
		PermMembershipsRead:        ResourceMembershipsID,
	}
	for key, wantResID := range wantPermResource {
		p, exists := permsByName[key]
		if !exists {
			t.Fatalf("missing permission %q", key)
		}
		if p.ResourceID.String() != wantResID || p.Scope != "school" || !p.IsActive || !p.IsSystem {
			t.Errorf("permission %q = %+v, want resource %s", key, p, wantResID)
		}
	}
	for _, forbidden := range []string{
		"academic.subjects.delete", "academic.subject_offerings.delete", "academic.memberships.delete",
		"academic.memberships.revoke", "academic.memberships.activate", "academic.memberships.assign",
	} {
		if _, exists := permsByName[forbidden]; exists {
			t.Errorf("contract must not seed %q", forbidden)
		}
	}

	roleByID := map[string]string{}
	for _, r := range c.Roles {
		roleByID[r.ID.String()] = r.Name
	}
	var adminSubjectGrants []string
	for _, g := range c.Grants {
		if !slices.Contains(schoolAdminSubjectPermissionKeys, g.Pattern) {
			continue
		}
		if roleByID[g.RoleID.String()] != RoleSchoolAdmin || g.Effect != "allow" {
			t.Errorf("unexpected grant %+v for role %q", g, roleByID[g.RoleID.String()])
		}
		adminSubjectGrants = append(adminSubjectGrants, g.Pattern)
	}
	slices.Sort(adminSubjectGrants)
	if !slices.Equal(adminSubjectGrants, schoolAdminSubjectPermissionKeys) {
		t.Errorf("school_admin grants = %v, want %v", adminSubjectGrants, schoolAdminSubjectPermissionKeys)
	}

	screensByKey := map[string]entities.ScreenInstance{}
	for _, s := range c.Screens {
		screensByKey[s.ScreenKey] = s
	}
	assertSubjectsListScreen(t, screensByKey[ScreenSubjectsListKey])
	assertSubjectFormScreen(t, screensByKey[ScreenSubjectFormKey])
	assertSubjectOfferingsListScreen(t, screensByKey[ScreenSubjectOfferingsListKey])
	assertSubjectOfferingFormScreen(t, screensByKey[ScreenSubjectOfferingFormKey])

	subjectRS := map[string]entities.ResourceScreen{}
	for _, rs := range c.ResourceScreens {
		if rs.ScreenKey == ScreenSubjectOfferingFormKey {
			t.Errorf("subject-offering-form must not be in resource_screens: %+v", rs)
		}
		if rs.ResourceKey == ResourceSubjectOfferingsKey {
			t.Errorf("hidden resource %q must not have resource_screen %+v", rs.ResourceKey, rs)
		}
		if rs.ResourceKey == ResourceSubjectsKey {
			subjectRS[rs.ScreenType] = rs
		}
	}
	if len(subjectRS) != 3 ||
		subjectRS["list"].ScreenKey != ScreenSubjectsListKey || !subjectRS["list"].IsDefault ||
		subjectRS["form"].ScreenKey != ScreenSubjectFormKey || subjectRS["form"].IsDefault ||
		subjectRS["child-list"].ScreenKey != ScreenSubjectOfferingsListKey || subjectRS["child-list"].IsDefault {
		t.Errorf("subjects resource_screens = %+v", subjectRS)
	}

	var dashSlot subjectListSlotView
	if err := json.Unmarshal(screensByKey[ScreenSchoolAdminDashboardKey].SlotData, &dashSlot); err != nil {
		t.Fatalf("dashboard slot_data: %v", err)
	}
	var foundShortcut bool
	for _, a := range dashSlot.ActionsAdded {
		if a.ID == "open-subjects" && a.Scope == "shortcut" && a.Label == "Materias" &&
			a.Opens == ScreenSubjectsListKey && a.Permission == PermSubjectsRead {
			foundShortcut = true
		}
	}
	if !foundShortcut {
		t.Errorf("dashboard missing open-subjects shortcut, got %+v", dashSlot.ActionsAdded)
	}
}

func assertSubjectsListScreen(t *testing.T, s entities.ScreenInstance) {
	t.Helper()
	if s.ScreenKey != ScreenSubjectsListKey || s.ID.String() != ScreenSubjectsListID ||
		s.TemplateID.String() != TemplateListBasicID || s.Scope != "school" ||
		s.RequiredPermission == nil || *s.RequiredPermission != PermSubjectsRead {
		t.Fatalf("subjects-list = %+v", s)
	}
	var slot subjectListSlotView
	if err := json.Unmarshal(s.SlotData, &slot); err != nil {
		t.Fatalf("subjects-list json: %v", err)
	}
	if slot.Rendering != RenderingSDUI || slot.APIPrefix != "academic" ||
		slot.BasePath != SubjectsAPIBasePath ||
		slot.Pagination.PageParam != "page" || slot.Pagination.SizeParam != "limit" || slot.Pagination.Size != 20 ||
		slot.ItemsKey != "subjects" || slot.TotalKey != "total" ||
		!slices.Equal(slot.ActionsRemoved, []string{"delete"}) {
		t.Errorf("subjects-list slot = %+v", slot)
	}
	if len(slot.Columns) != 2 || slot.Columns[0].Key != "name" || slot.Columns[1].Key != "code" {
		t.Errorf("subjects-list columns = %+v", slot.Columns)
	}
	if len(slot.ActionsAdded) != 1 {
		t.Fatalf("subjects-list actions_added len = %d, want 1", len(slot.ActionsAdded))
	}
	act := slot.ActionsAdded[0]
	if act.ID != "open-offerings" || act.Scope != "row" || act.Label != "Sesiones" ||
		act.Permission != PermSubjectOfferingsRead || act.Opens != ScreenSubjectOfferingsListKey ||
		act.Params["subject_id"] != "id" || act.TitleFrom != "name" {
		t.Errorf("open-offerings action = %+v", act)
	}
}

func assertSubjectFormScreen(t *testing.T, s entities.ScreenInstance) {
	t.Helper()
	if s.ScreenKey != ScreenSubjectFormKey || s.ID.String() != ScreenSubjectFormID ||
		s.TemplateID.String() != TemplateFormBasicID || s.Scope != "school" ||
		s.RequiredPermission == nil || *s.RequiredPermission != PermSubjectsRead {
		t.Fatalf("subject-form = %+v", s)
	}
	var slot subjectFormSlotView
	if err := json.Unmarshal(s.SlotData, &slot); err != nil {
		t.Fatalf("subject-form json: %v", err)
	}
	if slot.Rendering != RenderingSDUI || slot.WriteMode != "direct" ||
		slot.AlwaysSend == nil || len(slot.AlwaysSend) != 0 ||
		slot.APIPrefix != "academic" || slot.BasePath != SubjectsAPIBasePath ||
		slot.ItemPath != "/{id}" || !slices.Equal(slot.ActionsRemoved, []string{"delete"}) {
		t.Errorf("subject-form slot = %+v", slot)
	}
	wantFields := []struct {
		key, typ   string
		req, cOnly bool
	}{
		{"academic_unit_id", "remote_select", false, true},
		{"name", "text", true, false},
		{"code", "text", false, false},
		{"description", "textarea", false, false},
	}
	if len(slot.Fields) != len(wantFields) {
		t.Fatalf("subject-form fields len = %d, want %d", len(slot.Fields), len(wantFields))
	}
	fieldKeys := map[string]bool{}
	for i, wf := range wantFields {
		f := slot.Fields[i]
		fieldKeys[f.Key] = true
		gotCOnly := f.CreateOnly != nil && *f.CreateOnly
		if f.Key != wf.key || f.Type != wf.typ || f.Required != wf.req || gotCOnly != wf.cOnly {
			t.Errorf("subject-form field[%d] = %+v, want %+v", i, f, wf)
		}
	}
	if slot.Fields[0].OptionsSource["path"] != UnitsAPIBasePath {
		t.Errorf("subject-form unit options_source = %+v", slot.Fields[0].OptionsSource)
	}
	if len(slot.Texts) != 3 || slot.Texts["loading"] == "" || slot.Texts["forbidden"] == "" || slot.Texts["not_found"] == "" {
		t.Errorf("subject-form texts = %v", slot.Texts)
	}
	wantErrors := map[string]struct{ field, msg string }{
		"SUBJECT_NAME_ALREADY_EXISTS": {"name", "Ya hay una materia con ese nombre"},
		"UNIT_NOT_FOUND":              {"academic_unit_id", "Esa unidad ya no existe"},
	}
	if len(slot.Errors) != len(wantErrors) {
		t.Fatalf("subject-form errors len = %d, want %d", len(slot.Errors), len(wantErrors))
	}
	for _, e := range slot.Errors {
		want, ok := wantErrors[e.Code]
		if !ok || e.Field != want.field || e.Message != want.msg || !fieldKeys[e.Field] {
			t.Errorf("subject-form error = %+v, want %+v", e, want)
		}
	}
}

func assertSubjectOfferingsListScreen(t *testing.T, s entities.ScreenInstance) {
	t.Helper()
	if s.ScreenKey != ScreenSubjectOfferingsListKey || s.ID.String() != ScreenSubjectOfferingsListID ||
		s.TemplateID.String() != TemplateListBasicID || s.Scope != "school" ||
		s.RequiredPermission == nil || *s.RequiredPermission != PermSubjectOfferingsRead {
		t.Fatalf("subject-offerings-list = %+v", s)
	}
	var slot subjectListSlotView
	if err := json.Unmarshal(s.SlotData, &slot); err != nil {
		t.Fatalf("subject-offerings-list json: %v", err)
	}
	if slot.Rendering != RenderingSDUI || slot.Form != ScreenSubjectOfferingFormKey ||
		slot.ParentParam != "subject_id" || slot.APIPrefix != "academic" ||
		slot.BasePath != SubjectOfferingsChildAPIPath ||
		slot.Pagination.PageParam != "page" || slot.Pagination.SizeParam != "limit" || slot.Pagination.Size != 20 ||
		slot.ItemsKey != "offerings" || slot.TotalKey != "total" ||
		!slices.Equal(slot.ActionsRemoved, []string{"delete"}) {
		t.Errorf("subject-offerings-list slot = %+v", slot)
	}
	wantCols := []string{"academic_unit_name", "section_label", "period_name", "teacher_name"}
	if len(slot.Columns) != len(wantCols) {
		t.Fatalf("subject-offerings-list columns = %+v", slot.Columns)
	}
	for i, key := range wantCols {
		if slot.Columns[i].Key != key {
			t.Errorf("subject-offerings-list column[%d] = %q, want %q", i, slot.Columns[i].Key, key)
		}
	}
	uf := slot.UnitFilter
	if uf.Param != "academic_unit_id" || uf.Label != "Unidad" || uf.AllLabel != "Toda la escuela" ||
		uf.Permission != PermContextBrowseUnits || uf.OptionsSource["path"] != UnitsAPIBasePath ||
		uf.OptionsSource["limit"] != float64(100) || uf.OptionsSource["total_key"] != "total" {
		t.Errorf("subject-offerings-list unit_filter = %+v", uf)
	}
	if len(slot.ActionsAdded) != 2 || slot.ActionsAdded[0].ID != "create" ||
		slot.ActionsAdded[0].Scope != "header" || slot.ActionsAdded[0].Label != "Nueva sesión" ||
		slot.ActionsAdded[0].Permission != PermSubjectOfferingsCreate {
		t.Errorf("subject-offerings-list actions_added = %+v", slot.ActionsAdded)
	}
}

func assertSubjectOfferingFormScreen(t *testing.T, s entities.ScreenInstance) {
	t.Helper()
	if s.ScreenKey != ScreenSubjectOfferingFormKey || s.ID.String() != ScreenSubjectOfferingFormID ||
		s.TemplateID.String() != TemplateFormBasicID || s.Scope != "school" ||
		s.RequiredPermission == nil || *s.RequiredPermission != PermSubjectOfferingsRead {
		t.Fatalf("subject-offering-form = %+v", s)
	}
	var slot subjectFormSlotView
	if err := json.Unmarshal(s.SlotData, &slot); err != nil {
		t.Fatalf("subject-offering-form json: %v", err)
	}
	if slot.Rendering != RenderingSDUI || slot.Title != "Nueva sesión" || slot.EditTitle != "Editar sesión" ||
		slot.WriteMode != "direct" || slot.AlwaysSend == nil || len(slot.AlwaysSend) != 0 ||
		slot.APIPrefix != "academic" || slot.BasePath != SubjectOfferingsAPIBasePath ||
		slot.ItemPath != "/{id}" || slot.ParentBody["subject_id"] != "subject_id" || len(slot.ParentBody) != 1 ||
		!slices.Equal(slot.ActionsRemoved, []string{"delete"}) {
		t.Errorf("subject-offering-form slot = %+v", slot)
	}
	wantFields := []struct {
		key, typ   string
		req, cOnly bool
	}{
		{"academic_unit_id", "remote_select", true, true},
		{"period_id", "remote_select", true, true},
		{"teacher_membership_id", "remote_select", false, false},
		{"section_label", "text", false, false},
	}
	if len(slot.Fields) != len(wantFields) {
		t.Fatalf("subject-offering-form fields len = %d, want %d", len(slot.Fields), len(wantFields))
	}
	fieldKeys := map[string]bool{}
	for i, wf := range wantFields {
		f := slot.Fields[i]
		fieldKeys[f.Key] = true
		gotCOnly := f.CreateOnly != nil && *f.CreateOnly
		if f.Key != wf.key || f.Type != wf.typ || f.Required != wf.req || gotCOnly != wf.cOnly {
			t.Errorf("subject-offering-form field[%d] = %+v, want %+v", i, f, wf)
		}
	}
	unitSrc := slot.Fields[0].OptionsSource
	unitParams, _ := unitSrc["params"].(map[string]any)
	if unitSrc["path"] != UnitsAPIBasePath || unitSrc["items_key"] != "units" ||
		unitSrc["label_key"] != "display_name" || unitParams["is_active"] != "true" ||
		unitSrc["limit"] != float64(100) || unitSrc["total_key"] != "total" {
		t.Errorf("academic_unit_id options_source = %+v", unitSrc)
	}
	periodSrc := slot.Fields[1].OptionsSource
	periodParams, _ := periodSrc["params"].(map[string]any)
	periodDeps, _ := periodSrc["depends_on"].(map[string]any)
	if periodSrc["path"] != PeriodsAPIBasePath || periodParams["include_ancestors"] != "true" ||
		periodDeps["academic_unit_id"] != "academic_unit_id" ||
		periodSrc["empty_label"] != "Esta unidad aún no tiene períodos" {
		t.Errorf("period_id options_source = %+v", periodSrc)
	}
	teacherSrc := slot.Fields[2].OptionsSource
	teacherParams, _ := teacherSrc["params"].(map[string]any)
	if teacherSrc["path"] != MembershipsByRoleAPIPath || teacherSrc["items_key"] != "memberships" ||
		teacherSrc["label_key"] != "full_name" || teacherParams["role_key"] != "teacher" ||
		teacherSrc["limit"] != float64(100) || teacherSrc["total_key"] != "total" {
		t.Errorf("teacher_membership_id options_source = %+v", teacherSrc)
	}
	if len(slot.Texts) != 3 || slot.Texts["loading"] == "" || slot.Texts["forbidden"] == "" || slot.Texts["not_found"] == "" {
		t.Errorf("subject-offering-form texts = %v", slot.Texts)
	}
	wantErrors := map[string]string{
		"SUBJECT_UNIT_MISMATCH":           "academic_unit_id",
		"PERIOD_UNIT_MISMATCH":            "period_id",
		"SUBJECT_OFFERING_ALREADY_EXISTS": "section_label",
		"ACADEMIC_UNIT_REQUIRED":          "academic_unit_id",
		"UNIT_NOT_FOUND":                  "academic_unit_id",
		"SUBJECT_OFFERING_INVALID_INPUT":  "",
	}
	// Los textos que la ficha escribe literales (§2) y el de la R-190.
	wantMessages := map[string]string{
		"SUBJECT_UNIT_MISMATCH":           "Esta materia no se da en esa unidad: solo en la suya y en las que cuelgan de ella",
		"PERIOD_UNIT_MISMATCH":            "Ese período no es de esta unidad ni de una superior",
		"SUBJECT_OFFERING_ALREADY_EXISTS": "Ya hay una sesión de esta materia con esa unidad, período y sección",
		"SUBJECT_OFFERING_INVALID_INPUT":  "La materia, el período o el docente no son de esta escuela",
	}
	if len(slot.Errors) != len(wantErrors) {
		t.Fatalf("subject-offering-form errors len = %d, want %d", len(slot.Errors), len(wantErrors))
	}
	for _, e := range slot.Errors {
		wantField, ok := wantErrors[e.Code]
		if !ok || e.Field != wantField || e.Message == "" || (e.Field != "" && !fieldKeys[e.Field]) {
			t.Errorf("subject-offering-form error = %+v, want field %q", e, wantField)
		}
		if want, fixed := wantMessages[e.Code]; fixed && e.Message != want {
			t.Errorf("subject-offering-form error %q message = %q, want %q", e.Code, e.Message, want)
		}
	}
}

// TestValidateParentBody afirma el validador de `parent_body` de
// form_fields.go: vale si cada parámetro que nombra es el `parent_param` de
// una hija que abre ese formulario; si no, se rechaza (HU-04.4, §3).
func TestValidateParentBody(t *testing.T) {
	mutate := func(c *Contract, key string, fn func(map[string]any)) {
		t.Helper()
		for i := range c.Screens {
			if c.Screens[i].ScreenKey != key {
				continue
			}
			var slot map[string]any
			if err := json.Unmarshal(c.Screens[i].SlotData, &slot); err != nil {
				t.Fatalf("unmarshal %s: %v", key, err)
			}
			fn(slot)
			raw, err := json.Marshal(slot)
			if err != nil {
				t.Fatalf("marshal %s: %v", key, err)
			}
			c.Screens[i].SlotData = raw
			return
		}
		t.Fatalf("screen %q not found", key)
	}

	cases := []struct {
		name   string
		mutate func(*Contract)
		want   string
	}{
		{"valid parent_body matching child list parent_param", func(*Contract) {}, ""},
		{"unknown parent_body parameter is rejected", func(c *Contract) {
			mutate(c, ScreenSubjectOfferingFormKey, func(s map[string]any) { s["parent_body"] = map[string]string{"subject_id": "unknown_id"} })
		}, "parent_body"},
		{"parent_param from another resource child list is rejected", func(c *Contract) {
			mutate(c, ScreenSubjectOfferingFormKey, func(s map[string]any) { s["parent_body"] = map[string]string{"subject_id": "assessment_id"} })
		}, "parent_body"},
		{"child list without parent_param rejects parent_body", func(c *Contract) {
			mutate(c, ScreenSubjectOfferingsListKey, func(s map[string]any) { delete(s, "parent_param") })
		}, "parent_body"},
		{"child list without form rejects parent_body", func(c *Contract) {
			mutate(c, ScreenSubjectOfferingsListKey, func(s map[string]any) { delete(s, "form") })
		}, "parent_body"},
		{"empty parent_body object is rejected", func(c *Contract) {
			mutate(c, ScreenSubjectOfferingFormKey, func(s map[string]any) { s["parent_body"] = map[string]string{} })
		}, "parent_body"},
		{"blank parent_body param value is rejected", func(c *Contract) {
			mutate(c, ScreenSubjectOfferingFormKey, func(s map[string]any) { s["parent_body"] = map[string]string{"subject_id": "  "} })
		}, "parent_body"},
		{"non-object parent_body is rejected", func(c *Contract) {
			mutate(c, ScreenSubjectOfferingFormKey, func(s map[string]any) { s["parent_body"] = []string{"subject_id"} })
		}, "parent_body"},
		{"parent_body on a list screen is rejected", func(c *Contract) {
			mutate(c, ScreenSubjectsListKey, func(s map[string]any) { s["parent_body"] = map[string]string{"subject_id": "subject_id"} })
		}, "parent_body"},
		{"list form pointing to unknown screen is rejected", func(c *Contract) {
			mutate(c, ScreenSubjectOfferingsListKey, func(s map[string]any) { s["form"] = "ghost-form" })
		}, "ghost-form"},
		{"list form pointing to non-form screen is rejected", func(c *Contract) {
			mutate(c, ScreenSubjectOfferingsListKey, func(s map[string]any) { s["form"] = ScreenSubjectsListKey })
		}, ScreenSubjectsListKey},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c, w := BuildContract(), BuildWorld()
			tc.mutate(&c)
			err := Validate(c, w)
			switch {
			case tc.want == "" && err != nil:
				t.Fatalf("Validate() = %v, want nil", err)
			case tc.want != "" && err == nil:
				t.Fatalf("Validate() = nil, want error containing %q", tc.want)
			case tc.want != "" && !strings.Contains(err.Error(), tc.want):
				t.Fatalf("Validate() = %q, want it to contain %q", err, tc.want)
			}
		})
	}
}
