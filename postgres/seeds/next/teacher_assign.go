package next

import (
	"encoding/json"
	"time"

	"github.com/EduGoGroup/edugo-infrastructure/postgres/entities"
)

// Los dos permisos con los que el docente publica y asigna sus evaluaciones (AR-06.8). El
// segundo abre las cuatro rutas de asignaciones. Sobre qué evaluación y a qué clases, lo dice
// la regla de autoría de learning (ADR 0056 §4).
const (
	PermAssessmentsPublish = "content.assessments.publish"
	PermAssessmentsAssign  = "content.assessments.assign"
)

// appendTeacherAssignContract suma los dos permisos y su grant al docente. Va el último, para
// no mover el id de ningún otro grant.
func appendTeacherAssignContract(c *Contract) {
	for _, p := range []struct{ id, name, displayName, action string }{
		{PermAssessmentsPublishID, PermAssessmentsPublish, "Publicar evaluaciones", "publish"},
		{PermAssessmentsAssignID, PermAssessmentsAssign, "Asignar evaluaciones", "assign"},
	} {
		c.Permissions = append(c.Permissions, entities.Permission{
			ID: id(p.id), Name: p.name, DisplayName: p.displayName,
			ResourceID: id(ResourceAssessmentsID), Action: p.action, Scope: "unit", IsActive: true, IsSystem: true,
		})
		c.Grants = append(c.Grants, entities.RoleGrant{
			ID: derivedID(domRoleGrant, len(c.Grants)+1), RoleID: id(RoleTeacherID), Pattern: p.name, Effect: "allow",
		})
	}
}

// buildTeacherAssignWorld da a prof.martinez con qué asignar a varias clases: otra aula (5to B)
// con Matemáticas y una alumna, y otra materia (Lenguaje) en 5to A, sin alumnos. Las dos
// clases las lleva con la membresía que ya tiene en 5to A (R-229): con una segunda tendría que
// elegir aula cada vez que entra.
func buildTeacherAssignWorld(w *World) {
	sanIgnacio, fifthB, student := id(SchoolSanIgnacioID), id(UnitFifthBID), id(StudentEmiliaUserID)
	super, period, teacher := id(SuperUserID), id(PeriodSanIgnacioID), id(MembershipTeacherFifthAID)
	enrolledAt := utc(2026, time.March, 1, 8)
	emptyJSON := json.RawMessage(`{}`)

	w.Units = append(w.Units, entities.AcademicUnit{
		ID: fifthB, ParentUnitID: ptr(id(UnitSanIgnacioRootID)), SchoolID: sanIgnacio, Name: "5to B", Code: "5B",
		Type: "class", Level: ptr("secondary"), AcademicYear: 2026,
		Metadata: json.RawMessage(`{"section":"B","grade_number":5}`), IsActive: true,
	})
	w.Subjects = append(w.Subjects, entities.Subject{
		ID: id(SubjectLanguageID), SchoolID: sanIgnacio, Name: "Lenguaje", Code: ptr("LEN-5A"), IsActive: true,
	})
	w.Offerings = append(w.Offerings,
		entities.SubjectOffering{
			ID: id(OfferingMathFifthBID), SchoolID: sanIgnacio, SubjectID: id(SubjectMathID), AcademicUnitID: fifthB,
			PeriodID: period, TeacherMembershipID: &teacher, IsActive: true, Metadata: emptyJSON,
		},
		entities.SubjectOffering{
			ID: id(OfferingLanguageID), SchoolID: sanIgnacio, SubjectID: id(SubjectLanguageID), AcademicUnitID: id(UnitFifthAID),
			PeriodID: period, TeacherMembershipID: &teacher, IsActive: true, Metadata: emptyJSON,
		},
	)

	w.Users = append(w.Users, entities.User{ID: student, Email: StudentEmiliaEmail, FirstName: "Emilia", LastName: "Torres", IsActive: true})
	w.Memberships = append(w.Memberships, entities.Membership{
		ID: id(MembershipEmiliaFifthBID), UserID: student, SchoolID: sanIgnacio, AcademicUnitID: &fifthB,
		InvitationTypeID: id(InvitationTypeStudentID), Metadata: emptyJSON, Status: "active", EnrolledAt: enrolledAt,
	})
	w.UserRoles = append(w.UserRoles, entities.UserRole{
		ID: id(UserRoleStudentEmiliaIgnacioID), UserID: student, RoleID: id(RoleStudentID), SchoolID: &sanIgnacio,
		IsActive: true, GrantedBy: &super, GrantedAt: enrolledAt,
	})
	w.Enrollments = append(w.Enrollments, entities.SubjectOfferingEnrollment{
		OfferingID: id(OfferingMathFifthBID), StudentMembershipID: id(MembershipEmiliaFifthBID),
		SubjectID: id(SubjectMathID), PeriodID: period, EnrolledAt: enrolledAt,
	})
}
