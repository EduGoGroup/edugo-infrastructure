package next

import (
	"strings"
	"testing"

	"github.com/EduGoGroup/edugo-infrastructure/postgres/entities"
)

// TestSchoolSettingsOfBothSchools fija los seis ajustes: la IA encendida en las
// dos escuelas y una nota de corte distinta en cada una (AR-06.3).
func TestSchoolSettingsOfBothSchools(t *testing.T) {
	want := map[string]string{
		SchoolSanIgnacioID + " llm.pipeline.mode":         "on",
		SchoolSanIgnacioID + " llm.review.mode":           "local",
		SchoolSanIgnacioID + " assessment.pass_threshold": "60",
		SchoolAcademyID + " llm.pipeline.mode":            "on",
		SchoolAcademyID + " llm.review.mode":              "local",
		SchoolAcademyID + " assessment.pass_threshold":    "70",
	}
	settings := BuildWorld().SchoolSettings
	if len(settings) != len(want) {
		t.Fatalf("settings = %d, want %d", len(settings), len(want))
	}
	for _, s := range settings {
		if err := entities.ValidateSetting(s.Key, s.Value); err != nil {
			t.Error(err)
		}
		k := s.SchoolID.String() + " " + s.Key
		if v, ok := want[k]; !ok || v != s.Value {
			t.Errorf("%s = %q, want %q", k, s.Value, v)
		}
		delete(want, k)
	}
	if len(want) != 0 {
		t.Errorf("missing settings: %v", want)
	}
}

// TestValidateRejectsBrokenSettings: los casos rojos de los ajustes.
func TestValidateRejectsBrokenSettings(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(w *World)
		want   string
	}{
		{"unknown key", func(w *World) { w.SchoolSettings[0].Key = "llm.unknown" }, `clave de configuración desconocida: "llm.unknown"`},
		{"value out of range", func(w *World) { w.SchoolSettings[2].Value = "101" }, `valor inválido "101" para "assessment.pass_threshold"`},
		{"school out of the world", func(w *World) { w.SchoolSettings[0].SchoolID = id(SubjectMathID) }, "su escuela " + SubjectMathID + " no está en el mundo"},
		{"repeated key", func(w *World) { w.SchoolSettings[1] = w.SchoolSettings[0] }, `ajuste "llm.pipeline.mode": repetido en la escuela ` + SchoolSanIgnacioID},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := BuildWorld()
			tc.mutate(&w)
			err := Validate(BuildContract(), w)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("Validate = %v, want it to contain %q", err, tc.want)
			}
			t.Logf("rojo, como debe: %v", err)
		})
	}
}
