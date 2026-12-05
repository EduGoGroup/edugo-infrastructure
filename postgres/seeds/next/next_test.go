package next

import (
	"encoding/json"
	"sort"
	"strings"
	"testing"

	"github.com/EduGoGroup/edugo-infrastructure/postgres/entities"
)

// TestContractPermissionKeys fija las claves de permiso de la línea: las cuatro
// de anuncios y ninguna más. El cruce con enum.AllPermissions de edugo-shared
// vive en edugo-dev-environment (este módulo no importa edugo-shared).
func TestContractPermissionKeys(t *testing.T) {
	want := []string{
		"academic.announcements.create",
		"academic.announcements.delete",
		"academic.announcements.read",
		"academic.announcements.update",
	}
	var got []string
	for _, p := range BuildContract().Permissions {
		got = append(got, p.Name)
	}
	sort.Strings(got)
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Errorf("permission keys = %v, want %v", got, want)
	}
}

// TestContractRolesAndGrants fija los tres roles y lo que recibe cada uno.
func TestContractRolesAndGrants(t *testing.T) {
	c := BuildContract()
	names := map[string]string{}
	landings := map[string]string{}
	for _, r := range c.Roles {
		names[r.ID.String()] = r.Name
		if r.LandingScreenKey != nil {
			landings[r.Name] = *r.LandingScreenKey
		}
	}
	if len(c.Roles) != 3 || landings[RoleTeacher] != ScreenAnnouncementsListKey {
		t.Fatalf("roles = %v, landings = %v", names, landings)
	}
	if _, ok := landings[RoleStudent]; ok {
		t.Errorf("student landing = %q, want NULL until HU-02.1", landings[RoleStudent])
	}
	if _, ok := landings[RoleSuperAdmin]; ok {
		t.Errorf("super_admin landing = %q, want NULL", landings[RoleSuperAdmin])
	}

	got := map[string][]string{}
	for _, g := range c.Grants {
		if g.Effect != "allow" {
			t.Errorf("grant %q has effect %q", g.Pattern, g.Effect)
		}
		got[names[g.RoleID.String()]] = append(got[names[g.RoleID.String()]], g.Pattern)
	}
	if len(got[RoleStudent]) != 0 {
		t.Errorf("student grants = %v, want none", got[RoleStudent])
	}
	if strings.Join(got[RoleSuperAdmin], ",") != "*" {
		t.Errorf("super_admin grants = %v, want [*]", got[RoleSuperAdmin])
	}
	sort.Strings(got[RoleTeacher])
	wantTeacher := "academic.announcements.create,academic.announcements.delete,academic.announcements.read,academic.announcements.update"
	if strings.Join(got[RoleTeacher], ",") != wantTeacher {
		t.Errorf("teacher grants = %v", got[RoleTeacher])
	}
}

// TestScreensCarryWhatTheClientNeeds afirma que cada instancia trae en su
// slot_data lo que hoy suple el cliente.
func TestScreensCarryWhatTheClientNeeds(t *testing.T) {
	slots := map[string]map[string]any{}
	for _, s := range BuildContract().Screens {
		var slot map[string]any
		if err := json.Unmarshal(s.SlotData, &slot); err != nil {
			t.Fatalf("screen %q: slot_data: %v", s.ScreenKey, err)
		}
		slots[s.ScreenKey] = slot
		if slot["rendering"] != "sdui" {
			t.Errorf("screen %q: rendering = %v, want sdui", s.ScreenKey, slot["rendering"])
		}
		if slot["api_base_path"] != "/api/v1/announcements" {
			t.Errorf("screen %q: api_base_path = %v", s.ScreenKey, slot["api_base_path"])
		}
		if slot["api_prefix"] == nil {
			t.Errorf("screen %q: no api_prefix", s.ScreenKey)
		}
		if s.RequiredPermission == nil || *s.RequiredPermission != PermAnnouncementsRead {
			t.Errorf("screen %q: permission = %v", s.ScreenKey, s.RequiredPermission)
		}
	}
	if len(slots) != 2 {
		t.Fatalf("screens = %d, want 2", len(slots))
	}

	list := slots[ScreenAnnouncementsListKey]
	pagination, _ := list["pagination"].(map[string]any)
	if pagination["page_param"] != "page" || pagination["size_param"] != "per_page" || pagination["size"] != float64(10) {
		t.Errorf("list pagination = %v", list["pagination"])
	}
	if list["items_key"] != "data" || list["total_key"] != "total" {
		t.Errorf("list items_key/total_key = %v/%v", list["items_key"], list["total_key"])
	}

	form := slots[ScreenAnnouncementFormKey]
	if form["item_path"] != "/{id}" {
		t.Errorf("form item_path = %v", form["item_path"])
	}
	if always, ok := form["always_send"].([]any); !ok || len(always) != 0 {
		t.Errorf("form always_send = %v, want []", form["always_send"])
	}
}

// TestWorldAccounts fija los `sub` de identity-core: el canje busca al usuario
// por ese id.
func TestWorldAccounts(t *testing.T) {
	want := map[string]string{
		"super@edugo.test":         "00000000-0000-0000-0000-000000000001",
		"prof.martinez@edugo.test": "00000000-0000-0000-0000-000000000005",
		"est.sofia@edugo.test":     "00000000-0000-0000-0000-000000000009",
	}
	w := BuildWorld()
	if len(w.Users) != len(want) {
		t.Fatalf("users = %d, want %d", len(w.Users), len(want))
	}
	for _, u := range w.Users {
		if want[u.Email] != u.ID.String() {
			t.Errorf("user %s has id %s, want %s", u.Email, u.ID, want[u.Email])
		}
	}
	if len(w.Schools) != 2 || len(w.Announcements) != 2 {
		t.Errorf("schools = %d, announcements = %d", len(w.Schools), len(w.Announcements))
	}
}

// TestValidatePassesOnTheLine: la línea, tal como se siembra, es coherente.
func TestValidatePassesOnTheLine(t *testing.T) {
	if err := Validate(BuildContract(), BuildWorld()); err != nil {
		t.Fatalf("Validate: %v", err)
	}
}

// TestValidateNamesTheBrokenRow son los casos rojos: cada mutación rompe una
// regla y el error nombra la fila.
func TestValidateNamesTheBrokenRow(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(*Contract, *World)
		want   string
	}{
		{
			name: "screen without rendering",
			mutate: func(c *Contract, _ *World) {
				c.Screens[0].SlotData = json.RawMessage(`{"api_base_path":"/api/v1/announcements"}`)
			},
			want: `pantalla "announcements-list": a su slot_data le falta "rendering"`,
		},
		{
			name: "screen without api_base_path",
			mutate: func(c *Contract, _ *World) {
				c.Screens[1].SlotData = json.RawMessage(`{"rendering":"sdui"}`)
			},
			want: `pantalla "announcement-form": a su slot_data le falta "api_base_path"`,
		},
		{
			name:   "screen without permission",
			mutate: func(c *Contract, _ *World) { c.Screens[0].RequiredPermission = nil },
			want:   `pantalla "announcements-list": sin permiso`,
		},
		{
			name: "grant with a key that is not in the contract",
			mutate: func(c *Contract, _ *World) {
				c.Grants[1].Pattern = "academic.grades.read"
			},
			want: `grant "academic.grades.read" del rol "teacher"`,
		},
		{
			name: "wildcard outside super_admin",
			mutate: func(c *Contract, _ *World) {
				c.Grants[1].Pattern = GrantAll
			},
			want: `grant "*" del rol "teacher"`,
		},
		{
			name: "landing that is not a screen of the line",
			mutate: func(c *Contract, _ *World) {
				c.Roles[2].LandingScreenKey = ptr("dashboard-student")
			},
			want: `rol "student": su landing "dashboard-student"`,
		},
		{
			name: "action permission (slot.permission) outside the contract",
			mutate: func(c *Contract, _ *World) {
				c.Permissions = c.Permissions[:3]
				c.Grants = c.Grants[:4]
			},
			want: `pantalla "announcements-list": el permiso "academic.announcements.delete" de una acción`,
		},
		{
			name:   "repeated id",
			mutate: func(_ *Contract, w *World) { w.Units[1].ID = w.Units[0].ID },
			want:   "id repetido " + UnitSanIgnacioRootID,
		},
		{
			name: "membership with an invitation type outside the contract",
			mutate: func(c *Contract, _ *World) {
				c.InvitationTypes = c.InvitationTypes[:1]
			},
			want: "membresía " + MembershipStudentFifthAID,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c, w := BuildContract(), BuildWorld()
			tc.mutate(&c, &w)
			err := Validate(c, w)
			if err == nil {
				t.Fatalf("Validate passed, want an error containing %q", tc.want)
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Errorf("Validate error = %q, want it to contain %q", err, tc.want)
			}
			t.Logf("rojo, como debe: %v", err)
		})
	}
}

// TestSeedVersionCarriesTheContent: la versión que entra en el hash de la fila
// de versión lleva la huella de las filas, y la huella se mueve con una fila.
func TestSeedVersionCarriesTheContent(t *testing.T) {
	c, w := BuildContract(), BuildWorld()
	print := fingerprint(c, w)
	if print == unhashable || len(print) != 12 {
		t.Fatalf("fingerprint = %q, want 12 hex", print)
	}
	if want := seedVersion + "+" + print; SeedVersion() != want {
		t.Fatalf("SeedVersion() = %q, want %q", SeedVersion(), want)
	}
	if fingerprint(BuildContract(), BuildWorld()) != print {
		t.Fatal("fingerprint is not stable between two builds")
	}

	w.Announcements[0].Title += " (edited)"
	if fingerprint(c, w) == print {
		t.Fatal("a changed row did not move the fingerprint")
	}
}

// TestIDsNeverPanic: un literal malformado no entra en pánico; queda nulo y
// Validate lo nombra.
func TestIDsNeverPanic(t *testing.T) {
	if got := id("not-a-uuid"); got.String() != "00000000-0000-0000-0000-000000000000" {
		t.Fatalf("id(malformed) = %s, want the nil uuid", got)
	}
	c, w := BuildContract(), BuildWorld()
	w.Schools[0].ID = id("b1000000-0000-0000-0000-00000000000Z")
	err := Validate(c, w)
	if err == nil || !strings.Contains(err.Error(), "id nulo") {
		t.Fatalf("Validate = %v, want an error naming the nil id", err)
	}
}

// InsertUsersForTest deja a la prueba de integración (paquete next_test) usar el
// insert del paquete.
var InsertUsersForTest = insert[entities.User]
