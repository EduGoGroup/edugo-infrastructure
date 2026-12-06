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

	MyMaterialsAPIBasePath = "/api/v1/me/materials"
	MaterialsAPIBasePath   = "/api/v1/materials"

	// RenderingSDUI es la vía «SDUI total» de una pantalla (R-092, P4): la marca
	// que el cliente cruza con su propia declaración.
	RenderingSDUI = "sdui"
)

// Iconos del menú, en kebab-case: los que guarda hoy el seed de sistema para
// estos dos recursos. La plataforma los sirve tal cual y el puente del cliente
// los pasa a camelCase (`graduationCap`).
const (
	iconAcademic      = "graduation-cap"
	iconAnnouncements = "bullhorn"
	iconContent       = "book-open"
	iconMaterials     = "book"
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
    { "key": "created_at", "label": "Fecha" }
  ],
  "api_prefix": "platform",
  "api_base_path": "/api/v1/announcements",
  "pagination": { "page_param": "page", "size_param": "per_page", "size": 10 },
  "items_key": "data",
  "total_key": "total"
}`

// announcementFormSlotData es el slot_data del formulario, con la ruta del ítem
// y la lista (vacía) de campos que se mandan siempre.
const announcementFormSlotData = `{
  "rendering": "sdui",
  "title": "Anuncio",
  "page_title": "Anuncio",
  "edit_title": "Editar anuncio",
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
    { "key": "subject_name", "label": "Materia" },
    { "key": "file_count", "label": "Archivos" }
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
// (propuesta 1): el título, las secciones en su orden y la sección de
// archivos con sus claves y la ruta de la URL firmada.
const materialDetailSlotData = `{
  "rendering": "sdui",
  "title": "Material",
  "page_title": "Material",
  "api_prefix": "learning",
  "api_base_path": "/api/v1/materials",
  "item_path": "/{id}",
  "title_key": "title",
  "sections": [
    { "key": "subject_name", "label": "Materia" },
    { "key": "description", "label": "Descripción" }
  ],
  "files": {
    "label": "Archivos",
    "items_key": "files",
    "id_key": "id",
    "name_key": "file_name",
    "size_key": "file_size_bytes",
    "type_key": "file_type",
    "download_path": "/{id}/files/{file_id}/download-url"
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
			ID: id(TemplateFormBasicID), Pattern: "form", Name: "form-basic-v1", Version: 1,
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
			RequiredPermission: ptr(PermMaterialsRead), IsActive: true,
		},
		{
			ID: id(ScreenMaterialDetailID), ScreenKey: ScreenMaterialDetailKey, TemplateID: id(TemplateDetailID),
			Name: "Detalle de material", Description: ptr("Un material con sus archivos"),
			SlotData: json.RawMessage(materialDetailSlotData), Scope: "unit",
			RequiredPermission: ptr(PermMaterialsRead), IsActive: true,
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
			ID: id(ResourceScreenMaterialsListID), ResourceID: id(ResourceMaterialsID),
			ResourceKey: ResourceMaterialsKey, ScreenKey: ScreenMyMaterialsListKey,
			ScreenType: "list", IsDefault: true, SortOrder: 0, IsActive: true,
		},
		{
			ID: id(ResourceScreenMaterialsDetailID), ResourceID: id(ResourceMaterialsID),
			ResourceKey: ResourceMaterialsKey, ScreenKey: ScreenMaterialDetailKey,
			ScreenType: "detail", IsDefault: false, SortOrder: 1, IsActive: true,
		},
	}
	return templates, screens, resourceScreens
}
