package next

import (
	"encoding/json"

	"github.com/EduGoGroup/edugo-infrastructure/postgres/entities"
)

// Claves de recursos, permisos, pantallas y rutas de las materias y sus
// sesiones del directivo (HU-04.4).
const (
	ResourceSubjectsKey         = "subjects"
	ResourceSubjectOfferingsKey = "subject_offerings"
	ResourceMembershipsKey      = "memberships"

	PermSubjectsRead           = "academic.subjects.read"
	PermSubjectsCreate         = "academic.subjects.create"
	PermSubjectsUpdate         = "academic.subjects.update"
	PermSubjectOfferingsRead   = "academic.subject_offerings.read"
	PermSubjectOfferingsCreate = "academic.subject_offerings.create"
	PermSubjectOfferingsUpdate = "academic.subject_offerings.update"
	PermMembershipsRead        = "academic.memberships.read"

	ScreenSubjectsListKey         = "subjects-list"
	ScreenSubjectFormKey          = "subject-form"
	ScreenSubjectOfferingsListKey = "subject-offerings-list"
	ScreenSubjectOfferingFormKey  = "subject-offering-form"

	SubjectsAPIBasePath          = "/api/v1/subjects"
	SubjectOfferingsAPIBasePath  = "/api/v1/subject-offerings"
	SubjectOfferingsChildAPIPath = "/api/v1/subject-offerings?subject_id={subject_id}"
	MembershipsByRoleAPIPath     = "/api/v1/memberships/by-role"

	iconSubjects    = "book"
	iconMemberships = "user-plus"
)

// subjectsListSlotData declara el catálogo paginado de materias de la escuela
// (HU-04.4, ADR 0016), sin borrar y con la acción de fila «Sesiones» que abre
// la lista hija `subject-offerings-list`.
const subjectsListSlotData = `{
  "rendering": "sdui",
  "title": "Materias",
  "page_title": "Materias",
  "api_prefix": "academic",
  "api_base_path": "` + SubjectsAPIBasePath + `",
  "pagination": { "page_param": "page", "size_param": "limit", "size": 20 },
  "items_key": "subjects",
  "total_key": "total",
  "empty_state_title": "Sin materias",
  "empty_state_description": "Todavía no hay materias registradas en la escuela.",
  "actions_removed": ["delete"],
  "columns": [
    { "key": "name", "label": "Nombre" },
    { "key": "code", "label": "Código" }
  ],
  "actions_added": [
    {
      "id": "open-offerings",
      "scope": "row",
      "label": "Sesiones",
      "icon": "` + iconSubjects + `",
      "permission": "` + PermSubjectOfferingsRead + `",
      "condition": "always",
      "event_id": "open-offerings",
      "style": "text",
      "order": 10,
      "opens": "` + ScreenSubjectOfferingsListKey + `",
      "params": { "subject_id": "id" },
      "title_from": "name"
    }
  ]
}`

// subjectFormSlotData declara el formulario directo de materias (HU-04.4):
// unidad opcional e inmutable (`create_only`), nombre obligatorio, código y
// descripción, sin borrar y con `always_send: []`.
const subjectFormSlotData = `{
  "rendering": "sdui",
  "title": "Nueva materia",
  "page_title": "Materia",
  "edit_title": "Editar materia",
  "write_mode": "direct",
  "always_send": [],
  "api_prefix": "academic",
  "api_base_path": "` + SubjectsAPIBasePath + `",
  "item_path": "/{id}",
  "actions_removed": ["delete"],
  "fields": [
    { "key": "academic_unit_id", "label": "Unidad", "type": "remote_select", "create_only": true,
      "options_source": { "api_prefix": "academic", "path": "` + UnitsAPIBasePath + `", "items_key": "units",
        "value_key": "id", "label_key": "display_name", "params": { "is_active": "true" },
        "limit": 100, "total_key": "total" } },
    { "key": "name", "label": "Nombre", "type": "text", "required": true },
    { "key": "code", "label": "Código", "type": "text" },
    { "key": "description", "label": "Descripción", "type": "textarea" }
  ],
  "texts": {
    "loading": "Cargando la materia…",
    "forbidden": "No puedes editar esta materia",
    "not_found": "La materia ya no existe"
  },
  "errors": [
    { "code": "SUBJECT_NAME_ALREADY_EXISTS", "field": "name", "message": "Ya hay una materia con ese nombre" },
    { "code": "UNIT_NOT_FOUND", "field": "academic_unit_id", "message": "Esa unidad ya no existe" }
  ]
}`

// subjectOfferingsListSlotData declara la lista hija de sesiones de una materia
// (HU-04.4): estrena `form` para abrir `subject-offering-form` desde la hija,
// filtra por query `?subject_id={subject_id}` (propuesta 8), lleva el filtro
// de unidad de la AR-04.6 y relabela `create` como «Nueva sesión» (menor 11). La
// acción de fila «Alumnos» abre `offering-roster-list` (HU-04.6).
const subjectOfferingsListSlotData = `{
  "rendering": "sdui",
  "title": "Sesiones",
  "page_title": "Sesiones",
  "form": "` + ScreenSubjectOfferingFormKey + `",
  "parent_param": "subject_id",
  "api_prefix": "academic",
  "api_base_path": "` + SubjectOfferingsChildAPIPath + `",
  "pagination": { "page_param": "page", "size_param": "limit", "size": 20 },
  "items_key": "offerings",
  "total_key": "total",
  "empty_state_title": "Sin sesiones",
  "empty_state_description": "Todavía no hay sesiones registradas para esta materia.",
  "actions_removed": ["delete"],
  "columns": [
    { "key": "academic_unit_name", "label": "Unidad" },
    { "key": "section_label", "label": "Sección" },
    { "key": "period_name", "label": "Período" },
    { "key": "teacher_name", "label": "Docente" }
  ],
  "unit_filter": {
    "param": "academic_unit_id",
    "label": "Unidad",
    "all_label": "Toda la escuela",
    "permission": "` + PermContextBrowseUnits + `",
    "options_source": {
      "api_prefix": "academic",
      "path": "` + UnitsAPIBasePath + `",
      "items_key": "units",
      "value_key": "id",
      "label_key": "display_name",
      "params": { "is_active": "true" },
      "limit": 100,
      "total_key": "total"
    }
  },
  "actions_added": [
    {
      "id": "create",
      "scope": "header",
      "label": "Nueva sesión",
      "icon": "plus",
      "permission": "` + PermSubjectOfferingsCreate + `",
      "condition": "always",
      "event_id": "create",
      "style": "icon",
      "order": 10
    },
    {
      "id": "roster",
      "scope": "row",
      "label": "Alumnos",
      "icon": "` + iconMemberships + `",
      "permission": "` + PermMembershipsRead + `",
      "condition": "always",
      "event_id": "roster",
      "style": "text",
      "order": 20,
      "opens": "` + ScreenOfferingRosterListKey + `",
      "params": { "offering_id": "id", "academic_unit_id": "academic_unit_id" }
    }
  ]
}`

// subjectOfferingFormSlotData declara el formulario directo de sesiones
// (HU-04.4): recibe `subject_id` de la hija por `parent_body`, encadena
// `period_id` a `academic_unit_id` con `include_ancestors=true` (P6), ofrece
// docentes de toda la escuela y declara `SUBJECT_OFFERING_INVALID_INPUT` sin
// campo para mostrarse arriba (propuesta 12).
const subjectOfferingFormSlotData = `{
  "rendering": "sdui",
  "title": "Nueva sesión",
  "page_title": "Sesión",
  "edit_title": "Editar sesión",
  "write_mode": "direct",
  "always_send": [],
  "api_prefix": "academic",
  "api_base_path": "` + SubjectOfferingsAPIBasePath + `",
  "item_path": "/{id}",
  "parent_body": { "subject_id": "subject_id" },
  "actions_removed": ["delete"],
  "fields": [
    { "key": "academic_unit_id", "label": "Unidad", "type": "remote_select", "required": true, "create_only": true,
      "options_source": { "api_prefix": "academic", "path": "` + UnitsAPIBasePath + `", "items_key": "units",
        "value_key": "id", "label_key": "display_name", "params": { "is_active": "true" },
        "limit": 100, "total_key": "total" } },
    { "key": "period_id", "label": "Período", "type": "remote_select", "required": true, "create_only": true,
      "options_source": { "api_prefix": "academic", "path": "` + PeriodsAPIBasePath + `", "items_key": "periods",
        "value_key": "id", "label_key": "name", "params": { "include_ancestors": "true" },
        "depends_on": { "academic_unit_id": "academic_unit_id" },
        "empty_label": "Esta unidad aún no tiene períodos" } },
    { "key": "teacher_membership_id", "label": "Docente", "type": "remote_select",
      "options_source": { "api_prefix": "academic", "path": "` + MembershipsByRoleAPIPath + `", "items_key": "memberships",
        "value_key": "id", "label_key": "full_name", "params": { "role_key": "teacher" },
        "limit": 100, "total_key": "total" } },
    { "key": "section_label", "label": "Sección", "type": "text" }
  ],
  "texts": {
    "loading": "Cargando la sesión…",
    "forbidden": "No puedes editar esta sesión",
    "not_found": "La sesión ya no existe"
  },
  "errors": [
    { "code": "SUBJECT_UNIT_MISMATCH", "field": "academic_unit_id", "message": "Esta materia no se da en esa unidad: solo en la suya y en las que cuelgan de ella" },
    { "code": "PERIOD_UNIT_MISMATCH", "field": "period_id", "message": "Ese período no es de esta unidad ni de una superior" },
    { "code": "SUBJECT_OFFERING_ALREADY_EXISTS", "field": "section_label", "message": "Ya hay una sesión de esta materia con esa unidad, período y sección" },
    { "code": "ACADEMIC_UNIT_REQUIRED", "field": "academic_unit_id", "message": "Elige la unidad de la sesión" },
    { "code": "UNIT_NOT_FOUND", "field": "academic_unit_id", "message": "Esa unidad ya no existe" },
    { "code": "SUBJECT_OFFERING_INVALID_INPUT", "message": "La materia, el período o el docente no son de esta escuela" }
  ]
}`

// appendSubjectsContract suma los recursos `subjects` (bajo `academic`, con
// SortOrder -2, tras `periods` -3 y delante de `announcements` 0),
// `subject_offerings` (fuera del menú, propuesta 9) y `memberships` («Miembros»,
// en el menú con SortOrder -1 desde la HU-04.5, que pone sus pantallas), los siete
// permisos, sus siete grants al directivo (ordinales 34 a 40), las cuatro
// pantallas y los tres `resource_screens` de `subjects` (HU-04.4).
func appendSubjectsContract(c *Contract) {
	c.Resources = append(c.Resources,
		entities.Resource{
			ID: id(ResourceSubjectsID), Key: ResourceSubjectsKey, DisplayName: "Materias",
			Description: ptr("Catálogo de materias de la escuela"), Icon: ptr(iconSubjects),
			ParentID:  ptr(id(ResourceAcademicID)),
			SortOrder: -2, IsMenuVisible: true, Scope: "school", IsActive: true,
		},
		entities.Resource{
			ID: id(ResourceSubjectOfferingsID), Key: ResourceSubjectOfferingsKey, DisplayName: "Sesiones",
			Description: ptr("Sesiones de cada materia por unidad, período y docente"), Icon: ptr(iconSubjects),
			SortOrder: 99, IsMenuVisible: false, Scope: "school", IsActive: true,
		},
		entities.Resource{
			ID: id(ResourceMembershipsID), Key: ResourceMembershipsKey, DisplayName: "Miembros",
			Description: ptr("Miembros y docentes de la escuela"), Icon: ptr(iconMemberships),
			ParentID:  ptr(id(ResourceAcademicID)),
			SortOrder: -1, IsMenuVisible: true, Scope: "school", IsActive: true,
		},
	)
	c.Permissions = append(c.Permissions,
		entities.Permission{
			ID: id(PermSubjectsReadID), Name: PermSubjectsRead, DisplayName: "Ver Materias",
			ResourceID: id(ResourceSubjectsID), Action: "read",
			Scope: "school", IsActive: true, IsSystem: true,
		},
		entities.Permission{
			ID: id(PermSubjectsCreateID), Name: PermSubjectsCreate, DisplayName: "Crear Materias",
			ResourceID: id(ResourceSubjectsID), Action: "create",
			Scope: "school", IsActive: true, IsSystem: true,
		},
		entities.Permission{
			ID: id(PermSubjectsUpdateID), Name: PermSubjectsUpdate, DisplayName: "Editar Materias",
			ResourceID: id(ResourceSubjectsID), Action: "update",
			Scope: "school", IsActive: true, IsSystem: true,
		},
		entities.Permission{
			ID: id(PermSubjectOfferingsReadID), Name: PermSubjectOfferingsRead, DisplayName: "Ver Sesiones",
			ResourceID: id(ResourceSubjectOfferingsID), Action: "read",
			Scope: "school", IsActive: true, IsSystem: true,
		},
		entities.Permission{
			ID: id(PermSubjectOfferingsCreateID), Name: PermSubjectOfferingsCreate, DisplayName: "Crear Sesiones",
			ResourceID: id(ResourceSubjectOfferingsID), Action: "create",
			Scope: "school", IsActive: true, IsSystem: true,
		},
		entities.Permission{
			ID: id(PermSubjectOfferingsUpdateID), Name: PermSubjectOfferingsUpdate, DisplayName: "Editar Sesiones",
			ResourceID: id(ResourceSubjectOfferingsID), Action: "update",
			Scope: "school", IsActive: true, IsSystem: true,
		},
		entities.Permission{
			ID: id(PermMembershipsReadID), Name: PermMembershipsRead, DisplayName: "Ver Miembros",
			ResourceID: id(ResourceMembershipsID), Action: "read",
			Scope: "school", IsActive: true, IsSystem: true,
		},
	)
	for _, pattern := range []string{
		PermSubjectsRead,
		PermSubjectsCreate,
		PermSubjectsUpdate,
		PermSubjectOfferingsRead,
		PermSubjectOfferingsCreate,
		PermSubjectOfferingsUpdate,
		PermMembershipsRead,
	} {
		c.Grants = append(c.Grants, entities.RoleGrant{
			ID:      derivedID(domRoleGrant, len(c.Grants)+1),
			RoleID:  id(RoleSchoolAdminID),
			Pattern: pattern,
			Effect:  "allow",
		})
	}
	c.Screens = append(c.Screens,
		entities.ScreenInstance{
			ID: id(ScreenSubjectsListID), ScreenKey: ScreenSubjectsListKey,
			TemplateID: id(TemplateListBasicID),
			Name:       "Lista de materias", Description: ptr("Catálogo de materias de la escuela"),
			SlotData: json.RawMessage(subjectsListSlotData), Scope: "school",
			RequiredPermission: ptr(PermSubjectsRead), IsActive: true,
		},
		entities.ScreenInstance{
			ID: id(ScreenSubjectFormID), ScreenKey: ScreenSubjectFormKey,
			TemplateID: id(TemplateFormBasicID),
			Name:       "Formulario de materia", Description: ptr("Crear y editar una materia"),
			SlotData: json.RawMessage(subjectFormSlotData), Scope: "school",
			RequiredPermission: ptr(PermSubjectsRead), IsActive: true,
		},
		entities.ScreenInstance{
			ID: id(ScreenSubjectOfferingsListID), ScreenKey: ScreenSubjectOfferingsListKey,
			TemplateID: id(TemplateListBasicID),
			Name:       "Sesiones de la materia", Description: ptr("Sesiones de una materia con filtro de unidad"),
			SlotData: json.RawMessage(subjectOfferingsListSlotData), Scope: "school",
			RequiredPermission: ptr(PermSubjectOfferingsRead), IsActive: true,
		},
		entities.ScreenInstance{
			ID: id(ScreenSubjectOfferingFormID), ScreenKey: ScreenSubjectOfferingFormKey,
			TemplateID: id(TemplateFormBasicID),
			Name:       "Formulario de sesión", Description: ptr("Crear y editar una sesión de materia"),
			SlotData: json.RawMessage(subjectOfferingFormSlotData), Scope: "school",
			RequiredPermission: ptr(PermSubjectOfferingsRead), IsActive: true,
		},
	)
	c.ResourceScreens = append(c.ResourceScreens,
		entities.ResourceScreen{
			ID: id(ResourceScreenSubjectsListID), ResourceID: id(ResourceSubjectsID),
			ResourceKey: ResourceSubjectsKey, ScreenKey: ScreenSubjectsListKey,
			ScreenType: "list", IsDefault: true, SortOrder: 0, IsActive: true,
		},
		entities.ResourceScreen{
			ID: id(ResourceScreenSubjectsFormID), ResourceID: id(ResourceSubjectsID),
			ResourceKey: ResourceSubjectsKey, ScreenKey: ScreenSubjectFormKey,
			ScreenType: "form", IsDefault: false, SortOrder: 1, IsActive: true,
		},
		entities.ResourceScreen{
			ID: id(ResourceScreenSubjectsOfferingsListID), ResourceID: id(ResourceSubjectsID),
			ResourceKey: ResourceSubjectsKey, ScreenKey: ScreenSubjectOfferingsListKey,
			ScreenType: "child-list", IsDefault: false, SortOrder: 2, IsActive: true,
		},
	)
}
