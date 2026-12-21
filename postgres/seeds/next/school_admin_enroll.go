package next

import (
	"encoding/json"

	"github.com/EduGoGroup/edugo-infrastructure/postgres/entities"
)

// Claves y rutas de la inscripción de un alumno en una sesión (HU-04.6). El
// recurso `subject_offerings` nace en school_admin_subjects.go, igual que la
// acción «Alumnos» de su lista, que es de donde se llega aquí.
const (
	PermSubjectOfferingsEnroll = "academic.subject_offerings.enroll"

	ScreenOfferingRosterListKey = "offering-roster-list"
	ScreenOfferingEnrollFormKey = "offering-enroll-form"

	OfferingEnrollmentsAPIPath = "/api/v1/subject-offerings/{offering_id}/enrollments"
	OfferingEnrollAPIPath      = "/api/v1/subject-offerings/{offering_id}/enroll"
)

// offeringRosterListSlotData declara los alumnos de una sesión: una lista hija
// de otra hija, sin paginar (la ruta no pagina). «Nuevo» pide `.enroll` y no
// `$resource$.create`, así que la acción de la plantilla se quita y se añade la
// suya. No se edita ni se borra: no existe la ruta para desinscribir.
const offeringRosterListSlotData = `{
  "rendering": "sdui",
  "title": "Alumnos",
  "page_title": "Alumnos",
  "form": "` + ScreenOfferingEnrollFormKey + `",
  "parent_param": "offering_id",
  "api_prefix": "academic",
  "api_base_path": "` + OfferingEnrollmentsAPIPath + `",
  "pagination": "none",
  "items_key": "memberships",
  "total_key": "total",
  "empty_state_title": "Sin alumnos",
  "empty_state_description": "Todavía no hay alumnos inscritos en esta sesión.",
  "actions_removed": ["create", "edit", "delete"],
  "columns": [
    { "key": "full_name", "label": "Alumno" },
    { "key": "is_active", "label": "Estado", "labels": { "true": "Activo", "false": "Dado de baja" } }
  ],
  "actions_added": [
    {
      "id": "create",
      "scope": "header",
      "label": "Nuevo",
      "icon": "plus",
      "permission": "` + PermSubjectOfferingsEnroll + `",
      "condition": "always",
      "event_id": "create",
      "style": "icon",
      "order": 10
    }
  ]
}`

// offeringEnrollFormSlotData declara el formulario de solo alta que inscribe a
// un alumno. La sesión va en la ruta (`{offering_id}`), y su unidad acota la
// lista de alumnos (`params_from`): las dos llegan de la lista hija. El alumno
// viaja en un arreglo (`as_list`), y `create_outcome` dice cómo leer el 200, que
// también trae rechazos: su texto sale de aquí, no de la frase del servidor.
const offeringEnrollFormSlotData = `{
  "rendering": "sdui",
  "title": "Inscribir alumno",
  "page_title": "Inscribir alumno",
  "write_mode": "direct",
  "always_send": [],
  "api_prefix": "academic",
  "api_base_path": "` + OfferingEnrollAPIPath + `",
  "item_path": "/{id}",
  "actions_removed": ["save_new", "save", "delete"],
  "actions_added": [
    {
      "id": "save_new",
      "scope": "form-submit",
      "label": "Inscribir",
      "icon": "save",
      "permission": "` + PermSubjectOfferingsEnroll + `",
      "condition": "create-only",
      "event_id": "submit-form",
      "style": "filled",
      "order": 10
    }
  ],
  "fields": [
    { "key": "student_membership_ids", "label": "Alumno", "type": "remote_select", "required": true, "as_list": true,
      "options_source": { "api_prefix": "academic", "path": "` + MembershipsByRoleAPIPath + `", "items_key": "memberships",
        "value_key": "id", "label_key": "full_name", "params": { "role_key": "student", "is_active": "true" },
        "params_from": { "academic_unit_id": "academic_unit_id" },
        "limit": 100, "total_key": "total",
        "empty_label": "No hay alumnos activos en la unidad de esta sesión" } }
  ],
  "texts": {
    "loading": "Cargando…",
    "forbidden": "No puedes inscribir en esta sesión",
    "not_found": "La sesión ya no existe"
  },
  "errors": [
    { "code": "OFFERING_HAS_NO_TEACHER", "message": "Esta sesión no tiene docente: asígnale uno antes de inscribir" },
    { "code": "OFFERING_INACTIVE", "message": "Esta sesión está inactiva" },
    { "code": "SUBJECT_OFFERING_INVALID_INPUT", "field": "student_membership_ids", "message": "Ese alumno no es de tu escuela" }
  ],
  "create_outcome": {
    "rejected_key": "rejected",
    "done_key": "enrolled",
    "rejected_message": "Ya cursa esta materia en otra sesión de este período",
    "done_notice": "Alumno inscrito",
    "noop_notice": "Ya estaba inscrito en esta sesión"
  }
}`

// appendEnrollContract suma el permiso de inscribir, su grant al directivo
// (ordinal 42) y las dos pantallas (HU-04.6). Va al final del contrato, para no
// mover los ids de los grants ya sembrados. No llevan `resource_screens`: a las
// dos se llega por `opens` y `form`, y el bundle trae todas las pantallas.
func appendEnrollContract(c *Contract) {
	c.Permissions = append(c.Permissions, entities.Permission{
		ID: id(PermSubjectOfferingsEnrollID), Name: PermSubjectOfferingsEnroll, DisplayName: "Inscribir Alumnos",
		ResourceID: id(ResourceSubjectOfferingsID), Action: "enroll",
		Scope: "school", IsActive: true, IsSystem: true,
	})
	c.Grants = append(c.Grants, entities.RoleGrant{
		ID:      derivedID(domRoleGrant, len(c.Grants)+1),
		RoleID:  id(RoleSchoolAdminID),
		Pattern: PermSubjectOfferingsEnroll,
		Effect:  "allow",
	})
	c.Screens = append(c.Screens,
		entities.ScreenInstance{
			ID: id(ScreenOfferingRosterListID), ScreenKey: ScreenOfferingRosterListKey,
			TemplateID: id(TemplateListBasicID),
			Name:       "Alumnos de la sesión", Description: ptr("Alumnos inscritos en una sesión"),
			SlotData: json.RawMessage(offeringRosterListSlotData), Scope: "school",
			RequiredPermission: ptr(PermMembershipsRead), IsActive: true,
		},
		entities.ScreenInstance{
			ID: id(ScreenOfferingEnrollFormID), ScreenKey: ScreenOfferingEnrollFormKey,
			TemplateID: id(TemplateFormBasicID),
			Name:       "Inscribir a un alumno", Description: ptr("Inscribir a un alumno en una sesión"),
			SlotData: json.RawMessage(offeringEnrollFormSlotData), Scope: "school",
			RequiredPermission: ptr(PermSubjectOfferingsEnroll), IsActive: true,
		},
	)
}
