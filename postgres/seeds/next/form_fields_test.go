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
		{name: "remote_select is a type of the line", fields: `[{"key":"a","type":"remote_select"}]`},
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

// TestSlotDataWithoutFieldsPasses: una pantalla que no es formulario no lleva
// `fields` y el validador no le pide nada.
func TestSlotDataWithoutFieldsPasses(t *testing.T) {
	raw := json.RawMessage(`{"rendering":"sdui","api_base_path":"/api/v1/x"}`)
	if err := validateSlotData("p", raw); err != nil {
		t.Fatalf("validateSlotData() = %v", err)
	}
}
