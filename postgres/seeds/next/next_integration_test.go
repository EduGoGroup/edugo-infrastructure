//go:build integration
// +build integration

package next_test

import (
	"os"
	"testing"

	"github.com/EduGoGroup/edugo-infrastructure/postgres/entities"
	"github.com/EduGoGroup/edugo-infrastructure/postgres/internal/pgtest"
	"github.com/EduGoGroup/edugo-infrastructure/postgres/migrations"
	"github.com/EduGoGroup/edugo-infrastructure/postgres/seeds/next"
	"github.com/google/uuid"
	_ "github.com/lib/pq"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

// lineRowCounts es el número exacto de filas que la línea deja en cada tabla
// que toca: las dos tablas del §2 de la ficha AR-02.2 y lo que suman la HU-02.1,
// la HU-02.2, la HU-02.5, la AR-03.1, las HU-03.3 a HU-03.6, la AR-04.1, las
// HU-04.2 a HU-04.6, la AR-05.1, la HU-05.1, la HU-05.3, la AR-06.3, la AR-06.7, la AR-06.8, la AR-06.10, la AR-06.11b, la AR-06.12, la AR-06.13b y la AR-06.14, ni una más.
var lineRowCounts = map[string]int64{
	"iam.roles":                   5,
	"iam.permissions":             66,
	"iam.role_grants":             72,
	"iam.resources":               24,
	"academic.invitation_types":   4,
	"ui_config.screen_templates":  9,
	"ui_config.screen_instances":  35,
	"ui_config.resource_screens":  32,
	"academic.schools":            2,
	"academic.school_settings":    6,
	"academic.academic_units":     5,
	"academic.academic_periods":   2,
	"academic.subjects":           3,
	"academic.subject_offerings":  4,
	"auth.users":                  16,
	"academic.memberships":        13,
	"iam.user_roles":              17,
	"academic.announcements":      3,
	"academic.guardian_relations": 4,
	"academic.grades":             4,
	"academic.attendance":         10,

	"academic.school_invitation_roles":      8,
	"academic.subject_offering_enrollments": 7,
	"content.materials":                     2,
	"content.material_file":                 1,
	"content.material_assignment":           1,
	"content.books":                         1,
	"content.book_sections":                 2,
	"content.material_section":              2,

	"assessment.assessment":                6,
	"assessment.question":                  22,
	"assessment.question_option":           40,
	"assessment.assessment_assignment":     6,
	"assessment.assessment_attempt":        4,
	"assessment.assessment_attempt_answer": 17,
	"assessment.attempt_review":            1,
}

// systemOnlyTables son tablas que el seed de hoy llena y la línea nueva no toca.
var systemOnlyTables = []string{
	"academic.concept_types",
	"academic.school_concepts",
	"academic.school_guardian_policy",
	"iam.user_grants",
}

// TestApplyLeavesExactlyTheLine migra una base vacía con la línea nueva (el
// esquema y, encima, next.Apply) y cuenta las filas tabla a tabla. Con eso
// queda medido también el mínimo que exige cada clave foránea: si faltara una
// fila, Apply habría fallado.
func TestApplyLeavesExactlyTheLine(t *testing.T) {
	gdb := startLineDB(t)

	for table, want := range lineRowCounts {
		expectInt(t, gdb, want, "SELECT count(*) FROM "+table)
	}
	for _, table := range systemOnlyTables {
		expectInt(t, gdb, 0, "SELECT count(*) FROM "+table)
	}

	// Ningún rol fuera de los cinco: no queda nada de system.
	expectInt(t, gdb, 0, `SELECT count(*) FROM iam.roles WHERE name NOT IN ('super_admin','teacher','student','guardian','school_admin')`)
	expectInt(t, gdb, 0, `SELECT count(*) FROM auth.users WHERE email NOT LIKE '%@edugo.test'`)

	// Las cuentas llevan el `sub` de identity-core.
	for email, id := range map[string]string{
		next.SuperEmail:           next.SuperUserID,
		next.SchoolAdminEmail:     next.SchoolAdminUserID,
		next.TwoSchoolsAdminEmail: next.TwoSchoolsAdminUserID,
		next.TeacherEmail:         next.TeacherUserID,
		next.NonOwnerTeacherEmail: next.NonOwnerTeacherUserID,
		next.StudentCarlosEmail:   next.StudentCarlosUserID,
		next.StudentEmail:         next.StudentUserID,
		next.StudentDiegoEmail:    next.StudentDiegoUserID,
		next.GuardianMendozaEmail: next.GuardianMendozaUserID,
		next.GuardianCastroEmail:  next.GuardianCastroUserID,

		next.ApplicantTeacherEmail:  next.ApplicantTeacherUserID,
		next.ApplicantStudentEmail:  next.ApplicantStudentUserID,
		next.ApplicantGuardianEmail: next.ApplicantGuardianUserID,
		next.StudentEmiliaEmail:     next.StudentEmiliaUserID,
	} {
		expectInt(t, gdb, 1, `SELECT count(*) FROM auth.users WHERE email = ? AND id = ?`, email, id)
	}

	// El docente, en dos escuelas; la estudiante, en una. Cada membresía tiene
	// un rol aplicable en su escuela (el canje exige las dos cosas).
	expectInt(t, gdb, 2, `SELECT count(DISTINCT m.school_id) FROM academic.memberships m
		JOIN iam.user_roles ur ON ur.user_id = m.user_id AND ur.school_id = m.school_id
		WHERE m.user_id = ? AND m.status = 'active'`, next.TeacherUserID)
	expectInt(t, gdb, 1, `SELECT count(DISTINCT m.school_id) FROM academic.memberships m
		JOIN iam.user_roles ur ON ur.user_id = m.user_id AND ur.school_id = m.school_id
		WHERE m.user_id = ? AND m.status = 'active'`, next.StudentUserID)

	// scope_pattern lo calcula el hook de la entidad.
	expectInt(t, gdb, 1, `SELECT count(*) FROM iam.user_roles WHERE id = ? AND scope_pattern = '*'`, next.UserRoleSuperID)
	expectInt(t, gdb, 1, `SELECT count(*) FROM iam.user_roles WHERE id = ? AND scope_pattern = ?`,
		next.UserRoleTeacherIgnacioID, "school:"+next.SchoolSanIgnacioID)

	// La estudiante lleva los dos grants de sus materiales y aterriza en su
	// lista (HU-02.1); el docente aterriza en la de anuncios.
	expectInt(t, gdb, 2, `SELECT count(*) FROM iam.role_grants WHERE role_id = ?
		AND pattern IN ('content.materials_student.read', 'content.materials_student.download')`, next.RoleStudentID)
	expectInt(t, gdb, 1, `SELECT count(*) FROM iam.roles WHERE id = ? AND landing_screen_key = 'my-materials-list'`, next.RoleStudentID)
	expectInt(t, gdb, 1, `SELECT count(*) FROM iam.roles WHERE id = ? AND landing_screen_key = 'announcements-list'`, next.RoleTeacherID)
	expectInt(t, gdb, 1, `SELECT count(*) FROM iam.role_grants WHERE role_id = ? AND pattern = '*'`, next.RoleSuperAdminID)
	// Editar y borrar evaluaciones, solo el docente (AR-06.7).
	expectInt(t, gdb, 2, `SELECT count(*) FROM iam.role_grants g JOIN iam.permissions p ON p.name = g.pattern
		WHERE g.role_id = ? AND p.name IN ('content.assessments.update', 'content.assessments.delete')`, next.RoleTeacherID)

	// El menú: Académico › Anuncios, con sus tres pantallas (list, form, detail).
	expectInt(t, gdb, 1, `SELECT count(*) FROM iam.resources c JOIN iam.resources p ON p.id = c.parent_id
		WHERE c.key = 'announcements' AND p.key = 'academic' AND c.is_menu_visible AND p.is_menu_visible`)
	expectInt(t, gdb, 3, `SELECT count(*) FROM ui_config.resource_screens WHERE resource_key = 'announcements' AND is_active`)

	// Los temas son del docente, con sus seis permisos y nadie más (AR-06.13b y AR-06.14). Su entrada del
	// menú sigue sin pantallas hasta la AR-06.31.
	expectInt(t, gdb, 6, `SELECT count(*) FROM iam.role_grants g JOIN iam.permissions p ON p.name = g.pattern
		WHERE g.role_id = ? AND p.name LIKE 'content.materials.%'`, next.RoleTeacherID)
	expectInt(t, gdb, 6, `SELECT count(*) FROM iam.role_grants WHERE pattern LIKE 'content.materials.%'`)
	expectInt(t, gdb, 2, `SELECT count(*) FROM content.material_section ms JOIN content.book_sections s ON s.id = ms.section_id
		WHERE ms.material_id = ? AND (ms.sort_order, s.created_by_user_id::text) IN ((1, ?), (2, ?))`,
		next.MaterialFractionsID, next.TeacherUserID, next.NonOwnerTeacherUserID)
	expectInt(t, gdb, 0, `SELECT count(*) FROM ui_config.resource_screens WHERE resource_key = 'materials'`)
	expectInt(t, gdb, 1, `SELECT count(*) FROM iam.resources WHERE key = 'my_teaching' AND NOT is_menu_visible`)

	// Los ajustes de cada escuela, con su propia nota de corte (AR-06.3).
	expectInt(t, gdb, 1, `SELECT count(*) FROM academic.school_settings
		WHERE school_id = ? AND key = 'assessment.pass_threshold' AND value = '60'`, next.SchoolSanIgnacioID)
	expectInt(t, gdb, 1, `SELECT count(*) FROM academic.school_settings
		WHERE school_id = ? AND key = 'assessment.pass_threshold' AND value = '70'`, next.SchoolAcademyID)

	// Contenido › Materiales del alumno, con la lista y el detalle (HU-02.1, AR-06.3).
	expectInt(t, gdb, 1, `SELECT count(*) FROM iam.resources c JOIN iam.resources p ON p.id = c.parent_id
		WHERE c.key = 'materials_student' AND p.key = 'content' AND c.is_menu_visible AND p.is_menu_visible`)
	expectInt(t, gdb, 1, `SELECT count(*) FROM ui_config.resource_screens
		WHERE resource_key = 'materials_student' AND screen_type = 'list' AND screen_key = 'my-materials-list' AND is_default`)
	expectInt(t, gdb, 1, `SELECT count(*) FROM ui_config.resource_screens
		WHERE resource_key = 'materials_student' AND screen_type = 'detail' AND screen_key = 'material-detail'`)

	// El material asignado a 5to A, con su PDF en la clave que firma learning, y
	// sofia inscrita en la oferta: lo que lee `/me/materials`.
	expectInt(t, gdb, 1, `SELECT count(*) FROM content.materials m
		JOIN content.material_file f ON f.material_id = m.id
		JOIN content.material_assignment a ON a.material_id = m.id
		JOIN academic.subject_offering_enrollments e ON e.offering_id = a.subject_offering_id
		WHERE m.id = ? AND m.status = 'ready' AND f.file_type = 'application/pdf'
		AND f.file_size_bytes = ? AND f.file_url = ? AND e.student_membership_id = ?`,
		next.MaterialFractionsID, next.MaterialFractionsFileSize,
		next.MaterialFileKey(next.MaterialFractionsID, next.MaterialFractionsFileID), next.MembershipStudentFifthAID)

	// Las evaluaciones del estudiante (HU-02.2): sus dos grants, Contenido › Mis
	// evaluaciones con la lista por defecto y la toma, y la plantilla `take`.
	expectInt(t, gdb, 2, `SELECT count(*) FROM iam.role_grants WHERE role_id = ?
		AND pattern IN ('content.assessments_student.read', 'content.assessments_student.attempt')`, next.RoleStudentID)
	expectInt(t, gdb, 1, `SELECT count(*) FROM iam.resources c JOIN iam.resources p ON p.id = c.parent_id
		WHERE c.key = 'assessments_student' AND p.key = 'content' AND c.icon = 'clipboard' AND c.is_menu_visible`)
	expectInt(t, gdb, 1, `SELECT count(*) FROM ui_config.resource_screens
		WHERE resource_key = 'assessments_student' AND screen_type = 'list' AND screen_key = 'assigned-assessments-list' AND is_default`)
	expectInt(t, gdb, 1, `SELECT count(*) FROM ui_config.resource_screens
		WHERE resource_key = 'assessments_student' AND screen_type = 'take' AND screen_key = 'assessment-take'`)
	expectInt(t, gdb, 1, `SELECT count(*) FROM ui_config.screen_instances s
		JOIN ui_config.screen_templates t ON t.id = s.template_id
		WHERE s.screen_key = 'assessment-take' AND t.pattern = 'take' AND s.slot_data->>'rendering' = 'combined'
		AND s.slot_data->>'start_path' = ?`, next.AssessmentStartPath)

	// Las seis evaluaciones (las cinco de HU-02.2 y la de revisión de HU-02.5):
	// publicadas, de examen y asignadas a la oferta de 5to A.
	expectInt(t, gdb, 6, `SELECT count(*) FROM assessment.assessment a
		JOIN assessment.assessment_assignment aa ON aa.assessment_id = a.id
		JOIN academic.subject_offering_enrollments e ON e.offering_id = aa.subject_offering_id
		WHERE a.status = 'published' AND a.purpose = 'exam' AND a.pass_threshold = 60
		AND a.show_correct_answers AND a.deleted_at IS NULL AND e.student_membership_id = ?`, next.MembershipStudentFifthAID)
	expectInt(t, gdb, 1, `SELECT count(*) FROM assessment.assessment
		WHERE id = ? AND is_timed AND time_limit_minutes = 2 AND max_attempts IS NULL`, next.AssessmentTimedID)
	expectInt(t, gdb, 1, `SELECT count(*) FROM assessment.assessment
		WHERE id = ? AND available_until < '2026-12-05T00:00:00Z'`, next.AssessmentClosedID)

	// E-4 aprobada (lo que mira HasPassedAttempt) y E-5 sin cupo (CountCompleted).
	expectInt(t, gdb, 1, `SELECT count(*) FROM assessment.assessment_attempt
		WHERE assessment_id = ? AND student_membership_id = ? AND status = 'completed' AND percentage >= 60
		AND teacher_feedback IS NOT NULL`, next.AssessmentReadingID, next.MembershipStudentFifthAID)
	expectInt(t, gdb, 1, `SELECT count(*) FROM assessment.assessment_attempt t
		JOIN assessment.assessment a ON a.id = t.assessment_id
		WHERE t.assessment_id = ? AND t.status IN ('completed', 'pending_review') AND t.percentage < 60
		AND a.max_attempts = 1`, next.AssessmentIntegersID)
	expectInt(t, gdb, 1, `SELECT count(*) FROM assessment.assessment_attempt_answer
		WHERE attempt_id = ? AND review_status = 'cancelled'`, next.AttemptReadingPassedID)
	expectInt(t, gdb, 1, `SELECT count(*) FROM assessment.attempt_review r
		JOIN assessment.assessment_attempt_answer a ON a.id = r.attempt_answer_id
		WHERE a.attempt_id = ? AND a.review_status = 'reviewed' AND r.points_awarded = 1 AND r.feedback IS NOT NULL`,
		next.AttemptReadingPassedID)

	// Las tres pantallas de anuncios, con lo que el cliente necesita en su slot_data.
	expectInt(t, gdb, 3, `SELECT count(*) FROM ui_config.screen_instances
		WHERE slot_data->>'rendering' = 'sdui' AND slot_data->>'api_base_path' = '/api/v1/announcements'
		AND slot_data->>'api_prefix' = 'platform' AND required_permission = 'academic.announcements.read'`)
	expectInt(t, gdb, 1, `SELECT count(*) FROM ui_config.screen_instances
		WHERE screen_key = 'announcements-list' AND (slot_data->'pagination'->>'size')::int = 10
		AND slot_data->>'items_key' = 'data' AND slot_data->>'total_key' = 'total'`)
	expectInt(t, gdb, 1, `SELECT count(*) FROM ui_config.screen_instances
		WHERE screen_key = 'announcement-form' AND slot_data->>'item_path' = '/{id}'
		AND jsonb_array_length(slot_data->'always_send') = 0`)

	// Los anuncios de San Ignacio: el propio del docente y el de otra autora.
	expectInt(t, gdb, 1, `SELECT count(*) FROM academic.announcements
		WHERE id = ? AND author_id = ? AND academic_unit_id = ? AND scope = 'unit'`,
		next.AnnouncementMathTestID, next.TeacherUserID, next.UnitFifthAID)
	expectInt(t, gdb, 1, `SELECT count(*) FROM academic.announcements WHERE id = ? AND author_id = ? AND title = ?`,
		next.AnnouncementOtherAuthorID, next.SuperUserID, next.OtherAuthorAnnouncementTitle)

	// Revisión docente (HU-02.5): permisos del docente, Contenido › Evaluaciones,
	// las dos pantallas y los dos intentos pending_review de los alumnos de relleno.
	expectInt(t, gdb, 3, `SELECT count(*) FROM iam.role_grants WHERE role_id = ?
		AND pattern IN ('content.assessments.read', 'content.assessments.review', 'content.assessments.create')`, next.RoleTeacherID)
	expectInt(t, gdb, 1, `SELECT count(*) FROM iam.resources c JOIN iam.resources p ON p.id = c.parent_id
		WHERE c.key = 'assessments' AND p.key = 'content' AND c.is_menu_visible`)
	expectInt(t, gdb, 1, `SELECT count(*) FROM ui_config.resource_screens
		WHERE resource_key = 'assessments' AND screen_type = 'list' AND screen_key = 'assessments-management-list' AND is_default`)
	expectInt(t, gdb, 1, `SELECT count(*) FROM ui_config.resource_screens
		WHERE resource_key = 'assessments' AND screen_type = 'child-list' AND screen_key = 'assessment-review-dashboard'`)
	expectInt(t, gdb, 2, `SELECT count(*) FROM assessment.assessment_attempt t
		JOIN assessment.assessment a ON a.id = t.assessment_id
		JOIN assessment.assessment_assignment aa ON aa.assessment_id = a.id
		JOIN academic.subject_offerings o ON o.id = aa.subject_offering_id
		JOIN academic.subject_offering_enrollments e ON e.offering_id = o.id AND e.student_membership_id = t.student_membership_id
		WHERE a.id = ? AND o.teacher_membership_id = ? AND t.status = 'pending_review'`,
		next.AssessmentReviewID, next.MembershipTeacherFifthAID)

	// Calificación y cierre de revisión (HU-02.6): pantalla combinada
	// `attempt-review-detail`, docente no titular prof.gonzalez y respuesta
	// abierta `cancelled` en el intento pending_review de Mateo (E4).
	expectInt(t, gdb, 1, `SELECT count(*) FROM ui_config.resource_screens
		WHERE resource_key = 'assessments' AND screen_type = 'review' AND screen_key = 'attempt-review-detail'`)
	expectInt(t, gdb, 1, `SELECT count(*) FROM ui_config.screen_instances s
		JOIN ui_config.screen_templates t ON t.id = s.template_id
		WHERE s.screen_key = 'attempt-review-detail' AND t.pattern = 'review'
		AND s.slot_data->>'rendering' = 'combined' AND s.slot_data->>'detail_path' = ?`,
		next.AttemptReviewDetailPath)
	expectInt(t, gdb, 1, `SELECT count(*) FROM academic.memberships m
		JOIN iam.user_roles ur ON ur.user_id = m.user_id AND ur.school_id = m.school_id
		WHERE m.id = ? AND m.user_id = ? AND m.academic_unit_id = ? AND m.status = 'active'`,
		next.MembershipNonOwnerTeacherFifthAID, next.NonOwnerTeacherUserID, next.UnitFifthAID)
	expectInt(t, gdb, 0, `SELECT count(*) FROM academic.subject_offerings WHERE teacher_membership_id = ?`,
		next.MembershipNonOwnerTeacherFifthAID)
	expectInt(t, gdb, 1, `SELECT count(*) FROM assessment.assessment_attempt_answer a
		JOIN assessment.question q ON q.id = a.question_id
		WHERE a.id = ? AND a.attempt_id = ? AND q.question_type = 'open_ended' AND a.review_status = 'cancelled'`,
		next.AttemptAnswerMateoCancelledID, next.AttemptReviewMateoID)

	// El representante (AR-03.1, HU-03.3 a HU-03.6): rol, sus siete grants,
	// landing, cuatro vínculos resolubles por SQL, tutores sin membresías y scope_pattern.
	expectInt(t, gdb, 1, `SELECT count(*) FROM iam.roles WHERE id = ? AND name = 'guardian' AND landing_screen_key = 'dashboard-guardian'`, next.RoleGuardianID)
	expectInt(t, gdb, 7, `SELECT count(*) FROM iam.role_grants WHERE role_id = ?`, next.RoleGuardianID)
	expectInt(t, gdb, 1, `SELECT count(*) FROM iam.role_grants WHERE role_id = ? AND pattern = 'academic.my_wards_materials.download'`, next.RoleGuardianID)
	expectInt(t, gdb, 1, `SELECT count(*) FROM iam.role_grants WHERE role_id = ? AND pattern = 'academic.announcements.read'`, next.RoleGuardianID)
	expectInt(t, gdb, 1, `SELECT count(*) FROM iam.role_grants WHERE role_id = ? AND pattern = 'academic.my_wards_grades.read:own'`, next.RoleGuardianID)
	expectInt(t, gdb, 1, `SELECT count(*) FROM iam.role_grants WHERE role_id = ? AND pattern = 'academic.my_wards_attendance.read:own'`, next.RoleGuardianID)
	expectInt(t, gdb, 1, `SELECT count(*) FROM iam.role_grants WHERE role_id = ? AND pattern = 'academic.my_wards_assessments.read:own'`, next.RoleGuardianID)
	expectInt(t, gdb, 1, `SELECT count(*) FROM iam.role_grants WHERE role_id = ? AND pattern = 'academic.my_wards_materials.read:own'`, next.RoleGuardianID)
	expectInt(t, gdb, 1, `SELECT count(*) FROM iam.role_grants WHERE role_id = ? AND pattern = 'dashboard.view'`, next.RoleGuardianID)
	expectInt(t, gdb, 1, `SELECT count(*) FROM iam.resources
		WHERE key = 'dashboard' AND parent_id IS NULL AND icon = 'dashboard' AND display_name = 'Inicio' AND is_menu_visible`)
	expectInt(t, gdb, 1, `SELECT count(*) FROM ui_config.resource_screens
		WHERE resource_key = 'dashboard' AND screen_type = 'dashboard' AND screen_key = 'dashboard-guardian' AND is_default`)
	expectInt(t, gdb, 1, `SELECT count(*) FROM iam.resources c JOIN iam.resources p ON p.id = c.parent_id
		WHERE c.key = 'my_wards_grades' AND p.key = 'academic' AND c.icon = 'award' AND c.is_menu_visible`)
	expectInt(t, gdb, 1, `SELECT count(*) FROM iam.resources c JOIN iam.resources p ON p.id = c.parent_id
		WHERE c.key = 'my_wards_attendance' AND p.key = 'academic' AND c.icon = 'check-square' AND c.is_menu_visible`)
	expectInt(t, gdb, 1, `SELECT count(*) FROM iam.resources c JOIN iam.resources p ON p.id = c.parent_id
		WHERE c.key = 'my_wards_assessments' AND p.key = 'academic' AND c.icon = 'clipboard' AND c.is_menu_visible`)
	expectInt(t, gdb, 1, `SELECT count(*) FROM iam.resources c JOIN iam.resources p ON p.id = c.parent_id
		WHERE c.key = 'my_wards_materials' AND p.key = 'academic' AND c.icon = 'book' AND c.is_menu_visible`)
	expectInt(t, gdb, 1, `SELECT count(*) FROM ui_config.resource_screens
		WHERE resource_key = 'my_wards_grades' AND screen_type = 'list' AND screen_key = 'ward-grades-list' AND is_default`)
	expectInt(t, gdb, 1, `SELECT count(*) FROM ui_config.resource_screens
		WHERE resource_key = 'my_wards_attendance' AND screen_type = 'list' AND screen_key = 'ward-attendance-list' AND is_default`)
	expectInt(t, gdb, 1, `SELECT count(*) FROM ui_config.resource_screens
		WHERE resource_key = 'my_wards_assessments' AND screen_type = 'list' AND screen_key = 'ward-assessments-list' AND is_default`)
	expectInt(t, gdb, 1, `SELECT count(*) FROM ui_config.resource_screens
		WHERE resource_key = 'my_wards_materials' AND screen_type = 'list' AND screen_key = 'ward-materials-list' AND is_default`)
	expectInt(t, gdb, 1, `SELECT count(*) FROM ui_config.resource_screens
		WHERE resource_key = 'announcements' AND screen_type = 'detail' AND screen_key = 'announcement-detail' AND NOT is_default`)
	expectInt(t, gdb, 1, `SELECT count(*) FROM content.materials m
		WHERE m.id = ? AND m.status = 'ready'
		AND NOT EXISTS (SELECT 1 FROM content.material_assignment a WHERE a.material_id = m.id)`, next.MaterialUnassignedFractionsID)
	expectInt(t, gdb, 1, `SELECT count(*) FROM academic.announcements
		WHERE id = ? AND school_id = ? AND academic_unit_id IS NULL AND scope = 'school' AND expires_at IS NULL`,
		next.AnnouncementAcademyParentsID, next.SchoolAcademyID)
	expectInt(t, gdb, 4, `SELECT count(*) FROM academic.grades g
		JOIN academic.subject_offerings o ON o.subject_id = g.subject_id AND o.period_id = g.period_id
		JOIN academic.subject_offering_enrollments e ON e.offering_id = o.id AND e.student_membership_id = g.membership_id`)
	expectInt(t, gdb, 10, `SELECT count(*) FROM academic.attendance a
		JOIN academic.subject_offerings o ON o.subject_id = a.subject_id
		JOIN academic.subject_offering_enrollments e ON e.offering_id = o.id AND e.student_membership_id = a.membership_id`)
	expectInt(t, gdb, 4, `SELECT count(*) FROM academic.guardian_relations gr
		WHERE gr.is_active AND gr.status = 'active'
		AND EXISTS (SELECT 1 FROM iam.user_roles ur WHERE ur.user_id = gr.guardian_id AND ur.role_id = ? AND ur.school_id = gr.school_id AND ur.is_active)
		AND EXISTS (SELECT 1 FROM academic.memberships m WHERE m.user_id = gr.student_id AND m.school_id = gr.school_id AND m.academic_unit_id IS NOT NULL AND m.status = 'active')`,
		next.RoleGuardianID)
	expectInt(t, gdb, 2, `SELECT count(DISTINCT school_id) FROM academic.guardian_relations WHERE guardian_id = ? AND is_active`, next.GuardianCastroUserID)
	expectInt(t, gdb, 1, `SELECT count(DISTINCT school_id) FROM academic.guardian_relations WHERE guardian_id = ? AND is_active`, next.GuardianMendozaUserID)
	expectInt(t, gdb, 0, `SELECT count(*) FROM academic.memberships WHERE user_id IN (?, ?)`, next.GuardianMendozaUserID, next.GuardianCastroUserID)
	expectInt(t, gdb, 1, `SELECT count(*) FROM iam.user_roles WHERE id = ? AND scope_pattern = ?`,
		next.UserRoleGuardianCastroAcademyID, "school:"+next.SchoolAcademyID)

	// El directivo (AR-04.1, HU-04.2 a HU-04.6, AR-05.1): rol, sus treinta y dos grants,
	// recursos `reports`, `context`, `units`, `periods`, `subjects`, `subject_offerings`
	// y `memberships`, panel `dashboard-schooladmin`, membresía sin unidad y
	// `user_role` en San Ignacio.
	expectInt(t, gdb, 1, `SELECT count(*) FROM iam.roles WHERE id = ? AND name = 'school_admin' AND scope = 'school' AND landing_screen_key = 'dashboard-schooladmin'`, next.RoleSchoolAdminID)
	expectInt(t, gdb, 32, `SELECT count(*) FROM iam.role_grants WHERE role_id = ?`, next.RoleSchoolAdminID)
	expectInt(t, gdb, 1, `SELECT count(*) FROM iam.resources WHERE key = 'reports' AND parent_id IS NULL AND display_name = 'Inicio' AND is_menu_visible AND scope = 'school'`)
	expectInt(t, gdb, 1, `SELECT count(*) FROM iam.resources WHERE key = 'context' AND parent_id IS NULL AND NOT is_menu_visible`)
	expectInt(t, gdb, 1, `SELECT count(*) FROM iam.resources u JOIN iam.resources a ON a.id = u.parent_id AND a.key = 'academic' WHERE u.key = 'units' AND u.is_menu_visible AND u.scope = 'school' AND u.sort_order < (SELECT sort_order FROM iam.resources WHERE key = 'announcements')`)
	expectInt(t, gdb, 1, `SELECT count(*) FROM iam.resources p JOIN iam.resources a ON a.id = p.parent_id AND a.key = 'academic' WHERE p.key = 'periods' AND p.display_name = 'Períodos' AND p.is_menu_visible AND p.scope = 'school' AND p.sort_order > (SELECT sort_order FROM iam.resources WHERE key = 'units') AND p.sort_order < (SELECT sort_order FROM iam.resources WHERE key = 'announcements')`)
	expectInt(t, gdb, 1, `SELECT count(*) FROM iam.resources s JOIN iam.resources a ON a.id = s.parent_id AND a.key = 'academic' WHERE s.key = 'subjects' AND s.display_name = 'Materias' AND s.is_menu_visible AND s.scope = 'school' AND s.sort_order > (SELECT sort_order FROM iam.resources WHERE key = 'periods') AND s.sort_order < (SELECT sort_order FROM iam.resources WHERE key = 'announcements')`)
	expectInt(t, gdb, 1, `SELECT count(*) FROM iam.resources WHERE key = 'subject_offerings' AND NOT is_menu_visible AND scope = 'school'`)
	expectInt(t, gdb, 1, `SELECT count(*) FROM iam.resources m JOIN iam.resources a ON a.id = m.parent_id AND a.key = 'academic' WHERE m.key = 'memberships' AND m.display_name = 'Miembros' AND m.is_menu_visible AND m.scope = 'school' AND m.sort_order > (SELECT sort_order FROM iam.resources WHERE key = 'subjects') AND m.sort_order < (SELECT sort_order FROM iam.resources WHERE key = 'announcements')`)
	expectInt(t, gdb, 1, `SELECT count(*) FROM iam.role_grants WHERE pattern = 'academic.memberships.update'`)
	expectInt(t, gdb, 1, `SELECT count(*) FROM iam.role_grants WHERE pattern = 'academic.subject_offerings.enroll'`)
	expectInt(t, gdb, 1, `SELECT count(*) FROM ui_config.resource_screens WHERE resource_key = 'memberships' AND screen_type = 'list' AND screen_key = 'memberships-list' AND is_default`)
	expectInt(t, gdb, 1, `SELECT count(*) FROM ui_config.resource_screens WHERE resource_key = 'memberships' AND screen_type = 'form' AND screen_key = 'memberships-form' AND NOT is_default`)
	expectInt(t, gdb, 1, `SELECT count(*) FROM ui_config.resource_screens WHERE resource_key = 'periods' AND screen_type = 'list' AND screen_key = 'periods-list' AND is_default`)
	expectInt(t, gdb, 1, `SELECT count(*) FROM ui_config.resource_screens WHERE resource_key = 'periods' AND screen_type = 'form' AND screen_key = 'period-form' AND NOT is_default`)
	expectInt(t, gdb, 1, `SELECT count(*) FROM ui_config.resource_screens WHERE resource_key = 'subjects' AND screen_type = 'list' AND screen_key = 'subjects-list' AND is_default`)
	expectInt(t, gdb, 1, `SELECT count(*) FROM ui_config.resource_screens WHERE resource_key = 'subjects' AND screen_type = 'form' AND screen_key = 'subject-form' AND NOT is_default`)
	expectInt(t, gdb, 1, `SELECT count(*) FROM ui_config.resource_screens WHERE resource_key = 'subjects' AND screen_type = 'child-list' AND screen_key = 'subject-offerings-list' AND NOT is_default`)
	expectInt(t, gdb, 0, `SELECT count(*) FROM ui_config.resource_screens WHERE screen_key = 'subject-offering-form'`)
	expectInt(t, gdb, 1, `SELECT count(*) FROM ui_config.resource_screens WHERE resource_key = 'invitations' AND screen_type = 'list' AND screen_key = 'invitations-list' AND is_default`)
	expectInt(t, gdb, 1, `SELECT count(*) FROM ui_config.resource_screens WHERE resource_key = 'invitations' AND screen_type = 'form' AND screen_key = 'invitation-form' AND NOT is_default`)
	expectInt(t, gdb, 1, `SELECT count(*) FROM ui_config.resource_screens WHERE resource_key = 'join_requests' AND screen_type = 'list' AND screen_key = 'join-requests-list' AND is_default`)
	expectInt(t, gdb, 1, `SELECT count(*) FROM ui_config.resource_screens WHERE resource_key = 'join_requests' AND screen_type = 'form' AND screen_key = 'join-request-form' AND NOT is_default`)
	expectInt(t, gdb, 0, `SELECT count(*) FROM iam.permissions WHERE name IN ('academic.periods.delete', 'academic.subjects.delete', 'academic.subject_offerings.delete', 'academic.memberships.delete', 'academic.memberships.revoke', 'academic.memberships.activate', 'academic.memberships.assign')`)
	expectInt(t, gdb, 1, `SELECT count(*) FROM ui_config.resource_screens WHERE resource_key = 'reports' AND screen_type = 'dashboard' AND screen_key = 'dashboard-schooladmin' AND is_default`)
	expectInt(t, gdb, 1, `SELECT count(*) FROM academic.memberships m
		JOIN academic.invitation_types it ON it.id = m.invitation_type_id
		JOIN iam.user_roles ur ON ur.user_id = m.user_id AND ur.school_id = m.school_id
		WHERE m.id = ? AND m.user_id = ? AND m.school_id = ? AND m.academic_unit_id IS NULL
		AND it.key = 'admin' AND NOT it.requires_unit AND m.status = 'active'
		AND ur.id = ? AND ur.role_id = ? AND ur.scope_pattern = ?`,
		next.MembershipSchoolAdminSanIgnacioID, next.SchoolAdminUserID, next.SchoolSanIgnacioID,
		next.UserRoleSchoolAdminIgnacioID, next.RoleSchoolAdminID, "school:"+next.SchoolSanIgnacioID)

	// La directora de dos escuelas (HU-04.1b): una membresía sin unidad y un
	// `user_role` `school_admin` por escuela, y nada más.
	expectInt(t, gdb, 2, `SELECT count(DISTINCT m.school_id) FROM academic.memberships m
		JOIN academic.invitation_types it ON it.id = m.invitation_type_id
		JOIN iam.user_roles ur ON ur.user_id = m.user_id AND ur.school_id = m.school_id
		WHERE m.user_id = ? AND m.academic_unit_id IS NULL AND it.key = 'admin' AND m.status = 'active'
		AND ur.role_id = ? AND ur.is_active AND ur.academic_unit_id IS NULL`,
		next.TwoSchoolsAdminUserID, next.RoleSchoolAdminID)
	expectInt(t, gdb, 2, `SELECT count(*) FROM academic.memberships WHERE user_id = ?`, next.TwoSchoolsAdminUserID)
	expectInt(t, gdb, 2, `SELECT count(*) FROM iam.user_roles WHERE user_id = ?`, next.TwoSchoolsAdminUserID)

	// Las admisiones (AR-05.1): cada tipo, a su rol, en las dos escuelas; y las
	// tres cuentas sin escuela, sin membresía, rol ni vínculo.
	expectInt(t, gdb, 8, `SELECT count(*) FROM academic.school_invitation_roles e
		JOIN academic.schools s ON s.id = e.school_id
		JOIN academic.invitation_types it ON it.id = e.invitation_type_id
		JOIN iam.roles r ON r.id = e.iam_role_id
		WHERE r.name = CASE it.key WHEN 'admin' THEN 'school_admin' ELSE it.key END`)
	expectInt(t, gdb, 1, `SELECT count(*) FROM academic.invitation_types WHERE key = 'guardian' AND label = 'Representante' AND requires_unit`)
	applicants := []string{next.ApplicantTeacherUserID, next.ApplicantStudentUserID, next.ApplicantGuardianUserID}
	expectInt(t, gdb, 0, `SELECT count(*) FROM academic.memberships WHERE user_id IN ?`, applicants)
	expectInt(t, gdb, 0, `SELECT count(*) FROM iam.user_roles WHERE user_id IN ?`, applicants)
	expectInt(t, gdb, 0, `SELECT count(*) FROM academic.guardian_relations WHERE guardian_id IN ? OR student_id IN ?`, applicants, applicants)
}

// TestApplyTwiceDoesNotDuplicate: Apply es re-ejecutable.
func TestApplyTwiceDoesNotDuplicate(t *testing.T) {
	gdb := startLineDB(t)
	if err := next.Apply(gdb); err != nil {
		t.Fatalf("second Apply: %v", err)
	}
	for table, want := range lineRowCounts {
		expectInt(t, gdb, want, "SELECT count(*) FROM "+table)
	}
}

// startLineDB pide una base vacía a pgtest (un servidor por corrida) y la migra
// con la línea nueva.
func startLineDB(tb testing.TB) *gorm.DB {
	tb.Helper()
	if os.Getenv("ENABLE_INTEGRATION_TESTS") != "true" {
		tb.Skip("Set ENABLE_INTEGRATION_TESTS=true to run integration tests")
	}
	sqlDB := pgtest.NewDatabase(tb)

	if _, err := migrations.Migrate(sqlDB, migrations.MigrateOptions{
		Force:    true,
		DBUser:   "test",
		SeedLine: migrations.SeedLineNext,
	}); err != nil {
		tb.Fatalf("next integration: Migrate: %v", err)
	}

	gdb, err := gorm.Open(postgres.New(postgres.Config{Conn: sqlDB}), &gorm.Config{
		Logger: gormlogger.Default.LogMode(gormlogger.Silent),
	})
	if err != nil {
		tb.Fatalf("next integration: gorm.Open: %v", err)
	}
	return gdb
}

// TestInsertDoesNotSwallowAnotherUniqueKey: el conflicto que insert ignora es
// solo el del id. Un usuario con otro id y un email ya sembrado es un error,
// no una fila que se pierde en silencio.
func TestInsertDoesNotSwallowAnotherUniqueKey(t *testing.T) {
	gdb := startLineDB(t)

	clash := next.BuildWorld().Users[0]
	clash.ID = uuid.MustParse("5eed00ff-0000-0000-0000-000000000001")
	if err := next.InsertUsersForTest(gdb, []entities.User{clash}); err == nil {
		t.Fatal("insert swallowed a clash on the email unique key")
	} else {
		t.Logf("rojo, como debe: %v", err)
	}

	same := next.BuildWorld().Users[0]
	if err := next.InsertUsersForTest(gdb, []entities.User{same}); err != nil {
		t.Fatalf("insert of a row that already exists by id: %v", err)
	}
	expectInt(t, gdb, int64(len(next.BuildWorld().Users)), "SELECT count(*) FROM auth.users")
}

func expectInt(t *testing.T, gdb *gorm.DB, want int64, query string, args ...any) {
	t.Helper()
	var got int64
	if err := gdb.Raw(query, args...).Scan(&got).Error; err != nil {
		t.Fatalf("%s: %v", query, err)
	}
	if got != want {
		t.Errorf("got %d, want %d: %s %v", got, want, query, args)
	}
}
