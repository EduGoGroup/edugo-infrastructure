// Package next es la línea nueva de seed de EduGo (MVP-02, R-091): un seed
// mínimo que crece con cada MVP. Lleva juntos su contrato (roles, permisos,
// grants, recursos del menú, plantillas e instancias de pantalla) y su mundo
// (escuelas, aulas, usuarios, anuncios), y sustituye a system/ y a
// playground_v2/ en la base que lo usa: una base lleva una línea o la otra.
//
// Nació con la rodaja del MVP-01 (la entrada, el menú y los anuncios) y hoy
// lleva los roles super_admin, teacher, student, guardian y school_admin. Lo
// que sumó cada ficha está en la lista de seedVersion, más abajo.
//
// Reglas de la línea:
//   - Una fila entra con la ficha de la historia que la usa. Ningún rol,
//     permiso, recurso ni pantalla «por si acaso».
//   - Cada fila tiene una prueba que la cruza con quien la usa: Validate aquí, y
//     la tabla ruta por permiso por rol en edugo-dev-environment
//     (test/integration/next_line_routes).
//   - El seed manda y el cliente no suple: lo que una pantalla necesita para
//     pintarse (la paginación, la clave de los ítems) viaja en su slot_data.
//   - No importa nada de system/ ni de playground_v2/. Las tablas y las
//     entidades son las mismas; los ids del contrato son propios (ids.go).
//   - Queda fuera de seeds.ComputeFilesHash(): cambiarlo no toca el hash del
//     contrato de hoy. La fila de versión de una base de esta línea guarda un
//     hash propio (migrations.ExpectedContentHashForLine), que sí depende de
//     SeedVersion().
//
// Se aplica con migrations.Migrate y MigrateOptions.SeedLine = "next" (el flag
// -seed-line=next del migrador), siempre sobre una base recién recreada.
package next

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// seedVersion es la versión semántica de la línea, para quien la lee. Se sube
// al añadir o cambiar filas.
//
// 0.1.0 (2026-12-04, AR-02.2): nace con la rodaja del MVP-01.
// 0.2.0 (2026-12-05, HU-02.1): los materiales del estudiante (permisos,
// Contenido › Materiales, `my-materials-list`, `material-detail`, su landing)
// y el material de Matemáticas de 5to A con su PDF, su asignación y la
// inscripción de sofia.
// 0.3.0 (2026-12-05, HU-02.2): las evaluaciones del estudiante (dos permisos,
// Contenido › Mis evaluaciones, `assigned-assessments-list`, la plantilla
// `take-v1` y `assessment-take`) y las cinco evaluaciones de Matemáticas de
// 5to A con sus preguntas, su asignación y los dos intentos entregados de sofia.
// 0.4.0 (2026-12-06, HU-02.3): el resultado de un intento (la plantilla
// `detail-result-v1`, `assessment-result` y su enlace `result` con «Mis
// evaluaciones»). Sin datos nuevos: E-4 y la entrega de E-1 lo pintan.
// 0.5.0 (2026-12-11, HU-02.4): `announcement-form` crea: su título del modo
// crear («Nuevo anuncio») y la acción `save_new` con «Publicar». Sin filas
// nuevas: «Nuevo» ya lo trae la plantilla de la lista.
// 0.6.0 (2026-12-11, HU-02.5): revisión docente (permisos `read`, `review` y
// `create` de evaluaciones, Contenido › Evaluaciones, `assessments-management-list`
// y `assessment-review-dashboard`, dos alumnos de relleno en 5.º A, una evaluación
// propia de prof.martinez y dos intentos `pending_review`).
// 0.7.0 (2026-12-12, HU-02.6): calificación y cierre de revisión (plantilla
// `review-v1`, pantalla combinada `attempt-review-detail`, acción de fila
// `open-attempt` en `assessment-review-dashboard`, docente no titular
// prof.gonzalez en 5.º A y respuesta abierta `cancelled` en el intento
// `pending_review` de Mateo, propuesta E4).
// 0.8.0 (2026-12-15, AR-03.1): el representante en el seed nuevo (rol
// `guardian` con el único grant `academic.announcements.read`, cuentas
// `tutor.mendoza`, `tutor.castro`, `est.carlos` y `est.diego` — Diego en 5to A
// por propuesta 2 —, sus membresías, `user_roles` y los cuatro vínculos).
// 0.9.0 (2026-12-16, HU-03.3): las notas y la asistencia del representante
// (recursos `my_wards_grades` y `my_wards_attendance` bajo Académico, sus dos
// permisos `:own`, sus dos grants y las pantallas `ward-grades-list` y
// `ward-attendance-list`; materia y oferta de la Academia, inscripciones,
// cuatro notas y diez filas de asistencia).
// 0.10.0 (2026-12-16, HU-03.4): las evaluaciones, los materiales y la lectura
// de un anuncio del representante (recursos `my_wards_assessments` y
// `my_wards_materials`, sus dos permisos `:own` y grants 16 y 17, las pantallas
// `ward-assessments-list` y `ward-materials-list`, la plantilla `detail-text-v1`
// y `announcement-detail`; material sin asignar `e1…02` y anuncio de la
// Academia `a3…04`).
// 0.11.0 (2026-12-17, HU-03.5): el panel de inicio del representante (recurso
// `dashboard` «Inicio», permiso `dashboard.view`, grant 18, plantilla
// `dashboard-v1`, pantalla combinada `dashboard-guardian` y landing del rol
// `guardian` en `dashboard-guardian`).
// 0.12.0 (2026-12-17, HU-03.6): el detalle del material y el resultado de
// evaluación del acudido (permiso `academic.my_wards_materials.download`, grant
// 19 exclusivo de `guardian`, pantallas `ward-material-detail` y
// `ward-assessment-result` y sus enlaces `detail`).
// 0.13.0 (2026-12-18, AR-04.1): el directivo en el seed nuevo (rol
// `school_admin`, seis grants ordinales 20 a 25, recursos `reports` «Inicio» y
// `context`, permisos `reports.stats.school` y `context.browse_units`, tipo de
// invitación `admin`, panel `dashboard-schooladmin` y cuenta
// `admin.sanignacio@edugo.test`).
// 0.14.0 (2026-12-18, HU-04.1b): la directora de dos escuelas
// (`directora.rojas@edugo.test`, membresía sin unidad y rol `school_admin` en
// San Ignacio y en la Academia).
// 0.15.0 (2026-12-18, AR-04.2): `announcement-form` declara sus cuatro textos
// (`texts`: cargando, sin permiso, ya no existe y confirmar el borrado), que
// salen del cliente. Sin filas nuevas. Validate conoce los tipos de campo de
// un formulario (form_fields.go).
// 0.16.0 (2026-12-19, HU-04.2): recurso `units` (bajo `academic`, delante de
// `announcements`), sus cuatro permisos `academic.units.*` para el directivo,
// pantallas `units-list` y `units-form` (escritura directa, `clearable: false`,
// 6 códigos en `errors`) y atajo `open-units` del panel. Validate comprueba
// `write_mode`, `options_source` y `clearable`.
// 0.17.0 (2026-12-21, AR-04.7b): `announcement-form` declara
// `write_mode: "queue"`. Validate exige `write_mode` en toda instancia de
// `form-basic-v1`. Sin filas nuevas.
// 0.18.0 (2026-12-21, HU-04.3): recurso `periods` (bajo `academic`, entre
// `units` -4 y `announcements` 0), cuatro permisos `academic.periods.*` sin
// `.delete`, grants 30..33 del directivo, `periods-list` y `period-form`
// (`actions_removed`, `create_only`, `preselect`, acción `activate`) y atajo
// `open-periods`. Validate respeta `actions_removed` y valida `preselect`/`errors`.
// 0.18.1 (2026-12-21, HU-04.3): `period-form` declara `always_send: []`, que
// el cliente exige; Validate lo exige en toda instancia de `form-basic-v1`.
// 0.19.0 (2026-12-21, HU-04.4): recursos `subjects` (en el menú tras
// `periods`), `subject_offerings` y `memberships` (fuera del menú), siete
// permisos y grants 34..40 del directivo, cuatro pantallas (`subjects-list`,
// `subject-form`, `subject-offerings-list` con `form` y `unit_filter`, y
// `subject-offering-form` con `parent_body`), atajo `open-subjects` y
// validación de `parent_body` en `form_fields.go`.
// 0.20.0 (2026-12-21, HU-04.5): `memberships` entra en el menú («Miembros»,
// tras `subjects`), permiso `academic.memberships.update` y grant 41 del
// directivo, pantallas `memberships-list` (con `unit_filter`) y
// `memberships-form` (nombre y rol `read_only`), atajo `open-memberships` y
// validación de `read_only` en `form_fields.go`.
// 0.21.0 (2026-12-21, HU-04.6): permiso `academic.subject_offerings.enroll` y
// grant 42 del directivo, acción «Alumnos» en `subject-offerings-list` y las
// pantallas `offering-roster-list` y `offering-enroll-form`.
// 0.21.1 (2026-12-23, R-190): `subject-offering-form` declara
// `SUBJECT_UNIT_MISMATCH` bajo «Unidad». Sin filas nuevas.
// 0.22.0 (2026-12-23, R-190, el pulido): «Matemáticas» con tilde (deuda 377);
// `my-materials-list` sin `file_count` (deuda 377); la fecha de un anuncio es la
// de publicación en la lista y en la lectura, con `fallback_key` `created_at`
// para el que no la trae (bug 0223); la fila de una sesión empieza por su
// unidad, el alta de una unidad dice «Guardar» y un período sin activar,
// «Inactivo» (deuda 387). Sin filas nuevas.
// 0.23.0 (2026-12-24, AR-05.1): las admisiones (school_admin_admissions.go):
// recursos `invitations` y `join_requests`, nueve permisos y grants 43 a 51 del
// directivo, tipo `guardian`, ocho equivalencias y tres cuentas sin escuela.
// 0.24.0 (2026-12-26, HU-05.1): las invitaciones del directivo
// (school_admin_invitations.go): `invitations-list` e `invitation-form`, y
// Validate conoce `edit_only`, `copyable` y `after_create`.
// 0.25.0 (2026-12-27, HU-05.3): las solicitudes de ingreso, para aprobar o
// rechazar (school_admin_join_requests.go).
// 0.26.0 (2026-12-28, AR-06.3): los temas del alumno, aparte (student_topics.go);
// los ajustes de cada escuela (school_settings.go), vencimientos fijos en 2030 y
// dos textos de «Cerrar revisión» que dicen la verdad.
// 0.27.0 (2026-12-28, AR-06.4): los temas y las evaluaciones son de la persona, no de
// su membresía. Sin filas nuevas.
// 0.28.0 (2026-12-30, AR-06.25): las evaluaciones del docente se buscan por título.
// Sin filas nuevas.
// 0.29.0 (2026-12-30, AR-06.7): el docente edita y borra sus evaluaciones
// (teacher_assessment_edit.go), y cada una lleva una sola nota de corte.
// 0.30.0 (2026-12-31, AR-06.8): el docente publica y asigna, y tiene otra aula, otra
// materia y una alumna más (teacher_assign.go).
// 0.31.0 (2026-12-31, AR-06.26): la unidad de un miembro se elige buscando, y
// Validate conoce `search` y `selected_label_key`. Sin filas nuevas.
// 0.32.0 (2026-12-31, AR-06.10): los diez permisos de libros y secciones, del docente (books.go).
// 0.33.0 (2026-12-31, AR-06.11b): el primer libro, de prof.martinez y compartido (books.go).
// 0.34.0 (2027-01-01, AR-06.12): las dos secciones de ese libro, una de cada docente (books.go).
// 0.35.0 (2027-01-01, AR-06.13b): los cinco permisos de temas del docente y las dos secciones de su tema (teacher_topics.go).
// 0.36.0 (2027-01-01, AR-06.14): el docente asigna sus temas (teacher_topic_assign.go).
// 0.37.0 (2027-01-02, AR-06.15): los temas del acudido los lista learning, y los dos detalles de un tema enseñan sus secciones. Sin filas nuevas.
const seedVersion = "0.37.0"

// SeedVersion devuelve la versión de la línea seguida de la huella de sus
// filas ("0.1.0+a4af3634a354"). Es lo que entra en el hash de la fila de
// versión: la huella sale del contenido, así que una fila cambiada mueve ese
// hash aunque nadie se acuerde de subir seedVersion.
func SeedVersion() string {
	return seedVersion + "+" + fingerprint(BuildContract(), BuildWorld())
}

// unhashable es la huella de un contenido que no se pudo serializar. No debe
// salir nunca (las entidades son datos planos); una prueba lo afirma.
const unhashable = "unhashable"

// fingerprint resume las filas de la línea en 12 hex. También se mueve si una
// entidad compartida gana un campo: la base pasa a «desactualizada», que es el
// lado seguro.
func fingerprint(c Contract, w World) string {
	raw, err := json.Marshal(struct {
		Contract Contract
		World    World
	}{c, w})
	if err != nil {
		return unhashable
	}
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])[:12]
}

// Apply siembra la línea en una transacción: primero el contrato, luego el
// mundo. Valida antes de escribir, así que un contrato incoherente no llega a la
// base. Es re-ejecutable (OnConflict DoNothing por clave primaria), pero no
// actualiza una fila que ya existe: para eso se recrea la base.
func Apply(gdb *gorm.DB) error {
	c, w := BuildContract(), BuildWorld()
	if err := Validate(c, w); err != nil {
		return fmt.Errorf("seeds/next: %w", err)
	}
	return gdb.Transaction(func(tx *gorm.DB) error {
		if err := writeContract(tx, c); err != nil {
			return fmt.Errorf("seeds/next: contrato: %w", err)
		}
		if err := writeWorld(tx, w); err != nil {
			return fmt.Errorf("seeds/next: mundo: %w", err)
		}
		return nil
	})
}

// insert crea las filas ignorando las que ya existen por su clave primaria. El
// conflicto se limita al id: un choque por otra clave única (un email o un
// grant repetidos) es un error, no una fila que se pierde en silencio. Va
// fila a fila para que corran los hooks de la entidad (el scope_pattern de
// user_roles).
func insert[T any](tx *gorm.DB, rows []T) error {
	return insertOn(tx, rows, "id")
}

// insertOn es insert con otra clave primaria (la de una tabla sin `id`, como
// las inscripciones).
func insertOn[T any](tx *gorm.DB, rows []T, keys ...string) error {
	columns := make([]clause.Column, 0, len(keys))
	for _, key := range keys {
		columns = append(columns, clause.Column{Name: key})
	}
	for i := range rows {
		if err := tx.Clauses(clause.OnConflict{Columns: columns, DoNothing: true}).Create(&rows[i]).Error; err != nil {
			return err
		}
	}
	return nil
}

// requiredSlotKeys son las claves que toda instancia de la línea lleva en su
// slot_data, según su vía (R-092, P4). La SDUI total lleva la ruta base de su
// API, que se escribe siempre explícita (si falta, la plataforma la deriva del
// permiso: la causa de la deuda 252). La combinada (HU-02.2) lleva su prefijo
// y sus rutas, cada una explícita en una clave `*_path`
// (ver requireExplicitPath).
var requiredSlotKeys = map[string][]string{
	RenderingSDUI:     {"api_base_path"},
	RenderingCombined: {"api_prefix"},
}

// Validate cruza el contrato con el mundo, sin base. Devuelve el primer fallo
// con el nombre de la fila que lo causa:
//   - cada grant apunta a una clave de permiso del contrato; solo super_admin
//     lleva el comodín;
//   - cada pantalla tiene su permiso (y está en el contrato), su plantilla y las
//     claves de requiredSlotKeys en un slot_data que es un objeto JSON; y el
//     permiso de cada acción que hereda de la plantilla, y de cada una que
//     suma en `actions_added` (slot.permission), está en el contrato;
//   - cada landing de un rol es una pantalla del contrato o NULL;
//   - cada pantalla por recurso apunta a un recurso y a una pantalla que existen;
//   - cada membresía y cada rol de usuario apuntan a un tipo de invitación, un
//     rol y un usuario que existen;
//   - no hay ids repetidos;
//   - cada vínculo de acudido es resoluble por identity (validateGuardians);
//   - cada nota y cada asistencia es de una membresía inscrita en la oferta de
//     esa materia en su aula (validateWardRecords);
//   - cada libro es de una escuela y de una persona del mundo, y su PDF es uno
//     de los que hay (validateBooks);
//   - cada sección es de un libro confirmado, no pasa de su última página, y
//     quien la hizo es de la escuela del libro (validateBookSections).
func Validate(c Contract, w World) error {
	permissions := map[string]bool{}
	for _, p := range c.Permissions {
		permissions[p.Name] = true
	}
	roleNames := map[uuid.UUID]string{}
	for _, r := range c.Roles {
		roleNames[r.ID] = r.Name
	}
	templates := map[uuid.UUID][]templateAction{}
	templateNames := map[uuid.UUID]string{}
	for _, t := range c.Templates {
		actions, err := templateDefaultActions(t.Definition)
		if err != nil {
			return fmt.Errorf("plantilla %q: %w", t.Name, err)
		}
		templates[t.ID] = actions
		templateNames[t.ID] = t.Name
	}
	screens := map[string]bool{}
	for _, s := range c.Screens {
		screens[s.ScreenKey] = true
	}

	for _, g := range c.Grants {
		role, ok := roleNames[g.RoleID]
		if !ok {
			return fmt.Errorf("grant %q: su rol %s no está en el contrato", g.Pattern, g.RoleID)
		}
		if g.Pattern == GrantAll {
			if role != RoleSuperAdmin {
				return fmt.Errorf("grant %q del rol %q: el comodín es solo de %q", g.Pattern, role, RoleSuperAdmin)
			}
			continue
		}
		if !permissions[g.Pattern] {
			return fmt.Errorf("grant %q del rol %q: la clave no es un permiso del contrato", g.Pattern, role)
		}
	}

	for _, s := range c.Screens {
		if s.RequiredPermission == nil || *s.RequiredPermission == "" {
			return fmt.Errorf("pantalla %q: sin permiso (slot.permission)", s.ScreenKey)
		}
		if !permissions[*s.RequiredPermission] {
			return fmt.Errorf("pantalla %q: su permiso %q no es un permiso del contrato", s.ScreenKey, *s.RequiredPermission)
		}
		actions, ok := templates[s.TemplateID]
		if !ok {
			return fmt.Errorf("pantalla %q: su plantilla %s no está en el contrato", s.ScreenKey, s.TemplateID)
		}
		// slot.permission (ADR 0003): el permiso de cada acción heredada (salvo
		// las quitadas en `actions_removed`) y añadida, con `$resource$` expandido.
		resource := *s.RequiredPermission
		if i := strings.LastIndex(resource, "."); i > 0 {
			resource = resource[:i]
		}
		added, removed, err := slotActionSpec(s.ScreenKey, s.SlotData)
		if err != nil {
			return err
		}
		knownIDs := make(map[string]bool, len(actions))
		for _, a := range actions {
			knownIDs[a.ID] = true
		}
		removedSet := make(map[string]bool, len(removed))
		for _, rem := range removed {
			if rem == "" || !knownIDs[rem] {
				return fmt.Errorf("pantalla %q: actions_removed quita %q, que no existe en su plantilla", s.ScreenKey, rem)
			}
			removedSet[rem] = true
		}
		effective := make([]string, 0, len(actions)+len(added))
		for _, a := range actions {
			if !removedSet[a.ID] {
				effective = append(effective, a.Permission)
			}
		}
		effective = append(effective, added...)
		for _, action := range effective {
			permission := strings.ReplaceAll(action, "$resource$", resource)
			if !permissions[permission] {
				return fmt.Errorf("pantalla %q: el permiso %q de una acción (slot.permission) no es un permiso del contrato", s.ScreenKey, permission)
			}
		}
		if err := validateSlotDataForTemplate(s.ScreenKey, templateNames[s.TemplateID], s.SlotData); err != nil {
			return err
		}
	}

	if err := validateParentBodies(c); err != nil {
		return err
	}

	for _, r := range c.Roles {
		if r.LandingScreenKey != nil && !screens[*r.LandingScreenKey] {
			return fmt.Errorf("rol %q: su landing %q no es una pantalla del contrato", r.Name, *r.LandingScreenKey)
		}
	}

	resources := map[uuid.UUID]string{}
	for _, r := range c.Resources {
		resources[r.ID] = r.Key
	}
	for _, r := range c.Resources {
		if r.ParentID != nil {
			if _, ok := resources[*r.ParentID]; !ok {
				return fmt.Errorf("recurso %q: su padre %s no está en el contrato", r.Key, *r.ParentID)
			}
		}
	}
	for _, p := range c.Permissions {
		if _, ok := resources[p.ResourceID]; !ok {
			return fmt.Errorf("permiso %q: su recurso %s no está en el contrato", p.Name, p.ResourceID)
		}
	}
	for _, rs := range c.ResourceScreens {
		if key, ok := resources[rs.ResourceID]; !ok || key != rs.ResourceKey {
			return fmt.Errorf("pantalla por recurso %q/%q: el recurso no está en el contrato", rs.ResourceKey, rs.ScreenKey)
		}
		if !screens[rs.ScreenKey] {
			return fmt.Errorf("pantalla por recurso %q/%q: la pantalla no está en el contrato", rs.ResourceKey, rs.ScreenKey)
		}
	}

	invitationTypes := map[uuid.UUID]bool{}
	for _, t := range c.InvitationTypes {
		invitationTypes[t.ID] = true
	}
	users := map[uuid.UUID]string{}
	for _, u := range w.Users {
		users[u.ID] = u.Email
	}
	for _, m := range w.Memberships {
		if !invitationTypes[m.InvitationTypeID] {
			return fmt.Errorf("membresía %s: su tipo de invitación %s no está en el contrato", m.ID, m.InvitationTypeID)
		}
		if _, ok := users[m.UserID]; !ok {
			return fmt.Errorf("membresía %s: su usuario %s no está en el mundo", m.ID, m.UserID)
		}
	}
	for _, ur := range w.UserRoles {
		if _, ok := roleNames[ur.RoleID]; !ok {
			return fmt.Errorf("rol de usuario %s: su rol %s no está en el contrato", ur.ID, ur.RoleID)
		}
		if _, ok := users[ur.UserID]; !ok {
			return fmt.Errorf("rol de usuario %s: su usuario %s no está en el mundo", ur.ID, ur.UserID)
		}
	}
	for _, a := range w.Announcements {
		if _, ok := users[a.AuthorID]; !ok {
			return fmt.Errorf("anuncio %q: su autor %s no está en el mundo", a.Title, a.AuthorID)
		}
	}
	if err := duplicateID(c, w); err != nil {
		return err
	}
	if err := validateInvitationRoles(c, w); err != nil {
		return err
	}
	if err := validateGuardians(w); err != nil {
		return err
	}
	if err := validateMaterials(w); err != nil {
		return err
	}
	if err := validateBooks(w); err != nil {
		return err
	}
	if err := validateBookSections(w); err != nil {
		return err
	}
	if err := validateSchoolSettings(w); err != nil {
		return err
	}
	if err := validateStudentAssessments(w); err != nil {
		return err
	}
	return validateWardRecords(w)
}

// slotActionSpec lee `actions_added` (permisos explícitos sin `$resource$`) y
// `actions_removed` (ids de `default_actions` que la instancia retira).
func slotActionSpec(screenKey string, raw json.RawMessage) ([]string, []string, error) {
	var slot struct {
		ActionsAdded []struct {
			ID         string `json:"id"`
			Permission string `json:"permission"`
		} `json:"actions_added"`
		ActionsRemoved []string `json:"actions_removed"`
	}
	if err := json.Unmarshal(raw, &slot); err != nil {
		return nil, nil, fmt.Errorf("pantalla %q: slot_data no es un objeto JSON: %w", screenKey, err)
	}
	out := make([]string, 0, len(slot.ActionsAdded))
	for _, a := range slot.ActionsAdded {
		if a.Permission == "" {
			return nil, nil, fmt.Errorf("pantalla %q: la acción añadida %q no tiene permiso (slot.permission)", screenKey, a.ID)
		}
		out = append(out, a.Permission)
	}
	return out, slot.ActionsRemoved, nil
}

// validateSlotDataForTemplate exige al slot_data de una pantalla su vía, las
// claves que esa vía pide (requiredSlotKeys) y las reglas de formulario de su
// plantilla. Una vía combinada declara además al menos una ruta explícita: sin
// ella, el cliente no sabría a qué llamar.
func validateSlotDataForTemplate(screenKey, templateName string, raw json.RawMessage) error {
	var slot map[string]json.RawMessage
	if err := json.Unmarshal(raw, &slot); err != nil {
		return fmt.Errorf("pantalla %q: slot_data no es un objeto JSON: %w", screenKey, err)
	}
	rawRendering, ok := slot["rendering"]
	if !ok {
		return fmt.Errorf("pantalla %q: a su slot_data le falta %q", screenKey, "rendering")
	}
	var rendering string
	if err := json.Unmarshal(rawRendering, &rendering); err != nil {
		return fmt.Errorf("pantalla %q: su rendering no es un texto: %w", screenKey, err)
	}
	keys, known := requiredSlotKeys[rendering]
	if !known {
		return fmt.Errorf("pantalla %q: la vía %q no es de la línea", screenKey, rendering)
	}
	for _, key := range keys {
		if _, ok := slot[key]; !ok {
			return fmt.Errorf("pantalla %q: a su slot_data le falta %q", screenKey, key)
		}
	}
	if err := validateFormFields(screenKey, templateName, slot); err != nil {
		return err
	}
	if rendering == RenderingCombined {
		return requireExplicitPath(screenKey, slot)
	}
	return nil
}

// requireExplicitPath exige a una pantalla combinada al menos una clave
// `*_path`, y que cada una sea una ruta absoluta de la API.
func requireExplicitPath(screenKey string, slot map[string]json.RawMessage) error {
	found := 0
	for key, value := range slot {
		if !strings.HasSuffix(key, "_path") {
			continue
		}
		var path string
		if err := json.Unmarshal(value, &path); err != nil || !strings.HasPrefix(path, "/api/") {
			return fmt.Errorf("pantalla %q: su %q no es una ruta de la API", screenKey, key)
		}
		found++
	}
	if found == 0 {
		return fmt.Errorf("pantalla %q: la vía combinada no declara ninguna ruta (`*_path`)", screenKey)
	}
	return nil
}

// validateMaterials cruza los materiales con su mundo: cada archivo y cada
// asignación apuntan a un material que existe; cada asignación, a una oferta;
// cada inscripción, a una oferta y a una membresía; y la clave de cada archivo
// es la que learning firma.
func validateMaterials(w World) error {
	materials := map[uuid.UUID]bool{}
	for _, m := range w.Materials {
		materials[m.ID] = true
	}
	offerings := map[uuid.UUID]bool{}
	for _, o := range w.Offerings {
		offerings[o.ID] = true
	}
	memberships := map[uuid.UUID]bool{}
	for _, m := range w.Memberships {
		memberships[m.ID] = true
	}
	for _, f := range w.MaterialFiles {
		if !materials[f.MaterialID] {
			return fmt.Errorf("archivo %q: su material %s no está en el mundo", f.FileName, f.MaterialID)
		}
		if want := MaterialFileKey(f.MaterialID.String(), f.ID.String()); f.FileURL != want {
			return fmt.Errorf("archivo %q: su clave %q no es %q", f.FileName, f.FileURL, want)
		}
	}
	for _, a := range w.Assignments {
		if !materials[a.MaterialID] || !offerings[a.SubjectOfferingID] {
			return fmt.Errorf("asignación %s: su material o su oferta no están en el mundo", a.ID)
		}
	}
	for _, e := range w.Enrollments {
		if !offerings[e.OfferingID] || !memberships[e.StudentMembershipID] {
			return fmt.Errorf("inscripción %s/%s: su oferta o su membresía no están en el mundo", e.OfferingID, e.StudentMembershipID)
		}
	}
	return nil
}

// duplicateID devuelve un error si un id aparece dos veces entre el contrato y
// el mundo.
func duplicateID(c Contract, w World) error {
	groups := w.worldIDs()
	for _, r := range c.Roles {
		groups["role"] = append(groups["role"], r.ID)
	}
	for _, r := range c.Resources {
		groups["resource"] = append(groups["resource"], r.ID)
	}
	for _, r := range c.Permissions {
		groups["permission"] = append(groups["permission"], r.ID)
	}
	for _, r := range c.Grants {
		groups["grant"] = append(groups["grant"], r.ID)
	}
	for _, r := range c.InvitationTypes {
		groups["invitation_type"] = append(groups["invitation_type"], r.ID)
	}
	for _, r := range c.Templates {
		groups["template"] = append(groups["template"], r.ID)
	}
	for _, r := range c.Screens {
		groups["screen"] = append(groups["screen"], r.ID)
	}
	for _, r := range c.ResourceScreens {
		groups["resource_screen"] = append(groups["resource_screen"], r.ID)
	}
	seen := map[uuid.UUID]string{}
	for kind, ids := range groups {
		for _, v := range ids {
			if v == uuid.Nil {
				return fmt.Errorf("%s con id nulo: un literal de ids.go está malformado", kind)
			}
			if prev, ok := seen[v]; ok {
				return fmt.Errorf("id repetido %s (%s y %s)", v, prev, kind)
			}
			seen[v] = kind
		}
	}
	return nil
}

type templateAction struct {
	ID         string `json:"id"`
	Permission string `json:"permission"`
}

// templateDefaultActions devuelve las acciones por defecto de una plantilla
// con su id y permiso sin expandir.
func templateDefaultActions(definition json.RawMessage) ([]templateAction, error) {
	var parsed struct {
		DefaultActions []templateAction `json:"default_actions"`
	}
	if err := json.Unmarshal(definition, &parsed); err != nil {
		return nil, fmt.Errorf("definition no es un objeto JSON: %w", err)
	}
	for _, a := range parsed.DefaultActions {
		if a.Permission == "" {
			return nil, fmt.Errorf("la acción %q no declara permiso", a.ID)
		}
	}
	return parsed.DefaultActions, nil
}

// templateActionPermissions devuelve el permiso de cada default_action de una
// plantilla, con el marcador `$resource$` sin expandir.
func templateActionPermissions(definition json.RawMessage) ([]string, error) {
	actions, err := templateDefaultActions(definition)
	if err != nil {
		return nil, err
	}
	out := make([]string, 0, len(actions))
	for _, a := range actions {
		out = append(out, a.Permission)
	}
	return out, nil
}
