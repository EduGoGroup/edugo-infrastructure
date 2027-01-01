package next

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/EduGoGroup/edugo-infrastructure/postgres/entities"
	"github.com/google/uuid"
	"github.com/lib/pq"
	"gorm.io/gorm"
)

// World es el mundo de la línea nueva como datos en Go. Es puro: se arma sin
// tocar la base y las pruebas lo inspeccionan tal cual.
type World struct {
	Schools           []entities.School
	SchoolSettings    []entities.SchoolSetting
	Units             []entities.AcademicUnit
	Periods           []entities.AcademicPeriod
	Subjects          []entities.Subject
	Users             []entities.User
	Memberships       []entities.Membership
	UserRoles         []entities.UserRole
	GuardianRelations []entities.GuardianRelation
	InvitationRoles   []entities.SchoolInvitationRole
	Offerings         []entities.SubjectOffering
	Enrollments       []entities.SubjectOfferingEnrollment
	Announcements     []entities.Announcement
	Materials         []entities.Material
	MaterialFiles     []entities.MaterialFile
	Assignments       []entities.MaterialAssignment
	Books             []entities.Book // books.go
	BookSections      []entities.BookSection
	MaterialSections  []entities.MaterialSection // teacher_topics.go

	// Las evaluaciones del estudiante (HU-02.2): las arma y las valida
	// student_assessments.go.
	Assessments           []entities.Assessment
	Questions             []entities.Question
	QuestionOptions       []entities.QuestionOption
	AssessmentAssignments []entities.AssessmentAssignment
	Attempts              []entities.AssessmentAttempt
	AttemptAnswers        []entities.AssessmentAttemptAnswer
	AttemptReviews        []entities.AttemptReview

	// Notas y asistencia del representante (HU-03.3): las arma y valida
	// ward_records.go.
	Grades     []entities.Grade
	Attendance []entities.Attendance
}

// El PDF del material de Matemáticas: su nombre, su tipo y su tamaño exacto.
// El objeto vive fuera de git (`_demo/materials/` del raíz) y lo sube
// scripts/next-materials-upload.sh, que compara este tamaño con el del objeto.
const (
	MaterialFractionsTitle    = "Fracciones equivalentes"
	MaterialFractionsFileName = "fracciones-equivalentes.pdf"
	MaterialFractionsFileType = "application/pdf"
	MaterialFractionsFileSize = int64(245760)
)

// MaterialFileKey es la clave del objeto de un archivo en el bucket, la que
// learning firma: `materials/<material_id>/files/<file_id>`.
func MaterialFileKey(materialID, fileID string) string {
	return "materials/" + materialID + "/files/" + fileID
}

func ptr[T any](v T) *T { return &v }

func utc(year int, month time.Month, day, hour int) time.Time {
	return time.Date(year, month, day, hour, 0, 0, 0, time.UTC)
}

// BuildWorld arma el mundo de la rodaja del MVP-01: dos escuelas (el docente
// elige entre ellas; la estudiante, con una, entra directo), un aula por
// escuela, una materia ofertada en 5to A y dos anuncios; la HU-03.3 suma la
// materia y la oferta de la Academia, las notas y la asistencia. Los ids, los nombres y
// las fechas son los de playground_v2/base, a propósito.
func BuildWorld() World {
	sanIgnacio, academy := id(SchoolSanIgnacioID), id(SchoolAcademyID)
	super, teacher, student := id(SuperUserID), id(TeacherUserID), id(StudentUserID)
	fifthA, classMonday := id(UnitFifthAID), id(UnitClassMondayID)
	teacherType, studentType := id(InvitationTypeTeacherID), id(InvitationTypeStudentID)
	emptyJSON := json.RawMessage(`{}`)

	var w World

	// Sin tipo de concepto ni landing de escuela: ninguna HU de la rodaja los usa.
	w.Schools = []entities.School{
		{
			ID: sanIgnacio, Name: "Colegio San Ignacio", Code: "SCH_SI_001", Country: "Chile",
			Metadata: json.RawMessage(`{"level":"secondary"}`), IsActive: true,
			SubscriptionTier: "premium", GradeProfile: "basic", MaxTeachers: 20, MaxStudents: 300,
		},
		{
			ID: academy, Name: "Academia Global English", Code: "SCH_GE_001", Country: "Chile",
			Metadata: json.RawMessage(`{"level":"language_academy"}`), IsActive: true,
			SubscriptionTier: "basic", GradeProfile: "detailed", MaxTeachers: 10, MaxStudents: 150,
		},
	}

	// La raíz de cada escuela y su aula, colgada directamente de la raíz: el
	// grado intermedio de `base` no lo pide ninguna clave foránea.
	w.Units = []entities.AcademicUnit{
		{
			ID: id(UnitSanIgnacioRootID), SchoolID: sanIgnacio, Name: "Colegio San Ignacio", Code: "CSI-ROOT",
			Type: "school", Level: ptr("secondary"), AcademicYear: 0,
			Metadata: json.RawMessage(`{"is_root":true}`), IsActive: true,
		},
		{
			ID: fifthA, ParentUnitID: ptr(id(UnitSanIgnacioRootID)), SchoolID: sanIgnacio, Name: "5to A", Code: "5A",
			Type: "class", Level: ptr("secondary"), AcademicYear: 2026,
			Metadata: json.RawMessage(`{"section":"A","grade_number":5}`), IsActive: true,
		},
		{
			ID: id(UnitAcademyRootID), SchoolID: academy, Name: "Academia Global English", Code: "AGE-ROOT",
			Type: "school", Level: ptr("language"), AcademicYear: 0,
			Metadata: json.RawMessage(`{"is_root":true}`), IsActive: true,
		},
		{
			ID: classMonday, ParentUnitID: ptr(id(UnitAcademyRootID)), SchoolID: academy, Name: "Class Monday", Code: "CLS-MON",
			Type: "class", Level: ptr("language"), AcademicYear: 2026,
			Metadata: json.RawMessage(`{"day":"monday"}`), IsActive: true,
		},
	}

	// Un período activo por escuela, atado a la raíz (subject_offerings.period_id
	// no admite NULL).
	w.Periods = []entities.AcademicPeriod{
		{
			ID: id(PeriodSanIgnacioID), SchoolID: sanIgnacio, AcademicUnitID: id(UnitSanIgnacioRootID),
			Name: "Primer Semestre 2026", Code: ptr("S1-2026"), Type: "semester",
			StartDate: utc(2026, time.March, 1, 0), EndDate: utc(2026, time.July, 15, 0),
			IsActive: true, AcademicYear: 2026, SortOrder: 1,
		},
		{
			ID: id(PeriodAcademyID), SchoolID: academy, AcademicUnitID: id(UnitAcademyRootID),
			Name: "Bimestre 1", Code: ptr("B1-2026"), Type: "bimester",
			StartDate: utc(2026, time.March, 1, 0), EndDate: utc(2026, time.April, 30, 0),
			IsActive: true, AcademicYear: 2026, SortOrder: 1,
		},
	}

	w.Subjects = []entities.Subject{
		{ID: id(SubjectMathID), SchoolID: sanIgnacio, Name: "Matemáticas", Code: ptr("MAT-5A"), IsActive: true},
	}

	// Sin credencial: auth.users es la proyección local y el login lo hace
	// identity-core. El id es su `sub`.
	w.Users = []entities.User{
		{ID: super, Email: SuperEmail, FirstName: "Santiago", LastName: "Ramirez", IsActive: true},
		{ID: teacher, Email: TeacherEmail, FirstName: "Maria", LastName: "Martinez", IsActive: true},
		{ID: student, Email: StudentEmail, FirstName: "Sofia", LastName: "Rojas", IsActive: true},
	}

	w.Memberships = []entities.Membership{
		{
			ID: id(MembershipTeacherFifthAID), UserID: teacher, SchoolID: sanIgnacio, AcademicUnitID: &fifthA,
			InvitationTypeID: teacherType, Metadata: emptyJSON, Status: "active", EnrolledAt: utc(2026, time.February, 10, 9),
		},
		{
			ID: id(MembershipTeacherClassMondayID), UserID: teacher, SchoolID: academy, AcademicUnitID: &classMonday,
			InvitationTypeID: teacherType, Metadata: emptyJSON, Status: "active", EnrolledAt: utc(2026, time.February, 10, 9),
		},
		{
			ID: id(MembershipStudentFifthAID), UserID: student, SchoolID: sanIgnacio, AcademicUnitID: &fifthA,
			InvitationTypeID: studentType, Metadata: emptyJSON, Status: "active", EnrolledAt: utc(2026, time.March, 1, 8),
		},
	}

	// Los roles van por escuela, como en `base`; el de super_admin es global.
	// scope_pattern lo calcula el hook BeforeSave de la entidad.
	w.UserRoles = []entities.UserRole{
		{ID: id(UserRoleSuperID), UserID: super, RoleID: id(RoleSuperAdminID), IsActive: true, GrantedBy: &super, GrantedAt: utc(2026, time.January, 1, 0)},
		{ID: id(UserRoleTeacherIgnacioID), UserID: teacher, RoleID: id(RoleTeacherID), SchoolID: &sanIgnacio, IsActive: true, GrantedBy: &super, GrantedAt: utc(2026, time.February, 10, 9)},
		{ID: id(UserRoleTeacherAcademyID), UserID: teacher, RoleID: id(RoleTeacherID), SchoolID: &academy, IsActive: true, GrantedBy: &super, GrantedAt: utc(2026, time.February, 10, 9)},
		{ID: id(UserRoleStudentIgnacioID), UserID: student, RoleID: id(RoleStudentID), SchoolID: &sanIgnacio, IsActive: true, GrantedBy: &super, GrantedAt: utc(2026, time.March, 1, 8)},
	}

	w.Offerings = []entities.SubjectOffering{
		{
			ID: id(OfferingMathID), SchoolID: sanIgnacio, SubjectID: id(SubjectMathID), AcademicUnitID: fifthA,
			PeriodID: id(PeriodSanIgnacioID), TeacherMembershipID: ptr(id(MembershipTeacherFifthAID)),
			IsActive: true, Metadata: emptyJSON,
		},
	}

	// La inscripción de sofia en Matemáticas de 5to A: `/me/materials` lee las
	// asignaciones a través de ella (HU-02.1).
	w.Enrollments = []entities.SubjectOfferingEnrollment{
		{
			OfferingID: id(OfferingMathID), StudentMembershipID: id(MembershipStudentFifthAID),
			SubjectID: id(SubjectMathID), PeriodID: id(PeriodSanIgnacioID), EnrolledAt: utc(2026, time.March, 1, 8),
		},
	}

	w.Announcements = []entities.Announcement{
		{
			ID: id(AnnouncementMathTestID), SchoolID: sanIgnacio, AcademicUnitID: &fifthA, AuthorID: teacher,
			Title: "Prueba de Matemáticas - 5to A",
			Body:  "La prueba de Matemáticas del primer semestre se realizará el lunes 31 de marzo. Estudiar capítulos 1 al 4.",
			Scope: "unit", TargetRoles: pq.StringArray{"student", "guardian"},
			PublishedAt: ptr(utc(2026, time.March, 21, 14)),
		},
		{
			ID: id(AnnouncementOtherAuthorID), SchoolID: sanIgnacio, AuthorID: super,
			Title: OtherAuthorAnnouncementTitle,
			Body:  "Anuncio de otra autora: el docente lo ve en la lista y no puede editarlo.",
			Scope: "school", TargetRoles: pq.StringArray{"teacher"},
			PublishedAt: ptr(utc(2026, time.March, 20, 10)),
		},
	}

	// El material de Matemáticas de 5to A (HU-02.1): disponible al subirse
	// (ADR 0032), con un PDF y asignado a la oferta sin ventana.
	w.Materials = []entities.Material{
		{
			ID: id(MaterialFractionsID), SchoolID: sanIgnacio,
			UploadedByUserID: teacher,
			SubjectID:        id(SubjectMathID), AcademicUnitID: &fifthA,
			Title:       MaterialFractionsTitle,
			Description: ptr("Guía de fracciones equivalentes para el primer semestre: cómo reconocerlas y simplificarlas."),
			Status:      "ready",
			CreatedAt:   utc(2026, time.March, 10, 9), UpdatedAt: utc(2026, time.March, 10, 9),
		},
	}
	w.MaterialFiles = []entities.MaterialFile{
		{
			ID: id(MaterialFractionsFileID), MaterialID: id(MaterialFractionsID),
			FileURL:  MaterialFileKey(MaterialFractionsID, MaterialFractionsFileID),
			FileName: MaterialFractionsFileName, FileType: MaterialFractionsFileType,
			FileSizeBytes: MaterialFractionsFileSize, CreatedAt: utc(2026, time.March, 10, 9),
		},
	}
	w.Assignments = []entities.MaterialAssignment{
		{
			ID: id(MaterialAssignmentMathID), MaterialID: id(MaterialFractionsID),
			SubjectOfferingID: id(OfferingMathID), AssignedByMembershipID: id(MembershipTeacherFifthAID),
			AssignedAt: utc(2026, time.March, 10, 9),
		},
	}

	buildBooksWorld(&w)
	buildStudentAssessments(&w)
	buildReviewAssessment(&w)
	buildReviewGradeWorld(&w)
	buildGuardianWorld(&w)
	buildWardRecords(&w)
	buildSchoolAdminWorld(&w)
	buildAdmissionsWorld(&w)
	buildSchoolSettingsWorld(&w)
	buildTeacherAssignWorld(&w)
	buildTeacherTopicsWorld(&w)
	return w
}

// OtherAuthorAnnouncementTitle es el título que espera el arnés del formulario
// (`capture_form` de edugo-client) para el 403 de autoría.
const OtherAuthorAnnouncementTitle = "Campo HU-01.4 · de otra autora"

// worldIDs devuelve cada id del mundo con el nombre de su fila, para detectar
// repetidos.
func (w World) worldIDs() map[string][]uuid.UUID {
	out := map[string][]uuid.UUID{}
	for _, r := range w.Schools {
		out["school"] = append(out["school"], r.ID)
	}
	for _, r := range w.Units {
		out["unit"] = append(out["unit"], r.ID)
	}
	for _, r := range w.Periods {
		out["period"] = append(out["period"], r.ID)
	}
	for _, r := range w.Subjects {
		out["subject"] = append(out["subject"], r.ID)
	}
	for _, r := range w.Users {
		out["user"] = append(out["user"], r.ID)
	}
	for _, r := range w.Memberships {
		out["membership"] = append(out["membership"], r.ID)
	}
	for _, r := range w.UserRoles {
		out["user_role"] = append(out["user_role"], r.ID)
	}
	for _, r := range w.GuardianRelations {
		out["guardian_relation"] = append(out["guardian_relation"], r.ID)
	}
	for _, r := range w.InvitationRoles {
		out["invitation_role"] = append(out["invitation_role"], r.ID)
	}
	for _, r := range w.Offerings {
		out["offering"] = append(out["offering"], r.ID)
	}
	for _, r := range w.Announcements {
		out["announcement"] = append(out["announcement"], r.ID)
	}
	for _, r := range w.Materials {
		out["material"] = append(out["material"], r.ID)
	}
	for _, r := range w.MaterialFiles {
		out["material_file"] = append(out["material_file"], r.ID)
	}
	for _, r := range w.Assignments {
		out["material_assignment"] = append(out["material_assignment"], r.ID)
	}
	for _, r := range w.Books {
		out["book"] = append(out["book"], r.ID)
	}
	for _, r := range w.BookSections {
		out["book_section"] = append(out["book_section"], r.ID)
	}
	w.studentAssessmentIDs(out)
	for _, r := range w.Grades {
		out["grade"] = append(out["grade"], r.ID)
	}
	for _, r := range w.Attendance {
		out["attendance"] = append(out["attendance"], r.ID)
	}
	return out
}

// writeWorld escribe el mundo en el orden de sus claves foráneas.
func writeWorld(tx *gorm.DB, w World) error {
	steps := []struct {
		name string
		fn   func() error
	}{
		{"escuelas", func() error { return insert(tx, w.Schools) }},
		{"ajustes de escuela", func() error { return insertOn(tx, w.SchoolSettings, "school_id", "key") }},
		{"equivalencias de invitación", func() error { return insert(tx, w.InvitationRoles) }},
		{"unidades", func() error { return insert(tx, w.Units) }},
		{"períodos", func() error { return insert(tx, w.Periods) }},
		{"materias", func() error { return insert(tx, w.Subjects) }},
		{"usuarios", func() error { return insert(tx, w.Users) }},
		{"membresías", func() error { return insert(tx, w.Memberships) }},
		{"roles de usuario", func() error { return insert(tx, w.UserRoles) }},
		{"vínculos de acudido", func() error { return insert(tx, w.GuardianRelations) }},
		{"ofertas", func() error { return insert(tx, w.Offerings) }},
		{"inscripciones", func() error {
			return insertOn(tx, w.Enrollments, "offering_id", "student_membership_id")
		}},
		{"anuncios", func() error { return insert(tx, w.Announcements) }},
		{"materiales", func() error { return insert(tx, w.Materials) }},
		{"archivos de material", func() error { return insert(tx, w.MaterialFiles) }},
		{"asignaciones de material", func() error { return insert(tx, w.Assignments) }},
		{"libros", func() error { return insert(tx, w.Books) }},
		{"secciones de libros", func() error { return insert(tx, w.BookSections) }},
		{"secciones de los temas", func() error { return insertOn(tx, w.MaterialSections, "material_id", "section_id") }},
		{"evaluaciones del estudiante", func() error { return writeStudentAssessments(tx, w) }},
		{"notas", func() error { return insert(tx, w.Grades) }},
		{"asistencia", func() error { return insert(tx, w.Attendance) }},
	}
	for _, s := range steps {
		if err := s.fn(); err != nil {
			return fmt.Errorf("%s: %w", s.name, err)
		}
	}
	return nil
}
