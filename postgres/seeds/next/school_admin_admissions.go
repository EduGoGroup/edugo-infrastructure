package next

import (
	"fmt"

	"github.com/EduGoGroup/edugo-infrastructure/postgres/entities"
	"github.com/google/uuid"
)

// Claves de las admisiones (AR-05.1): invitar con un código, ver las solicitudes
// y aprobarlas o rechazarlas. Todas son del directivo. Los permisos de aprobar
// son dinámicos en academic (sello por tipo) y no están en el enum de
// edugo-shared. Los de representante entran con la HU-05.4.
const (
	ResourceInvitationsKey  = "invitations"
	ResourceJoinRequestsKey = "join_requests"

	PermInvitationsCreate  = "academic.invitations.create"
	PermInvitationsRead    = "academic.invitations.read"
	PermInvitationsRevoke  = "academic.invitations.revoke"
	PermJoinRequestsRead   = "academic.join_requests.read"
	PermJoinRequestsReject = "academic.join_requests.reject"

	PermApproveSchoolTeacher = "academic.join_request_approvals.school.teacher"
	PermApproveSchoolStudent = "academic.join_request_approvals.school.student"
	PermApproveUnitTeacher   = "academic.join_request_approvals.unit.teacher"
	PermApproveUnitStudent   = "academic.join_request_approvals.unit.student"

	// iconInvitations no está en el catálogo del cliente: se pinta el de por defecto.
	iconInvitations  = "ticket"
	iconJoinRequests = "user-plus"
)

// appendAdmissionsContract suma los dos recursos, sus nueve permisos con su
// grant al directivo (ordinales 43 a 51) y el tipo de invitación `guardian`
// (AR-05.1). Va al final del contrato, para no mover los ids de los grants ya
// sembrados. Las pantallas de `invitations` entran con la HU-05.1
// (school_admin_invitations.go); `join_requests` no tiene todavía, así que
// platform lo poda del menú hasta que la HU-05.3 siembre la suya.
func appendAdmissionsContract(c *Contract) {
	c.Resources = append(c.Resources,
		entities.Resource{
			ID: id(ResourceInvitationsID), Key: ResourceInvitationsKey, DisplayName: "Invitaciones",
			Description: ptr("Códigos para entrar a la escuela"), Icon: ptr(iconInvitations),
			ParentID:  ptr(id(ResourceAcademicID)),
			SortOrder: 5, IsMenuVisible: true, Scope: "school", IsActive: true,
		},
		entities.Resource{
			ID: id(ResourceJoinRequestsID), Key: ResourceJoinRequestsKey, DisplayName: "Solicitudes",
			Description: ptr("Solicitudes de ingreso a la escuela"), Icon: ptr(iconJoinRequests),
			ParentID:  ptr(id(ResourceAcademicID)),
			SortOrder: 6, IsMenuVisible: true, Scope: "school", IsActive: true,
		},
	)
	for _, p := range []struct{ id, resource, name, display, action string }{
		{PermInvitationsCreateID, ResourceInvitationsID, PermInvitationsCreate, "Crear Invitaciones", "create"},
		{PermInvitationsReadID, ResourceInvitationsID, PermInvitationsRead, "Ver Invitaciones", "read"},
		{PermInvitationsRevokeID, ResourceInvitationsID, PermInvitationsRevoke, "Revocar Invitaciones", "revoke"},
		{PermJoinRequestsReadID, ResourceJoinRequestsID, PermJoinRequestsRead, "Ver Solicitudes", "read"},
		{PermJoinRequestsRejectID, ResourceJoinRequestsID, PermJoinRequestsReject, "Rechazar Solicitudes", "reject"},
		{PermApproveSchoolTeacherID, ResourceJoinRequestsID, PermApproveSchoolTeacher, "Aprobar Docentes (escuela)", "school.teacher"},
		{PermApproveSchoolStudentID, ResourceJoinRequestsID, PermApproveSchoolStudent, "Aprobar Alumnos (escuela)", "school.student"},
		{PermApproveUnitTeacherID, ResourceJoinRequestsID, PermApproveUnitTeacher, "Aprobar Docentes (unidad)", "unit.teacher"},
		{PermApproveUnitStudentID, ResourceJoinRequestsID, PermApproveUnitStudent, "Aprobar Alumnos (unidad)", "unit.student"},
	} {
		c.Permissions = append(c.Permissions, entities.Permission{
			ID: id(p.id), Name: p.name, DisplayName: p.display,
			ResourceID: id(p.resource), Action: p.action,
			Scope: "school", IsActive: true, IsSystem: true,
		})
		c.Grants = append(c.Grants, entities.RoleGrant{
			ID:      derivedID(domRoleGrant, len(c.Grants)+1),
			RoleID:  id(RoleSchoolAdminID),
			Pattern: p.name,
			Effect:  "allow",
		})
	}
	c.InvitationTypes = append(c.InvitationTypes, entities.InvitationType{
		ID: id(InvitationTypeGuardianID), Key: "guardian", Label: "Representante", RequiresUnit: true,
	})
}

// buildAdmissionsWorld suma las ocho equivalencias de tipo a rol (cuatro por
// escuela) y las tres cuentas sin escuela: solo su fila de `auth.users`, sin
// membresía, rol ni vínculo. La equivalencia de `admin` no abre invitar a otro
// directivo (nadie puede aprobarlo): sirve para que su baja le quite el rol.
func buildAdmissionsWorld(w *World) {
	for i, school := range []string{SchoolSanIgnacioID, SchoolAcademyID} {
		for j, pair := range []struct{ invitationType, role string }{
			{InvitationTypeTeacherID, RoleTeacherID},
			{InvitationTypeStudentID, RoleStudentID},
			{InvitationTypeGuardianID, RoleGuardianID},
			{InvitationTypeAdminID, RoleSchoolAdminID},
		} {
			w.InvitationRoles = append(w.InvitationRoles, entities.SchoolInvitationRole{
				ID: derivedID(domInvitationRole, 4*i+j+1), SchoolID: id(school),
				InvitationTypeID: id(pair.invitationType), IAMRoleID: id(pair.role),
			})
		}
	}
	w.Users = append(w.Users,
		entities.User{ID: id(ApplicantTeacherUserID), Email: ApplicantTeacherEmail, FirstName: "Tomás", LastName: "Ibarra", IsActive: true},
		entities.User{ID: id(ApplicantStudentUserID), Email: ApplicantStudentEmail, FirstName: "Lucas", LastName: "Peña", IsActive: true},
		entities.User{ID: id(ApplicantGuardianUserID), Email: ApplicantGuardianEmail, FirstName: "Andrea", LastName: "Silva", IsActive: true},
	)
}

// validateInvitationRoles exige que cada equivalencia apunte a una escuela del
// mundo y a un tipo y un rol del contrato, y que no haya dos del mismo tipo en
// la misma escuela (uq_school_invitation_roles_school_type).
func validateInvitationRoles(c Contract, w World) error {
	schools, types, roles := map[uuid.UUID]bool{}, map[uuid.UUID]bool{}, map[uuid.UUID]bool{}
	for _, s := range w.Schools {
		schools[s.ID] = true
	}
	for _, t := range c.InvitationTypes {
		types[t.ID] = true
	}
	for _, r := range c.Roles {
		roles[r.ID] = true
	}
	seen := map[[2]uuid.UUID]uuid.UUID{}
	for _, e := range w.InvitationRoles {
		if !schools[e.SchoolID] {
			return fmt.Errorf("equivalencia %s: su escuela %s no está en el mundo", e.ID, e.SchoolID)
		}
		if !types[e.InvitationTypeID] {
			return fmt.Errorf("equivalencia %s: su tipo de invitación %s no está en el contrato", e.ID, e.InvitationTypeID)
		}
		if !roles[e.IAMRoleID] {
			return fmt.Errorf("equivalencia %s: su rol %s no está en el contrato", e.ID, e.IAMRoleID)
		}
		pair := [2]uuid.UUID{e.SchoolID, e.InvitationTypeID}
		if prev, ok := seen[pair]; ok {
			return fmt.Errorf("equivalencia %s: repite el tipo y la escuela de %s", e.ID, prev)
		}
		seen[pair] = e.ID
	}
	return nil
}
