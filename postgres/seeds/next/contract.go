package next

import (
	"fmt"

	"github.com/EduGoGroup/edugo-infrastructure/postgres/entities"
	"gorm.io/gorm"
)

// Nombres de los roles y claves de permiso de la línea. Son los mismos del seed
// de hoy (R-092, P12): cambian los ids y lo que cada rol recibe, no las claves.
const (
	RoleSuperAdmin = "super_admin"
	RoleTeacher    = "teacher"
	RoleStudent    = "student"

	PermAnnouncementsRead   = "academic.announcements.read"
	PermAnnouncementsCreate = "academic.announcements.create"
	PermAnnouncementsUpdate = "academic.announcements.update"
	PermAnnouncementsDelete = "academic.announcements.delete"

	// GrantAll es el comodín del super_admin.
	GrantAll = "*"

	ResourceAcademicKey      = "academic"
	ResourceAnnouncementsKey = "announcements"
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

// roleGrants son los grants de cada rol, por nombre de rol. La estudiante no
// lleva ninguno hasta la HU-02.1 (R-093): entra y ve el menú vacío.
func roleGrants() map[string][]string {
	return map[string][]string{
		RoleSuperAdmin: {GrantAll},
		RoleTeacher: {
			PermAnnouncementsRead,
			PermAnnouncementsCreate,
			PermAnnouncementsUpdate,
			PermAnnouncementsDelete,
		},
		RoleStudent: {},
	}
}

// BuildContract arma el contrato de la rodaja del MVP-01: tres roles, los cuatro
// permisos de anuncios, sus grants, los dos recursos del menú, las dos pantallas
// con sus plantillas y los dos tipos de invitación que exigen las membresías.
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
			// Sin landing hasta la HU-02.1, que le da sus materiales y su menú.
			ID: id(RoleStudentID), Name: RoleStudent, DisplayName: "Estudiante",
			Description: ptr("Estudiante de un aula."),
			Scope:       "unit", IsActive: true, IsSystem: true,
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
	}

	permission := func(idStr, name, displayName, action string) entities.Permission {
		return entities.Permission{
			ID: id(idStr), Name: name, DisplayName: displayName,
			ResourceID: id(ResourceAnnouncementsID), Action: action,
			Scope: "school", IsActive: true, IsSystem: true,
		}
	}
	c.Permissions = []entities.Permission{
		permission(PermAnnouncementsReadID, PermAnnouncementsRead, "Ver Anuncios", "read"),
		permission(PermAnnouncementsCreateID, PermAnnouncementsCreate, "Crear Anuncio", "create"),
		permission(PermAnnouncementsUpdateID, PermAnnouncementsUpdate, "Editar Anuncio", "update"),
		permission(PermAnnouncementsDeleteID, PermAnnouncementsDelete, "Eliminar Anuncio", "delete"),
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
	return c
}

// writeContract escribe el contrato en el orden de sus claves foráneas.
func writeContract(tx *gorm.DB, c Contract) error {
	steps := []struct {
		name string
		fn   func() error
	}{
		{"roles", func() error { return insert(tx, c.Roles) }},
		{"recursos", func() error { return insert(tx, c.Resources) }},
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
