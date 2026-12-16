package next

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/EduGoGroup/edugo-infrastructure/postgres/entities"
	"github.com/google/uuid"
)

// buildGuardianWorld suma al mundo los tutores, los dos alumnos que faltan,
// sus membresías (Diego en 5to A, propuesta 2), los user_roles y los cuatro
// vínculos de acudido (AR-03.1).
func buildGuardianWorld(w *World) {
	sanIgnacio, academy := id(SchoolSanIgnacioID), id(SchoolAcademyID)
	fifthA, classMonday := id(UnitFifthAID), id(UnitClassMondayID)
	super := id(SuperUserID)
	carlos, sofia, diego := id(StudentCarlosUserID), id(StudentUserID), id(StudentDiegoUserID)
	mendoza, castro := id(GuardianMendozaUserID), id(GuardianCastroUserID)
	studentType := id(InvitationTypeStudentID)
	enrolledAt := utc(2026, time.March, 1, 8)
	emptyJSON := json.RawMessage(`{}`)

	w.Users = append(w.Users,
		entities.User{ID: carlos, Email: StudentCarlosEmail, FirstName: "Carlos", LastName: "Mendoza", IsActive: true},
		entities.User{ID: diego, Email: StudentDiegoEmail, FirstName: "Diego", LastName: "Vargas", IsActive: true},
		entities.User{ID: mendoza, Email: GuardianMendozaEmail, FirstName: "Laura", LastName: "Mendoza", IsActive: true},
		entities.User{ID: castro, Email: GuardianCastroEmail, FirstName: "Miguel", LastName: "Castro", IsActive: true},
	)

	w.Memberships = append(w.Memberships,
		entities.Membership{
			ID: id(MembershipCarlosFifthAID), UserID: carlos, SchoolID: sanIgnacio, AcademicUnitID: &fifthA,
			InvitationTypeID: studentType, Metadata: emptyJSON, Status: "active", EnrolledAt: enrolledAt,
		},
		entities.Membership{
			ID: id(MembershipCarlosClassMondayID), UserID: carlos, SchoolID: academy, AcademicUnitID: &classMonday,
			InvitationTypeID: studentType, Metadata: emptyJSON, Status: "active", EnrolledAt: enrolledAt,
		},
		entities.Membership{
			ID: id(MembershipDiegoFifthAID), UserID: diego, SchoolID: sanIgnacio, AcademicUnitID: &fifthA,
			InvitationTypeID: studentType, Metadata: emptyJSON, Status: "active", EnrolledAt: enrolledAt,
		},
	)

	w.UserRoles = append(w.UserRoles,
		entities.UserRole{
			ID: id(UserRoleStudentCarlosIgnacioID), UserID: carlos, RoleID: id(RoleStudentID),
			SchoolID: &sanIgnacio, IsActive: true, GrantedBy: &super, GrantedAt: enrolledAt,
		},
		entities.UserRole{
			ID: id(UserRoleStudentCarlosAcademyID), UserID: carlos, RoleID: id(RoleStudentID),
			SchoolID: &academy, IsActive: true, GrantedBy: &super, GrantedAt: enrolledAt,
		},
		entities.UserRole{
			ID: id(UserRoleStudentDiegoIgnacioID), UserID: diego, RoleID: id(RoleStudentID),
			SchoolID: &sanIgnacio, IsActive: true, GrantedBy: &super, GrantedAt: enrolledAt,
		},
		entities.UserRole{
			ID: id(UserRoleGuardianMendozaIgnacioID), UserID: mendoza, RoleID: id(RoleGuardianID),
			SchoolID: &sanIgnacio, IsActive: true, GrantedBy: &super, GrantedAt: enrolledAt,
		},
		entities.UserRole{
			ID: id(UserRoleGuardianCastroIgnacioID), UserID: castro, RoleID: id(RoleGuardianID),
			SchoolID: &sanIgnacio, IsActive: true, GrantedBy: &super, GrantedAt: enrolledAt,
		},
		entities.UserRole{
			ID: id(UserRoleGuardianCastroAcademyID), UserID: castro, RoleID: id(RoleGuardianID),
			SchoolID: &academy, IsActive: true, GrantedBy: &super, GrantedAt: enrolledAt,
		},
	)

	w.GuardianRelations = append(w.GuardianRelations,
		entities.GuardianRelation{
			ID: id(GuardianRelationMendozaSofiaID), GuardianID: mendoza, StudentID: sofia, SchoolID: sanIgnacio,
			RelationshipType: "parent", IsPrimary: true, IsActive: true, Status: "active",
			CreatedAt: enrolledAt, UpdatedAt: enrolledAt,
		},
		entities.GuardianRelation{
			ID: id(GuardianRelationCastroCarlosIgnacioID), GuardianID: castro, StudentID: carlos, SchoolID: sanIgnacio,
			RelationshipType: "parent", IsPrimary: true, IsActive: true, Status: "active",
			CreatedAt: enrolledAt, UpdatedAt: enrolledAt,
		},
		entities.GuardianRelation{
			ID: id(GuardianRelationCastroCarlosAcademyID), GuardianID: castro, StudentID: carlos, SchoolID: academy,
			RelationshipType: "parent", IsPrimary: true, IsActive: true, Status: "active",
			CreatedAt: enrolledAt, UpdatedAt: enrolledAt,
		},
		entities.GuardianRelation{
			ID: id(GuardianRelationCastroDiegoIgnacioID), GuardianID: castro, StudentID: diego, SchoolID: sanIgnacio,
			RelationshipType: "parent", IsPrimary: true, IsActive: true, Status: "active",
			CreatedAt: enrolledAt, UpdatedAt: enrolledAt,
		},
	)
}

// validateGuardians afirma que cada vínculo de acudido es resoluble por
// identity: tutor y alumno están en el mundo, la escuela existe, el tutor tiene
// user_role guardian activo en esa escuela y el alumno tiene membresía activa
// con unidad en esa escuela.
func validateGuardians(w World) error {
	users := map[uuid.UUID]bool{}
	for _, u := range w.Users {
		users[u.ID] = true
	}
	schools := map[uuid.UUID]bool{}
	for _, s := range w.Schools {
		schools[s.ID] = true
	}

	type userSchoolKey struct {
		userID   uuid.UUID
		schoolID uuid.UUID
	}
	guardianRoleID := id(RoleGuardianID)
	guardianRoles := map[userSchoolKey]bool{}
	for _, ur := range w.UserRoles {
		if ur.IsActive && ur.RoleID == guardianRoleID && ur.SchoolID != nil {
			guardianRoles[userSchoolKey{ur.UserID, *ur.SchoolID}] = true
		}
	}
	studentMemberships := map[userSchoolKey]bool{}
	for _, m := range w.Memberships {
		if m.Status == "active" && m.AcademicUnitID != nil {
			studentMemberships[userSchoolKey{m.UserID, m.SchoolID}] = true
		}
	}

	for _, rel := range w.GuardianRelations {
		if !users[rel.GuardianID] {
			return fmt.Errorf("vínculo %s: su tutor %s no está en el mundo", rel.ID, rel.GuardianID)
		}
		if !users[rel.StudentID] {
			return fmt.Errorf("vínculo %s: su alumno %s no está en el mundo", rel.ID, rel.StudentID)
		}
		if !schools[rel.SchoolID] {
			return fmt.Errorf("vínculo %s: su escuela %s no está en el mundo", rel.ID, rel.SchoolID)
		}
		if !guardianRoles[userSchoolKey{rel.GuardianID, rel.SchoolID}] {
			return fmt.Errorf("vínculo %s: el tutor %s no tiene rol guardian activo en la escuela %s",
				rel.ID, rel.GuardianID, rel.SchoolID)
		}
		if !studentMemberships[userSchoolKey{rel.StudentID, rel.SchoolID}] {
			return fmt.Errorf("vínculo %s: el alumno %s no tiene membresía activa con unidad en la escuela %s",
				rel.ID, rel.StudentID, rel.SchoolID)
		}
	}
	return nil
}
