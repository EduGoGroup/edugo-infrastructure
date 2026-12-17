package next

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/EduGoGroup/edugo-infrastructure/postgres/entities"
	"github.com/google/uuid"
	"github.com/lib/pq"
)

// buildWardRecords suma al mundo la materia y oferta de la Academia, las
// inscripciones de Carlos y Diego, las cuatro notas y las diez filas de
// asistencia (HU-03.3, R-167 P2 y R-169 propuesta 3).
func buildWardRecords(w *World) {
	academy := id(SchoolAcademyID)
	classMonday := id(UnitClassMondayID)
	periodIgnacio, periodAcademy := id(PeriodSanIgnacioID), id(PeriodAcademyID)
	mathID, engID := id(SubjectMathID), id(SubjectEnglishA2ID)
	teacherIgnacio := id(MembershipTeacherFifthAID)
	teacherNonOwner := id(MembershipNonOwnerTeacherFifthAID)
	teacherAcademy := id(MembershipTeacherClassMondayID)
	teacherUser := id(TeacherUserID)
	enrolledAt := utc(2026, time.March, 1, 8)
	finalizedAt := utc(2026, time.March, 20, 10)
	emptyJSON := json.RawMessage(`{}`)
	emptyScores := json.RawMessage(`[]`)

	w.Subjects = append(w.Subjects, entities.Subject{
		ID: engID, SchoolID: academy, Name: "English Basics A2", Code: ptr("ENG-A2"),
		Description: ptr("English course for level A2"), IsActive: true,
	})

	w.Offerings = append(w.Offerings, entities.SubjectOffering{
		ID: id(OfferingEnglishA2ID), SchoolID: academy, SubjectID: engID,
		AcademicUnitID: classMonday, PeriodID: periodAcademy,
		TeacherMembershipID: ptr(teacherAcademy), IsActive: true, Metadata: emptyJSON,
	})

	// Se añaden detrás para no mover w.Enrollments[0] (Sofía).
	w.Enrollments = append(w.Enrollments,
		entities.SubjectOfferingEnrollment{
			OfferingID: id(OfferingMathID), StudentMembershipID: id(MembershipCarlosFifthAID),
			SubjectID: mathID, PeriodID: periodIgnacio, EnrolledAt: enrolledAt,
		},
		entities.SubjectOfferingEnrollment{
			OfferingID: id(OfferingEnglishA2ID), StudentMembershipID: id(MembershipCarlosClassMondayID),
			SubjectID: engID, PeriodID: periodAcademy, EnrolledAt: enrolledAt,
		},
		entities.SubjectOfferingEnrollment{
			OfferingID: id(OfferingMathID), StudentMembershipID: id(MembershipDiegoFifthAID),
			SubjectID: mathID, PeriodID: periodIgnacio, EnrolledAt: enrolledAt,
		},
	)

	w.Grades = append(w.Grades,
		entities.Grade{
			ID: id(GradeSofiaIgnacioID), MembershipID: id(MembershipStudentFifthAID),
			SubjectID: mathID, PeriodID: periodIgnacio,
			GradeValue: ptr(6.0), GradeLetter: ptr("B+"), AssessmentScores: emptyScores,
			Source: "manual", TeacherID: ptr(teacherIgnacio), Notes: ptr("Progreso constante"),
			FinalizedAt: &finalizedAt, CreatedAt: finalizedAt, UpdatedAt: finalizedAt,
		},
		entities.Grade{
			ID: id(GradeCarlosIgnacioID), MembershipID: id(MembershipCarlosFifthAID),
			SubjectID: mathID, PeriodID: periodIgnacio,
			GradeValue: ptr(6.5), GradeLetter: ptr("B+"), AssessmentScores: emptyScores,
			Source: "manual", TeacherID: ptr(teacherIgnacio), Notes: ptr("Buen rendimiento"),
			FinalizedAt: &finalizedAt, CreatedAt: finalizedAt, UpdatedAt: finalizedAt,
		},
		entities.Grade{
			ID: id(GradeCarlosAcademyID), MembershipID: id(MembershipCarlosClassMondayID),
			SubjectID: engID, PeriodID: periodAcademy,
			GradeValue: ptr(5.2), GradeLetter: ptr("B"), AssessmentScores: emptyScores,
			Source: "manual", TeacherID: ptr(teacherAcademy), Notes: ptr("Buen avance oral"),
			FinalizedAt: nil, CreatedAt: utc(2026, time.March, 24, 10), UpdatedAt: utc(2026, time.March, 24, 10),
		},
		entities.Grade{
			ID: id(GradeDiegoIgnacioID), MembershipID: id(MembershipDiegoFifthAID),
			SubjectID: mathID, PeriodID: periodIgnacio,
			GradeValue: ptr(5.0), GradeLetter: ptr("C+"), AssessmentScores: emptyScores,
			Source: "manual", TeacherID: ptr(teacherNonOwner), Notes: ptr("Debe mejorar"),
			FinalizedAt: nil, CreatedAt: utc(2026, time.March, 21, 10), UpdatedAt: utc(2026, time.March, 21, 10),
		},
	)

	attSpec := []struct {
		id           string
		membershipID string
		subjectID    uuid.UUID
		day          int
		status       string
	}{
		{AttendanceSofiaIgnacioDay1ID, MembershipStudentFifthAID, mathID, 17, "present"},
		{AttendanceSofiaIgnacioDay2ID, MembershipStudentFifthAID, mathID, 18, "present"},
		{AttendanceSofiaIgnacioDay3ID, MembershipStudentFifthAID, mathID, 19, "late"},
		{AttendanceCarlosIgnacioDay1ID, MembershipCarlosFifthAID, mathID, 17, "present"},
		{AttendanceCarlosIgnacioDay2ID, MembershipCarlosFifthAID, mathID, 18, "late"},
		{AttendanceCarlosIgnacioDay3ID, MembershipCarlosFifthAID, mathID, 19, "present"},
		{AttendanceCarlosAcademyDay1ID, MembershipCarlosClassMondayID, engID, 16, "present"},
		{AttendanceCarlosAcademyDay2ID, MembershipCarlosClassMondayID, engID, 23, "absent"},
		{AttendanceDiegoIgnacioDay1ID, MembershipDiegoFifthAID, mathID, 17, "present"},
		{AttendanceDiegoIgnacioDay2ID, MembershipDiegoFifthAID, mathID, 18, "present"},
	}
	for _, a := range attSpec {
		day := utc(2026, time.March, a.day, 0)
		w.Attendance = append(w.Attendance, entities.Attendance{
			ID: id(a.id), MembershipID: id(a.membershipID),
			SubjectID: ptr(a.subjectID), Date: day, Status: a.status,
			RecordedBy: teacherUser, CreatedAt: utc(2026, time.March, a.day, 8),
		})
	}

	// Propuesta 4 (R-169, HU-03.4): añadidos detrás para no mover w.Materials[0] ni w.Announcements[0].
	fifthA := id(UnitFifthAID)
	sanIgnacio := id(SchoolSanIgnacioID)
	unassignedAt := utc(2026, time.March, 12, 9)
	w.Materials = append(w.Materials, entities.Material{
		ID: id(MaterialUnassignedFractionsID), SchoolID: sanIgnacio,
		UploadedByMembershipID: teacherIgnacio,
		SubjectID:              ptr(mathID), AcademicUnitID: &fifthA,
		Title:       "Repaso de fracciones",
		Description: ptr("Material de práctica de fracciones sin asignar al aula: mide la deuda 105."),
		Status:      "ready",
		CreatedAt:   unassignedAt, UpdatedAt: unassignedAt,
	})
	w.Announcements = append(w.Announcements, entities.Announcement{
		ID: id(AnnouncementAcademyParentsID), SchoolID: academy, AuthorID: id(SuperUserID),
		Title:       "Reunión de apoderados",
		Body:        "Reunión informativa de apoderados de Academia Global English el próximo viernes a las 18:00.",
		Scope:       "school",
		TargetRoles: pq.StringArray{RoleGuardian},
		PublishedAt: ptr(utc(2026, time.March, 20, 10)),
	})
}

// validateWardRecords afirma que cada nota y cada asistencia pertenece a una
// membresía del mundo, con unidad e inscrita en una oferta de esa misma materia en su
// aula (y período en notas), sin repetir las claves únicas de BD.
func validateWardRecords(w World) error {
	memberships := map[uuid.UUID]entities.Membership{}
	for _, m := range w.Memberships {
		memberships[m.ID] = m
	}
	subjects := map[uuid.UUID]bool{}
	for _, s := range w.Subjects {
		subjects[s.ID] = true
	}
	periods := map[uuid.UUID]bool{}
	for _, p := range w.Periods {
		periods[p.ID] = true
	}
	users := map[uuid.UUID]bool{}
	for _, u := range w.Users {
		users[u.ID] = true
	}
	offerings := map[uuid.UUID]entities.SubjectOffering{}
	for _, o := range w.Offerings {
		offerings[o.ID] = o
	}

	type enrollmentKey struct {
		membershipID uuid.UUID
		subjectID    uuid.UUID
		unitID       uuid.UUID
	}
	enrolledInUnit := map[enrollmentKey]bool{}
	type gradeEnrollKey struct {
		membershipID uuid.UUID
		subjectID    uuid.UUID
		periodID     uuid.UUID
		unitID       uuid.UUID
	}
	enrolledForGrade := map[gradeEnrollKey]bool{}
	for _, e := range w.Enrollments {
		off, ok := offerings[e.OfferingID]
		if !ok {
			continue
		}
		enrolledInUnit[enrollmentKey{e.StudentMembershipID, off.SubjectID, off.AcademicUnitID}] = true
		enrolledForGrade[gradeEnrollKey{e.StudentMembershipID, off.SubjectID, off.PeriodID, off.AcademicUnitID}] = true
	}

	type gradeUnique struct {
		membershipID uuid.UUID
		subjectID    uuid.UUID
		periodID     uuid.UUID
	}
	seenGrades := map[gradeUnique]bool{}
	for _, g := range w.Grades {
		m, ok := memberships[g.MembershipID]
		if !ok || m.AcademicUnitID == nil {
			return fmt.Errorf("nota %s: su membresía %s no tiene aula en el mundo", g.ID, g.MembershipID)
		}
		if !subjects[g.SubjectID] {
			return fmt.Errorf("nota %s: su materia %s no está en el mundo", g.ID, g.SubjectID)
		}
		if !periods[g.PeriodID] {
			return fmt.Errorf("nota %s: su período %s no está en el mundo", g.ID, g.PeriodID)
		}
		if g.TeacherID != nil {
			if _, ok := memberships[*g.TeacherID]; !ok {
				return fmt.Errorf("nota %s: su docente %s no está en el mundo", g.ID, *g.TeacherID)
			}
		}
		if !enrolledForGrade[gradeEnrollKey{g.MembershipID, g.SubjectID, g.PeriodID, *m.AcademicUnitID}] {
			return fmt.Errorf("nota %s: la membresía %s no está inscrita en materia %s / período %s en su aula %s",
				g.ID, g.MembershipID, g.SubjectID, g.PeriodID, *m.AcademicUnitID)
		}
		uk := gradeUnique{g.MembershipID, g.SubjectID, g.PeriodID}
		if seenGrades[uk] {
			return fmt.Errorf("nota %s: duplicada para membresía %s, materia %s y período %s",
				g.ID, g.MembershipID, g.SubjectID, g.PeriodID)
		}
		seenGrades[uk] = true
	}

	type attUnique struct {
		membershipID uuid.UUID
		subjectID    uuid.UUID
		date         string
	}
	seenAtt := map[attUnique]bool{}
	for _, a := range w.Attendance {
		m, ok := memberships[a.MembershipID]
		if !ok || m.AcademicUnitID == nil {
			return fmt.Errorf("asistencia %s: su membresía %s no tiene aula en el mundo", a.ID, a.MembershipID)
		}
		if a.SubjectID == nil || !subjects[*a.SubjectID] {
			return fmt.Errorf("asistencia %s: su materia %v no está en el mundo", a.ID, a.SubjectID)
		}
		if !users[a.RecordedBy] {
			return fmt.Errorf("asistencia %s: quien la registró %s no está en el mundo", a.ID, a.RecordedBy)
		}
		if !enrolledInUnit[enrollmentKey{a.MembershipID, *a.SubjectID, *m.AcademicUnitID}] {
			return fmt.Errorf("asistencia %s: la membresía %s no está inscrita en materia %s en su aula %s",
				a.ID, a.MembershipID, *a.SubjectID, *m.AcademicUnitID)
		}
		uk := attUnique{a.MembershipID, *a.SubjectID, a.Date.UTC().Format("2006-01-02")}
		if seenAtt[uk] {
			return fmt.Errorf("asistencia %s: duplicada para membresía %s, materia %s y fecha %s",
				a.ID, a.MembershipID, *a.SubjectID, uk.date)
		}
		seenAtt[uk] = true
	}
	return nil
}
