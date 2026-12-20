package next

import (
	"encoding/json"
	"strings"
	"testing"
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
// campo declarado es de un tipo que la línea conoce.
func TestFormFieldsOfTheLineAreKnown(t *testing.T) {
	for _, s := range BuildContract().Screens {
		if err := validateSlotData(s.ScreenKey, s.SlotData); err != nil {
			t.Errorf("validateSlotData(%q) = %v", s.ScreenKey, err)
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
			err := validateSlotData("p", json.RawMessage(head+tc.fields+`}`))
			switch {
			case tc.want == "" && err != nil:
				t.Fatalf("validateSlotData() = %v, want nil", err)
			case tc.want != "" && err == nil:
				t.Fatalf("validateSlotData() = nil, want %q", tc.want)
			case tc.want != "" && !strings.Contains(err.Error(), tc.want):
				t.Fatalf("validateSlotData() = %q, want it to contain %q", err, tc.want)
			}
		})
	}
}

func TestValidateWriteMode(t *testing.T) {
	cases := []struct {
		name string
		raw  string
		want string
	}{
		{name: "queue", raw: `{"rendering":"sdui","api_base_path":"/api/v1/x","write_mode":"queue"}`},
		{name: "direct", raw: `{"rendering":"sdui","api_base_path":"/api/v1/x","write_mode":"direct"}`},
		{name: "absent", raw: `{"rendering":"sdui","api_base_path":"/api/v1/x"}`},
		{
			name: "queued is rejected",
			raw:  `{"rendering":"sdui","api_base_path":"/api/v1/x","write_mode":"queued"}`,
			want: `pantalla "p": write_mode "queued" no es válido (queue o direct)`,
		},
		{
			name: "non-string is rejected",
			raw:  `{"rendering":"sdui","api_base_path":"/api/v1/x","write_mode":true}`,
			want: `pantalla "p": write_mode no es un texto`,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := validateSlotData("p", json.RawMessage(tc.raw))
			switch {
			case tc.want == "" && err != nil:
				t.Fatalf("validateSlotData() = %v, want nil", err)
			case tc.want != "" && err == nil:
				t.Fatalf("validateSlotData() = nil, want %q", tc.want)
			case tc.want != "" && !strings.Contains(err.Error(), tc.want):
				t.Fatalf("validateSlotData() = %q, want it to contain %q", err, tc.want)
			}
		})
	}
}

// TestSlotDataWithoutFieldsPasses: una pantalla que no es formulario no lleva
// `fields` y el validador no le pide nada.
func TestSlotDataWithoutFieldsPasses(t *testing.T) {
	raw := json.RawMessage(`{"rendering":"sdui","api_base_path":"/api/v1/x"}`)
	if err := validateSlotData("p", raw); err != nil {
		t.Fatalf("validateSlotData() = %v", err)
	}
}
