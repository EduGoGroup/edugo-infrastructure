package next

import (
	"encoding/json"
	"sort"
	"strings"
	"testing"

	"github.com/EduGoGroup/edugo-infrastructure/postgres/entities"
)

// TestContractRolesAndGrants fija los cuatro roles y lo que recibe cada uno.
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
	if len(c.Roles) != 5 || landings[RoleTeacher] != ScreenAnnouncementsListKey {
		t.Fatalf("roles = %v, landings = %v", names, landings)
	}
	if landings[RoleStudent] != ScreenMyMaterialsListKey {
		t.Errorf("student landing = %q, want %q (HU-02.1, propuesta 12)", landings[RoleStudent], ScreenMyMaterialsListKey)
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
	sort.Strings(got[RoleStudent])
	wantStudent := "content.assessments_student.attempt,content.assessments_student.read," +
		"content.materials_student.download,content.materials_student.read"
	if strings.Join(got[RoleStudent], ",") != wantStudent {
		t.Errorf("student grants = %v, want the two of their topics and the two of the assessments", got[RoleStudent])
	}
	if strings.Join(got[RoleSuperAdmin], ",") != "*" {
		t.Errorf("super_admin grants = %v, want [*]", got[RoleSuperAdmin])
	}
	sort.Strings(got[RoleTeacher])
	wantTeacher := "academic.announcements.create,academic.announcements.delete,academic.announcements.read,academic.announcements.update," +
		"academic.my_teaching.read:own," +
		"content.assessments.assign,content.assessments.create,content.assessments.delete,content.assessments.publish,content.assessments.read,content.assessments.review,content.assessments.update," +
		"content.book_sections.create,content.book_sections.delete,content.book_sections.read,content.book_sections.update," +
		"content.books.create,content.books.delete,content.books.download,content.books.read,content.books.share,content.books.update," +
		"content.materials.assign,content.materials.create,content.materials.delete,content.materials.download,content.materials.read,content.materials.update"
	if strings.Join(got[RoleTeacher], ",") != wantTeacher {
		t.Errorf("teacher grants = %v", got[RoleTeacher])
	}
}

// TestAssessmentsStudentResource fija Contenido › Mis evaluaciones con su
// lista por defecto y su toma, y la plantilla `take-v1` con su única acción.
func TestAssessmentsStudentResource(t *testing.T) {
	c := BuildContract()
	var found bool
	for _, r := range c.Resources {
		if r.Key != ResourceAssessmentsStudentKey {
			continue
		}
		found = true
		if r.DisplayName != "Mis evaluaciones" || r.ParentID == nil || r.ParentID.String() != ResourceContentID ||
			r.Icon == nil || *r.Icon != "clipboard" || r.SortOrder != 2 || r.Scope != "unit" || !r.IsMenuVisible {
			t.Errorf("assessments_student resource = %+v", r)
		}
	}
	if !found {
		t.Fatal("no assessments_student resource")
	}

	types := map[string]string{}
	for _, rs := range c.ResourceScreens {
		if rs.ResourceKey == ResourceAssessmentsStudentKey {
			types[rs.ScreenType] = rs.ScreenKey
			if rs.ScreenType == "list" && !rs.IsDefault {
				t.Errorf("the list of assessments_student is not the default")
			}
		}
	}
	if types["list"] != ScreenAssignedAssessmentsListKey || types["take"] != ScreenAssessmentTakeKey ||
		types["result"] != ScreenAssessmentResultKey || len(types) != 3 {
		t.Errorf("assessments_student screens = %v", types)
	}

	for _, tpl := range c.Templates {
		if tpl.Name != "take-v1" {
			continue
		}
		if tpl.Pattern != "take" {
			t.Errorf("take-v1 pattern = %q", tpl.Pattern)
		}
		actions, err := templateActionPermissions(tpl.Definition)
		if err != nil || strings.Join(actions, ",") != "$resource$.attempt" {
			t.Errorf("take-v1 actions = %v (%v)", actions, err)
		}
		return
	}
	t.Fatal("no take-v1 template")
}

// TestWorldAccounts fija los `sub` de identity-core: el canje busca al usuario
// por ese id.
func TestWorldAccounts(t *testing.T) {
	want := map[string]string{
		"super@edugo.test":                   "00000000-0000-0000-0000-000000000001",
		"admin.sanignacio@edugo.test":        SchoolAdminUserID,
		"directora.rojas@edugo.test":         TwoSchoolsAdminUserID,
		"prof.martinez@edugo.test":           "00000000-0000-0000-0000-000000000005",
		"prof.gonzalez@edugo.test":           "00000000-0000-0000-0000-000000000006",
		"est.carlos@edugo.test":              StudentCarlosUserID,
		"est.sofia@edugo.test":               "00000000-0000-0000-0000-000000000009",
		"est.diego@edugo.test":               StudentDiegoUserID,
		"tutor.mendoza@edugo.test":           GuardianMendozaUserID,
		"tutor.castro@edugo.test":            GuardianCastroUserID,
		"prof.ibarra@edugo.test":             ApplicantTeacherUserID,
		"est.lucas@edugo.test":               ApplicantStudentUserID,
		"tutor.silva@edugo.test":             ApplicantGuardianUserID,
		"est.emilia@edugo.test":              StudentEmiliaUserID,
		"mateo.silva.relleno@edugo.test":     FillerStudentMateoUserID,
		"valentina.perez.relleno@edugo.test": FillerStudentValentinaUserID,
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
	if len(w.Schools) != 2 || len(w.Announcements) != 3 {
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
				c.Permissions = withoutPermission(c.Permissions, PermAnnouncementsDelete)
				c.Grants = withoutGrant(c.Grants, PermAnnouncementsDelete)
			},
			want: `pantalla "announcements-list": el permiso "academic.announcements.delete" de una acción`,
		},
		{
			name: "file action of the detail (slot.permission) outside the contract",
			mutate: func(c *Contract, _ *World) {
				c.Permissions = withoutPermission(c.Permissions, PermMaterialsStudentDownload)
				c.Grants = withoutGrant(c.Grants, PermMaterialsStudentDownload)
			},
			want: `pantalla "material-detail": el permiso "content.materials_student.download" de una acción`,
		},
		{
			name: "file whose key is not the one learning signs",
			mutate: func(_ *Contract, w *World) {
				w.MaterialFiles[0].FileURL = "materials/otro.pdf"
			},
			want: `archivo "fracciones-equivalentes.pdf": su clave "materials/otro.pdf"`,
		},
		{
			name: "assignment of a material that is not in the world",
			mutate: func(_ *Contract, w *World) {
				w.Materials = nil
				w.MaterialFiles = nil
			},
			want: "asignación " + MaterialAssignmentMathID,
		},
		{
			name: "start action of the take (slot.permission) outside the contract",
			mutate: func(c *Contract, _ *World) {
				c.Permissions = withoutPermission(c.Permissions, PermAssessmentsStudentAttempt)
				c.Grants = withoutGrant(c.Grants, PermAssessmentsStudentAttempt)
			},
			want: `pantalla "assessment-take": el permiso "content.assessments_student.attempt" de una acción`,
		},
		{
			name: "combined screen without any explicit path",
			mutate: func(c *Contract, _ *World) {
				c.Screens[5].SlotData = json.RawMessage(`{"rendering":"combined","api_prefix":"learning"}`)
			},
			want: `pantalla "assessment-take": la vía combinada no declara ninguna ruta`,
		},
		{
			name: "added action (slot.permission) outside the contract",
			mutate: func(c *Contract, _ *World) {
				c.Screens[1].SlotData = json.RawMessage(`{"rendering":"sdui","api_base_path":"/api/v1/announcements",` +
					`"actions_added":[{"id":"save_new","permission":"academic.announcements.publish"}]}`)
			},
			want: `pantalla "announcement-form": el permiso "academic.announcements.publish" de una acción`,
		},
		{
			name: "added action without permission",
			mutate: func(c *Contract, _ *World) {
				c.Screens[1].SlotData = json.RawMessage(`{"rendering":"sdui","api_base_path":"/api/v1/announcements",` +
					`"actions_added":[{"id":"save_new"}]}`)
			},
			want: `pantalla "announcement-form": la acción añadida "save_new" no tiene permiso`,
		},
		{
			name: "rendering that is not of the line",
			mutate: func(c *Contract, _ *World) {
				c.Screens[0].SlotData = json.RawMessage(`{"rendering":"native","api_base_path":"/api/v1/announcements"}`)
			},
			want: `pantalla "announcements-list": la vía "native" no es de la línea`,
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

func withoutPermission(in []entities.Permission, name string) []entities.Permission {
	var out []entities.Permission
	for _, p := range in {
		if p.Name != name {
			out = append(out, p)
		}
	}
	return out
}

func withoutGrant(in []entities.RoleGrant, pattern string) []entities.RoleGrant {
	var out []entities.RoleGrant
	for _, g := range in {
		if g.Pattern != pattern {
			out = append(out, g)
		}
	}
	return out
}

// InsertUsersForTest deja a la prueba de integración (paquete next_test) usar el
// insert del paquete.
var InsertUsersForTest = insert[entities.User]

// TestAnnouncementFormCreates fija lo que la HU-02.4 suma al formulario del
// anuncio: el título del modo crear y «Publicar», con el permiso de crear y
// solo en ese modo.
func TestAnnouncementFormCreates(t *testing.T) {
	var form *entities.ScreenInstance
	screens := BuildContract().Screens
	for i := range screens {
		if screens[i].ScreenKey == ScreenAnnouncementFormKey {
			form = &screens[i]
		}
	}
	if form == nil {
		t.Fatalf("no está %q", ScreenAnnouncementFormKey)
	}
	var slot struct {
		Title        string `json:"title"`
		EditTitle    string `json:"edit_title"`
		ActionsAdded []struct {
			ID         string `json:"id"`
			Scope      string `json:"scope"`
			Label      string `json:"label"`
			Permission string `json:"permission"`
			Condition  string `json:"condition"`
			EventID    string `json:"event_id"`
			Order      int    `json:"order"`
		} `json:"actions_added"`
	}
	if err := json.Unmarshal(form.SlotData, &slot); err != nil {
		t.Fatalf("slot_data: %v", err)
	}
	if slot.Title != "Nuevo anuncio" || slot.EditTitle != "Editar anuncio" {
		t.Errorf("title = %q, edit_title = %q", slot.Title, slot.EditTitle)
	}
	if len(slot.ActionsAdded) != 1 {
		t.Fatalf("actions_added = %d, quiero 1", len(slot.ActionsAdded))
	}
	got := slot.ActionsAdded[0]
	if got.ID != "save_new" || got.Scope != "form-submit" || got.Label != "Publicar" ||
		got.Permission != PermAnnouncementsCreate || got.Condition != "create-only" ||
		got.EventID != "submit-form" || got.Order != 10 {
		t.Errorf("save_new = %+v", got)
	}
}
