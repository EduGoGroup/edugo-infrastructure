package migrations

import (
	"database/sql"
	"fmt"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"github.com/EduGoGroup/edugo-infrastructure/postgres/entities"
)

// openGORM wraps an existing *sql.DB connection into a *gorm.DB,
// reusing the caller's connection pool without opening a new one.
func openGORM(db *sql.DB) (*gorm.DB, error) {
	gdb, err := gorm.Open(postgres.New(postgres.Config{Conn: db}), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		return nil, fmt.Errorf("error abriendo GORM desde *sql.DB: %w", err)
	}
	return gdb, nil
}

// autoMigrateAll runs gorm.AutoMigrate for all system entities.
// Order matters: entities with no external FKs first, dependents after.
// AutoMigrate is idempotent: existing tables are only altered to add missing columns/indexes.
func autoMigrateAll(gdb *gorm.DB) error {
	return gdb.AutoMigrate(
		// Auth (no cross-schema deps)
		&entities.User{},
		&entities.ServiceClient{},
		// Outbox de la sincronización con identity-core (plan 053 T3.7, ADR 0040).
		&entities.IdentitySyncOutbox{},

		// IAM (depends on iam ENUM types created in pre_gorm.sql)
		&entities.Resource{},
		&entities.Role{},
		&entities.Permission{},
		&entities.UserRole{},
		&entities.RoleGrant{},
		&entities.UserGrant{},
		// Acceso por sistema (MP-08): systems (catalogo) antes de system_roles
		// (puente sistema<->rol; FK a iam.systems y a iam.roles, ambos migrados
		// arriba en este bloque IAM).
		&entities.System{},
		&entities.SystemRole{},

		// Academic base (concept_types before schools due to FK).
		// invitation_types (catalogo global de tipos de invitacion, MP-08) sin
		// deps; debe migrarse antes de schools/memberships/school_invitations/
		// school_join_requests/school_invitation_roles (todas lo referencian via
		// invitation_type_id).
		&entities.ConceptType{},
		&entities.InvitationType{},
		&entities.School{},
		// Configuración clave/valor por escuela (plan 039). Va DESPUES de School
		// por la FK school_id → academic.schools (materializada en post_gorm.sql).
		&entities.SchoolSetting{},
		&entities.AcademicUnit{},
		&entities.Membership{},
		&entities.Subject{},
		&entities.GuardianRelation{},
		&entities.SchoolInvitation{},
		&entities.SchoolJoinRequest{},
		// Equivalencia (escuela, tipo de invitacion) -> rol IAM (MP-08).
		// Depende de schools e invitation_types (migrados arriba) y de iam.roles
		// (bloque IAM, ya migrado); la FK cross-schema iam_role_id vive en
		// post_gorm.sql.
		&entities.SchoolInvitationRole{},
		&entities.SchoolGuardianPolicy{},
		&entities.ConceptDefinition{},
		&entities.SchoolConcept{},
		&entities.AcademicPeriod{},
		// Sesiones de materia (ADR 0009 / plan 010 N1.7). subject_offerings
		// referencia subjects, academic_units, academic_periods y memberships
		// (todos migrados arriba); enrollments referencia subject_offerings y
		// memberships, por eso va inmediatamente despues.
		&entities.SubjectOffering{},
		&entities.SubjectOfferingEnrollment{},
		&entities.Grade{},
		// Notas N4 / ADR 0020: grade_item (componentes de nota) antes de
		// grade_history (auditoria) por la FK grade_history.grade_item_id.
		// Ambas referencian memberships/subjects/periods (migradas arriba) y
		// grades; grade_history ademas referencia grade_item.
		&entities.GradeItem{},
		&entities.GradeHistory{},
		// academic.practice_result ELIMINADA (plan 037 F1g): la deprecó el plan 036
		// (D-036.3). La materializacion de resultados de practica ya no existe como
		// espejo de grade_item; la trazabilidad de practica vive en el plano
		// assessment.practice_session / practice_session_answer / user_question_stat
		// (plan 035 F1a).
		&entities.Attendance{},
		&entities.Announcement{},

		// Content (N4 / ADR 0019: material gana subject_id).
		// F2 (plan 018, maestro-detalle): material es el TEMA; material_file es el
		// DETALLE (N archivos por tema, va DESPUES de Material por la FK material_id).
		// content.material_version ELIMINADA (versionaba el unico archivo inline).
		// content.courses ELIMINADA (feature muerta: ningun codigo vivo la lee).
		// content.progress ELIMINADA (MP-04: huerfana — productor y lector removidos).
		&entities.Material{},
		&entities.MaterialFile{},
		// Libro, sus secciones y las que usa cada tema (ADR 0056), en el orden de sus claves.
		&entities.Book{},
		&entities.BookSection{},
		&entities.MaterialSection{},
		// material_assignment: puente material → oferta (calca assessment_assignment).
		// Va DESPUES de Material por la FK material_id → content.materials.
		&entities.MaterialAssignment{},
		// user_material_tags: etiquetas personales por usuario (plan 033, D-B2.6).
		// Sin FK dura (user_id vive en auth, material_id en content);
		// UNIQUE (user_id, material_id, tag) + indice por user_id via tags GORM.
		&entities.UserMaterialTag{},

		// Pipeline material → evaluación (plan 043 F0). Cabecera (job) antes que
		// detalle (chunk, FK job_id) y candidata (FK job_id + chunk_id). FKs
		// same-schema y triggers set_updated_at en post_gorm.sql; el UNIQUE
		// (job_id, seq) del chunk lo materializa GORM desde el tag uniqueIndex.
		&entities.MaterialPipelineJob{},
		&entities.MaterialPipelineChunk{},
		&entities.MaterialPipelineCandidate{},

		// Assessment (N4 / ADR 0019: llaveado al modelo de sesion). assessment
		// primero; question antes de question_option/attempt_answer; attempt antes
		// de attempt_answer; attempt_answer antes de attempt_review;
		// assessment_material despues de Material (FK a content.materials).
		&entities.Assessment{},
		&entities.Question{},
		&entities.QuestionOption{},
		&entities.AssessmentMaterial{},
		&entities.AssessmentAssignment{},
		&entities.AssessmentAttempt{},
		&entities.AssessmentAttemptAnswer{},
		&entities.AttemptReview{},
		// ai_failure (MVP-IA HU-IA.6, ADR 0050): el registro de lo que falla en el
		// carril de IA, una fila por destino (intento o pregunta). Sin FK: el
		// destino se nombra con target_type + target_id.
		&entities.AIFailure{},

		// Plano de PRACTICA (plan 035 D-035.4). practice_session (cabecera del log)
		// antes de practice_session_answer (FK session_id → practice_session).
		// user_question_stat es el acumulador acotado del alumno (una fila por
		// alumno×pregunta). FKs cross-schema y SET NULL en post_gorm.sql.
		&entities.PracticeSession{},
		&entities.PracticeSessionAnswer{},
		&entities.UserQuestionStat{},

		// UI Config (templates before instances due to FK)
		&entities.ScreenTemplate{},
		&entities.ScreenInstance{},
		&entities.ResourceScreen{},
		&entities.ScreenUserPreference{},

		// Audit
		&entities.AuditEvent{},

		// Notifications
		&entities.Notification{},
		&entities.DeviceToken{},
	)
}
