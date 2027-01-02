package next

import (
	"encoding/json"

	"github.com/EduGoGroup/edugo-infrastructure/postgres/entities"
)

// Claves de las pantallas de la línea y la ruta base de su API.
const (
	ScreenAnnouncementsListKey = "announcements-list"
	ScreenAnnouncementFormKey  = "announcement-form"

	AnnouncementsAPIBasePath = "/api/v1/announcements"

	// La lista de materiales del estudiante (HU-02.1, propuesta 2: instancia
	// propia, como las demás `my-*`) y el detalle de un material.
	ScreenMyMaterialsListKey = "my-materials-list"
	ScreenMaterialDetailKey  = "material-detail"

	// MyMaterialsAPIBasePath es la ruta de las dos: el alumno no usa la del
	// docente, `/api/v1/materials` (AR-06.3).
	MyMaterialsAPIBasePath = "/api/v1/me/materials"

	// Las evaluaciones del estudiante (HU-02.2, decisión 5): la lista de las
	// asignadas (SDUI total, filas anidadas y sin paginar) y la toma (vía
	// combinada: los rótulos y las rutas vienen de la instancia, la conducta es
	// del cliente).
	ScreenAssignedAssessmentsListKey = "assigned-assessments-list"
	ScreenAssessmentTakeKey          = "assessment-take"

	AssignedAssessmentsAPIBasePath = "/api/v1/me/assigned-assessments"
	AssessmentStartPath            = "/api/v1/assessments/{id}/start"
	AttemptAnswerPath              = "/api/v1/attempts/{attempt_id}/answers/{index}"
	AttemptSubmitPath              = "/api/v1/attempts/{attempt_id}/submit"

	// El resultado de un intento (HU-02.3, decisión 1): el detalle genérico de
	// la HU-02.1 por SDUI total, con el bloque de respuestas. Se abre desde la
	// toma (al entregar y con «Ver mi último resultado»), nunca desde el menú.
	ScreenAssessmentResultKey = "assessment-result"

	// Las rutas del resultado: el slot data las lee de aquí y la prueba de
	// rutas de edugo-dev-environment, también.
	AttemptsAPIBasePath = "/api/v1/attempts"
	AttemptResultsPath  = "/{id}/results"
	MyAttemptsPath      = "/api/v1/me/attempts?assessment_id={assessment_id}"

	// RenderingSDUI es la vía «SDUI total» de una pantalla (R-092, P4): la marca
	// que el cliente cruza con su propia declaración.
	RenderingSDUI = "sdui"

	// RenderingCombined es la vía combinada: la instancia trae los textos y las
	// rutas, y la pantalla la pinta el cliente con su propia conducta.
	RenderingCombined = "combined"

	// TemplateFormBasicName es el nombre de la plantilla de formulario base;
	// toda instancia que la usa declara `write_mode` (AR-04.7b).
	TemplateFormBasicName = "form-basic-v1"
)

// Iconos del menú, en kebab-case: los que guarda hoy el seed de sistema para
// estos dos recursos. La plataforma los sirve tal cual y el puente del cliente
// los pasa a camelCase (`graduationCap`).
const (
	iconAcademic      = "graduation-cap"
	iconAnnouncements = "bullhorn"
	iconContent       = "book-open"
	iconMaterials     = "book"

	// iconAssessmentsStudent está en el catálogo cerrado de iconos del cliente.
	iconAssessmentsStudent = "clipboard"
)

// listBasicV1Definition es la copia propia de la plantilla list-basic-v1 del
// seed de hoy, con sus zones y sus default_actions. El compositor de la
// plataforma expande `$resource$` con el permiso de la instancia sin su último
// segmento (`academic.announcements`) y deja en slot_data.actions el permiso de
// cada acción: eso es `slot.permission` (ADR 0003).
const listBasicV1Definition = `{
  "navigation": {"topBar": {"title": "slot:page_title", "showBack": false}},
  "default_actions": [
    {"id": "create", "scope": "header", "label": "Nuevo",    "icon": "plus",   "permission": "$resource$.create", "condition": "always", "event_id": "create", "style": "icon",        "order": 10},
    {"id": "edit",   "scope": "row",    "label": "Editar",   "icon": "pencil", "permission": "$resource$.update", "condition": "always", "event_id": "edit",   "style": "icon",        "order": 10},
    {"id": "delete", "scope": "row",    "label": "Eliminar", "icon": "trash",  "permission": "$resource$.delete", "condition": "always", "event_id": "delete", "style": "destructive", "order": 20}
  ],
  "zones": [
    {"id": "search_zone", "type": "container", "slots": [
      {"id": "search_bar", "controlType": "search-bar", "bind": "slot:search_placeholder", "default": "Buscar..."}
    ]},
    {"id": "list_actions", "type": "action-group", "scope": "header", "slots": []},
    {"id": "row_actions",  "type": "action-group", "scope": "row",    "slots": []},
    {"id": "filters", "type": "container", "distribution": "flow-row", "slots": [
      {"id": "filter_all", "controlType": "chip", "bind": "slot:filter_all_label", "selected": true, "default": "Todos"},
      {"id": "filter_ready", "controlType": "chip", "bind": "slot:filter_ready_label", "default": "Activos"},
      {"id": "filter_processing", "controlType": "chip", "bind": "slot:filter_processing_label", "default": "Otros"}
    ]},
    {"id": "empty_state", "type": "container", "condition": "data.isEmpty", "slots": [
      {"id": "empty_icon", "controlType": "icon", "bind": "slot:empty_icon"},
      {"id": "empty_title", "controlType": "label", "style": "headline", "bind": "slot:empty_state_title", "default": "Sin resultados"},
      {"id": "empty_desc", "controlType": "label", "style": "body", "bind": "slot:empty_state_description", "default": "No hay datos para mostrar."},
      {"id": "empty_action", "controlType": "filled-button", "bind": "slot:empty_action_label", "event_id": "create", "default": "Crear el primero"}
    ]},
    {"id": "list_content", "type": "simple-list", "condition": "!data.isEmpty", "itemLayout": {"slots": [
      {"id": "item_icon", "controlType": "icon", "field": "file_type_icon"},
      {"id": "item_title", "controlType": "label", "style": "headline-small", "field": "title"},
      {"id": "item_subtitle", "controlType": "label", "style": "body-small", "field": "subtitle"},
      {"id": "item_status", "controlType": "chip", "field": "status"},
      {"id": "item_date", "controlType": "label", "style": "caption", "field": "created_at"}
    ]}}
  ]
}`

// formBasicV1Definition es la copia propia de la plantilla form-basic-v1.
const formBasicV1Definition = `{
  "navigation": {"topBar": {"title": "slot:page_title", "showBack": true}},
  "default_actions": [
    {"id": "save_new", "scope": "form-submit", "label": "Guardar",  "icon": "save",  "permission": "$resource$.create", "condition": "create-only", "event_id": "submit-form", "style": "filled",      "order": 10},
    {"id": "save",     "scope": "form-submit", "label": "Guardar",  "icon": "save",  "permission": "$resource$.update", "condition": "edit-only",   "event_id": "submit-form", "style": "filled",      "order": 10},
    {"id": "delete",   "scope": "form-submit", "label": "Eliminar", "icon": "trash", "permission": "$resource$.delete", "condition": "edit-only",   "event_id": "delete",      "style": "destructive", "order": 20}
  ],
  "zones": [
    {"id": "form_fields", "type": "form-section", "slots": []},
    {"id": "form_submit", "type": "action-group", "scope": "form-submit", "layout_strategy": "row", "slots": []}
  ]
}`

// announcementsListSlotData es el slot_data de la lista. Además de lo que ya
// traía el seed de hoy, lleva lo que suplía el cliente en su fichero de contrato
// local: la vía, la ruta base (siempre explícita), la paginación y las claves
// de los ítems y del total.
const announcementsListSlotData = `{
  "rendering": "sdui",
  "title": "Anuncios",
  "page_title": "Anuncios",
  "filter_ready_label": "Fijados",
  "filter_processing_label": "No fijados",
  "columns": [
    { "key": "title", "label": "Título" },
    { "key": "published_at", "label": "Fecha", "fallback_key": "created_at" }
  ],
  "api_prefix": "platform",
  "api_base_path": "/api/v1/announcements",
  "pagination": { "page_param": "page", "size_param": "per_page", "size": 10 },
  "items_key": "data",
  "total_key": "total"
}`

// announcementFormSlotData es el slot_data del formulario, con la ruta del ítem
// y la lista (vacía) de campos que se mandan siempre. Desde la HU-02.4 crea:
// `title` es el del modo crear («Nuevo anuncio»; `edit_title` el de editar) y
// `actions_added` sustituye la `save_new` de la plantilla para decir
// «Publicar», con su permiso ya resuelto (slot.permission, ADR 0003). Desde la
// AR-04.2 declara en `texts` los cuatro textos que el cliente llevaba fijos.
// Desde la AR-04.7b declara `write_mode: "queue"`.
const announcementFormSlotData = `{
  "rendering": "sdui",
  "title": "Nuevo anuncio",
  "page_title": "Anuncio",
  "edit_title": "Editar anuncio",
  "write_mode": "queue",
  "actions_added": [
    {"id": "save_new", "scope": "form-submit", "label": "Publicar", "icon": "save", "permission": "academic.announcements.create", "condition": "create-only", "event_id": "submit-form", "style": "filled", "order": 10}
  ],
  "fields": [
    { "key": "title", "label": "Título", "type": "text", "required": true },
    { "key": "body", "label": "Cuerpo", "type": "textarea", "required": true },
    { "key": "scope", "label": "Alcance", "type": "select", "required": true, "default": "school", "options": [
      { "label": "Toda la escuela", "value": "school" },
      { "label": "Solo la unidad", "value": "unit" }
    ] },
    { "key": "is_pinned", "label": "Fijar arriba", "type": "toggle", "default": "false" },
    { "key": "published_at", "label": "Fecha de publicación", "type": "datetime", "required": false }
  ],
  "texts": {
    "loading": "Cargando el anuncio…",
    "forbidden": "No puedes editar este anuncio",
    "not_found": "El anuncio ya no existe",
    "confirm_delete": "¿Eliminar este anuncio?"
  },
  "api_prefix": "platform",
  "api_base_path": "/api/v1/announcements",
  "item_path": "/{id}",
  "always_send": []
}`

// listReadV1Definition es una lista de solo lectura: las zonas de
// list-basic-v1 sin sus default_actions. Una lista del estudiante con
// list-basic-v1 heredaría crear, editar y eliminar, con tres permisos que la
// línea no siembra (Validate lo rechaza).
const listReadV1Definition = `{
  "navigation": {"topBar": {"title": "slot:page_title", "showBack": false}},
  "default_actions": [],
  "zones": [
    {"id": "empty_state", "type": "container", "condition": "data.isEmpty", "slots": [
      {"id": "empty_title", "controlType": "label", "style": "headline", "bind": "slot:empty_state_title", "default": "Sin resultados"},
      {"id": "empty_desc", "controlType": "label", "style": "body", "bind": "slot:empty_state_description", "default": "No hay datos para mostrar."}
    ]},
    {"id": "list_content", "type": "simple-list", "condition": "!data.isEmpty", "itemLayout": {"slots": []}}
  ]
}`

// detailReadV1Definition es el detalle de lectura (HU-02.1, propuesta 1: SDUI
// total). Las secciones y los archivos los dice la instancia; la plantilla
// solo trae la acción de abrir un archivo, cuyo permiso resuelve la
// plataforma (`$resource$.download`): eso es `slot.permission` (ADR 0003).
const detailReadV1Definition = `{
  "navigation": {"topBar": {"title": "slot:page_title", "showBack": true}},
  "default_actions": [
    {"id": "open_file", "scope": "file", "label": "Abrir", "icon": "file", "permission": "$resource$.download", "condition": "always", "event_id": "open-file", "style": "text", "order": 10}
  ],
  "zones": [
    {"id": "detail_sections", "type": "detail-section", "slots": []},
    {"id": "detail_files", "type": "file-list", "slots": []}
  ]
}`

// myMaterialsListSlotData es la lista del estudiante. `/me/materials` no
// pagina (propuesta 11): la lista lo declara con `"pagination": "none"` y el
// cliente la trata como completa, sin «Cargar más».
const myMaterialsListSlotData = `{
  "rendering": "sdui",
  "title": "Mis materiales",
  "page_title": "Mis materiales",
  "columns": [
    { "key": "title", "label": "Título" },
    { "key": "subject_name", "label": "Materia" }
  ],
  "empty_state_title": "Sin materiales",
  "empty_state_description": "Todavía no tienes materiales asignados.",
  "api_prefix": "learning",
  "api_base_path": "/api/v1/me/materials",
  "pagination": "none",
  "items_key": "materials",
  "total_key": "total"
}`

// materialDetailSlotData es el detalle de un material, entero en el seed
// (propuesta 1): el título, los campos en su orden y el bloque `files` con sus
// claves y la ruta de la URL firmada. El bloque conserva el nombre con que lo lee
// el cliente, pero lo que lista son las secciones del tema (AR-06.15); `{file_id}`
// es el hueco que él rellena con el id de la sección.
const materialDetailSlotData = `{
  "rendering": "sdui",
  "title": "Material",
  "page_title": "Material",
  "api_prefix": "learning",
  "api_base_path": "/api/v1/me/materials",
  "item_path": "/{id}",
  "title_key": "title",
  "sections": [
    { "key": "subject_name", "label": "Materia" },
    { "key": "description", "label": "Descripción" }
  ],
  "files": {
    "label": "Secciones",
    "items_key": "sections",
    "id_key": "id",
    "name_key": "name",
    "size_key": "file_size_bytes",
    "type_key": "media_type",
    "page_from_key": "page_from",
    "page_to_key": "page_to",
    "author_key": "author_name",
    "download_path": "/{id}/sections/{file_id}/download-url"
  }
}`

// detailResultV1Definition es el detalle de solo lectura del resultado
// (HU-02.3): como detail-read-v1, pero sin la acción `open_file`, que bajo
// `assessments_student` pediría un permiso `.download` que el contrato no
// tiene. Las respuestas las pinta el cliente con el bloque tipado.
const detailResultV1Definition = `{
  "navigation": {"topBar": {"title": "slot:page_title", "showBack": true}},
  "zones": [
    {"id": "detail_sections", "type": "detail-section", "slots": []},
    {"id": "result_answers", "type": "answer-list", "slots": []}
  ]
}`

// takeV1Definition es la toma de una evaluación (HU-02.2, patrón `take`). La
// única acción es «Empezar», cuyo permiso resuelve la plataforma
// (`$resource$.attempt` → `content.assessments_student.attempt`): eso es
// `slot.permission` (ADR 0003). Las preguntas las pinta el cliente.
const takeV1Definition = `{
  "default_actions": [
    {"id": "start", "scope": "header", "label": "Empezar", "icon": "check-square", "permission": "$resource$.attempt", "condition": "always", "event_id": "start-attempt", "style": "filled", "order": 10}
  ],
  "zones": [
    {"id": "take_content", "type": "container", "slots": []}
  ]
}`

// assignedAssessmentsListSlotData es la lista de las evaluaciones asignadas.
// El endpoint da filas anidadas (`{assessment: {...}, due_date, ...}`) y no
// pagina: las columnas van con ruta de puntos, el id de la fila sale de
// `row_id_key` y la lista se declara completa (`"pagination": "none"`).
const assignedAssessmentsListSlotData = `{
  "rendering": "sdui",
  "title": "Mis evaluaciones",
  "page_title": "Mis evaluaciones",
  "columns": [
    { "key": "assessment.title", "label": "Evaluación" },
    { "key": "assessment.subject_name", "label": "Materia" },
    { "key": "due_date", "label": "Vence" }
  ],
  "empty_state_title": "Sin evaluaciones",
  "empty_state_description": "Todavía no tienes evaluaciones asignadas.",
  "api_prefix": "learning",
  "api_base_path": "/api/v1/me/assigned-assessments",
  "pagination": "none",
  "items_key": "assessments",
  "total_key": "total",
  "row_id_key": "assessment.id"
}`

// assessmentTakeSlotData es la toma, por la vía combinada: los rótulos de la
// confirmación y de la navegación, y las tres rutas de learning (empezar,
// guardar una respuesta por su índice y entregar). No lleva `api_base_path`:
// sus rutas son las tres explícitas (ver requiredSlotKeys, en next.go).
const assessmentTakeSlotData = `{
  "rendering": "combined",
  "title": "Evaluación",
  "page_title": "Evaluación",
  "confirm_text": "Al empezar se abre un intento. Tus respuestas se guardan solas mientras respondes.",
  "cancel_label": "Cancelar",
  "previous_label": "Anterior",
  "next_label": "Siguiente",
  "finish_label": "Finalizar",
  "back_label": "Volver a mis evaluaciones",
  "api_prefix": "learning",
  "start_path": "/api/v1/assessments/{id}/start",
  "answer_path": "/api/v1/attempts/{attempt_id}/answers/{index}",
  "submit_path": "/api/v1/attempts/{attempt_id}/submit"
}`

// assessmentResultSlotData es el resultado de un intento (HU-02.3), por SDUI
// total (R-093): el título, la ruta del resultado bajo `/attempts`, la de los
// intentos de la estudiante para «Ver mi último resultado» y el bloque
// `result`: los campos de la cabecera en su orden con su rótulo y los rótulos
// de cada respuesta. Los valores los escribe el cliente desde lo que manda el
// servidor (ADR 0047): no calcula ninguno.
const assessmentResultSlotData = `{
  "rendering": "sdui",
  "title": "Resultado",
  "page_title": "Resultado",
  "api_prefix": "learning",
  "api_base_path": "` + AttemptsAPIBasePath + `",
  "item_path": "` + AttemptResultsPath + `",
  "attempts_path": "` + MyAttemptsPath + `",
  "sections": [],
  "result": {
    "header": [
      { "key": "score", "label": "Puntaje" },
      { "key": "percentage", "label": "Porcentaje" },
      { "key": "teacher_feedback", "label": "Comentario de la docente" }
    ],
    "answers_label": "Respuestas",
    "your_answer_label": "Tu respuesta",
    "correct_answer_label": "Respuesta correcta",
    "feedback_label": "Comentario de la docente",
    "points_label": "Puntos"
  }
}`

// buildScreens arma las plantillas, las instancias y su enlace con su recurso
// (la lista es la pantalla por defecto de cada recurso).
func buildScreens() ([]entities.ScreenTemplate, []entities.ScreenInstance, []entities.ResourceScreen) {
	templates := []entities.ScreenTemplate{
		{
			ID: id(TemplateListBasicID), Pattern: "list", Name: "list-basic-v1", Version: 1,
			Definition: json.RawMessage(listBasicV1Definition), IsActive: true,
		},
		{
			ID: id(TemplateFormBasicID), Pattern: "form", Name: TemplateFormBasicName, Version: 1,
			Definition: json.RawMessage(formBasicV1Definition), IsActive: true,
		},
		{
			ID: id(TemplateListReadID), Pattern: "list", Name: "list-read-v1", Version: 1,
			Definition: json.RawMessage(listReadV1Definition), IsActive: true,
		},
		{
			ID: id(TemplateDetailID), Pattern: "detail", Name: "detail-read-v1", Version: 1,
			Definition: json.RawMessage(detailReadV1Definition), IsActive: true,
		},
		{
			// `take` no está en screenconfig.ValidatePattern de edugo-shared, que
			// hoy no llama nadie fuera de sus pruebas.
			ID: id(TemplateTakeID), Pattern: "take", Name: "take-v1", Version: 1,
			Definition: json.RawMessage(takeV1Definition), IsActive: true,
		},
		{
			ID: id(TemplateDetailResultID), Pattern: "detail", Name: "detail-result-v1", Version: 1,
			Definition: json.RawMessage(detailResultV1Definition), IsActive: true,
		},
	}

	screens := []entities.ScreenInstance{
		{
			ID: id(ScreenAnnouncementsListID), ScreenKey: ScreenAnnouncementsListKey, TemplateID: id(TemplateListBasicID),
			Name: "Anuncios — Listado", Description: ptr("Listado de anuncios institucionales"),
			SlotData: json.RawMessage(announcementsListSlotData), Scope: "school",
			RequiredPermission: ptr(PermAnnouncementsRead), IsActive: true,
		},
		{
			ID: id(ScreenAnnouncementFormID), ScreenKey: ScreenAnnouncementFormKey, TemplateID: id(TemplateFormBasicID),
			Name: "Formulario de anuncio", Description: ptr("Formulario de creación/edición de anuncios"),
			SlotData: json.RawMessage(announcementFormSlotData), Scope: "school",
			RequiredPermission: ptr(PermAnnouncementsRead), IsActive: true,
		},
		{
			ID: id(ScreenMyMaterialsListID), ScreenKey: ScreenMyMaterialsListKey, TemplateID: id(TemplateListReadID),
			Name: "Mis materiales", Description: ptr("Materiales asignados al estudiante"),
			SlotData: json.RawMessage(myMaterialsListSlotData), Scope: "unit",
			RequiredPermission: ptr(PermMaterialsStudentRead), IsActive: true,
		},
		{
			ID: id(ScreenMaterialDetailID), ScreenKey: ScreenMaterialDetailKey, TemplateID: id(TemplateDetailID),
			Name: "Detalle de material", Description: ptr("Un material con sus archivos"),
			SlotData: json.RawMessage(materialDetailSlotData), Scope: "unit",
			RequiredPermission: ptr(PermMaterialsStudentRead), IsActive: true,
		},
		{
			ID: id(ScreenAssignedAssessmentsListID), ScreenKey: ScreenAssignedAssessmentsListKey, TemplateID: id(TemplateListReadID),
			Name: "Mis evaluaciones", Description: ptr("Evaluaciones asignadas al estudiante"),
			SlotData: json.RawMessage(assignedAssessmentsListSlotData), Scope: "unit",
			RequiredPermission: ptr(PermAssessmentsStudentRead), IsActive: true,
		},
		{
			ID: id(ScreenAssessmentTakeID), ScreenKey: ScreenAssessmentTakeKey, TemplateID: id(TemplateTakeID),
			Name: "Rendir evaluación", Description: ptr("La toma de una evaluación asignada"),
			SlotData: json.RawMessage(assessmentTakeSlotData), Scope: "unit",
			RequiredPermission: ptr(PermAssessmentsStudentRead), IsActive: true,
		},
		{
			ID: id(ScreenAssessmentResultID), ScreenKey: ScreenAssessmentResultKey, TemplateID: id(TemplateDetailResultID),
			Name: "Resultado del intento", Description: ptr("El resultado de un intento entregado"),
			SlotData: json.RawMessage(assessmentResultSlotData), Scope: "unit",
			RequiredPermission: ptr(PermAssessmentsStudentRead), IsActive: true,
		},
	}

	resourceScreens := []entities.ResourceScreen{
		{
			ID: id(ResourceScreenAnnouncementsListID), ResourceID: id(ResourceAnnouncementsID),
			ResourceKey: ResourceAnnouncementsKey, ScreenKey: ScreenAnnouncementsListKey,
			ScreenType: "list", IsDefault: true, SortOrder: 0, IsActive: true,
		},
		{
			ID: id(ResourceScreenAnnouncementsFormID), ResourceID: id(ResourceAnnouncementsID),
			ResourceKey: ResourceAnnouncementsKey, ScreenKey: ScreenAnnouncementFormKey,
			ScreenType: "form", IsDefault: false, SortOrder: 1, IsActive: true,
		},
		{
			ID: id(ResourceScreenMaterialsListID), ResourceID: id(ResourceMaterialsStudentID),
			ResourceKey: ResourceMaterialsStudentKey, ScreenKey: ScreenMyMaterialsListKey,
			ScreenType: "list", IsDefault: true, SortOrder: 0, IsActive: true,
		},
		{
			ID: id(ResourceScreenMaterialsDetailID), ResourceID: id(ResourceMaterialsStudentID),
			ResourceKey: ResourceMaterialsStudentKey, ScreenKey: ScreenMaterialDetailKey,
			ScreenType: "detail", IsDefault: false, SortOrder: 1, IsActive: true,
		},
		{
			ID: id(ResourceScreenAssessmentsListID), ResourceID: id(ResourceAssessmentsStudentID),
			ResourceKey: ResourceAssessmentsStudentKey, ScreenKey: ScreenAssignedAssessmentsListKey,
			ScreenType: "list", IsDefault: true, SortOrder: 0, IsActive: true,
		},
		{
			ID: id(ResourceScreenAssessmentsTakeID), ResourceID: id(ResourceAssessmentsStudentID),
			ResourceKey: ResourceAssessmentsStudentKey, ScreenKey: ScreenAssessmentTakeKey,
			ScreenType: "take", IsDefault: false, SortOrder: 1, IsActive: true,
		},
		{
			// `result`, no `detail`: una fila de «Mis evaluaciones» abre la toma;
			// el resultado se abre desde ella (HU-02.3).
			ID: id(ResourceScreenAssessmentsResultID), ResourceID: id(ResourceAssessmentsStudentID),
			ResourceKey: ResourceAssessmentsStudentKey, ScreenKey: ScreenAssessmentResultKey,
			ScreenType: "result", IsDefault: false, SortOrder: 2, IsActive: true,
		},
	}
	teacherScreens, teacherResourceScreens := buildTeacherScreens()
	screens = append(screens, teacherScreens...)
	resourceScreens = append(resourceScreens, teacherResourceScreens...)

	guardianScreens, guardianResourceScreens := buildGuardianScreens()
	screens = append(screens, guardianScreens...)
	resourceScreens = append(resourceScreens, guardianResourceScreens...)

	return templates, screens, resourceScreens
}
