package next

import (
	"encoding/json"
	"testing"
)

func TestGuardianDashboardContract(t *testing.T) {
	c := BuildContract()
	if err := Validate(c, BuildWorld()); err != nil {
		t.Fatalf("Validate() = %v", err)
	}

	templatesByID := map[string]string{}
	for _, tpl := range c.Templates {
		templatesByID[tpl.ID.String()] = tpl.Pattern
	}
	permissions := map[string]bool{}
	for _, p := range c.Permissions {
		permissions[p.Name] = true
	}
	screenPerms := map[string]string{}
	var dashScreen *struct {
		pattern  string
		slotData json.RawMessage
	}
	for _, s := range c.Screens {
		if s.RequiredPermission != nil {
			screenPerms[s.ScreenKey] = *s.RequiredPermission
		}
		if s.ScreenKey == ScreenGuardianDashboardKey {
			dashScreen = &struct {
				pattern  string
				slotData json.RawMessage
			}{
				pattern:  templatesByID[s.TemplateID.String()],
				slotData: s.SlotData,
			}
		}
	}
	if dashScreen == nil {
		t.Fatalf("missing screen %q", ScreenGuardianDashboardKey)
	}
	if dashScreen.pattern != "dashboard" {
		t.Errorf("template pattern = %q, want %q", dashScreen.pattern, "dashboard")
	}

	var slot struct {
		Rendering      string `json:"rendering"`
		Title          string `json:"title"`
		PageTitle      string `json:"page_title"`
		APIPrefix      string `json:"api_prefix"`
		StatsPath      string `json:"stats_path"`
		ShortcutsLabel string `json:"shortcuts_label"`
		ErrorTitle     string `json:"error_title"`
		RetryLabel     string `json:"retry_label"`
		Metrics        []struct {
			Key        string `json:"key"`
			Label      string `json:"label"`
			Format     string `json:"format"`
			CountKey   string `json:"count_key"`
			EmptyLabel string `json:"empty_label"`
		} `json:"metrics"`
		ActionsAdded []struct {
			ID         string `json:"id"`
			Scope      string `json:"scope"`
			Label      string `json:"label"`
			Opens      string `json:"opens"`
			Permission string `json:"permission"`
		} `json:"actions_added"`
	}
	if err := json.Unmarshal(dashScreen.slotData, &slot); err != nil {
		t.Fatalf("slot_data unmarshal: %v", err)
	}
	if slot.Rendering != RenderingCombined {
		t.Errorf("rendering = %q, want %q", slot.Rendering, RenderingCombined)
	}
	if slot.APIPrefix != "academic" || slot.StatsPath != GuardianStatsAPIPath {
		t.Errorf("api_prefix/stats_path = %q/%q, want academic/%q", slot.APIPrefix, slot.StatsPath, GuardianStatsAPIPath)
	}
	if slot.Title != "Inicio" || slot.PageTitle != "Inicio" || slot.ShortcutsLabel != "Ver" ||
		slot.ErrorTitle != "No se pudo cargar el resumen" || slot.RetryLabel != "Reintentar" {
		t.Errorf("unexpected labels: %+v", slot)
	}

	wantMetrics := []struct {
		key, label, format, countKey, emptyLabel string
	}{
		{"avg_grade", "Promedio", "decimal", "grades_count", "Sin notas"},
		{"attendance_rate", "Asistencia", "percent", "attendance_count", "Sin registros"},
		{"total_subjects", "Materias", "integer", "", ""},
	}
	if len(slot.Metrics) != len(wantMetrics) {
		t.Fatalf("metrics count = %d, want %d", len(slot.Metrics), len(wantMetrics))
	}
	for i, w := range wantMetrics {
		m := slot.Metrics[i]
		if m.Key != w.key || m.Label != w.label || m.Format != w.format || m.CountKey != w.countKey || m.EmptyLabel != w.emptyLabel {
			t.Errorf("metric[%d] = %+v, want %+v", i, m, w)
		}
	}

	wantShortcuts := []struct {
		id, label, opens, perm string
	}{
		{"open-grades", "Notas", ScreenWardGradesListKey, PermMyWardsGradesReadOwn},
		{"open-attendance", "Asistencia", ScreenWardAttendanceListKey, PermMyWardsAttendanceReadOwn},
		{"open-assessments", "Evaluaciones", ScreenWardAssessmentsListKey, PermMyWardsAssessmentsReadOwn},
		{"open-materials", "Materiales", ScreenWardMaterialsListKey, PermMyWardsMaterialsReadOwn},
		{"open-announcements", "Anuncios", ScreenAnnouncementsListKey, PermAnnouncementsRead},
	}
	if len(slot.ActionsAdded) != len(wantShortcuts) {
		t.Fatalf("actions_added count = %d, want %d", len(slot.ActionsAdded), len(wantShortcuts))
	}
	for i, w := range wantShortcuts {
		a := slot.ActionsAdded[i]
		if a.ID != w.id || a.Scope != "shortcut" || a.Label != w.label || a.Opens != w.opens || a.Permission != w.perm {
			t.Errorf("shortcut[%d] = %+v, want %+v", i, a, w)
		}
		if !permissions[a.Permission] {
			t.Errorf("shortcut[%d] permission %q not in contract.Permissions", i, a.Permission)
		}
		targetPerm, ok := screenPerms[a.Opens]
		if !ok {
			t.Errorf("shortcut[%d] opens unknown screen %q", i, a.Opens)
		} else if targetPerm != a.Permission {
			t.Errorf("shortcut[%d] permission %q != target screen permission %q", i, a.Permission, targetPerm)
		}
	}

	// Rol guardian landing y dashboard.view exclusivo para guardian.
	roleNames := map[string]string{}
	var guardianLanding *string
	for _, r := range c.Roles {
		roleNames[r.ID.String()] = r.Name
		if r.Name == RoleGuardian {
			guardianLanding = r.LandingScreenKey
		}
	}
	if guardianLanding == nil || *guardianLanding != ScreenGuardianDashboardKey {
		t.Errorf("guardian landing = %v, want %q", guardianLanding, ScreenGuardianDashboardKey)
	}
	var dashGrantRoles []string
	for _, g := range c.Grants {
		if g.Pattern == PermDashboardView {
			dashGrantRoles = append(dashGrantRoles, roleNames[g.RoleID.String()])
		}
	}
	if len(dashGrantRoles) != 1 || dashGrantRoles[0] != RoleGuardian {
		t.Errorf("%s granted to roles = %v, want only [%s]", PermDashboardView, dashGrantRoles, RoleGuardian)
	}
}
