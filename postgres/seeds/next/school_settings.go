package next

import (
	"fmt"

	"github.com/EduGoGroup/edugo-infrastructure/postgres/entities"
	"github.com/google/uuid"
)

// Las notas de corte sembradas, en %. Son distintas a propósito: si una escuela
// usara la de la otra, con el mismo número no se vería (AR-06.3, decisión 1).
const (
	SanIgnacioPassThreshold = "60"
	AcademyPassThreshold    = "70"
)

// buildSchoolSettingsWorld enciende la IA en las dos escuelas (genera, y corrige
// con el modelo de la casa, nunca el de pago) y les da su nota de corte. El flujo
// de la corrección no se siembra: su valor por defecto, `teacher`, es el que se
// quiere.
func buildSchoolSettingsWorld(w *World) {
	for _, school := range []struct{ id, passThreshold string }{
		{SchoolSanIgnacioID, SanIgnacioPassThreshold},
		{SchoolAcademyID, AcademyPassThreshold},
	} {
		for _, setting := range []struct{ key, value string }{
			{entities.SettingLLMPipelineMode, "on"},
			{entities.SettingLLMReviewMode, "local"},
			{entities.SettingAssessmentPassThreshold, school.passThreshold},
		} {
			w.SchoolSettings = append(w.SchoolSettings, entities.SchoolSetting{
				SchoolID: id(school.id), Key: setting.key, Value: setting.value,
			})
		}
	}
}

// validateSchoolSettings exige a cada ajuste una escuela del mundo, una clave y
// un valor del catálogo, y una sola fila por escuela y clave.
func validateSchoolSettings(w World) error {
	schools := map[uuid.UUID]bool{}
	for _, s := range w.Schools {
		schools[s.ID] = true
	}
	type settingKey struct {
		school uuid.UUID
		key    string
	}
	seen := map[settingKey]bool{}
	for _, s := range w.SchoolSettings {
		if !schools[s.SchoolID] {
			return fmt.Errorf("ajuste %q: su escuela %s no está en el mundo", s.Key, s.SchoolID)
		}
		if err := entities.ValidateSetting(s.Key, s.Value); err != nil {
			return fmt.Errorf("ajuste de la escuela %s: %w", s.SchoolID, err)
		}
		k := settingKey{s.SchoolID, s.Key}
		if seen[k] {
			return fmt.Errorf("ajuste %q: repetido en la escuela %s", s.Key, s.SchoolID)
		}
		seen[k] = true
	}
	return nil
}
