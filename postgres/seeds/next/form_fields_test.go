package next

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/google/uuid"
)

// TestAnnouncementFormDeclaresItsTexts fija los cuatro textos que la AR-04.2
// saca del cliente: el formulario del anuncio dice en pantalla lo mismo que
// antes de que salieran de él.
func TestAnnouncementFormDeclaresItsTexts(t *testing.T) {
	var slot struct {
		Texts map[string]string `json:"texts"`
	}
	if err := json.Unmarshal([]byte(announcementFormSlotData), &slot); err != nil {
		t.Fatalf("announcement-form slot_data: %v", err)
	}
	want := map[string]string{
		"loading":        "Cargando el anuncio…",
		"forbidden":      "No puedes editar este anuncio",
		"not_found":      "El anuncio ya no existe",
		"confirm_delete": "¿Eliminar este anuncio?",
	}
	if len(slot.Texts) != len(want) {
		t.Fatalf("texts = %v, want exactly %v", slot.Texts, want)
	}
	for key, text := range want {
		if slot.Texts[key] != text {
			t.Errorf("texts[%q] = %q, want %q", key, slot.Texts[key], text)
		}
	}
}

// TestFormFieldsOfTheLineAreKnown recorre cada pantalla de la línea: todo
// campo declarado es de un tipo que la línea conoce y todo formulario cumple
// las reglas de su plantilla.
func TestFormFieldsOfTheLineAreKnown(t *testing.T) {
	c := BuildContract()
	templateNames := map[uuid.UUID]string{}
	for _, tpl := range c.Templates {
		templateNames[tpl.ID] = tpl.Name
	}
	for _, s := range c.Screens {
		if err := validateSlotDataForTemplate(s.ScreenKey, templateNames[s.TemplateID], s.SlotData); err != nil {
			t.Errorf("validateSlotDataForTemplate(%q, %q) = %v", s.ScreenKey, templateNames[s.TemplateID], err)
		}
	}
}

// TestFormsOfTheLineDeclareWriteMode fija el write_mode de los formularios
// sembrados: anuncios va por cola, unidades en directo y ninguna instancia de
// form-basic-v1 queda sin modo.
func TestFormsOfTheLineDeclareWriteMode(t *testing.T) {
	c := BuildContract()
	templateNames := map[uuid.UUID]string{}
	for _, tpl := range c.Templates {
		templateNames[tpl.ID] = tpl.Name
	}
	wantByScreen := map[string]string{
		ScreenAnnouncementFormKey: "queue",
		ScreenUnitsFormKey:        "direct",
	}
	found := map[string]string{}
	formCount := 0
	for _, s := range c.Screens {
		if templateNames[s.TemplateID] != TemplateFormBasicName {
			continue
		}
		formCount++
		var slot struct {
			WriteMode string `json:"write_mode"`
		}
		if err := json.Unmarshal(s.SlotData, &slot); err != nil {
			t.Fatalf("screen %q slot_data: %v", s.ScreenKey, err)
		}
		if slot.WriteMode != "queue" && slot.WriteMode != "direct" {
			t.Errorf("form screen %q has write_mode = %q, want queue or direct", s.ScreenKey, slot.WriteMode)
		}
		found[s.ScreenKey] = slot.WriteMode
	}
	if formCount < 2 {
		t.Fatalf("formCount = %d, want at least 2", formCount)
	}
	for key, want := range wantByScreen {
		if got := found[key]; got != want {
			t.Errorf("screen %q write_mode = %q, want %q", key, got, want)
		}
	}
}

func TestValidateFormFields(t *testing.T) {
	const head = `{"rendering":"sdui","api_base_path":"/api/v1/x","fields":`
	cases := []struct {
		name   string
		fields string
		want   string // vacío: pasa
	}{
		{name: "the seven field types the line knows besides remote_select", fields: `[
			{"key":"a","type":"text"},{"key":"b","type":"textarea"},
			{"key":"c","type":"select","options":[{"label":"X","value":"x"}]},
			{"key":"d","type":"toggle"},{"key":"e","type":"datetime"},
			{"key":"f","type":"number","integer":true,"min":1900,"max":2100},
			{"key":"g","type":"date"}]`},
		{
			name:   "remote_select without options_source is rejected",
			fields: `[{"key":"a","type":"remote_select"}]`,
			want:   `pantalla "p": el campo "a" es de tipo "remote_select": options_source va en remote_select, y solo ahí`,
		},
		{
			name:   "options_source on another type is rejected",
			fields: `[{"key":"a","type":"select","options_source":{"api_prefix":"academic","path":"/api/v1/units","value_key":"id","label_key":"display_name"}}]`,
			want:   `pantalla "p": el campo "a" es de tipo "select": options_source va en remote_select, y solo ahí`,
		},
		{name: "number without range", fields: `[{"key":"a","type":"number"}]`},
		{name: "number with min equal to max", fields: `[{"key":"a","type":"number","min":5,"max":5}]`},
		{name: "number with only min", fields: `[{"key":"a","type":"number","min":5}]`},
		{name: "empty list", fields: `[]`},
		{
			name:   "unknown type",
			fields: `[{"key":"rating","type":"stars"}]`,
			want:   `pantalla "p": el campo "rating" es de tipo "stars", que la línea no conoce`,
		},
		{
			name:   "field without type",
			fields: `[{"key":"title"}]`,
			want:   `pantalla "p": el campo "title" es de tipo "", que la línea no conoce`,
		},
		{
			name:   "field without key",
			fields: `[{"type":"text"}]`,
			want:   `pantalla "p": su campo 1 no tiene key`,
		},
		{
			name:   "number with min above max",
			fields: `[{"key":"year","type":"number","min":2100,"max":1900}]`,
			want:   `pantalla "p": el campo "year" tiene min 2100 mayor que max 1900`,
		},
		{
			name:   "fields is not a list",
			fields: `{"key":"a"}`,
			want:   `pantalla "p": fields no es una lista de campos`,
		},
		{
			name:   "min is not a number",
			fields: `[{"key":"year","type":"number","min":"1900"}]`,
			want:   `pantalla "p": fields no es una lista de campos`,
		},
		{
			name: "valid remote_select with options_source and clearable",
			fields: `[{"key":"parent_unit_id","type":"remote_select","clearable":false,"options_source":{
				"api_prefix":"academic","path":"/api/v1/units","items_key":"units","value_key":"id","label_key":"display_name","limit":100}}]`,
		},
		{
			name:   "clearable on non remote_select is rejected",
			fields: `[{"key":"display_name","type":"text","clearable":false}]`,
			want:   `pantalla "p": el campo "display_name" declara clearable pero no es remote_select`,
		},
		{
			name: "options_source with limit 0 is rejected",
			fields: `[{"key":"u","type":"remote_select","options_source":{
				"api_prefix":"academic","path":"/api/v1/units","items_key":"units","value_key":"id","label_key":"display_name","limit":0}}]`,
			want: `pantalla "p": el campo "u" tiene options_source.limit 0 fuera de 1..100`,
		},
		{
			name: "options_source with limit 101 is rejected",
			fields: `[{"key":"u","type":"remote_select","options_source":{
				"api_prefix":"academic","path":"/api/v1/units","items_key":"units","value_key":"id","label_key":"display_name","limit":101}}]`,
			want: `pantalla "p": el campo "u" tiene options_source.limit 101 fuera de 1..100`,
		},
		{
			name: "options_source path with {id} is rejected",
			fields: `[{"key":"u","type":"remote_select","options_source":{
				"api_prefix":"academic","path":"/api/v1/units/{id}","items_key":"units","value_key":"id","label_key":"display_name","limit":50}}]`,
			want: `pantalla "p": el campo "u" tiene options_source.path "/api/v1/units/{id}": va bajo /api/, sin llaves ni query`,
		},
		{
			name: "options_source missing value_key is rejected",
			fields: `[{"key":"u","type":"remote_select","options_source":{
				"api_prefix":"academic","path":"/api/v1/units","items_key":"units","label_key":"display_name","limit":50}}]`,
			want: `pantalla "p": el campo "u" tiene options_source sin value_key`,
		},
		{
			name: "options_source missing label_key is rejected",
			fields: `[{"key":"u","type":"remote_select","options_source":{
				"api_prefix":"academic","path":"/api/v1/units","items_key":"units","value_key":"id","limit":50}}]`,
			want: `pantalla "p": el campo "u" tiene options_source sin label_key`,
		},
		{
			name: "options_source without items_key or limit passes",
			fields: `[{"key":"u","type":"remote_select","options_source":{
				"api_prefix":"academic","path":"/api/v1/units","value_key":"id","label_key":"display_name"}}]`,
		},
		{
			name: "search with every key passes",
			fields: `[{"key":"u","type":"remote_select","options_source":{
				"api_prefix":"academic","path":"/api/v1/units","value_key":"id","label_key":"display_name","limit":20,"params":{"is_active":"true"},"search":{"param":"search","min_chars":5},"selected_label_key":"unit_name"}}]`,
		},
		{
			name: "search with only its param passes",
			fields: `[{"key":"u","type":"remote_select","options_source":{
				"api_prefix":"academic","path":"/api/v1/units","value_key":"id","label_key":"display_name","limit":20,"search":{"param":"search"}}}]`,
		},
		{
			name: "null search and label key pass",
			fields: `[{"key":"u","type":"remote_select","options_source":{
				"api_prefix":"academic","path":"/api/v1/units","value_key":"id","label_key":"display_name","search":null,"selected_label_key":null}}]`,
		},
		{
			name: "search without limit is rejected",
			fields: `[{"key":"u","type":"remote_select","options_source":{
				"api_prefix":"academic","path":"/api/v1/units","value_key":"id","label_key":"display_name","search":{"param":"search"}}}]`,
			want: `options_source.search sin limit`,
		},
		{
			name: "search without param is rejected",
			fields: `[{"key":"u","type":"remote_select","options_source":{
				"api_prefix":"academic","path":"/api/v1/units","value_key":"id","label_key":"display_name","limit":20,"search":{"min_chars":2}}}]`,
			want: `options_source.search sin param`,
		},
		{
			name: "search with an unknown key is rejected",
			fields: `[{"key":"u","type":"remote_select","options_source":{
				"api_prefix":"academic","path":"/api/v1/units","value_key":"id","label_key":"display_name","limit":20,"search":{"param":"search","label":"x"}}}]`,
			want: `options_source.search inválido`,
		},
		{
			name: "search that is not an object is rejected",
			fields: `[{"key":"u","type":"remote_select","options_source":{
				"api_prefix":"academic","path":"/api/v1/units","value_key":"id","label_key":"display_name","limit":20,"search":"search"}}]`,
			want: `options_source.search inválido`,
		},
		{
			name: "search min_chars 0 is rejected",
			fields: `[{"key":"u","type":"remote_select","options_source":{
				"api_prefix":"academic","path":"/api/v1/units","value_key":"id","label_key":"display_name","limit":20,"search":{"param":"search","min_chars":0}}}]`,
			want: `options_source.search.min_chars 0 fuera de 1..5`,
		},
		{
			name: "search min_chars 6 is rejected",
			fields: `[{"key":"u","type":"remote_select","options_source":{
				"api_prefix":"academic","path":"/api/v1/units","value_key":"id","label_key":"display_name","limit":20,"search":{"param":"search","min_chars":6}}}]`,
			want: `options_source.search.min_chars 6 fuera de 1..5`,
		},
		{
			name: "search param taken by params is rejected",
			fields: `[{"key":"u","type":"remote_select","options_source":{
				"api_prefix":"academic","path":"/api/v1/units","value_key":"id","label_key":"display_name","limit":20,"params":{"search":"x"},"search":{"param":"search"}}}]`,
			want: `options_source.search.param "search", que ya es otro parámetro`,
		},
		{
			name: "search param taken by depends_on is rejected",
			fields: `[{"key":"u","type":"remote_select","options_source":{
				"api_prefix":"academic","path":"/api/v1/units","value_key":"id","label_key":"display_name","limit":20,"depends_on":{"unit":"a"},"search":{"param":"unit"}}}]`,
			want: `options_source.search.param "unit", que ya es otro parámetro`,
		},
		{
			name: "search param taken by params_from is rejected",
			fields: `[{"key":"u","type":"remote_select","options_source":{
				"api_prefix":"academic","path":"/api/v1/units","value_key":"id","label_key":"display_name","limit":20,"params_from":{"unit":"a"},"search":{"param":"unit"}}}]`,
			want: `options_source.search.param "unit", que ya es otro parámetro`,
		},
		{
			name: "search param page is rejected",
			fields: `[{"key":"u","type":"remote_select","options_source":{
				"api_prefix":"academic","path":"/api/v1/units","value_key":"id","label_key":"display_name","limit":20,"search":{"param":"page"}}}]`,
			want: `options_source.search.param "page", que ya es otro parámetro`,
		},
		{
			name: "search param limit is rejected",
			fields: `[{"key":"u","type":"remote_select","options_source":{
				"api_prefix":"academic","path":"/api/v1/units","value_key":"id","label_key":"display_name","limit":20,"search":{"param":"limit"}}}]`,
			want: `options_source.search.param "limit", que ya es otro parámetro`,
		},
		{
			name: "selected_label_key without search is rejected",
			fields: `[{"key":"u","type":"remote_select","options_source":{
				"api_prefix":"academic","path":"/api/v1/units","value_key":"id","label_key":"display_name","limit":20,"selected_label_key":"unit_name"}}]`,
			want: `options_source.selected_label_key sin search`,
		},
		{
			name: "blank selected_label_key is rejected",
			fields: `[{"key":"u","type":"remote_select","options_source":{
				"api_prefix":"academic","path":"/api/v1/units","value_key":"id","label_key":"display_name","limit":20,"search":{"param":"search"},"selected_label_key":" "}}]`,
			want: `options_source.selected_label_key que no es un texto con algo`,
		},
		{
			name: "options_source without api_prefix is rejected",
			fields: `[{"key":"u","type":"remote_select","options_source":{
				"path":"/api/v1/units","value_key":"id","label_key":"display_name"}}]`,
			want: `pantalla "p": el campo "u" tiene options_source.api_prefix "", que el cliente no conoce`,
		},
		{
			name: "options_source path with a query is rejected",
			fields: `[{"key":"u","type":"remote_select","options_source":{
				"api_prefix":"academic","path":"/api/v1/units?limit=5","value_key":"id","label_key":"display_name"}}]`,
			want: `options_source.path "/api/v1/units?limit=5": va bajo /api/, sin llaves ni query`,
		},
		{
			name: "options_source path outside /api/ is rejected",
			fields: `[{"key":"u","type":"remote_select","options_source":{
				"api_prefix":"academic","path":"/units","value_key":"id","label_key":"display_name"}}]`,
			want: `options_source.path "/units": va bajo /api/, sin llaves ni query`,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := validateSlotDataForTemplate("p", "", json.RawMessage(head+tc.fields+`}`))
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

func TestValidateWriteMode(t *testing.T) {
	cases := []struct {
		name     string
		template string
		raw      string
		want     string
	}{
		{name: "form with queue", template: TemplateFormBasicName, raw: `{"rendering":"sdui","api_base_path":"/api/v1/x","write_mode":"queue","always_send":[]}`},
		{name: "form with direct", template: TemplateFormBasicName, raw: `{"rendering":"sdui","api_base_path":"/api/v1/x","write_mode":"direct","always_send":[]}`},
		{
			name:     "form without write_mode is rejected",
			template: TemplateFormBasicName,
			raw:      `{"rendering":"sdui","api_base_path":"/api/v1/x"}`,
			want:     `pantalla "p": un formulario (form-basic-v1) debe declarar write_mode`,
		},
		{
			name:     "form with empty write_mode is rejected",
			template: TemplateFormBasicName,
			raw:      `{"rendering":"sdui","api_base_path":"/api/v1/x","write_mode":""}`,
			want:     `pantalla "p": write_mode "" no es válido (queue o direct)`,
		},
		{
			name:     "form with queued is rejected",
			template: TemplateFormBasicName,
			raw:      `{"rendering":"sdui","api_base_path":"/api/v1/x","write_mode":"queued"}`,
			want:     `pantalla "p": write_mode "queued" no es válido (queue o direct)`,
		},
		{
			name:     "form with non-string is rejected",
			template: TemplateFormBasicName,
			raw:      `{"rendering":"sdui","api_base_path":"/api/v1/x","write_mode":true}`,
			want:     `pantalla "p": write_mode no es un texto`,
		},
		{name: "list without write_mode passes", template: "list-basic-v1", raw: `{"rendering":"sdui","api_base_path":"/api/v1/x"}`},
		{name: "take without write_mode passes", template: "take-v1", raw: `{"rendering":"sdui","api_base_path":"/api/v1/x"}`},
		{name: "review without write_mode passes", template: "review-v1", raw: `{"rendering":"sdui","api_base_path":"/api/v1/x"}`},
		{name: "detail without write_mode passes", template: "detail-read-v1", raw: `{"rendering":"sdui","api_base_path":"/api/v1/x"}`},
		{
			name:     "list with invalid write_mode is still rejected",
			template: "list-basic-v1",
			raw:      `{"rendering":"sdui","api_base_path":"/api/v1/x","write_mode":"queued"}`,
			want:     `pantalla "p": write_mode "queued" no es válido (queue o direct)`,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := validateSlotDataForTemplate("p", tc.template, json.RawMessage(tc.raw))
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

func TestValidateRejectsFormWithoutWriteMode(t *testing.T) {
	cases := []struct {
		name      string
		screenKey string
		slotData  string
	}{
		{
			name:      "announcement-form without write_mode",
			screenKey: ScreenAnnouncementFormKey,
			slotData:  `{"rendering":"sdui","api_base_path":"/api/v1/announcements"}`,
		},
		{
			name:      "units-form without write_mode",
			screenKey: ScreenUnitsFormKey,
			slotData:  `{"rendering":"sdui","api_base_path":"/api/v1/units"}`,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c, w := BuildContract(), BuildWorld()
			var mutated bool
			for i := range c.Screens {
				if c.Screens[i].ScreenKey == tc.screenKey {
					c.Screens[i].SlotData = json.RawMessage(tc.slotData)
					mutated = true
					break
				}
			}
			if !mutated {
				t.Fatalf("screen %q not found in contract", tc.screenKey)
			}
			err := Validate(c, w)
			if err == nil {
				t.Fatalf("Validate() = nil, want error naming %q and write_mode", tc.screenKey)
			}
			if !strings.Contains(err.Error(), tc.screenKey) || !strings.Contains(err.Error(), "write_mode") {
				t.Fatalf("Validate() = %q, want it to contain %q and %q", err, tc.screenKey, "write_mode")
			}
		})
	}
}

// TestSlotDataWithoutFieldsPasses: una pantalla que no es formulario no lleva
// `fields` y el validador no le pide nada.
func TestSlotDataWithoutFieldsPasses(t *testing.T) {
	raw := json.RawMessage(`{"rendering":"sdui","api_base_path":"/api/v1/x"}`)
	if err := validateSlotDataForTemplate("p", "", raw); err != nil {
		t.Fatalf("validateSlotDataForTemplate() = %v", err)
	}
}

// TestValidateAlwaysSend fija que todo formulario declara `always_send`: el
// cliente lo exige y no le pone valor por defecto (AR-02.6). Lo descubrió la
// entrega 2 de la HU-04.3: `period-form` salió sin él en v0.900.54.
func TestValidateAlwaysSend(t *testing.T) {
	const head = `{"rendering":"sdui","api_base_path":"/api/v1/x","write_mode":"direct"`
	cases := []struct {
		name, template, raw, want string
	}{
		{name: "empty list passes", template: TemplateFormBasicName, raw: head + `,"always_send":[]}`},
		{name: "list of keys passes", template: TemplateFormBasicName, raw: head + `,"always_send":["parent_unit_id"]}`},
		{name: "missing is rejected", template: TemplateFormBasicName, raw: head + `}`,
			want: `pantalla "p": un formulario (form-basic-v1) debe declarar always_send`},
		{name: "not a list is rejected", template: TemplateFormBasicName, raw: head + `,"always_send":"x"}`,
			want: `pantalla "p": always_send no es una lista de textos`},
		{name: "blank key is rejected", template: TemplateFormBasicName, raw: head + `,"always_send":[" "]}`,
			want: `pantalla "p": always_send lleva una clave vacía`},
		{name: "list without always_send passes", template: "list-basic-v1", raw: `{"rendering":"sdui","api_base_path":"/api/v1/x"}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := validateSlotDataForTemplate("p", tc.template, json.RawMessage(tc.raw))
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

// TestValidateShownOnlyFields fija las reglas de `edit_only` y `copyable`, las
// mismas del cliente (AR-05.5): cada mezcla prohibida nombra pantalla y campo.
func TestValidateShownOnlyFields(t *testing.T) {
	const units = `,"options_source":{"api_prefix":"academic","path":"/api/v1/units","value_key":"id","label_key":"display_name"}`
	for _, tc := range []struct{ name, field, want string }{
		{"the code of an invitation passes", `"type":"text","read_only":true,"edit_only":true,"copyable":true`, ""},
		{"edit_only on a number passes", `"type":"number","read_only":true,"edit_only":true`, ""},
		{"both in false pass anywhere", `"type":"number","edit_only":false,"copyable":false`, ""},
		{"edit_only without read_only", `"type":"text","edit_only":true`, "es edit_only: tiene que ser read_only"},
		{"edit_only with create_only", `"type":"text","edit_only":true,"create_only":true`, "es edit_only: tiene que ser read_only"},
		{"edit_only on a remote_select", `"type":"remote_select","read_only":true,"edit_only":true` + units, "es edit_only: no puede ser remote_select"},
		{"copyable without read_only", `"type":"text","copyable":true`, "es copyable: tiene que ser read_only"},
		{"copyable on a number", `"type":"number","read_only":true,"copyable":true`, `es copyable: tiene que ser de tipo text, no "number"`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			raw := `{"rendering":"sdui","api_base_path":"/api/v1/x","fields":[{"key":"a",` + tc.field + `}]}`
			want := tc.want
			if want != "" {
				want = `pantalla "p": el campo "a" ` + want
			}
			expectSlotError(t, "", raw, want)
		})
	}
}

// TestValidateAfterCreate: solo `open_item`, solo en un formulario de escritura
// directa y nunca junto a `create_outcome` (AR-05.5).
func TestValidateAfterCreate(t *testing.T) {
	const head = `{"rendering":"sdui","api_base_path":"/api/v1/x","always_send":[],"write_mode":`
	for _, tc := range []struct{ name, template, raw, want string }{
		{"open_item with direct passes", TemplateFormBasicName, head + `"direct","after_create":"open_item"}`, ""},
		{"null passes", TemplateFormBasicName, head + `"queue","after_create":null}`, ""},
		{"another value", TemplateFormBasicName, head + `"direct","after_create":"open_list"}`, `after_create "open_list" no es válido (solo open_item)`},
		{"not a text", TemplateFormBasicName, head + `"direct","after_create":true}`, "after_create true no es válido (solo open_item)"},
		{"with the queue", TemplateFormBasicName, head + `"queue","after_create":"open_item"}`, "after_create pide write_mode direct"},
		{"with create_outcome", TemplateFormBasicName, head + `"direct","after_create":"open_item","create_outcome":{}}`, "after_create y create_outcome no van juntos"},
		{"on a list", "list-basic-v1", head + `"direct","after_create":"open_item"}`, "after_create solo va en un formulario (form-basic-v1)"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			want := tc.want
			if want != "" {
				want = `pantalla "p": ` + want
			}
			expectSlotError(t, tc.template, tc.raw, want)
		})
	}
}

// expectSlotError valida raw como el slot_data de la pantalla `p` y exige el
// error want, o ninguno si va vacío.
func expectSlotError(t *testing.T, template, raw, want string) {
	t.Helper()
	err := validateSlotDataForTemplate("p", template, json.RawMessage(raw))
	switch {
	case want == "" && err != nil:
		t.Fatalf("validateSlotDataForTemplate() = %v, want nil", err)
	case want != "" && (err == nil || !strings.Contains(err.Error(), want)):
		t.Fatalf("validateSlotDataForTemplate() = %v, want it to contain %q", err, want)
	}
}
