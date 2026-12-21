package next

import (
	"encoding/json"
	"sort"
	"strings"
	"testing"

	"github.com/EduGoGroup/edugo-infrastructure/postgres/entities"
)

// TestContractPermissionKeys fija las claves de permiso de la línea: las cuatro
// de anuncios, las dos de materiales (HU-02.1), las dos de evaluaciones del
// estudiante (HU-02.2) y ninguna más. El cruce con enum.AllPermissions de edugo-shared
// vive en edugo-dev-environment (este módulo no importa edugo-shared).
func TestContractPermissionKeys(t *testing.T) {
	want := []string{
		"academic.announcements.create",
		"academic.announcements.delete",
		"academic.announcements.read",
		"academic.announcements.update",
		"academic.my_wards_assessments.read:own",
		"academic.my_wards_attendance.read:own",
		"academic.my_wards_grades.read:own",
		"academic.my_wards_materials.download",
		"academic.my_wards_materials.read:own",
		"content.assessments.create",
		"content.assessments.read",
		"content.assessments.review",
		"content.assessments_student.attempt",
		"content.assessments_student.read",
		"content.materials.download",
		"content.materials.read",
		"context.browse_units",
		"dashboard.view",
		"reports.stats.school",
	}
	want = append(want, schoolAdminUnitPermissionKeys...)
	want = append(want, schoolAdminPeriodPermissionKeys...)
	sort.Strings(want)
	var got []string
	for _, p := range BuildContract().Permissions {
		got = append(got, p.Name)
	}
	sort.Strings(got)
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Errorf("permission keys = %v, want %v", got, want)
	}
}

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
		"content.materials.download,content.materials.read"
	if strings.Join(got[RoleStudent], ",") != wantStudent {
		t.Errorf("student grants = %v, want the two of the materials and the two of the assessments", got[RoleStudent])
	}
	if strings.Join(got[RoleSuperAdmin], ",") != "*" {
		t.Errorf("super_admin grants = %v, want [*]", got[RoleSuperAdmin])
	}
	sort.Strings(got[RoleTeacher])
	wantTeacher := "academic.announcements.create,academic.announcements.delete,academic.announcements.read,academic.announcements.update," +
		"content.assessments.create,content.assessments.read,content.assessments.review"
	if strings.Join(got[RoleTeacher], ",") != wantTeacher {
		t.Errorf("teacher grants = %v", got[RoleTeacher])
	}
}

// TestScreensCarryWhatTheClientNeeds afirma que cada instancia trae en su
// slot_data lo que hoy suple el cliente. La toma (HU-02.2) va por la vía
// combinada y sin ruta base: sus rutas son las tres explícitas.
func TestScreensCarryWhatTheClientNeeds(t *testing.T) {
	basePath := map[string]string{
		ScreenAnnouncementsListKey:         AnnouncementsAPIBasePath,
		ScreenAnnouncementFormKey:          AnnouncementsAPIBasePath,
		ScreenMyMaterialsListKey:           MyMaterialsAPIBasePath,
		ScreenMaterialDetailKey:            MaterialsAPIBasePath,
		ScreenAssignedAssessmentsListKey:   AssignedAssessmentsAPIBasePath,
		ScreenAssessmentTakeKey:            "",
		ScreenAssessmentResultKey:          AttemptsAPIBasePath,
		ScreenAssessmentsManagementListKey: AssessmentsAPIBasePath,
		ScreenAssessmentReviewDashboardKey: AssessmentAttemptsAPIBasePath,
		ScreenAttemptReviewDetailKey:       "",
		ScreenWardGradesListKey:            WardGradesAPIBasePath,
		ScreenWardAttendanceListKey:        WardAttendanceAPIBasePath,
		ScreenWardAssessmentsListKey:       WardAssessmentsAPIBasePath,
		ScreenWardMaterialsListKey:         WardMaterialsAPIBasePath,
		ScreenAnnouncementDetailKey:        AnnouncementsAPIBasePath,
		ScreenGuardianDashboardKey:         "",
		ScreenWardMaterialDetailKey:        WardMaterialsAPIBasePath,
		ScreenWardAssessmentResultKey:      WardAssessmentsAPIBasePath,
		ScreenSchoolAdminDashboardKey:      "",
		ScreenUnitsListKey:                 UnitsAPIBasePath,
		ScreenUnitsFormKey:                 UnitsAPIBasePath,
		ScreenPeriodsListKey:               PeriodsAPIBasePath,
		ScreenPeriodFormKey:                PeriodsAPIBasePath,
	}
	permission := map[string]string{
		ScreenAnnouncementsListKey:         PermAnnouncementsRead,
		ScreenAnnouncementFormKey:          PermAnnouncementsRead,
		ScreenMyMaterialsListKey:           PermMaterialsRead,
		ScreenMaterialDetailKey:            PermMaterialsRead,
		ScreenAssignedAssessmentsListKey:   PermAssessmentsStudentRead,
		ScreenAssessmentTakeKey:            PermAssessmentsStudentRead,
		ScreenAssessmentResultKey:          PermAssessmentsStudentRead,
		ScreenAssessmentsManagementListKey: PermAssessmentsRead,
		ScreenAssessmentReviewDashboardKey: PermAssessmentsReview,
		ScreenAttemptReviewDetailKey:       PermAssessmentsReview,
		ScreenWardGradesListKey:            PermMyWardsGradesReadOwn,
		ScreenWardAttendanceListKey:        PermMyWardsAttendanceReadOwn,
		ScreenWardAssessmentsListKey:       PermMyWardsAssessmentsReadOwn,
		ScreenWardMaterialsListKey:         PermMyWardsMaterialsReadOwn,
		ScreenAnnouncementDetailKey:        PermAnnouncementsRead,
		ScreenGuardianDashboardKey:         PermDashboardView,
		ScreenWardMaterialDetailKey:        PermMyWardsMaterialsReadOwn,
		ScreenWardAssessmentResultKey:      PermMyWardsAssessmentsReadOwn,
		ScreenSchoolAdminDashboardKey:      PermReportsStatsSchool,
		ScreenUnitsListKey:                 PermUnitsRead,
		ScreenUnitsFormKey:                 PermUnitsRead,
		ScreenPeriodsListKey:               PermPeriodsRead,
		ScreenPeriodFormKey:                PermPeriodsRead,
	}
	rendering := map[string]string{
		ScreenAssessmentTakeKey:       RenderingCombined,
		ScreenAttemptReviewDetailKey:  RenderingCombined,
		ScreenGuardianDashboardKey:    RenderingCombined,
		ScreenSchoolAdminDashboardKey: RenderingCombined,
	}
	slots := map[string]map[string]any{}
	for _, s := range BuildContract().Screens {
		var slot map[string]any
		if err := json.Unmarshal(s.SlotData, &slot); err != nil {
			t.Fatalf("screen %q: slot_data: %v", s.ScreenKey, err)
		}
		slots[s.ScreenKey] = slot
		wantRendering := RenderingSDUI
		if r, ok := rendering[s.ScreenKey]; ok {
			wantRendering = r
		}
		if slot["rendering"] != wantRendering {
			t.Errorf("screen %q: rendering = %v, want %s", s.ScreenKey, slot["rendering"], wantRendering)
		}
		if got, _ := slot["api_base_path"].(string); got != basePath[s.ScreenKey] {
			t.Errorf("screen %q: api_base_path = %v", s.ScreenKey, slot["api_base_path"])
		}
		if slot["api_prefix"] == nil {
			t.Errorf("screen %q: no api_prefix", s.ScreenKey)
		}
		if s.RequiredPermission == nil || *s.RequiredPermission != permission[s.ScreenKey] {
			t.Errorf("screen %q: permission = %v", s.ScreenKey, s.RequiredPermission)
		}
	}
	if len(slots) != len(basePath) {
		t.Fatalf("screens = %d, want %d", len(slots), len(basePath))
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

	// La lista del estudiante no pagina (propuesta 11) y lo dice.
	mine := slots[ScreenMyMaterialsListKey]
	if mine["pagination"] != "none" || mine["items_key"] != "materials" || mine["total_key"] != "total" || mine["api_prefix"] != "learning" {
		t.Errorf("my-materials-list = %v", mine)
	}

	// El detalle, entero en el seed (propuesta 1): título, secciones en su
	// orden y la sección de archivos con sus claves.
	detail := slots[ScreenMaterialDetailKey]
	if detail["item_path"] != "/{id}" || detail["title_key"] != "title" {
		t.Errorf("material-detail item_path/title_key = %v/%v", detail["item_path"], detail["title_key"])
	}
	sections, _ := detail["sections"].([]any)
	var keys []string
	for _, section := range sections {
		entry, _ := section.(map[string]any)
		keys = append(keys, entry["key"].(string))
	}
	if strings.Join(keys, ",") != "subject_name,description" {
		t.Errorf("material-detail sections = %v", keys)
	}
	files, _ := detail["files"].(map[string]any)
	for key, want := range map[string]string{
		"items_key": "files", "id_key": "id", "name_key": "file_name", "size_key": "file_size_bytes",
		"type_key": "file_type", "download_path": "/{id}/files/{file_id}/download-url",
	} {
		if files[key] != want {
			t.Errorf("material-detail files.%s = %v, want %q", key, files[key], want)
		}
	}

	// La lista de evaluaciones (HU-02.2, decisión 5): filas anidadas, el id de
	// la fila por `row_id_key` y sin paginar.
	assigned := slots[ScreenAssignedAssessmentsListKey]
	if assigned["pagination"] != "none" || assigned["items_key"] != "assessments" || assigned["total_key"] != "total" ||
		assigned["row_id_key"] != "assessment.id" || assigned["api_prefix"] != "learning" {
		t.Errorf("assigned-assessments-list = %v", assigned)
	}
	columns, _ := assigned["columns"].([]any)
	var columnKeys []string
	for _, column := range columns {
		entry, _ := column.(map[string]any)
		columnKeys = append(columnKeys, entry["key"].(string))
	}
	if strings.Join(columnKeys, ",") != "assessment.title,assessment.subject_name,due_date" {
		t.Errorf("assigned-assessments-list columns = %v", columnKeys)
	}

	// La toma: las tres rutas de learning y los rótulos de la confirmación.
	take := slots[ScreenAssessmentTakeKey]
	for key, want := range map[string]string{
		"api_prefix": "learning", "start_path": AssessmentStartPath, "answer_path": AttemptAnswerPath,
		"submit_path": AttemptSubmitPath, "finish_label": "Finalizar", "cancel_label": "Cancelar",
	} {
		if take[key] != want {
			t.Errorf("assessment-take %s = %v, want %q", key, take[key], want)
		}
	}
	if take["confirm_text"] == nil || take["back_label"] == nil {
		t.Errorf("assessment-take without confirm_text/back_label: %v", take)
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
				c.Permissions = withoutPermission(c.Permissions, PermMaterialsDownload)
				c.Grants = withoutGrant(c.Grants, PermMaterialsDownload)
			},
			want: `pantalla "material-detail": el permiso "content.materials.download" de una acción`,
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
