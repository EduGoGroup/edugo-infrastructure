package next

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"github.com/google/uuid"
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
	APIPrefix string          `json:"api_prefix"`
	Path      string          `json:"path"`
	ValueKey  string          `json:"value_key"`
	LabelKey  string          `json:"label_key"`
	Limit     *int            `json:"limit"`
	Preselect json.RawMessage `json:"preselect"`
	// Los tres sitios de donde salen los parámetros de la query, por nombre.
	Params     map[string]json.RawMessage `json:"params"`
	DependsOn  map[string]json.RawMessage `json:"depends_on"`
	ParamsFrom map[string]json.RawMessage `json:"params_from"`
	// Elegir buscando (AR-06.26).
	Search           json.RawMessage `json:"search"`
	SelectedLabelKey json.RawMessage `json:"selected_label_key"`
}

// knownAPIPrefixes son las APIs que el cliente sabe llamar.
var knownAPIPrefixes = map[string]bool{
	"identity": true, "academic": true, "learning": true, "platform": true,
}

// formField es lo que el validador mira de cada campo del `fields` de un
// slot_data. Lo demás (rótulo, opciones, valor por defecto) es del cliente.
type formField struct {
	Key           string          `json:"key"`
	Type          string          `json:"type"`
	Min           *float64        `json:"min"`
	Max           *float64        `json:"max"`
	Clearable     *bool           `json:"clearable"`
	Required      *bool           `json:"required"`
	CreateOnly    *bool           `json:"create_only"`
	ReadOnly      *bool           `json:"read_only"`
	EditOnly      *bool           `json:"edit_only"`
	Copyable      *bool           `json:"copyable"`
	Preselect     json.RawMessage `json:"preselect"`
	OptionsSource *optionsSource  `json:"options_source"`
}

type formErrorRule struct {
	Code    string `json:"code"`
	Field   string `json:"field"`
	Message string `json:"message"`
}

// validateFormFields valida `write_mode` (a nivel de pantalla; obligatorio en
// `form-basic-v1`) y el array `fields` del slot_data, si lo lleva: cada campo
// tiene `key`, es de un tipo que la línea conoce, `clearable` y `options_source`
// solo aparecen en `remote_select`, que lleva siempre su `options_source` (con
// las reglas del cliente: ver validateOptionsSource), `read_only` no se combina
// con `required` ni con `create_only` (HU-04.5), `edit_only`, `copyable` y
// `after_create` cumplen lo que exige el cliente (HU-05.1), y si es un número su
// `min` no supera su `max`.
func validateFormFields(screenKey, templateName string, slot map[string]json.RawMessage) error {
	if err := validateWriteMode(screenKey, templateName, slot); err != nil {
		return err
	}
	if err := validateAlwaysSend(screenKey, templateName, slot); err != nil {
		return err
	}
	if err := validateParentBodySyntax(screenKey, templateName, slot); err != nil {
		return err
	}
	if err := validateAfterCreate(screenKey, templateName, slot); err != nil {
		return err
	}
	fieldKeys := map[string]bool{}
	if raw, ok := slot["fields"]; ok {
		var fields []formField
		if err := json.Unmarshal(raw, &fields); err != nil {
			return fmt.Errorf("pantalla %q: fields no es una lista de campos: %w", screenKey, err)
		}
		for i, f := range fields {
			if f.Key == "" {
				return fmt.Errorf("pantalla %q: su campo %d no tiene key", screenKey, i+1)
			}
			fieldKeys[f.Key] = true
			if !knownFieldTypes[f.Type] {
				return fmt.Errorf("pantalla %q: el campo %q es de tipo %q, que la línea no conoce", screenKey, f.Key, f.Type)
			}
			if f.Clearable != nil && f.Type != "remote_select" {
				return fmt.Errorf("pantalla %q: el campo %q declara clearable pero no es remote_select", screenKey, f.Key)
			}
			if isTrue(f.ReadOnly) && (isTrue(f.Required) || isTrue(f.CreateOnly)) {
				return fmt.Errorf("pantalla %q: el campo %q es read_only: no puede ser required ni create_only", screenKey, f.Key)
			}
			if err := validateShownOnly(screenKey, f); err != nil {
				return err
			}
			if hasJSONValue(f.Preselect) {
				return fmt.Errorf("pantalla %q: el campo %q declara preselect fuera de options_source (solo va en options_source de un remote_select)", screenKey, f.Key)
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
	}
	return validateFormErrors(screenKey, slot, fieldKeys)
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

// validateAlwaysSend exige `always_send` (lista de textos no vacíos, puede ir
// vacía) en todo formulario: el cliente lo pide y no le pone valor por defecto
// (AR-02.6, R-091). Una clave que falta se añade al seed, nunca al cliente.
func validateAlwaysSend(screenKey, templateName string, slot map[string]json.RawMessage) error {
	raw, ok := slot["always_send"]
	if !ok {
		if templateName == TemplateFormBasicName {
			return fmt.Errorf("pantalla %q: un formulario (%s) debe declarar always_send (puede ser [])", screenKey, templateName)
		}
		return nil
	}
	var keys []string
	if err := json.Unmarshal(raw, &keys); err != nil || keys == nil {
		return fmt.Errorf("pantalla %q: always_send no es una lista de textos", screenKey)
	}
	for _, k := range keys {
		if strings.TrimSpace(k) == "" {
			return fmt.Errorf("pantalla %q: always_send lleva una clave vacía", screenKey)
		}
	}
	return nil
}

// validateOptionsSource aplica lo que el cliente exige al leerlo: una API que
// conoce, un `path` bajo `/api/` sin llaves ni query, `value_key`, `label_key` y,
// si viene, `limit` en 1..100. Si busca, además, validateOptionsSearch.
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
	if hasJSONValue(src.Preselect) {
		if err := validatePreselect(screenKey, fieldKey, src.Preselect); err != nil {
			return err
		}
	}
	return validateOptionsSearch(screenKey, fieldKey, src)
}

// validateOptionsSearch aplica las reglas del cliente a un campo que busca en
// el servidor (AR-06.26): `search` lleva solo `param` y `min_chars` (1..5), pide
// `limit`, su `param` no choca con otro de la query, y `selected_label_key` no va
// sin él.
func validateOptionsSearch(screenKey, fieldKey string, src *optionsSource) error {
	if !hasJSONValue(src.Search) {
		if hasJSONValue(src.SelectedLabelKey) {
			return fmt.Errorf("pantalla %q: el campo %q tiene options_source.selected_label_key sin search", screenKey, fieldKey)
		}
		return nil
	}
	var search struct {
		Param    string `json:"param"`
		MinChars *int   `json:"min_chars"`
	}
	dec := json.NewDecoder(bytes.NewReader(src.Search))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&search); err != nil {
		return fmt.Errorf("pantalla %q: el campo %q tiene options_source.search inválido: %w", screenKey, fieldKey, err)
	}
	if strings.TrimSpace(search.Param) == "" {
		return fmt.Errorf("pantalla %q: el campo %q tiene options_source.search sin param", screenKey, fieldKey)
	}
	if src.Limit == nil {
		return fmt.Errorf("pantalla %q: el campo %q tiene options_source.search sin limit", screenKey, fieldKey)
	}
	taken := search.Param == "page" || search.Param == "limit"
	for _, query := range []map[string]json.RawMessage{src.Params, src.DependsOn, src.ParamsFrom} {
		if _, ok := query[search.Param]; ok {
			taken = true
		}
	}
	if taken {
		return fmt.Errorf("pantalla %q: el campo %q tiene options_source.search.param %q, que ya es otro parámetro", screenKey, fieldKey, search.Param)
	}
	if search.MinChars != nil && (*search.MinChars < 1 || *search.MinChars > 5) {
		return fmt.Errorf("pantalla %q: el campo %q tiene options_source.search.min_chars %d fuera de 1..5", screenKey, fieldKey, *search.MinChars)
	}
	if hasJSONValue(src.SelectedLabelKey) {
		var key string
		if err := json.Unmarshal(src.SelectedLabelKey, &key); err != nil || strings.TrimSpace(key) == "" {
			return fmt.Errorf("pantalla %q: el campo %q tiene options_source.selected_label_key que no es un texto con algo", screenKey, fieldKey)
		}
	}
	return nil
}

func validatePreselect(screenKey, fieldKey string, raw json.RawMessage) error {
	var rule struct {
		Missing string `json:"missing"`
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&rule); err != nil {
		return fmt.Errorf("pantalla %q: el campo %q tiene options_source.preselect inválido: %w", screenKey, fieldKey, err)
	}
	if strings.TrimSpace(rule.Missing) == "" {
		return fmt.Errorf("pantalla %q: el campo %q tiene options_source.preselect sin missing", screenKey, fieldKey)
	}
	return nil
}

func validateFormErrors(screenKey string, slot map[string]json.RawMessage, fieldKeys map[string]bool) error {
	raw, ok := slot["errors"]
	if !ok {
		return nil
	}
	var rules []formErrorRule
	if err := json.Unmarshal(raw, &rules); err != nil {
		return fmt.Errorf("pantalla %q: errors no es una lista de reglas: %w", screenKey, err)
	}
	for i, e := range rules {
		if strings.TrimSpace(e.Code) == "" {
			return fmt.Errorf("pantalla %q: la regla %d de errors no tiene code", screenKey, i+1)
		}
		if strings.TrimSpace(e.Message) == "" {
			return fmt.Errorf("pantalla %q: el error %q no tiene message", screenKey, e.Code)
		}
		if e.Field != "" && !fieldKeys[e.Field] {
			return fmt.Errorf("pantalla %q: el error %q apunta al campo %q, que no está en fields", screenKey, e.Code, e.Field)
		}
	}
	return nil
}

// validateShownOnly aplica las reglas de `edit_only` y `copyable` (AR-05.5):
// son de un valor que solo se enseña. Cualquier otra mezcla es un error de
// contrato en el cliente, que no abre el formulario.
func validateShownOnly(screenKey string, f formField) error {
	switch {
	case isTrue(f.EditOnly) && !isTrue(f.ReadOnly):
		return fmt.Errorf("pantalla %q: el campo %q es edit_only: tiene que ser read_only", screenKey, f.Key)
	case isTrue(f.EditOnly) && f.Type == "remote_select":
		return fmt.Errorf("pantalla %q: el campo %q es edit_only: no puede ser remote_select", screenKey, f.Key)
	case isTrue(f.Copyable) && !isTrue(f.ReadOnly):
		return fmt.Errorf("pantalla %q: el campo %q es copyable: tiene que ser read_only", screenKey, f.Key)
	case isTrue(f.Copyable) && f.Type != "text":
		return fmt.Errorf("pantalla %q: el campo %q es copyable: tiene que ser de tipo text, no %q", screenKey, f.Key, f.Type)
	}
	return nil
}

// validateAfterCreate exige que `after_create`, si viene, vaya en un formulario,
// valga `open_item`, sea de escritura directa y no conviva con `create_outcome`
// (AR-05.5).
func validateAfterCreate(screenKey, templateName string, slot map[string]json.RawMessage) error {
	raw, ok := slot["after_create"]
	if !ok || !hasJSONValue(raw) {
		return nil
	}
	if templateName != "" && templateName != TemplateFormBasicName {
		return fmt.Errorf("pantalla %q: after_create solo va en un formulario (%s)", screenKey, TemplateFormBasicName)
	}
	var what string
	if err := json.Unmarshal(raw, &what); err != nil || what != "open_item" {
		return fmt.Errorf("pantalla %q: after_create %s no es válido (solo open_item)", screenKey, raw)
	}
	var mode string
	if err := json.Unmarshal(slot["write_mode"], &mode); err != nil || mode != "direct" {
		return fmt.Errorf("pantalla %q: after_create pide write_mode direct", screenKey)
	}
	if hasJSONValue(slot["create_outcome"]) {
		return fmt.Errorf("pantalla %q: after_create y create_outcome no van juntos", screenKey)
	}
	return nil
}

func isTrue(b *bool) bool { return b != nil && *b }

func hasJSONValue(raw json.RawMessage) bool {
	trimmed := bytes.TrimSpace(raw)
	return len(trimmed) > 0 && !bytes.Equal(trimmed, []byte("null"))
}

// validateParentBodySyntax exige que `parent_body`, si viene, vaya solo en un
// formulario y sea un mapa no vacío de clave del cuerpo → parámetro de la hija.
func validateParentBodySyntax(screenKey, templateName string, slot map[string]json.RawMessage) error {
	raw, ok := slot["parent_body"]
	if !ok || !hasJSONValue(raw) {
		return nil
	}
	if templateName != "" && templateName != TemplateFormBasicName {
		return fmt.Errorf("pantalla %q: parent_body solo va en un formulario (%s)", screenKey, TemplateFormBasicName)
	}
	var pb map[string]string
	if err := json.Unmarshal(raw, &pb); err != nil {
		return fmt.Errorf("pantalla %q: parent_body no es un mapa de clave de cuerpo a parámetro: %w", screenKey, err)
	}
	if len(pb) == 0 {
		return fmt.Errorf("pantalla %q: parent_body no puede ir vacío", screenKey)
	}
	for bodyKey, param := range pb {
		if strings.TrimSpace(bodyKey) == "" {
			return fmt.Errorf("pantalla %q: parent_body lleva una clave de cuerpo vacía", screenKey)
		}
		if strings.TrimSpace(param) == "" {
			return fmt.Errorf("pantalla %q: parent_body[%q] no nombra el parámetro de la hija", screenKey, bodyKey)
		}
	}
	return nil
}

// validateParentBodies cruza `form`, `parent_param` y `parent_body` en todas
// las pantallas del contrato (HU-04.4): una lista que declara `form` apunta a
// un formulario que existe, y cada parámetro que nombra un `parent_body` es el
// `parent_param` de alguna hija que abre ese formulario.
func validateParentBodies(c Contract) error {
	templateNames := make(map[uuid.UUID]string, len(c.Templates))
	for _, tpl := range c.Templates {
		templateNames[tpl.ID] = tpl.Name
	}
	type screenMeta struct {
		templateName string
		form         string
		parentParam  string
		parentBody   map[string]string
	}
	metas := make(map[string]screenMeta, len(c.Screens))
	for _, s := range c.Screens {
		var slot struct {
			Form        string            `json:"form"`
			ParentParam string            `json:"parent_param"`
			ParentBody  map[string]string `json:"parent_body"`
		}
		if err := json.Unmarshal(s.SlotData, &slot); err != nil {
			return fmt.Errorf("pantalla %q: form, parent_param o parent_body no tienen la forma esperada: %w", s.ScreenKey, err)
		}
		metas[s.ScreenKey] = screenMeta{
			templateName: templateNames[s.TemplateID],
			form:         slot.Form,
			parentParam:  slot.ParentParam,
			parentBody:   slot.ParentBody,
		}
	}
	childParamsByForm := map[string]map[string]bool{}
	for _, s := range c.Screens {
		m := metas[s.ScreenKey]
		if m.form == "" {
			continue
		}
		target, ok := metas[m.form]
		if !ok {
			return fmt.Errorf("pantalla %q: su form %q no está en el contrato", s.ScreenKey, m.form)
		}
		if target.templateName != TemplateFormBasicName {
			return fmt.Errorf("pantalla %q: su form %q no es un formulario (%s)", s.ScreenKey, m.form, TemplateFormBasicName)
		}
		if strings.TrimSpace(m.parentParam) != "" {
			if childParamsByForm[m.form] == nil {
				childParamsByForm[m.form] = map[string]bool{}
			}
			childParamsByForm[m.form][m.parentParam] = true
		}
	}
	for _, s := range c.Screens {
		m := metas[s.ScreenKey]
		if len(m.parentBody) == 0 {
			continue
		}
		allowed := childParamsByForm[s.ScreenKey]
		for bodyKey, param := range m.parentBody {
			if !allowed[param] {
				return fmt.Errorf("pantalla %q: parent_body[%q] pide %q, que no es el parent_param de ninguna hija que la abra", s.ScreenKey, bodyKey, param)
			}
		}
	}
	return nil
}
