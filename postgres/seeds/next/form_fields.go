package next

import (
	"encoding/json"
	"fmt"
	"strconv"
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

// formField es lo que el validador mira de cada campo del `fields` de un
// slot_data. Lo demás (rótulo, opciones, valor por defecto) es del cliente.
type formField struct {
	Key  string   `json:"key"`
	Type string   `json:"type"`
	Min  *float64 `json:"min"`
	Max  *float64 `json:"max"`
}

// validateFormFields mira el array `fields` del slot_data de una pantalla, si
// lo lleva: cada campo tiene `key`, es de un tipo que la línea conoce y, si es
// un número, su `min` no supera su `max`.
func validateFormFields(screenKey string, slot map[string]json.RawMessage) error {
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
		if f.Type == "number" && f.Min != nil && f.Max != nil && *f.Min > *f.Max {
			return fmt.Errorf("pantalla %q: el campo %q tiene min %s mayor que max %s", screenKey, f.Key,
				strconv.FormatFloat(*f.Min, 'f', -1, 64), strconv.FormatFloat(*f.Max, 'f', -1, 64))
		}
	}
	return nil
}
