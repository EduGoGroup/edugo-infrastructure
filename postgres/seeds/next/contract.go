package next

import (
	"fmt"

	"github.com/EduGoGroup/edugo-infrastructure/postgres/entities"
	"gorm.io/gorm"
)

// Nombres de los roles y claves de permiso de la línea. Son los mismos del seed
// de hoy (R-092, P12): cambian los ids y lo que cada rol recibe, no las claves.
const (
	RoleSuperAdmin  = "super_admin"
	RoleTeacher     = "teacher"
	RoleStudent     = "student"
	RoleGuardian    = "guardian"
	RoleSchoolAdmin = "school_admin"

	PermAnnouncementsRead   = "academic.announcements.read"
	PermAnnouncementsCreate = "academic.announcements.create"
	PermAnnouncementsUpdate = "academic.announcements.update"
	PermAnnouncementsDelete = "academic.announcements.delete"

	// Las dos primeras de los temas del docente: las otras tres, y sus grants, en
	// teacher_topics.go. El alumno tiene las suyas (student_topics.go).
	PermMaterialsRead     = "content.materials.read"
	PermMaterialsDownload = "content.materials.download"

	// Las dos de las evaluaciones del estudiante (HU-02.2): leer la lista y
	// rendir (start, guardar cada respuesta y entregar). `.attempt` es una
	// constante local de learning (cmd/builder/routes_attempt.go), no del enum
	// de edugo-shared.
	PermAssessmentsStudentRead    = "content.assessments_student.read"
	PermAssessmentsStudentAttempt = "content.assessments_student.attempt"

	// Los tres de evaluaciones del docente (HU-02.5): leer su lista, revisar
	// intentos y (propuesta 2) `.create` para que `GET /api/v1/assessments`
	// filtre por autoría.
	PermAssessmentsRead   = "content.assessments.read"
	PermAssessmentsReview = "content.assessments.review"
	PermAssessmentsCreate = "content.assessments.create"

	// Los de notas, asistencia, evaluaciones, materiales y panel del representante (HU-03.3, HU-03.4, HU-03.5).
	PermMyWardsGradesReadOwn      = "academic.my_wards_grades.read:own"
	PermMyWardsAttendanceReadOwn  = "academic.my_wards_attendance.read:own"
	PermMyWardsAssessmentsReadOwn = "academic.my_wards_assessments.read:own"
	PermMyWardsMaterialsReadOwn   = "academic.my_wards_materials.read:own"
	PermMyWardsMaterialsDownload  = "academic.my_wards_materials.download"
	PermDashboardView             = "dashboard.view"
	PermReportsStatsSchool        = "reports.stats.school"
	PermContextBrowseUnits        = "context.browse_units"
	PermUnitsRead                 = "academic.units.read"
	PermUnitsCreate               = "academic.units.create"
	PermUnitsUpdate               = "academic.units.update"
	PermUnitsDelete               = "academic.units.delete"

	// GrantAll es el comodín del super_admin.
	GrantAll = "*"

	ResourceAcademicKey      = "academic"
	ResourceAnnouncementsKey = "announcements"
	ResourceContentKey       = "content"
	ResourceMaterialsKey     = "materials"

	ResourceAssessmentsStudentKey = "assessments_student"
	ResourceAssessmentsKey        = "assessments"
	ResourceMyWardsGradesKey      = "my_wards_grades"
	ResourceMyWardsAttendanceKey  = "my_wards_attendance"
	ResourceMyWardsAssessmentsKey = "my_wards_assessments"
	ResourceMyWardsMaterialsKey   = "my_wards_materials"
	ResourceDashboardKey          = "dashboard"
	ResourceReportsKey            = "reports"
	ResourceContextKey            = "context"
	ResourceUnitsKey              = "units"
)

// Contract es el contrato de la línea nueva como datos en Go: las filas de iam,
// las de ui_config y los tipos de invitación. Es puro, como World.
type Contract struct {
	Roles           []entities.Role
	Resources       []entities.Resource
	Permissions     []entities.Permission
	Grants          []entities.RoleGrant
	InvitationTypes []entities.InvitationType
	Templates       []entities.ScreenTemplate
	Screens         []entities.ScreenInstance
	ResourceScreens []entities.ResourceScreen
}

// roleGrants son los grants de cada rol, por nombre de rol. La estudiante lleva
// los dos de sus temas (el menú le trae «Materiales»), que desde la AR-06.3 son
// los propios, en el mismo hueco para no mover el id de ningún otro grant, y
// los dos de sus evaluaciones desde la HU-02.2, explícitos: sin `.attempt`,
// `start` da 403.
func roleGrants() map[string][]string {
	return map[string][]string{
		RoleSuperAdmin: {GrantAll},
		RoleTeacher: {
			PermAnnouncementsRead,
			PermAnnouncementsCreate,
			PermAnnouncementsUpdate,
			PermAnnouncementsDelete,
			PermAssessmentsRead,
			PermAssessmentsReview,
			PermAssessmentsCreate,
		},
		RoleStudent: {
			PermMaterialsStudentRead,
			PermMaterialsStudentDownload,
			PermAssessmentsStudentRead,
			PermAssessmentsStudentAttempt,
		},
		RoleGuardian: {
			PermAnnouncementsRead,
			PermMyWardsGradesReadOwn,
			PermMyWardsAttendanceReadOwn,
			PermMyWardsAssessmentsReadOwn,
			PermMyWardsMaterialsReadOwn,
			PermDashboardView,
			PermMyWardsMaterialsDownload,
		},
		RoleSchoolAdmin: {
			PermAnnouncementsRead,
			PermAnnouncementsCreate,
			PermAnnouncementsUpdate,
			PermAnnouncementsDelete,
			PermReportsStatsSchool,
			PermContextBrowseUnits,
			PermUnitsRead,
			PermUnitsCreate,
			PermUnitsUpdate,
			PermUnitsDelete,
		},
	}
}

// BuildContract arma el contrato de la línea: la rodaja del MVP-01 (tres roles,
// los cuatro permisos de anuncios, sus grants, Académico › Anuncios y sus dos
// pantallas) y, desde la HU-02.1, los materiales del estudiante (dos permisos,
// Contenido › Materiales, la lista y el detalle) y, desde la HU-02.2, sus
// evaluaciones (dos permisos, Contenido › Mis evaluaciones, la lista y la
// toma), con sus plantillas y los dos tipos de invitación que exigen las
// membresías; y, desde la AR-03.1, el rol del representante con la lectura de
// anuncios. Desde la AR-06.3, los permisos y las pantallas de los materiales del
// estudiante son de su propio recurso (student_topics.go).
func BuildContract() Contract {
	var c Contract

	c.Roles = []entities.Role{
		{
			ID: id(RoleSuperAdminID), Name: RoleSuperAdmin, DisplayName: "Super Administrador",
			Description: ptr("Rol con acceso total al sistema."),
			Scope:       "system", IsActive: true, IsSystem: true,
		},
		{
			ID: id(RoleTeacherID), Name: RoleTeacher, DisplayName: "Profesor",
			Description:      ptr("Docente de un aula."),
			Scope:            "unit",
			LandingScreenKey: ptr(ScreenAnnouncementsListKey),
			IsActive:         true, IsSystem: true,
		},
		{
			// La landing es su lista de materiales (HU-02.1, propuesta 12): sin
			// ella, identity cae en `dashboard-home`, que la línea no tiene.
			ID: id(RoleStudentID), Name: RoleStudent, DisplayName: "Estudiante",
			Description:      ptr("Estudiante de un aula."),
			Scope:            "unit",
			LandingScreenKey: ptr(ScreenMyMaterialsListKey),
			IsActive:         true, IsSystem: true,
		},
		{
			// Va al final de c.Roles para no mover los 12 ids de grants previos.
			// Su landing pasa al panel `dashboard-guardian` en HU-03.5.
			ID: id(RoleGuardianID), Name: RoleGuardian, DisplayName: "Apoderado",
			Description:      ptr("Tutor legal o apoderado vinculado a uno o más estudiantes."),
			Scope:            "unit",
			LandingScreenKey: ptr(ScreenGuardianDashboardKey),
			IsActive:         true, IsSystem: true,
		},
		{
			// Al final de c.Roles para no mover los 19 ids de grants previos (AR-04.1).
			ID: id(RoleSchoolAdminID), Name: RoleSchoolAdmin, DisplayName: "Administrador de Escuela",
			Description:      ptr("Administrador con control total dentro de una institución educativa."),
			Scope:            "school",
			LandingScreenKey: ptr(ScreenSchoolAdminDashboardKey),
			IsActive:         true, IsSystem: true,
		},
	}

	// Las claves y los iconos del menú son los del seed de hoy.
	c.Resources = []entities.Resource{
		{
			ID: id(ResourceAcademicID), Key: ResourceAcademicKey, DisplayName: "Académico",
			Description: ptr("Módulo académico"), Icon: ptr(iconAcademic),
			SortOrder: 3, IsMenuVisible: true, Scope: "school", IsActive: true,
		},
		{
			ID: id(ResourceAnnouncementsID), Key: ResourceAnnouncementsKey, DisplayName: "Anuncios",
			Description: ptr("Comunicaciones y anuncios institucionales"), Icon: ptr(iconAnnouncements),
			ParentID:  ptr(id(ResourceAcademicID)),
			SortOrder: 0, IsMenuVisible: true, Scope: "school", IsActive: true,
		},
		{
			ID: id(ResourceContentID), Key: ResourceContentKey, DisplayName: "Contenido",
			Description: ptr("Contenido educativo"), Icon: ptr(iconContent),
			SortOrder: 4, IsMenuVisible: true, Scope: "unit", IsActive: true,
		},
		{
			ID: id(ResourceMaterialsID), Key: ResourceMaterialsKey, DisplayName: "Materiales",
			Description: ptr("Materiales educativos"), Icon: ptr(iconMaterials),
			ParentID:  ptr(id(ResourceContentID)),
			SortOrder: 1, IsMenuVisible: true, Scope: "unit", IsActive: true,
		},
		{
			ID: id(ResourceAssessmentsStudentID), Key: ResourceAssessmentsStudentKey, DisplayName: "Mis evaluaciones",
			Description: ptr("Evaluaciones asignadas al estudiante"), Icon: ptr(iconAssessmentsStudent),
			ParentID:  ptr(id(ResourceContentID)),
			SortOrder: 2, IsMenuVisible: true, Scope: "unit", IsActive: true,
		},
		{
			ID: id(ResourceAssessmentsID), Key: ResourceAssessmentsKey, DisplayName: "Evaluaciones",
			Description: ptr("Evaluaciones del docente y revisión de intentos"), Icon: ptr(iconAssessmentsStudent),
			ParentID:  ptr(id(ResourceContentID)),
			SortOrder: 3, IsMenuVisible: true, Scope: "unit", IsActive: true,
		},
		{
			ID: id(ResourceMyWardsGradesID), Key: ResourceMyWardsGradesKey, DisplayName: "Notas",
			Description: ptr("Notas de los alumnos a cargo del representante"), Icon: ptr(iconWardGrades),
			ParentID:  ptr(id(ResourceAcademicID)),
			SortOrder: 1, IsMenuVisible: true, Scope: "unit", IsActive: true,
		},
		{
			ID: id(ResourceMyWardsAttendanceID), Key: ResourceMyWardsAttendanceKey, DisplayName: "Asistencia",
			Description: ptr("Asistencia de los alumnos a cargo del representante"), Icon: ptr(iconWardAttendance),
			ParentID:  ptr(id(ResourceAcademicID)),
			SortOrder: 2, IsMenuVisible: true, Scope: "unit", IsActive: true,
		},
		{
			ID: id(ResourceMyWardsAssessmentsID), Key: ResourceMyWardsAssessmentsKey, DisplayName: "Evaluaciones",
			Description: ptr("Evaluaciones de los alumnos a cargo del representante"), Icon: ptr(iconWardAssessments),
			ParentID:  ptr(id(ResourceAcademicID)),
			SortOrder: 3, IsMenuVisible: true, Scope: "unit", IsActive: true,
		},
		{
			ID: id(ResourceMyWardsMaterialsID), Key: ResourceMyWardsMaterialsKey, DisplayName: "Materiales",
			Description: ptr("Materiales asignados a los alumnos a cargo del representante"), Icon: ptr(iconWardMaterials),
			ParentID:  ptr(id(ResourceAcademicID)),
			SortOrder: 4, IsMenuVisible: true, Scope: "unit", IsActive: true,
		},
	}

	permission := func(idStr, resourceID, name, displayName, action, scope string) entities.Permission {
		return entities.Permission{
			ID: id(idStr), Name: name, DisplayName: displayName,
			ResourceID: id(resourceID), Action: action,
			Scope: scope, IsActive: true, IsSystem: true,
		}
	}
	c.Permissions = []entities.Permission{
		permission(PermAnnouncementsReadID, ResourceAnnouncementsID, PermAnnouncementsRead, "Ver Anuncios", "read", "school"),
		permission(PermAnnouncementsCreateID, ResourceAnnouncementsID, PermAnnouncementsCreate, "Crear Anuncio", "create", "school"),
		permission(PermAnnouncementsUpdateID, ResourceAnnouncementsID, PermAnnouncementsUpdate, "Editar Anuncio", "update", "school"),
		permission(PermAnnouncementsDeleteID, ResourceAnnouncementsID, PermAnnouncementsDelete, "Eliminar Anuncio", "delete", "school"),
		// Las del seed de hoy (system/), con su scope `unit`.
		permission(PermMaterialsReadID, ResourceMaterialsID, PermMaterialsRead, "Ver Materiales", "read", "unit"),
		permission(PermMaterialsDownloadID, ResourceMaterialsID, PermMaterialsDownload, "Descargar Materiales", "download", "unit"),
		// La de lectura es la del seed de hoy; `.attempt` nace con la línea.
		permission(PermAssessmentsStudentReadID, ResourceAssessmentsStudentID, PermAssessmentsStudentRead, "Ver evaluaciones como estudiante", "read", "unit"),
		permission(PermAssessmentsStudentAttemptID, ResourceAssessmentsStudentID, PermAssessmentsStudentAttempt, "Rendir evaluaciones", "attempt", "unit"),
		// Los del docente (HU-02.5): lectura, revisión y autoría (.create).
		permission(PermAssessmentsReadID, ResourceAssessmentsID, PermAssessmentsRead, "Ver evaluaciones", "read", "unit"),
		permission(PermAssessmentsReviewID, ResourceAssessmentsID, PermAssessmentsReview, "Revisar intentos de evaluaciones", "review", "unit"),
		permission(PermAssessmentsCreateID, ResourceAssessmentsID, PermAssessmentsCreate, "Crear evaluaciones", "create", "unit"),
		// Los del representante (HU-03.3, HU-03.4).
		permission(PermMyWardsGradesReadOwnID, ResourceMyWardsGradesID, PermMyWardsGradesReadOwn, "Ver Notas de Acudidos", "read:own", "unit"),
		permission(PermMyWardsAttendanceReadOwnID, ResourceMyWardsAttendanceID, PermMyWardsAttendanceReadOwn, "Ver Asistencia de Acudidos", "read:own", "unit"),
		permission(PermMyWardsAssessmentsReadOwnID, ResourceMyWardsAssessmentsID, PermMyWardsAssessmentsReadOwn, "Ver Evaluaciones de Acudidos", "read:own", "unit"),
		permission(PermMyWardsMaterialsReadOwnID, ResourceMyWardsMaterialsID, PermMyWardsMaterialsReadOwn, "Ver Materiales de Acudidos", "read:own", "unit"),
		permission(PermMyWardsMaterialsDownloadID, ResourceMyWardsMaterialsID, PermMyWardsMaterialsDownload, "Descargar materiales del acudido", "download", "unit"),
	}

	// Orden estable: el de c.Roles, y dentro de cada rol el de roleGrants.
	grants := roleGrants()
	n := 0
	for _, role := range c.Roles {
		for _, pattern := range grants[role.Name] {
			n++
			c.Grants = append(c.Grants, entities.RoleGrant{
				ID: derivedID(domRoleGrant, n), RoleID: role.ID, Pattern: pattern, Effect: "allow",
			})
		}
	}

	c.InvitationTypes = []entities.InvitationType{
		{ID: id(InvitationTypeTeacherID), Key: "teacher", Label: "Profesor", RequiresUnit: true},
		{ID: id(InvitationTypeStudentID), Key: "student", Label: "Estudiante", RequiresUnit: true},
	}

	c.Templates, c.Screens, c.ResourceScreens = buildScreens()
	appendReviewGradeContract(&c)
	appendGuardianReadingContract(&c)
	appendGuardianDashboardContract(&c)
	appendGuardianDetailContract(&c)
	appendSchoolAdminContract(&c)
	appendSchoolAdminUnitsContract(&c)
	appendEnrollContract(&c)
	appendAdmissionsContract(&c)
	appendInvitationScreens(&c)
	appendJoinRequestScreens(&c)
	appendStudentTopicsContract(&c)
	appendTeacherAssessmentEditContract(&c)
	appendTeacherAssignContract(&c)
	appendBooksContract(&c)
	appendTeacherTopicsContract(&c)
	appendTeacherTopicAssignContract(&c)
	return c
}

// writeContract escribe el contrato en el orden de sus claves foráneas.
func writeContract(tx *gorm.DB, c Contract) error {
	steps := []struct {
		name string
		fn   func() error
	}{
		{"roles", func() error { return insert(tx, c.Roles) }},
		{"recursos", func() error { return insertResources(tx, c.Resources) }},
		{"permisos", func() error { return insert(tx, c.Permissions) }},
		{"grants", func() error { return insert(tx, c.Grants) }},
		{"tipos de invitación", func() error { return insert(tx, c.InvitationTypes) }},
		{"plantillas", func() error { return insert(tx, c.Templates) }},
		{"pantallas", func() error { return insert(tx, c.Screens) }},
		{"pantallas por recurso", func() error { return insert(tx, c.ResourceScreens) }},
	}
	for _, s := range steps {
		if err := s.fn(); err != nil {
			return fmt.Errorf("%s: %w", s.name, err)
		}
	}
	return nil
}

// insertResources inserta recursos por SQL crudo para evitar el bug de
// zero-value de GORM: `is_menu_visible` lleva `default:true`, por lo que
// `Create` omite `false` y Postgres aplica el default `true`.
func insertResources(tx *gorm.DB, rows []entities.Resource) error {
	const sql = `
		INSERT INTO iam.resources
			(id, key, display_name, description, icon, parent_id, sort_order, is_menu_visible, scope, is_active, priority, pin, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?::iam.permission_scope, ?, ?, ?, NOW(), NOW())
		ON CONFLICT (id) DO NOTHING
	`
	for i := range rows {
		r := rows[i]
		if err := tx.Exec(sql,
			r.ID, r.Key, r.DisplayName, r.Description, r.Icon, r.ParentID,
			r.SortOrder, r.IsMenuVisible, r.Scope, r.IsActive, r.Priority, r.Pin,
		).Error; err != nil {
			return err
		}
	}
	return nil
}
