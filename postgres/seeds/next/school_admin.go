package next

import (
	"encoding/json"
	"time"

	"github.com/EduGoGroup/edugo-infrastructure/postgres/entities"
	"github.com/google/uuid"
)

// Claves y rutas del directivo (AR-04.1).
const (
	ScreenSchoolAdminDashboardKey = "dashboard-schooladmin"
	SchoolStatsAPIPath            = "/api/v1/stats/school"
	UnitsAPIBasePath              = "/api/v1/units"

	iconContext = "arrow-left-right"
)

// schoolAdminDashboardSlotData declara las cinco métricas de la escuela, el
// atajo a Anuncios y los textos del panel del directivo (AR-04.1).
const schoolAdminDashboardSlotData = `{
  "rendering": "combined",
  "title": "Inicio",
  "page_title": "Inicio",
  "api_prefix": "academic",
  "stats_path": "` + SchoolStatsAPIPath + `",
  "metrics": [
    { "key": "total_students", "label": "Estudiantes", "format": "integer" },
    { "key": "total_teachers", "label": "Docentes", "format": "integer" },
    { "key": "total_units", "label": "Unidades", "format": "integer" },
    { "key": "total_subjects", "label": "Materias", "format": "integer" },
    { "key": "pending_memberships", "label": "Solicitudes pendientes", "format": "integer" }
  ],
  "shortcuts_label": "Ver",
  "actions_added": [
    { "id": "open-announcements", "scope": "shortcut", "label": "Anuncios", "opens": "` + ScreenAnnouncementsListKey + `", "permission": "` + PermAnnouncementsRead + `" },
    { "id": "open-units", "scope": "shortcut", "label": "Unidades", "opens": "` + ScreenUnitsListKey + `", "permission": "` + PermUnitsRead + `" },
    { "id": "open-periods", "scope": "shortcut", "label": "Períodos", "opens": "` + ScreenPeriodsListKey + `", "permission": "` + PermPeriodsRead + `" },
    { "id": "open-subjects", "scope": "shortcut", "label": "Materias", "opens": "` + ScreenSubjectsListKey + `", "permission": "` + PermSubjectsRead + `" },
    { "id": "open-memberships", "scope": "shortcut", "label": "Miembros", "opens": "` + ScreenMembershipsListKey + `", "permission": "` + PermMembershipsRead + `" }
  ],
  "error_title": "No se pudo cargar el resumen",
  "retry_label": "Reintentar"
}`

// appendSchoolAdminContract suma los recursos `reports` («Inicio») y
// `context` (fuera del menú), los dos permisos nuevos (`reports.stats.school` y
// `context.browse_units`), el tipo de invitación `admin`, la pantalla combinada
// `dashboard-schooladmin` y su enlace a `reports` (AR-04.1).
func appendSchoolAdminContract(c *Contract) {
	c.Resources = append(c.Resources,
		entities.Resource{
			ID: id(ResourceReportsID), Key: ResourceReportsKey, DisplayName: "Inicio",
			Description: ptr("Panel de inicio del directivo"), Icon: ptr(iconDashboard),
			SortOrder: 1, IsMenuVisible: true, Scope: "school", IsActive: true,
		},
		entities.Resource{
			ID: id(ResourceContextID), Key: ResourceContextKey, DisplayName: "Contexto",
			Description: ptr("Exploración de escuelas y unidades para selección de contexto"), Icon: ptr(iconContext),
			SortOrder: 99, IsMenuVisible: false, Scope: "system", IsActive: true,
		},
	)
	c.Permissions = append(c.Permissions,
		entities.Permission{
			ID: id(PermReportsStatsSchoolID), Name: PermReportsStatsSchool, DisplayName: "Estadísticas de Escuela",
			ResourceID: id(ResourceReportsID), Action: "school",
			Scope: "school", IsActive: true, IsSystem: true,
		},
		entities.Permission{
			ID: id(PermContextBrowseUnitsID), Name: PermContextBrowseUnits, DisplayName: "Explorar Unidades",
			ResourceID: id(ResourceContextID), Action: "browse_units",
			Scope: "school", IsActive: true, IsSystem: true,
		},
	)
	c.InvitationTypes = append(c.InvitationTypes, entities.InvitationType{
		ID: id(InvitationTypeAdminID), Key: "admin", Label: "Administrador", RequiresUnit: false,
	})
	c.Screens = append(c.Screens, entities.ScreenInstance{
		ID: id(ScreenSchoolAdminDashboardID), ScreenKey: ScreenSchoolAdminDashboardKey,
		TemplateID: id(TemplateDashboardID),
		Name:       "Panel del directivo", Description: ptr("Panel de inicio con los indicadores de la escuela"),
		SlotData: json.RawMessage(schoolAdminDashboardSlotData), Scope: "school",
		RequiredPermission: ptr(PermReportsStatsSchool), IsActive: true,
	})
	c.ResourceScreens = append(c.ResourceScreens, entities.ResourceScreen{
		ID: id(ResourceScreenSchoolAdminDashboardID), ResourceID: id(ResourceReportsID),
		ResourceKey: ResourceReportsKey, ScreenKey: ScreenSchoolAdminDashboardKey,
		ScreenType: "dashboard", IsDefault: true, SortOrder: 0, IsActive: true,
	})
	appendPeriodsContract(c)
	appendSubjectsContract(c)
	appendMembersContract(c)
}

// buildSchoolAdminWorld suma al mundo la cuenta `admin.sanignacio@edugo.test`
// (Carmen Valdes, con su `sub` de hoy), su membresía de San Ignacio sin unidad
// y de tipo `admin`, y su `user_role` `school_admin` en San Ignacio (AR-04.1);
// y la cuenta `directora.rojas@edugo.test` (Elena Rojas), directiva de San
// Ignacio y de la Academia, sin unidad en ninguna (HU-04.1b).
func buildSchoolAdminWorld(w *World) {
	sanIgnacio := id(SchoolSanIgnacioID)
	admin := id(SchoolAdminUserID)
	super := id(SuperUserID)
	enrolledAt := utc(2026, time.January, 15, 9)

	w.Users = append(w.Users, entities.User{
		ID: admin, Email: SchoolAdminEmail, FirstName: "Carmen", LastName: "Valdes", IsActive: true,
	})
	w.Memberships = append(w.Memberships, entities.Membership{
		ID: id(MembershipSchoolAdminSanIgnacioID), UserID: admin, SchoolID: sanIgnacio,
		AcademicUnitID: nil, InvitationTypeID: id(InvitationTypeAdminID),
		Metadata: json.RawMessage(`{}`), Status: "active", EnrolledAt: enrolledAt,
	})
	w.UserRoles = append(w.UserRoles, entities.UserRole{
		ID: id(UserRoleSchoolAdminIgnacioID), UserID: admin, RoleID: id(RoleSchoolAdminID),
		SchoolID: &sanIgnacio, IsActive: true, GrantedBy: &super, GrantedAt: enrolledAt,
	})

	// HU-04.1b: la directora de dos escuelas. Sin unidad en ninguna, así que
	// el canje le devuelve las dos escuelas y ningún contexto.
	academy := id(SchoolAcademyID)
	twoSchools := id(TwoSchoolsAdminUserID)
	w.Users = append(w.Users, entities.User{
		ID: twoSchools, Email: TwoSchoolsAdminEmail, FirstName: "Elena", LastName: "Rojas", IsActive: true,
	})
	for _, seat := range []struct {
		membership, userRole string
		school               uuid.UUID
	}{
		{MembershipTwoSchoolsAdminIgnacioID, UserRoleTwoSchoolsAdminIgnacioID, sanIgnacio},
		{MembershipTwoSchoolsAdminAcademyID, UserRoleTwoSchoolsAdminAcademyID, academy},
	} {
		school := seat.school
		w.Memberships = append(w.Memberships, entities.Membership{
			ID: id(seat.membership), UserID: twoSchools, SchoolID: school,
			AcademicUnitID: nil, InvitationTypeID: id(InvitationTypeAdminID),
			Metadata: json.RawMessage(`{}`), Status: "active", EnrolledAt: enrolledAt,
		})
		w.UserRoles = append(w.UserRoles, entities.UserRole{
			ID: id(seat.userRole), UserID: twoSchools, RoleID: id(RoleSchoolAdminID),
			SchoolID: &school, IsActive: true, GrantedBy: &super, GrantedAt: enrolledAt,
		})
	}
}
