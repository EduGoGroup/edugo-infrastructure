package next

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

// knownFieldTypes son los tipos de campo de un formulario de la línea
// (AR-04.2). El cliente tolera uno que no conoce (lo pinta «no disponible»);
// el seed no: un tipo que no está aquí no se siembra. `remote_select` lo pinta
// el cliente desde la AR-04.2b.
var knownFieldTypes = map[string]bool{
	"text":          true,
	"textarea":      true,
	"select":        true,
	"toggle":        true,
	"datetime":      true,
	"number":        true,
	"date":          true,
	"remote_select": true,
}

// optionsSource es lo que el validador mira de `options_source` en un campo
// `remote_select` (HU-04.2, propuesta 11 de la AR-04.2b). `items_key` no se
// mira: es opcional, sin ella la respuesta es la lista.
type optionsSource struct {
	APIPrefix string `json:"api_prefix"`
	Path      string `json:"path"`
	ValueKey  string `json:"value_key"`
	LabelKey  string `json:"label_key"`
	Limit     *int   `json:"limit"`
}

// knownAPIPrefixes son las APIs que el cliente sabe llamar.
var knownAPIPrefixes = map[string]bool{
	"identity": true, "academic": true, "learning": true, "platform": true,
}

// formField es lo que el validador mira de cada campo del `fields` de un
// slot_data. Lo demás (rótulo, opciones, valor por defecto) es del cliente.
type formField struct {
	Key           string         `json:"key"`
	Type          string         `json:"type"`
	Min           *float64       `json:"min"`
	Max           *float64       `json:"max"`
	Clearable     *bool          `json:"clearable"`
	OptionsSource *optionsSource `json:"options_source"`
}

// validateFormFields valida `write_mode` (a nivel de pantalla; obligatorio en
// `form-basic-v1`) y el array `fields` del slot_data, si lo lleva: cada campo
// tiene `key`, es de un tipo que la línea conoce, `clearable` y `options_source`
// solo aparecen en `remote_select`, que lleva siempre su `options_source` (con
// las reglas del cliente: ver validateOptionsSource), y si es un número su `min`
// no supera su `max`.
func validateFormFields(screenKey, templateName string, slot map[string]json.RawMessage) error {
	if err := validateWriteMode(screenKey, templateName, slot); err != nil {
		return err
	}
	raw, ok := slot["fields"]
	if !ok {
		return nil
	}
	var fields []formField
	if err := json.Unmarshal(raw, &fields); err != nil {
		return fmt.Errorf("pantalla %q: fields no es una lista de campos: %w", screenKey, err)
	}
	for i, f := range fields {
		if f.Key == "" {
			return fmt.Errorf("pantalla %q: su campo %d no tiene key", screenKey, i+1)
		}
		if !knownFieldTypes[f.Type] {
			return fmt.Errorf("pantalla %q: el campo %q es de tipo %q, que la línea no conoce", screenKey, f.Key, f.Type)
		}
		if f.Clearable != nil && f.Type != "remote_select" {
			return fmt.Errorf("pantalla %q: el campo %q declara clearable pero no es remote_select", screenKey, f.Key)
		}
		if (f.OptionsSource != nil) != (f.Type == "remote_select") {
			return fmt.Errorf("pantalla %q: el campo %q es de tipo %q: options_source va en remote_select, y solo ahí", screenKey, f.Key, f.Type)
		}
		if f.OptionsSource != nil {
			if err := validateOptionsSource(screenKey, f.Key, f.OptionsSource); err != nil {
				return err
			}
		}
		if f.Type == "number" && f.Min != nil && f.Max != nil && *f.Min > *f.Max {
			return fmt.Errorf("pantalla %q: el campo %q tiene min %s mayor que max %s", screenKey, f.Key,
				strconv.FormatFloat(*f.Min, 'f', -1, 64), strconv.FormatFloat(*f.Max, 'f', -1, 64))
		}
	}
	return nil
}

func validateWriteMode(screenKey, templateName string, slot map[string]json.RawMessage) error {
	raw, ok := slot["write_mode"]
	if !ok {
		if templateName == TemplateFormBasicName {
			return fmt.Errorf("pantalla %q: un formulario (%s) debe declarar write_mode (queue o direct)", screenKey, templateName)
		}
		return nil
	}
	var mode string
	if err := json.Unmarshal(raw, &mode); err != nil {
		return fmt.Errorf("pantalla %q: write_mode no es un texto: %w", screenKey, err)
	}
	if mode != "queue" && mode != "direct" {
		return fmt.Errorf("pantalla %q: write_mode %q no es válido (queue o direct)", screenKey, mode)
	}
	return nil
}

// validateOptionsSource aplica lo que el cliente exige al leerlo: una API que
// conoce, un `path` bajo `/api/` sin llaves ni query, `value_key`, `label_key` y,
// si viene, `limit` en 1..100.
func validateOptionsSource(screenKey, fieldKey string, src *optionsSource) error {
	if !knownAPIPrefixes[src.APIPrefix] {
		return fmt.Errorf("pantalla %q: el campo %q tiene options_source.api_prefix %q, que el cliente no conoce", screenKey, fieldKey, src.APIPrefix)
	}
	if src.Path == "" {
		return fmt.Errorf("pantalla %q: el campo %q tiene options_source sin path", screenKey, fieldKey)
	}
	if !strings.HasPrefix(src.Path, "/api/") || strings.ContainsAny(src.Path, "{}?") {
		return fmt.Errorf("pantalla %q: el campo %q tiene options_source.path %q: va bajo /api/, sin llaves ni query", screenKey, fieldKey, src.Path)
	}
	if src.ValueKey == "" {
		return fmt.Errorf("pantalla %q: el campo %q tiene options_source sin value_key", screenKey, fieldKey)
	}
	if src.LabelKey == "" {
		return fmt.Errorf("pantalla %q: el campo %q tiene options_source sin label_key", screenKey, fieldKey)
	}
	if src.Limit != nil && (*src.Limit < 1 || *src.Limit > 100) {
		return fmt.Errorf("pantalla %q: el campo %q tiene options_source.limit %d fuera de 1..100", screenKey, fieldKey, *src.Limit)
	}
	return nil
}
