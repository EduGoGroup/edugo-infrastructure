-- ============================================================
-- post_gorm.sql: Triggers, Views, IAM Functions, Partial Indexes,
--                Analytics tables (no entity files), extra FKs
-- Runs AFTER gorm.AutoMigrate()
-- All statements are idempotent (CREATE OR REPLACE / IF NOT EXISTS)
-- Requires PostgreSQL 14+ for CREATE OR REPLACE TRIGGER
-- ============================================================

-- ============================================================
-- Analitica de evaluacion: DIFERIDA en N4 (ADR 0019).
-- Las tablas viejas assessment.attempt_analytics y assessment.assessment_stats
-- (llaveadas a auth.users, modelo global muerto) se ELIMINAN. El resumen del
-- docente se computa on-the-fly; si luego se requiere analitica materializada,
-- se rehace por membership (deuda anotada).
-- ============================================================

-- ============================================================
-- Valores por defecto que no van en la etiqueta de la entidad (AR-06.7c): con
-- `default:` GORM los escribe en lugar de un 0 o un false al insertar.
-- ============================================================
ALTER TABLE assessment.assessment ALTER COLUMN show_correct_answers SET DEFAULT true;
ALTER TABLE assessment.question ALTER COLUMN points SET DEFAULT 1;

-- ============================================================
-- Extra FK that GORM cannot express (cross-schema, non-entity-annotated)
-- ============================================================

-- ui_config.resource_screens.screen_key → ui_config.screen_instances.screen_key
-- (noted in resource_screen.go entity comment)
DO $$ BEGIN
    ALTER TABLE ui_config.resource_screens
        ADD CONSTRAINT fk_resource_screens_screen_key
            FOREIGN KEY (screen_key) REFERENCES ui_config.screen_instances(screen_key);
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;

-- academic.school_invitations / academic.school_join_requests (onboarding, plan 005)
-- GORM no materializa FKs desde el tag `constraint:` cuando la entity no
-- declara un campo de relación (mismo caso que academic.guardian_relations).
-- Por eso se declaran aquí explícitamente, espejando
-- los nombres de constraint anotados en las entities. Idempotente.

-- school_invitations → schools / academic_units / users (created_by)
DO $$ BEGIN
    ALTER TABLE academic.school_invitations
        ADD CONSTRAINT school_invitations_school_fkey
            FOREIGN KEY (school_id) REFERENCES academic.schools(id) ON DELETE CASCADE;
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;

DO $$ BEGIN
    ALTER TABLE academic.school_invitations
        ADD CONSTRAINT school_invitations_unit_fkey
            FOREIGN KEY (academic_unit_id) REFERENCES academic.academic_units(id) ON DELETE CASCADE;
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;

DO $$ BEGIN
    ALTER TABLE academic.school_invitations
        ADD CONSTRAINT school_invitations_created_by_fkey
            FOREIGN KEY (created_by) REFERENCES auth.users(id) ON DELETE SET NULL;
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;

DO $$ BEGIN
    ALTER TABLE academic.school_invitations
        ADD CONSTRAINT school_invitations_student_fkey
            FOREIGN KEY (student_id) REFERENCES auth.users(id) ON DELETE SET NULL;
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;

-- school_join_requests → users / schools / academic_units / invitation + aprobadores
DO $$ BEGIN
    ALTER TABLE academic.school_join_requests
        ADD CONSTRAINT school_join_requests_user_fkey
            FOREIGN KEY (user_id) REFERENCES auth.users(id) ON DELETE CASCADE;
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;

DO $$ BEGIN
    ALTER TABLE academic.school_join_requests
        ADD CONSTRAINT school_join_requests_school_fkey
            FOREIGN KEY (school_id) REFERENCES academic.schools(id) ON DELETE CASCADE;
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;

DO $$ BEGIN
    ALTER TABLE academic.school_join_requests
        ADD CONSTRAINT school_join_requests_unit_fkey
            FOREIGN KEY (academic_unit_id) REFERENCES academic.academic_units(id) ON DELETE CASCADE;
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;

DO $$ BEGIN
    ALTER TABLE academic.school_join_requests
        ADD CONSTRAINT school_join_requests_invitation_fkey
            FOREIGN KEY (invitation_id) REFERENCES academic.school_invitations(id) ON DELETE SET NULL;
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;

DO $$ BEGIN
    ALTER TABLE academic.school_join_requests
        ADD CONSTRAINT school_join_requests_school_approver_fkey
            FOREIGN KEY (school_approved_by) REFERENCES auth.users(id) ON DELETE SET NULL;
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;

DO $$ BEGIN
    ALTER TABLE academic.school_join_requests
        ADD CONSTRAINT school_join_requests_unit_approver_fkey
            FOREIGN KEY (unit_approved_by) REFERENCES auth.users(id) ON DELETE SET NULL;
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;

DO $$ BEGIN
    ALTER TABLE academic.school_join_requests
        ADD CONSTRAINT school_join_requests_rejected_by_fkey
            FOREIGN KEY (rejected_by) REFERENCES auth.users(id) ON DELETE SET NULL;
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;

-- ============================================================
-- MP-08 F3 — swap role(string+CHECK) -> invitation_type_id(uuid+FK) en las 3
-- tablas de membresía/invitación. El CHECK inline de rol se eliminó de las
-- entities; la validez del tipo la garantiza ahora esta FK por id, same-schema
-- (academic -> academic). GORM no materializa la FK porque invitation_type_id es
-- una columna plana sin campo de relación. La de memberships es RESTRICT: un tipo
-- con miembros no se borra (R-199). Las de school_invitations, school_join_requests
-- y school_invitation_roles son CASCADE: se van con el tipo. Idempotente.
-- ============================================================

DO $$ BEGIN
    ALTER TABLE academic.memberships
        ADD CONSTRAINT memberships_invitation_type_fkey
            FOREIGN KEY (invitation_type_id) REFERENCES academic.invitation_types(id) ON DELETE RESTRICT;
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;

DO $$ BEGIN
    ALTER TABLE academic.school_invitations
        ADD CONSTRAINT school_invitations_invitation_type_fkey
            FOREIGN KEY (invitation_type_id) REFERENCES academic.invitation_types(id) ON DELETE CASCADE;
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;

DO $$ BEGIN
    ALTER TABLE academic.school_join_requests
        ADD CONSTRAINT school_join_requests_invitation_type_fkey
            FOREIGN KEY (invitation_type_id) REFERENCES academic.invitation_types(id) ON DELETE CASCADE;
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;

-- ============================================================
-- iam.system_roles (MP-08) — puente sistema<->rol. GORM no materializa FKs
-- desde el tag `constraint:` sin campo de relacion (mismo patron que
-- iam.role_grants), por eso ambas FKs (same-schema iam) se declaran aqui
-- espejando los nombres de constraint anotados en la entity. CASCADE: borrar
-- un sistema o un rol limpia sus filas puente. Idempotente.
-- ============================================================

DO $$ BEGIN
    ALTER TABLE iam.system_roles
        ADD CONSTRAINT system_roles_system_fkey
            FOREIGN KEY (system_id) REFERENCES iam.systems(id) ON DELETE CASCADE;
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;

DO $$ BEGIN
    ALTER TABLE iam.system_roles
        ADD CONSTRAINT system_roles_role_fkey
            FOREIGN KEY (iam_role_id) REFERENCES iam.roles(id) ON DELETE CASCADE;
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;

-- ============================================================
-- academic.school_invitation_roles (MP-08) — equivalencia (escuela, tipo) ->
-- rol IAM. GORM no materializa FKs sin campo de relacion, por eso TODAS van
-- aqui: school_id e invitation_type_id son same-schema (academic); iam_role_id
-- es CROSS-SCHEMA (academic -> iam) y obligatoriamente fuera del tag. CASCADE
-- en las tres (tabla de relacion): borrar escuela/tipo/rol limpia la fila.
-- Idempotente.
-- ============================================================

DO $$ BEGIN
    ALTER TABLE academic.school_invitation_roles
        ADD CONSTRAINT school_invitation_roles_school_fkey
            FOREIGN KEY (school_id) REFERENCES academic.schools(id) ON DELETE CASCADE;
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;

DO $$ BEGIN
    ALTER TABLE academic.school_invitation_roles
        ADD CONSTRAINT school_invitation_roles_type_fkey
            FOREIGN KEY (invitation_type_id) REFERENCES academic.invitation_types(id) ON DELETE CASCADE;
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;

DO $$ BEGIN
    ALTER TABLE academic.school_invitation_roles
        ADD CONSTRAINT school_invitation_roles_role_fkey
            FOREIGN KEY (iam_role_id) REFERENCES iam.roles(id) ON DELETE CASCADE;
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;

-- ============================================================
-- academic.school_settings (plan 039, D-039.1) — configuración clave/valor por
-- escuela. GORM no materializa la FK desde el tag `constraint:` sin campo de
-- relación (mismo patrón que academic.school_invitation_roles), por eso se
-- declara aquí. CASCADE: borrar la escuela limpia su configuración. Idempotente.
-- ============================================================

DO $$ BEGIN
    ALTER TABLE academic.school_settings
        ADD CONSTRAINT school_settings_school_fkey
            FOREIGN KEY (school_id) REFERENCES academic.schools(id) ON DELETE CASCADE;
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;

-- academic.subject_offerings / academic.subject_offering_enrollments
-- (sesiones de materia + inscripcion, ADR 0009 / plan 010 N1.7).
-- GORM no materializa FKs desde el tag `constraint:` sin campo de relacion
-- (mismo caso que academic.subjects). Se declaran aqui espejando los nombres
-- de constraint anotados en las entities.
-- Idempotente.

-- subject_offerings → schools / subjects / academic_units / periods / teacher membership
DO $$ BEGIN
    ALTER TABLE academic.subject_offerings
        ADD CONSTRAINT subject_offerings_school_fkey
            FOREIGN KEY (school_id) REFERENCES academic.schools(id) ON DELETE CASCADE;
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;

DO $$ BEGIN
    ALTER TABLE academic.subject_offerings
        ADD CONSTRAINT subject_offerings_subject_fkey
            FOREIGN KEY (subject_id) REFERENCES academic.subjects(id) ON DELETE CASCADE;
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;

DO $$ BEGIN
    ALTER TABLE academic.subject_offerings
        ADD CONSTRAINT subject_offerings_unit_fkey
            FOREIGN KEY (academic_unit_id) REFERENCES academic.academic_units(id) ON DELETE CASCADE;
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;

DO $$ BEGIN
    ALTER TABLE academic.subject_offerings
        ADD CONSTRAINT subject_offerings_period_fkey
            FOREIGN KEY (period_id) REFERENCES academic.academic_periods(id) ON DELETE CASCADE;
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;

-- Docente = SET NULL: borrar/expirar la membresia del docente no debe borrar
-- la sesion ni desinscribir alumnos; la sesion queda sin docente asignado.
DO $$ BEGIN
    ALTER TABLE academic.subject_offerings
        ADD CONSTRAINT subject_offerings_teacher_fkey
            FOREIGN KEY (teacher_membership_id) REFERENCES academic.memberships(id) ON DELETE SET NULL;
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;

-- subject_offering_enrollments → subject_offerings / membership del alumno
DO $$ BEGIN
    ALTER TABLE academic.subject_offering_enrollments
        ADD CONSTRAINT subject_offering_enrollments_offering_fkey
            FOREIGN KEY (offering_id) REFERENCES academic.subject_offerings(id) ON DELETE CASCADE;
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;

DO $$ BEGIN
    ALTER TABLE academic.subject_offering_enrollments
        ADD CONSTRAINT subject_offering_enrollments_student_fkey
            FOREIGN KEY (student_membership_id) REFERENCES academic.memberships(id) ON DELETE CASCADE;
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;

-- subject_id denormalizado (copia inmutable de la oferta) → materia. Respalda el
-- invariante "una oferta por materia por alumno" (uniqueIndex
-- uq_enrollment_student_subject, materializado por GORM); bug 0036.
DO $$ BEGIN
    ALTER TABLE academic.subject_offering_enrollments
        ADD CONSTRAINT subject_offering_enrollments_subject_fkey
            FOREIGN KEY (subject_id) REFERENCES academic.subjects(id) ON DELETE CASCADE;
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;

-- academic.grades.teacher_id → academic.memberships (docente que califica).
-- GORM no materializa esta FK desde el tag `constraint:grades_teacher_fkey` de la
-- entity Grade porque no declara campo de relacion (mismo caso que
-- subject_offerings.teacher_membership_id). teacher_id es nullable, asi que el
-- docente que califica se desvincula con SET NULL al borrar/expirar su membresia:
-- la nota persiste sin docente asignado (paridad con subject_offerings_teacher_fkey).
DO $$ BEGIN
    ALTER TABLE academic.grades
        ADD CONSTRAINT grades_teacher_fkey
            FOREIGN KEY (teacher_id) REFERENCES academic.memberships(id) ON DELETE SET NULL;
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;

-- ============================================================
-- academic.grade_item / academic.grade_history (N4 / ADR 0020) — componentes de
-- nota, procedencia y auditoria de override. GORM no materializa FKs desde el tag
-- `constraint:` sin campo de relacion (mismo patron que academic.grades.teacher_id),
-- por eso TODAS las FKs (academic y cross-schema a assessment.*), el CHECK XOR y el
-- UNIQUE parcial viven aqui. Idempotente.
-- ============================================================

-- academic.grade_item → memberships / subjects / periods / membership autor, todas RESTRICT: un componente de
-- nota es historial y no se borra con su alumno (R-203).
DO $$ BEGIN
    ALTER TABLE academic.grade_item
        ADD CONSTRAINT grade_item_membership_fkey
            FOREIGN KEY (membership_id) REFERENCES academic.memberships(id) ON DELETE RESTRICT;
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;

DO $$ BEGIN
    ALTER TABLE academic.grade_item
        ADD CONSTRAINT grade_item_subject_fkey
            FOREIGN KEY (subject_id) REFERENCES academic.subjects(id) ON DELETE RESTRICT;
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;

DO $$ BEGIN
    ALTER TABLE academic.grade_item
        ADD CONSTRAINT grade_item_period_fkey
            FOREIGN KEY (period_id) REFERENCES academic.academic_periods(id) ON DELETE RESTRICT;
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;

DO $$ BEGIN
    ALTER TABLE academic.grade_item
        ADD CONSTRAINT grade_item_created_by_fkey
            FOREIGN KEY (created_by_membership_id) REFERENCES academic.memberships(id) ON DELETE RESTRICT;
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;

-- Cross-schema: trazabilidad al origen auto_scored/auto_llm (SET NULL: la nota
-- persiste si se borra el intento/evaluacion de origen).
DO $$ BEGIN
    ALTER TABLE academic.grade_item
        ADD CONSTRAINT grade_item_source_attempt_fkey
            FOREIGN KEY (source_attempt_id) REFERENCES assessment.assessment_attempt(id) ON DELETE SET NULL;
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;

DO $$ BEGIN
    ALTER TABLE academic.grade_item
        ADD CONSTRAINT grade_item_source_assessment_fkey
            FOREIGN KEY (source_assessment_id) REFERENCES assessment.assessment(id) ON DELETE SET NULL;
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;

-- academic.grade_history → grades (CASCADE) / grade_item (CASCADE) / membership
-- que cambia (RESTRICT)
DO $$ BEGIN
    ALTER TABLE academic.grade_history
        ADD CONSTRAINT grade_history_grade_fkey
            FOREIGN KEY (grade_id) REFERENCES academic.grades(id) ON DELETE CASCADE;
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;

DO $$ BEGIN
    ALTER TABLE academic.grade_history
        ADD CONSTRAINT grade_history_item_fkey
            FOREIGN KEY (grade_item_id) REFERENCES academic.grade_item(id) ON DELETE CASCADE;
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;

DO $$ BEGIN
    ALTER TABLE academic.grade_history
        ADD CONSTRAINT grade_history_changed_by_fkey
            FOREIGN KEY (changed_by_membership_id) REFERENCES academic.memberships(id) ON DELETE RESTRICT;
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;

-- XOR: cada fila de auditoria apunta a EXACTAMENTE UNO de grade_id / grade_item_id.
DO $$ BEGIN
    ALTER TABLE academic.grade_history
        ADD CONSTRAINT grade_history_target_xor_check
            CHECK (((grade_id IS NOT NULL)::int + (grade_item_id IS NOT NULL)::int) = 1);
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;

-- academic.practice_result ELIMINADA (plan 037 F1g): la deprecó el plan 036
-- (D-036.3). Se retiran sus FKs (academic + cross-schema a assessment.*); la
-- tabla ya no se crea (entity borrada + fuera del AutoMigrate). La trazabilidad
-- de practica vive ahora en assessment.practice_session / practice_session_answer
-- / user_question_stat (plan 035 F1a).

-- ============================================================
-- assessment.* y content.* (N4 / ADR 0019) — esquema de evaluacion/contenido
-- anclado al modelo de sesion. GORM no materializa FKs desde el tag
-- `constraint:` sin campo de relacion (mismo caso que subject_offerings),
-- por eso TODAS las FKs cross-schema y el UNIQUE de assignment se declaran
-- aqui, espejando los nombres de constraint anotados en las entities.
-- Idempotente.
-- ============================================================

-- content.materials → schools (CASCADE) / subjects (SET NULL, nullable) /
-- academic_units (SET NULL, nullable) / persona autora (RESTRICT)
DO $$ BEGIN
    ALTER TABLE content.materials
        ADD CONSTRAINT materials_school_fkey
            FOREIGN KEY (school_id) REFERENCES academic.schools(id) ON DELETE CASCADE;
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;

DO $$ BEGIN
    ALTER TABLE content.materials
        ADD CONSTRAINT materials_subject_fkey
            FOREIGN KEY (subject_id) REFERENCES academic.subjects(id) ON DELETE RESTRICT;
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;

DO $$ BEGIN
    ALTER TABLE content.materials
        ADD CONSTRAINT materials_unit_fkey
            FOREIGN KEY (academic_unit_id) REFERENCES academic.academic_units(id) ON DELETE SET NULL;
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;

DO $$ BEGIN
    ALTER TABLE content.materials
        ADD CONSTRAINT materials_uploaded_by_fkey
            FOREIGN KEY (uploaded_by_user_id) REFERENCES auth.users(id) ON DELETE RESTRICT;
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;

-- content.material_file (rediseño F2 plan 018): su unica FK material_id →
-- content.materials(id) ON DELETE CASCADE es same-schema y la materializa GORM
-- desde el tag `constraint:material_file_material_fkey`, por eso NO se declara
-- aqui (a diferencia de las FKs cross-schema). La vieja content.material_version
-- (y sus FKs material_version_material_fkey / material_version_membership_fkey)
-- fue ELIMINADA en F2.

-- content.material_assignment → material (CASCADE) / subject_offering
-- (CASCADE, la sesion/grupo) / membership que asigna (RESTRICT). Calca
-- assessment.assessment_assignment. GORM no materializa FKs desde el tag
-- `constraint:` sin campo de relacion, por eso van aqui (incluida material_id,
-- same-schema content → content).
DO $$ BEGIN
    ALTER TABLE content.material_assignment
        ADD CONSTRAINT material_assignment_material_fkey
            FOREIGN KEY (material_id) REFERENCES content.materials(id) ON DELETE CASCADE;
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;

DO $$ BEGIN
    ALTER TABLE content.material_assignment
        ADD CONSTRAINT material_assignment_offering_fkey
            FOREIGN KEY (subject_offering_id) REFERENCES academic.subject_offerings(id) ON DELETE CASCADE;
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;

DO $$ BEGIN
    ALTER TABLE content.material_assignment
        ADD CONSTRAINT material_assignment_assigned_by_fkey
            FOREIGN KEY (assigned_by_membership_id) REFERENCES academic.memberships(id) ON DELETE RESTRICT;
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;

-- No duplicar el mismo material a la misma sesion.
DO $$ BEGIN
    ALTER TABLE content.material_assignment
        ADD CONSTRAINT uq_material_assignment_material_offering
            UNIQUE (material_id, subject_offering_id);
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;

-- content.material_pipeline_* (plan 043 F0) — pipeline material → evaluación.
-- FKs same-schema content → content (GORM no las materializa desde el tag
-- `constraint:` sin campo de relacion, mismo caso que material_assignment).
-- school_id / requested_by_membership_id quedan como UUID indexado SIN FK dura
-- (mismo criterio que user_material_tags). El UNIQUE (job_id, seq) del chunk lo
-- materializa GORM (tag uniqueIndex), por eso NO se declara aqui.
DO $$ BEGIN
    ALTER TABLE content.material_pipeline_job
        ADD CONSTRAINT material_pipeline_job_material_fkey
            FOREIGN KEY (material_id) REFERENCES content.materials(id) ON DELETE CASCADE;
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;

DO $$ BEGIN
    ALTER TABLE content.material_pipeline_chunk
        ADD CONSTRAINT material_pipeline_chunk_job_fkey
            FOREIGN KEY (job_id) REFERENCES content.material_pipeline_job(id) ON DELETE CASCADE;
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;

DO $$ BEGIN
    ALTER TABLE content.material_pipeline_candidate
        ADD CONSTRAINT material_pipeline_candidate_job_fkey
            FOREIGN KEY (job_id) REFERENCES content.material_pipeline_job(id) ON DELETE CASCADE;
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;

DO $$ BEGIN
    ALTER TABLE content.material_pipeline_candidate
        ADD CONSTRAINT material_pipeline_candidate_chunk_fkey
            FOREIGN KEY (chunk_id) REFERENCES content.material_pipeline_chunk(id) ON DELETE CASCADE;
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;

-- assessment.assessment → schools (CASCADE) / persona autora (RESTRICT) /
-- subjects (RESTRICT, catalogo de escuela)
DO $$ BEGIN
    ALTER TABLE assessment.assessment
        ADD CONSTRAINT assessment_school_fkey
            FOREIGN KEY (school_id) REFERENCES academic.schools(id) ON DELETE CASCADE;
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;

DO $$ BEGIN
    ALTER TABLE assessment.assessment
        ADD CONSTRAINT assessment_created_by_fkey
            FOREIGN KEY (created_by_user_id) REFERENCES auth.users(id) ON DELETE RESTRICT;
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;

DO $$ BEGIN
    ALTER TABLE assessment.assessment
        ADD CONSTRAINT assessment_subject_fkey
            FOREIGN KEY (subject_id) REFERENCES academic.subjects(id) ON DELETE RESTRICT;
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;

-- assessment.question → assessment (CASCADE)
DO $$ BEGIN
    ALTER TABLE assessment.question
        ADD CONSTRAINT question_assessment_fkey
            FOREIGN KEY (assessment_id) REFERENCES assessment.assessment(id) ON DELETE CASCADE;
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;

-- assessment.question_option → question (CASCADE)
DO $$ BEGIN
    ALTER TABLE assessment.question_option
        ADD CONSTRAINT question_option_question_fkey
            FOREIGN KEY (question_id) REFERENCES assessment.question(id) ON DELETE CASCADE;
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;

-- assessment.assessment_material (N:N) → assessment (CASCADE) / materials (CASCADE)
DO $$ BEGIN
    ALTER TABLE assessment.assessment_material
        ADD CONSTRAINT assessment_material_assessment_fkey
            FOREIGN KEY (assessment_id) REFERENCES assessment.assessment(id) ON DELETE CASCADE;
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;

DO $$ BEGIN
    ALTER TABLE assessment.assessment_material
        ADD CONSTRAINT assessment_material_material_fkey
            FOREIGN KEY (material_id) REFERENCES content.materials(id) ON DELETE CASCADE;
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;

-- assessment.assessment_assignment → assessment (CASCADE) / subject_offering
-- (CASCADE, la sesion/grupo) / membership que asigna (RESTRICT)
DO $$ BEGIN
    ALTER TABLE assessment.assessment_assignment
        ADD CONSTRAINT assessment_assignment_assessment_fkey
            FOREIGN KEY (assessment_id) REFERENCES assessment.assessment(id) ON DELETE CASCADE;
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;

DO $$ BEGIN
    ALTER TABLE assessment.assessment_assignment
        ADD CONSTRAINT assessment_assignment_offering_fkey
            FOREIGN KEY (subject_offering_id) REFERENCES academic.subject_offerings(id) ON DELETE CASCADE;
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;

DO $$ BEGIN
    ALTER TABLE assessment.assessment_assignment
        ADD CONSTRAINT assessment_assignment_assigned_by_fkey
            FOREIGN KEY (assigned_by_membership_id) REFERENCES academic.memberships(id) ON DELETE RESTRICT;
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;

-- No duplicar la misma evaluacion a la misma sesion.
DO $$ BEGIN
    ALTER TABLE assessment.assessment_assignment
        ADD CONSTRAINT uq_assignment_assessment_offering
            UNIQUE (assessment_id, subject_offering_id);
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;

-- assessment.assessment_attempt → assessment (CASCADE) / membership del alumno (RESTRICT: es historial, R-203)
DO $$ BEGIN
    ALTER TABLE assessment.assessment_attempt
        ADD CONSTRAINT assessment_attempt_assessment_fkey
            FOREIGN KEY (assessment_id) REFERENCES assessment.assessment(id) ON DELETE CASCADE;
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;

DO $$ BEGIN
    ALTER TABLE assessment.assessment_attempt
        ADD CONSTRAINT assessment_attempt_student_fkey
            FOREIGN KEY (student_membership_id) REFERENCES academic.memberships(id) ON DELETE RESTRICT;
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;

-- assessment.assessment_attempt_answer → attempt (CASCADE) / question (SET NULL)
DO $$ BEGIN
    ALTER TABLE assessment.assessment_attempt_answer
        ADD CONSTRAINT assessment_attempt_answer_attempt_fkey
            FOREIGN KEY (attempt_id) REFERENCES assessment.assessment_attempt(id) ON DELETE CASCADE;
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;

DO $$ BEGIN
    ALTER TABLE assessment.assessment_attempt_answer
        ADD CONSTRAINT assessment_attempt_answer_question_fkey
            FOREIGN KEY (question_id) REFERENCES assessment.question(id) ON DELETE SET NULL;
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;

-- assessment.attempt_review → attempt_answer (CASCADE) / membership revisor (RESTRICT)
DO $$ BEGIN
    ALTER TABLE assessment.attempt_review
        ADD CONSTRAINT attempt_review_answer_fkey
            FOREIGN KEY (attempt_answer_id) REFERENCES assessment.assessment_attempt_answer(id) ON DELETE CASCADE;
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;

DO $$ BEGIN
    ALTER TABLE assessment.attempt_review
        ADD CONSTRAINT attempt_review_reviewer_fkey
            FOREIGN KEY (reviewer_membership_id) REFERENCES academic.memberships(id) ON DELETE RESTRICT;
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;

-- Plano de PRACTICA (plan 035 D-035.4). Log prescindible + acumulador acotado.
-- assessment.practice_session → schools (CASCADE) / membership del alumno
-- (CASCADE) / subject (CASCADE) / assessment (SET NULL: el historial NO cuelga
-- del assessment, la sesion sobrevive huerfana al borrarlo).
DO $$ BEGIN
    ALTER TABLE assessment.practice_session
        ADD CONSTRAINT practice_session_school_fkey
            FOREIGN KEY (school_id) REFERENCES academic.schools(id) ON DELETE CASCADE;
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;

DO $$ BEGIN
    ALTER TABLE assessment.practice_session
        ADD CONSTRAINT practice_session_membership_fkey
            FOREIGN KEY (membership_id) REFERENCES academic.memberships(id) ON DELETE CASCADE;
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;

DO $$ BEGIN
    ALTER TABLE assessment.practice_session
        ADD CONSTRAINT practice_session_subject_fkey
            FOREIGN KEY (subject_id) REFERENCES academic.subjects(id) ON DELETE CASCADE;
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;

DO $$ BEGIN
    ALTER TABLE assessment.practice_session
        ADD CONSTRAINT practice_session_assessment_fkey
            FOREIGN KEY (assessment_id) REFERENCES assessment.assessment(id) ON DELETE SET NULL;
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;

-- assessment.practice_session_answer → practice_session (CASCADE) / question
-- (SET NULL: el log sobrevive al borrado de la pregunta).
DO $$ BEGIN
    ALTER TABLE assessment.practice_session_answer
        ADD CONSTRAINT practice_session_answer_session_fkey
            FOREIGN KEY (session_id) REFERENCES assessment.practice_session(id) ON DELETE CASCADE;
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;

DO $$ BEGIN
    ALTER TABLE assessment.practice_session_answer
        ADD CONSTRAINT practice_session_answer_question_fkey
            FOREIGN KEY (question_id) REFERENCES assessment.question(id) ON DELETE SET NULL;
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;

-- assessment.user_question_stat → schools (CASCADE) / membership del alumno
-- (CASCADE) / subject (CASCADE) / question (SET NULL: el acumulador es historia
-- del alumno, sobrevive al borrado de la pregunta via question_snapshot).
DO $$ BEGIN
    ALTER TABLE assessment.user_question_stat
        ADD CONSTRAINT user_question_stat_school_fkey
            FOREIGN KEY (school_id) REFERENCES academic.schools(id) ON DELETE CASCADE;
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;

DO $$ BEGIN
    ALTER TABLE assessment.user_question_stat
        ADD CONSTRAINT user_question_stat_membership_fkey
            FOREIGN KEY (membership_id) REFERENCES academic.memberships(id) ON DELETE CASCADE;
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;

DO $$ BEGIN
    ALTER TABLE assessment.user_question_stat
        ADD CONSTRAINT user_question_stat_subject_fkey
            FOREIGN KEY (subject_id) REFERENCES academic.subjects(id) ON DELETE CASCADE;
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;

DO $$ BEGIN
    ALTER TABLE assessment.user_question_stat
        ADD CONSTRAINT user_question_stat_question_fkey
            FOREIGN KEY (question_id) REFERENCES assessment.question(id) ON DELETE SET NULL;
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;

-- Las 26 claves que las entidades declaraban y la base no tenía (AR-05.10, R-197). GORM no las crea desde la
-- etiqueta `constraint:` sin campo de relación. TestDeclaredForeignKeysExist avisa si vuelve a faltar una.

-- academic.academic_units: sus unidades se van con la escuela; al borrar la superior, la hija queda suelta.
DO $$ BEGIN
    ALTER TABLE academic.academic_units
        ADD CONSTRAINT academic_units_school_fkey
            FOREIGN KEY (school_id) REFERENCES academic.schools(id) ON DELETE CASCADE;
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;
DO $$ BEGIN
    ALTER TABLE academic.academic_units
        ADD CONSTRAINT academic_units_parent_fkey
            FOREIGN KEY (parent_unit_id) REFERENCES academic.academic_units(id) ON DELETE SET NULL;
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;

-- academic.memberships: la membresía no existe sin su usuario, su escuela ni su unidad.
DO $$ BEGIN
    ALTER TABLE academic.memberships
        ADD CONSTRAINT memberships_user_fkey
            FOREIGN KEY (user_id) REFERENCES auth.users(id) ON DELETE CASCADE;
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;
DO $$ BEGIN
    ALTER TABLE academic.memberships
        ADD CONSTRAINT memberships_school_fkey
            FOREIGN KEY (school_id) REFERENCES academic.schools(id) ON DELETE CASCADE;
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;
DO $$ BEGIN
    ALTER TABLE academic.memberships
        ADD CONSTRAINT memberships_unit_fkey
            FOREIGN KEY (academic_unit_id) REFERENCES academic.academic_units(id) ON DELETE CASCADE;
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;

-- academic.academic_periods: el período es de una unidad de una escuela, y se va con ellas.
DO $$ BEGIN
    ALTER TABLE academic.academic_periods
        ADD CONSTRAINT academic_periods_school_fkey
            FOREIGN KEY (school_id) REFERENCES academic.schools(id) ON DELETE CASCADE;
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;
DO $$ BEGIN
    ALTER TABLE academic.academic_periods
        ADD CONSTRAINT academic_periods_unit_fkey
            FOREIGN KEY (academic_unit_id) REFERENCES academic.academic_units(id) ON DELETE CASCADE;
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;

-- academic.subjects: la materia es del catálogo de la escuela (ADR 0016); sin su unidad, sigue en él.
DO $$ BEGIN
    ALTER TABLE academic.subjects
        ADD CONSTRAINT subjects_school_fkey
            FOREIGN KEY (school_id) REFERENCES academic.schools(id) ON DELETE CASCADE;
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;
DO $$ BEGIN
    ALTER TABLE academic.subjects
        ADD CONSTRAINT subjects_unit_fkey
            FOREIGN KEY (academic_unit_id) REFERENCES academic.academic_units(id) ON DELETE SET NULL;
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;

-- academic.grades: RESTRICT. Quien tiene historial no se borra, se da de baja (R-196 y R-198): borrar una
-- membresía, una materia o un período con notas lo rechaza la base.
DO $$ BEGIN
    ALTER TABLE academic.grades
        ADD CONSTRAINT grades_membership_fkey
            FOREIGN KEY (membership_id) REFERENCES academic.memberships(id) ON DELETE RESTRICT;
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;
DO $$ BEGIN
    ALTER TABLE academic.grades
        ADD CONSTRAINT grades_subject_fkey
            FOREIGN KEY (subject_id) REFERENCES academic.subjects(id) ON DELETE RESTRICT;
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;
DO $$ BEGIN
    ALTER TABLE academic.grades
        ADD CONSTRAINT grades_period_fkey
            FOREIGN KEY (period_id) REFERENCES academic.academic_periods(id) ON DELETE RESTRICT;
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;

-- academic.attendance: RESTRICT, por lo mismo que las notas.
DO $$ BEGIN
    ALTER TABLE academic.attendance
        ADD CONSTRAINT attendance_membership_fkey
            FOREIGN KEY (membership_id) REFERENCES academic.memberships(id) ON DELETE RESTRICT;
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;
DO $$ BEGIN
    ALTER TABLE academic.attendance
        ADD CONSTRAINT attendance_subject_fkey
            FOREIGN KEY (subject_id) REFERENCES academic.subjects(id) ON DELETE RESTRICT;
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;

-- academic.announcements: el anuncio se va con la escuela o la unidad a la que se dirige.
DO $$ BEGIN
    ALTER TABLE academic.announcements
        ADD CONSTRAINT announcements_school_fkey
            FOREIGN KEY (school_id) REFERENCES academic.schools(id) ON DELETE CASCADE;
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;
DO $$ BEGIN
    ALTER TABLE academic.announcements
        ADD CONSTRAINT announcements_unit_fkey
            FOREIGN KEY (academic_unit_id) REFERENCES academic.academic_units(id) ON DELETE CASCADE;
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;

-- academic.guardian_relations: el vínculo no existe sin sus dos personas, su escuela ni su unidad.
DO $$ BEGIN
    ALTER TABLE academic.guardian_relations
        ADD CONSTRAINT guardian_relations_guardian_fkey
            FOREIGN KEY (guardian_id) REFERENCES auth.users(id) ON DELETE CASCADE;
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;
DO $$ BEGIN
    ALTER TABLE academic.guardian_relations
        ADD CONSTRAINT guardian_relations_student_fkey
            FOREIGN KEY (student_id) REFERENCES auth.users(id) ON DELETE CASCADE;
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;
DO $$ BEGIN
    ALTER TABLE academic.guardian_relations
        ADD CONSTRAINT guardian_relations_school_fkey
            FOREIGN KEY (school_id) REFERENCES academic.schools(id) ON DELETE CASCADE;
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;
DO $$ BEGIN
    ALTER TABLE academic.guardian_relations
        ADD CONSTRAINT guardian_relations_unit_fkey
            FOREIGN KEY (academic_unit_id) REFERENCES academic.academic_units(id) ON DELETE CASCADE;
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;
DO $$ BEGIN
    ALTER TABLE academic.guardian_relations
        ADD CONSTRAINT guardian_relations_created_by_fkey
            FOREIGN KEY (created_by) REFERENCES auth.users(id) ON DELETE SET NULL;
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;

-- academic.school_guardian_policy: la política se va con la escuela o la unidad que regula.
DO $$ BEGIN
    ALTER TABLE academic.school_guardian_policy
        ADD CONSTRAINT school_guardian_policy_school_fkey
            FOREIGN KEY (school_id) REFERENCES academic.schools(id) ON DELETE CASCADE;
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;
DO $$ BEGIN
    ALTER TABLE academic.school_guardian_policy
        ADD CONSTRAINT school_guardian_policy_unit_fkey
            FOREIGN KEY (academic_unit_id) REFERENCES academic.academic_units(id) ON DELETE CASCADE;
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;

-- content.material_file: el fichero es el detalle de su material.
DO $$ BEGIN
    ALTER TABLE content.material_file
        ADD CONSTRAINT material_file_material_fkey
            FOREIGN KEY (material_id) REFERENCES content.materials(id) ON DELETE CASCADE;
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;

-- content.books, content.book_sections y content.material_section (ADR 0056): el libro se va con su
-- escuela, y las secciones, con su libro. Una sección que usa un tema no se borra: su RESTRICT corta también
-- el borrado del libro entero. Quien subió un libro o creó una sección tampoco se borra.
DO $$ BEGIN
    ALTER TABLE content.books
        ADD CONSTRAINT books_school_fkey
            FOREIGN KEY (school_id) REFERENCES academic.schools(id) ON DELETE CASCADE;
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;
DO $$ BEGIN
    ALTER TABLE content.books
        ADD CONSTRAINT books_uploaded_by_fkey
            FOREIGN KEY (uploaded_by_user_id) REFERENCES auth.users(id) ON DELETE RESTRICT;
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;
DO $$ BEGIN
    ALTER TABLE content.book_sections
        ADD CONSTRAINT book_sections_book_fkey
            FOREIGN KEY (book_id) REFERENCES content.books(id) ON DELETE CASCADE;
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;
DO $$ BEGIN
    ALTER TABLE content.book_sections
        ADD CONSTRAINT book_sections_created_by_fkey
            FOREIGN KEY (created_by_user_id) REFERENCES auth.users(id) ON DELETE RESTRICT;
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;
DO $$ BEGIN
    ALTER TABLE content.material_section
        ADD CONSTRAINT material_section_material_fkey
            FOREIGN KEY (material_id) REFERENCES content.materials(id) ON DELETE CASCADE;
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;
DO $$ BEGIN
    ALTER TABLE content.material_section
        ADD CONSTRAINT material_section_section_fkey
            FOREIGN KEY (section_id) REFERENCES content.book_sections(id) ON DELETE RESTRICT;
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;

-- notifications: el dispositivo y el aviso son de un usuario.
DO $$ BEGIN
    ALTER TABLE notifications.device_tokens
        ADD CONSTRAINT device_tokens_user_fkey
            FOREIGN KEY (user_id) REFERENCES auth.users(id) ON DELETE CASCADE;
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;
DO $$ BEGIN
    ALTER TABLE notifications.notifications
        ADD CONSTRAINT notifications_user_fkey
            FOREIGN KEY (user_id) REFERENCES auth.users(id) ON DELETE CASCADE;
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;

-- Otras 17 claves declaradas, con el prefijo `fk_` (AR-05.11, R-202 y R-203).

-- iam.user_roles: el rol dado se va con su usuario, su escuela o su unidad; un rol dado alguna vez no se borra (R-203).
DO $$ BEGIN
    ALTER TABLE iam.user_roles
        ADD CONSTRAINT fk_user_roles_user
            FOREIGN KEY (user_id) REFERENCES auth.users(id) ON DELETE CASCADE;
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;
DO $$ BEGIN
    ALTER TABLE iam.user_roles
        ADD CONSTRAINT fk_user_roles_role
            FOREIGN KEY (role_id) REFERENCES iam.roles(id) ON DELETE RESTRICT;
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;
DO $$ BEGIN
    ALTER TABLE iam.user_roles
        ADD CONSTRAINT fk_user_roles_school
            FOREIGN KEY (school_id) REFERENCES academic.schools(id) ON DELETE CASCADE;
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;
DO $$ BEGIN
    ALTER TABLE iam.user_roles
        ADD CONSTRAINT fk_user_roles_unit
            FOREIGN KEY (academic_unit_id) REFERENCES academic.academic_units(id) ON DELETE CASCADE;
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;
DO $$ BEGIN
    ALTER TABLE iam.user_roles
        ADD CONSTRAINT fk_user_roles_granted_by
            FOREIGN KEY (granted_by) REFERENCES auth.users(id) ON DELETE SET NULL;
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;

-- iam.role_grants y iam.user_grants: el permiso dado se va con su rol o su usuario.
DO $$ BEGIN
    ALTER TABLE iam.role_grants
        ADD CONSTRAINT fk_role_grants_role
            FOREIGN KEY (role_id) REFERENCES iam.roles(id) ON DELETE CASCADE;
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;
DO $$ BEGIN
    ALTER TABLE iam.user_grants
        ADD CONSTRAINT fk_user_grants_user
            FOREIGN KEY (user_id) REFERENCES auth.users(id) ON DELETE CASCADE;
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;
DO $$ BEGIN
    ALTER TABLE iam.user_grants
        ADD CONSTRAINT fk_user_grants_granted_by
            FOREIGN KEY (granted_by) REFERENCES auth.users(id) ON DELETE SET NULL;
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;

-- iam.permissions y iam.resources: un recurso con permisos no se borra; al borrar el superior, el hijo queda suelto.
DO $$ BEGIN
    ALTER TABLE iam.permissions
        ADD CONSTRAINT fk_permissions_resource
            FOREIGN KEY (resource_id) REFERENCES iam.resources(id) ON DELETE RESTRICT;
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;
DO $$ BEGIN
    ALTER TABLE iam.resources
        ADD CONSTRAINT fk_resources_parent
            FOREIGN KEY (parent_id) REFERENCES iam.resources(id) ON DELETE SET NULL;
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;

-- ui_config: un recurso con pantalla o una plantilla con instancia no se borran (R-203); la preferencia es del usuario.
DO $$ BEGIN
    ALTER TABLE ui_config.resource_screens
        ADD CONSTRAINT fk_resource_screens_resource
            FOREIGN KEY (resource_id) REFERENCES iam.resources(id) ON DELETE RESTRICT;
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;
DO $$ BEGIN
    ALTER TABLE ui_config.screen_instances
        ADD CONSTRAINT fk_screen_instances_template
            FOREIGN KEY (template_id) REFERENCES ui_config.screen_templates(id) ON DELETE RESTRICT;
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;
DO $$ BEGIN
    ALTER TABLE ui_config.screen_instances
        ADD CONSTRAINT fk_screen_instances_created_by
            FOREIGN KEY (created_by) REFERENCES auth.users(id) ON DELETE SET NULL;
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;
DO $$ BEGIN
    ALTER TABLE ui_config.screen_templates
        ADD CONSTRAINT fk_screen_templates_created_by
            FOREIGN KEY (created_by) REFERENCES auth.users(id) ON DELETE SET NULL;
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;
DO $$ BEGIN
    ALTER TABLE ui_config.screen_user_preferences
        ADD CONSTRAINT fk_screen_user_prefs_user
            FOREIGN KEY (user_id) REFERENCES auth.users(id) ON DELETE CASCADE;
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;

-- academic: los conceptos de la escuela y las definiciones del tipo son su detalle. Falta fk_schools_concept_type a
-- propósito (R-204): las escuelas de la seed vieja apuntan a tipos que no existen. Entra cuando esa seed se retire.
DO $$ BEGIN
    ALTER TABLE academic.school_concepts
        ADD CONSTRAINT fk_school_concepts_school
            FOREIGN KEY (school_id) REFERENCES academic.schools(id) ON DELETE CASCADE;
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;
DO $$ BEGIN
    ALTER TABLE academic.concept_definitions
        ADD CONSTRAINT fk_concept_definitions_type
            FOREIGN KEY (concept_type_id) REFERENCES academic.concept_types(id) ON DELETE CASCADE;
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;

-- ============================================================
-- Triggers (CREATE OR REPLACE TRIGGER — PostgreSQL 14+)
-- ============================================================

-- auth.users
CREATE OR REPLACE TRIGGER set_updated_at
    BEFORE UPDATE ON auth.users
    FOR EACH ROW EXECUTE FUNCTION public.update_updated_at_column();

-- auth.identity_sync_outbox (plan 053 T3.7, ADR 0040)
CREATE OR REPLACE TRIGGER set_updated_at
    BEFORE UPDATE ON auth.identity_sync_outbox
    FOR EACH ROW EXECUTE FUNCTION public.update_updated_at_column();

COMMENT ON TABLE auth.identity_sync_outbox IS
    'Outbox de la sincronización de accesos con identity-core (ADR 0040). Una fila por usuario; generation sube en cada apunte y el envío solo borra la fila si generation no cambió.';

-- iam.resources
CREATE OR REPLACE TRIGGER set_updated_at
    BEFORE UPDATE ON iam.resources
    FOR EACH ROW EXECUTE FUNCTION public.update_updated_at_column();

-- iam.roles
CREATE OR REPLACE TRIGGER set_updated_at
    BEFORE UPDATE ON iam.roles
    FOR EACH ROW EXECUTE FUNCTION public.update_updated_at_column();

-- iam.permissions
CREATE OR REPLACE TRIGGER set_updated_at
    BEFORE UPDATE ON iam.permissions
    FOR EACH ROW EXECUTE FUNCTION public.update_updated_at_column();

-- iam.user_roles
CREATE OR REPLACE TRIGGER set_updated_at
    BEFORE UPDATE ON iam.user_roles
    FOR EACH ROW EXECUTE FUNCTION public.update_updated_at_column();

-- iam.systems (MP-08)
CREATE OR REPLACE TRIGGER set_updated_at
    BEFORE UPDATE ON iam.systems
    FOR EACH ROW EXECUTE FUNCTION public.update_updated_at_column();

-- iam.system_roles (MP-08)
CREATE OR REPLACE TRIGGER set_updated_at
    BEFORE UPDATE ON iam.system_roles
    FOR EACH ROW EXECUTE FUNCTION public.update_updated_at_column();

-- academic.schools
CREATE OR REPLACE TRIGGER set_updated_at
    BEFORE UPDATE ON academic.schools
    FOR EACH ROW EXECUTE FUNCTION public.update_updated_at_column();

-- academic.school_settings (plan 039)
CREATE OR REPLACE TRIGGER set_updated_at
    BEFORE UPDATE ON academic.school_settings
    FOR EACH ROW EXECUTE FUNCTION public.update_updated_at_column();

-- academic.academic_units
CREATE OR REPLACE TRIGGER set_updated_at
    BEFORE UPDATE ON academic.academic_units
    FOR EACH ROW EXECUTE FUNCTION public.update_updated_at_column();

CREATE OR REPLACE TRIGGER trigger_prevent_academic_unit_cycles
    BEFORE INSERT OR UPDATE OF parent_unit_id ON academic.academic_units
    FOR EACH ROW EXECUTE FUNCTION public.prevent_academic_unit_cycles();

-- academic.memberships
CREATE OR REPLACE TRIGGER set_updated_at
    BEFORE UPDATE ON academic.memberships
    FOR EACH ROW EXECUTE FUNCTION public.update_updated_at_column();

-- academic.subjects
CREATE OR REPLACE TRIGGER set_updated_at
    BEFORE UPDATE ON academic.subjects
    FOR EACH ROW EXECUTE FUNCTION public.update_updated_at_column();

-- academic.subject_offerings (sesiones de materia; enrollments no tiene
-- updated_at, solo enrolled_at, por eso no lleva trigger).
CREATE OR REPLACE TRIGGER set_updated_at
    BEFORE UPDATE ON academic.subject_offerings
    FOR EACH ROW EXECUTE FUNCTION public.update_updated_at_column();

-- academic.guardian_relations
CREATE OR REPLACE TRIGGER set_updated_at
    BEFORE UPDATE ON academic.guardian_relations
    FOR EACH ROW EXECUTE FUNCTION public.update_updated_at_column();

-- academic.school_invitations
CREATE OR REPLACE TRIGGER set_updated_at
    BEFORE UPDATE ON academic.school_invitations
    FOR EACH ROW EXECUTE FUNCTION public.update_updated_at_column();

-- academic.school_join_requests
CREATE OR REPLACE TRIGGER set_updated_at
    BEFORE UPDATE ON academic.school_join_requests
    FOR EACH ROW EXECUTE FUNCTION public.update_updated_at_column();

-- academic.invitation_types (MP-08)
CREATE OR REPLACE TRIGGER set_updated_at
    BEFORE UPDATE ON academic.invitation_types
    FOR EACH ROW EXECUTE FUNCTION public.update_updated_at_column();

-- academic.school_invitation_roles (MP-08)
CREATE OR REPLACE TRIGGER set_updated_at
    BEFORE UPDATE ON academic.school_invitation_roles
    FOR EACH ROW EXECUTE FUNCTION public.update_updated_at_column();

-- academic.school_guardian_policy
CREATE OR REPLACE TRIGGER set_updated_at
    BEFORE UPDATE ON academic.school_guardian_policy
    FOR EACH ROW EXECUTE FUNCTION public.update_updated_at_column();

-- academic.concept_types
CREATE OR REPLACE TRIGGER set_updated_at
    BEFORE UPDATE ON academic.concept_types
    FOR EACH ROW EXECUTE FUNCTION public.update_updated_at_column();

-- academic.concept_definitions
CREATE OR REPLACE TRIGGER set_updated_at
    BEFORE UPDATE ON academic.concept_definitions
    FOR EACH ROW EXECUTE FUNCTION public.update_updated_at_column();

-- academic.school_concepts
CREATE OR REPLACE TRIGGER set_updated_at
    BEFORE UPDATE ON academic.school_concepts
    FOR EACH ROW EXECUTE FUNCTION public.update_updated_at_column();

-- academic.academic_periods
CREATE OR REPLACE TRIGGER set_updated_at
    BEFORE UPDATE ON academic.academic_periods
    FOR EACH ROW EXECUTE FUNCTION public.update_updated_at_column();

-- academic.grades
CREATE OR REPLACE TRIGGER set_updated_at
    BEFORE UPDATE ON academic.grades
    FOR EACH ROW EXECUTE FUNCTION public.update_updated_at_column();

-- academic.grade_item (N4 / ADR 0020). grade_history no tiene updated_at (es
-- append-only: changed_at lo fija el insert), por eso no lleva trigger.
CREATE OR REPLACE TRIGGER set_updated_at
    BEFORE UPDATE ON academic.grade_item
    FOR EACH ROW EXECUTE FUNCTION public.update_updated_at_column();

-- academic.announcements
CREATE OR REPLACE TRIGGER set_updated_at
    BEFORE UPDATE ON academic.announcements
    FOR EACH ROW EXECUTE FUNCTION public.update_updated_at_column();

-- content.materials
CREATE OR REPLACE TRIGGER set_updated_at
    BEFORE UPDATE ON content.materials
    FOR EACH ROW EXECUTE FUNCTION public.update_updated_at_column();

-- content.books y content.book_sections (material_section solo tiene created_at)
CREATE OR REPLACE TRIGGER set_updated_at
    BEFORE UPDATE ON content.books
    FOR EACH ROW EXECUTE FUNCTION public.update_updated_at_column();

CREATE OR REPLACE TRIGGER set_updated_at
    BEFORE UPDATE ON content.book_sections
    FOR EACH ROW EXECUTE FUNCTION public.update_updated_at_column();

-- content.material_assignment
CREATE OR REPLACE TRIGGER set_updated_at
    BEFORE UPDATE ON content.material_assignment
    FOR EACH ROW EXECUTE FUNCTION public.update_updated_at_column();

-- content.material_pipeline_job (plan 043)
CREATE OR REPLACE TRIGGER set_updated_at
    BEFORE UPDATE ON content.material_pipeline_job
    FOR EACH ROW EXECUTE FUNCTION public.update_updated_at_column();

-- content.material_pipeline_chunk (plan 043; material_pipeline_candidate solo
-- tiene created_at, por eso no lleva trigger set_updated_at).
CREATE OR REPLACE TRIGGER set_updated_at
    BEFORE UPDATE ON content.material_pipeline_chunk
    FOR EACH ROW EXECUTE FUNCTION public.update_updated_at_column();

-- assessment.assessment
CREATE OR REPLACE TRIGGER set_updated_at
    BEFORE UPDATE ON assessment.assessment
    FOR EACH ROW EXECUTE FUNCTION public.update_updated_at_column();

-- assessment.question
CREATE OR REPLACE TRIGGER set_updated_at
    BEFORE UPDATE ON assessment.question
    FOR EACH ROW EXECUTE FUNCTION public.update_updated_at_column();

-- assessment.question_option
CREATE OR REPLACE TRIGGER set_updated_at
    BEFORE UPDATE ON assessment.question_option
    FOR EACH ROW EXECUTE FUNCTION public.update_updated_at_column();

-- assessment.assessment_assignment
CREATE OR REPLACE TRIGGER set_updated_at
    BEFORE UPDATE ON assessment.assessment_assignment
    FOR EACH ROW EXECUTE FUNCTION public.update_updated_at_column();

-- assessment.assessment_attempt
CREATE OR REPLACE TRIGGER set_updated_at
    BEFORE UPDATE ON assessment.assessment_attempt
    FOR EACH ROW EXECUTE FUNCTION public.update_updated_at_column();

-- assessment.assessment_attempt_answer
CREATE OR REPLACE TRIGGER set_updated_at
    BEFORE UPDATE ON assessment.assessment_attempt_answer
    FOR EACH ROW EXECUTE FUNCTION public.update_updated_at_column();

-- assessment.attempt_review
CREATE OR REPLACE TRIGGER set_updated_at
    BEFORE UPDATE ON assessment.attempt_review
    FOR EACH ROW EXECUTE FUNCTION public.update_updated_at_column();

-- assessment.ai_failure (MVP-IA HU-IA.6, ADR 0050: el rescate de lo fallado)
CREATE OR REPLACE TRIGGER set_updated_at
    BEFORE UPDATE ON assessment.ai_failure
    FOR EACH ROW EXECUTE FUNCTION public.update_updated_at_column();

-- assessment.practice_session (plan 035; practice_session_answer no tiene
-- updated_at, solo answered_at, por eso no lleva trigger).
CREATE OR REPLACE TRIGGER set_updated_at
    BEFORE UPDATE ON assessment.practice_session
    FOR EACH ROW EXECUTE FUNCTION public.update_updated_at_column();

-- assessment.user_question_stat (plan 035)
CREATE OR REPLACE TRIGGER set_updated_at
    BEFORE UPDATE ON assessment.user_question_stat
    FOR EACH ROW EXECUTE FUNCTION public.update_updated_at_column();

-- ui_config.screen_templates
CREATE OR REPLACE TRIGGER update_screen_templates_updated_at
    BEFORE UPDATE ON ui_config.screen_templates
    FOR EACH ROW EXECUTE FUNCTION public.update_updated_at_column();

-- ui_config.screen_instances
CREATE OR REPLACE TRIGGER update_screen_instances_updated_at
    BEFORE UPDATE ON ui_config.screen_instances
    FOR EACH ROW EXECUTE FUNCTION public.update_updated_at_column();

-- ui_config.resource_screens
CREATE OR REPLACE TRIGGER update_resource_screens_updated_at
    BEFORE UPDATE ON ui_config.resource_screens
    FOR EACH ROW EXECUTE FUNCTION public.update_updated_at_column();

-- ui_config.screen_user_preferences
CREATE OR REPLACE TRIGGER update_screen_user_prefs_updated_at
    BEFORE UPDATE ON ui_config.screen_user_preferences
    FOR EACH ROW EXECUTE FUNCTION public.update_updated_at_column();

-- ============================================================
-- Views
-- ============================================================

CREATE OR REPLACE VIEW academic.v_academic_unit_tree AS
WITH RECURSIVE unit_hierarchy AS (
    SELECT id, parent_unit_id, school_id, name, code, type, level, academic_year,
           1 AS depth, ARRAY[id] AS path, name::text AS full_path
    FROM academic.academic_units
    WHERE parent_unit_id IS NULL AND deleted_at IS NULL
    UNION ALL
    SELECT au.id, au.parent_unit_id, au.school_id, au.name, au.code, au.type, au.level, au.academic_year,
           uh.depth + 1, uh.path || au.id, uh.full_path || ' > ' || au.name::text
    FROM academic.academic_units au
    JOIN unit_hierarchy uh ON au.parent_unit_id = uh.id
    WHERE au.deleted_at IS NULL
)
SELECT uh.*, s.name AS school_name, s.code AS school_code
FROM unit_hierarchy uh
LEFT JOIN academic.schools s ON uh.school_id = s.id
ORDER BY uh.school_id, uh.path;

-- ============================================================
-- IAM permissions redesign (P1-1)
--
-- P4-1 (plan B): se eliminaron las funciones iam.get_user_permissions(),
-- iam.get_user_resources() y iam.user_has_permission(). Estaban basadas
-- en la tabla legacy iam.role_permissions (enumeración 1:1 rol×permiso)
-- que ya no existe. El modelo nuevo de permisos vive en iam.role_grants
-- (patterns wildcard) e iam.user_grants. La lógica de resolución del
-- permiso efectivo se computa en backend (edugo-shared/auth.PermissionMatches)
-- y no en SQL. Ningún consumer en Go llamaba estas funciones.
-- Functions iam.permission_matches() e iam.scope_covers(),
-- CHECK constraints regex sobre iam.role_grants/iam.user_grants.
-- ============================================================

CREATE OR REPLACE FUNCTION iam.permission_matches(pattern TEXT, request TEXT)
RETURNS BOOLEAN
LANGUAGE plpgsql IMMUTABLE PARALLEL SAFE AS $$
DECLARE
    pos     INT;
    head    TEXT;
    tail    TEXT;
    middle  TEXT;
    suffix  TEXT;
BEGIN
    -- Wildcard global
    IF pattern = '*' THEN RETURN TRUE; END IF;

    -- Match exacto
    IF pattern = request THEN RETURN TRUE; END IF;

    -- Glob prefix: 'academic.*' matches 'academic' OR 'academic.<anything>'
    IF right(pattern, 2) = '.*' THEN
        RETURN request = left(pattern, length(pattern)-2)
            OR request LIKE left(pattern, length(pattern)-1) || '%';
    END IF;

    -- Wildcard leading: '*.suffix' matches '<algo>.suffix' (sin importar profundidad).
    IF left(pattern, 2) = '*.' THEN
        suffix := substr(pattern, 2); -- ej ".create"
        RETURN length(request) > length(suffix)
           AND right(request, length(suffix)) = suffix;
    END IF;

    -- Wildcard medio: 'prefix.*.suffix' matches 'prefix.<algo>.suffix'
    -- con uno o más segmentos intermedios.
    pos := position('.*.' IN pattern);
    IF pos > 1 THEN
        head := left(pattern, pos);           -- 'prefix.'
        tail := substr(pattern, pos + 2);     -- '.suffix'
        IF position('*' IN head) > 0 OR position('*' IN tail) > 0 THEN
            RETURN FALSE;
        END IF;
        IF left(request, length(head)) <> head
           OR right(request, length(tail)) <> tail THEN
            RETURN FALSE;
        END IF;
        middle := substr(request, length(head) + 1,
                         length(request) - length(head) - length(tail));
        RETURN length(middle) > 0
           AND left(middle, 1) <> '.'
           AND right(middle, 1) <> '.';
    END IF;

    RETURN FALSE;
END;
$$;

CREATE OR REPLACE FUNCTION iam.scope_covers(pattern TEXT, request TEXT)
RETURNS BOOLEAN
LANGUAGE plpgsql IMMUTABLE PARALLEL SAFE AS $$
DECLARE
    p_segs TEXT[];
    r_segs TEXT[];
    i INT;
BEGIN
    IF pattern = '*' THEN RETURN TRUE; END IF;
    IF request = '*' THEN RETURN FALSE; END IF;

    p_segs := string_to_array(pattern, '/');
    r_segs := string_to_array(request, '/');

    IF array_length(p_segs, 1) > array_length(r_segs, 1) THEN
        RETURN FALSE;
    END IF;

    FOR i IN 1..array_length(p_segs, 1) LOOP
        IF p_segs[i] = r_segs[i] THEN CONTINUE; END IF;
        IF split_part(p_segs[i], ':', 2) = '*'
           AND split_part(p_segs[i], ':', 1) = split_part(r_segs[i], ':', 1)
        THEN CONTINUE; END IF;
        RETURN FALSE;
    END LOOP;

    RETURN TRUE;
END;
$$;

-- CHECK constraints on iam.role_grants
-- P1-2: regex acepta ambos formatos: legacy (recurso:accion[:own]) y
-- path-based (recurso.accion[.*][:own]). Mirror desde role_permissions
-- usa nombres legacy con `:`.
-- {0,3}: el path llega a 4 segmentos (p.ej.
-- academic.join_request_approvals.unit.student — SELLO × TIPO); alinea con
-- enum.PathPermissionRegex del shared (que ya permite hasta 4 segmentos).
DO $$ BEGIN
    ALTER TABLE iam.role_grants
        ADD CONSTRAINT role_grants_pattern_format
        CHECK (pattern ~ '^(\*|[a-z_]+(\.[a-z_]+){0,3}(\.\*)?|\*\.[a-z_]+|[a-z_]+\.\*\.[a-z_]+|[a-z_]+(:[a-z_]+){0,1})(:own)?$');
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;

DO $$ BEGIN
    ALTER TABLE iam.role_grants
        ADD CONSTRAINT role_grants_effect_format
        CHECK (effect IN ('allow','deny'));
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;

-- CHECK constraints on iam.user_grants
-- (ADR 0024 DEC-4: el CHECK user_grants_scope_format se eliminó junto con la
-- columna scope_pattern decorativa; el motor de auth nunca la evaluaba.)
-- {0,3}: ver nota en role_grants_pattern_format (path de hasta 4 segmentos,
-- alineado con enum.PathPermissionRegex del shared).
DO $$ BEGIN
    ALTER TABLE iam.user_grants
        ADD CONSTRAINT user_grants_permission_format
        CHECK (permission_pattern ~ '^(\*|[a-z_]+(\.[a-z_]+){0,3}(\.\*)?|\*\.[a-z_]+|[a-z_]+\.\*\.[a-z_]+|[a-z_]+(:[a-z_]+){0,1})(:own)?$');
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;

DO $$ BEGIN
    ALTER TABLE iam.user_grants
        ADD CONSTRAINT user_grants_effect_format
        CHECK (effect IN ('allow','deny'));
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;

CREATE INDEX IF NOT EXISTS idx_user_grants_user_active
    ON iam.user_grants (user_id, effect, expires_at);

-- ADR-6 (herencia de roles): FK self-referencial nullable de
-- iam.roles.parent_role_id → iam.roles(id). GORM no la emite para una
-- columna UUID sin campo de asociación (mismo caso que resources.parent_id),
-- así que se declara aquí. ON DELETE SET NULL: borrar un canónico no
-- rompe sus alias (quedan sin parent). Idempotente.
DO $$ BEGIN
    ALTER TABLE iam.roles
        ADD CONSTRAINT fk_roles_parent
        FOREIGN KEY (parent_role_id) REFERENCES iam.roles(id) ON DELETE SET NULL;
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;

-- ============================================================
-- Partial Indexes (WHERE clauses that GORM tags cannot express)
-- ============================================================

-- auth
CREATE INDEX IF NOT EXISTS idx_users_active
    ON auth.users (is_active) WHERE is_active = true;

CREATE INDEX IF NOT EXISTS idx_service_clients_active
    ON auth.service_clients (client_id) WHERE is_active = true;

-- auth.login_attempts se retira (plan 053 T5.1): ninguna pieza la leía ni la
-- escribía. AutoMigrate no borra tablas, así que una BD ya migrada la conserva
-- hasta este DROP explícito (con ella se van sus índices, incluido el parcial
-- idx_login_attempts_rate_limit que vivía aquí).
DROP TABLE IF EXISTS auth.login_attempts;

-- auth.refresh_tokens y las columnas password_hash y token_version de
-- auth.users se retiran (plan 053 T6.2): el login y el refresh los hace
-- identity-core y el token de usuario es solo ES256. AutoMigrate no borra
-- tablas ni columnas, así que una BD ya migrada las conserva hasta estos DROP
-- explícitos (con la tabla se va su índice parcial
-- idx_refresh_tokens_revoked_at, que vivía aquí). Son idempotentes.
DROP TABLE IF EXISTS auth.refresh_tokens;
ALTER TABLE auth.users DROP COLUMN IF EXISTS password_hash;
ALTER TABLE auth.users DROP COLUMN IF EXISTS token_version;

-- AR-06.4: el autor de un tema y de una evaluación es la persona. Idempotentes.
ALTER TABLE content.materials DROP COLUMN IF EXISTS uploaded_by_membership_id;
ALTER TABLE assessment.assessment DROP COLUMN IF EXISTS created_by_membership_id;

-- AR-06.7: una sola nota de corte, pass_threshold (R-220). Con cada columna se va lo suyo:
-- assessment_passing_score_check y el índice único assessment_mongo_unique.
ALTER TABLE assessment.assessment DROP COLUMN IF EXISTS passing_score;
ALTER TABLE assessment.assessment DROP COLUMN IF EXISTS mongo_document_id;

-- iam
CREATE INDEX IF NOT EXISTS idx_user_roles_active
    ON iam.user_roles (user_id, school_id) WHERE is_active = true AND expires_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_user_roles_expires
    ON iam.user_roles (expires_at) WHERE expires_at IS NOT NULL;

CREATE UNIQUE INDEX IF NOT EXISTS idx_user_roles_user_active_covering
    ON iam.user_roles (user_id, school_id, academic_unit_id, role_id) WHERE is_active = true;

-- academic
-- MP-08 F3: reexpresado de (academic_unit_id, role) a (academic_unit_id,
-- invitation_type_id) tras el swap role->invitation_type_id.
CREATE INDEX IF NOT EXISTS idx_memberships_unit_invitation_type_active
    ON academic.memberships (academic_unit_id, invitation_type_id) WHERE status = 'active';

CREATE UNIQUE INDEX IF NOT EXISTS idx_academic_periods_active
    ON academic.academic_periods (school_id, academic_unit_id) WHERE is_active = true;

CREATE INDEX IF NOT EXISTS idx_concept_types_active
    ON academic.concept_types (is_active) WHERE is_active = true;

-- Una sola solicitud de ingreso pendiente por (usuario, colegio, unidad).
CREATE UNIQUE INDEX IF NOT EXISTS idx_join_requests_pending_unique
    ON academic.school_join_requests (user_id, school_id, academic_unit_id) WHERE status = 'pending';

-- Un solo componente auto_scored por (alumno, materia, periodo, intento de origen):
-- previene duplicar el grade_item derivado del mismo intento (N4 / ADR 0020). Los
-- componentes manuales (source_attempt_id NULL) quedan fuera del indice parcial.
CREATE UNIQUE INDEX IF NOT EXISTS uq_grade_item_attempt
    ON academic.grade_item (membership_id, subject_id, period_id, source_attempt_id) WHERE source_attempt_id IS NOT NULL;

-- school_guardian_policy: un solo default por escuela (academic_unit_id NULL) y
-- una sola override por (escuela, unidad). Postgres trata NULL como distinto en
-- únicos → se necesitan dos índices parciales en lugar del único inline.
CREATE UNIQUE INDEX IF NOT EXISTS idx_school_guardian_policy_default_unique
    ON academic.school_guardian_policy (school_id) WHERE academic_unit_id IS NULL;
CREATE UNIQUE INDEX IF NOT EXISTS idx_school_guardian_policy_unit_unique
    ON academic.school_guardian_policy (school_id, academic_unit_id) WHERE academic_unit_id IS NOT NULL;

-- content
CREATE INDEX IF NOT EXISTS idx_materials_status_active
    ON content.materials (status) WHERE deleted_at IS NULL;

-- assessment (N4 / ADR 0019: llaveado al modelo de sesion)
CREATE INDEX IF NOT EXISTS idx_attempt_completed
    ON assessment.assessment_attempt (assessment_id, percentage) WHERE status = 'completed';

CREATE INDEX IF NOT EXISTS idx_attempt_pending_review
    ON assessment.assessment_attempt (assessment_id) WHERE status = 'pending_review';

-- Un solo intento ACTIVO por (evaluacion, alumno): soporta "reusar intento
-- in_progress". Reemplaza los indices viejos por student_id/academic_unit_id
-- (modelo global muerto) que ya no existen.
CREATE UNIQUE INDEX IF NOT EXISTS idx_attempt_active_unique
    ON assessment.assessment_attempt (assessment_id, student_membership_id) WHERE status = 'in_progress';

-- evaluacion activa (soft delete)
CREATE INDEX IF NOT EXISTS idx_assessment_active
    ON assessment.assessment (id) WHERE deleted_at IS NULL;

-- ui_config
CREATE INDEX IF NOT EXISTS idx_screen_templates_active
    ON ui_config.screen_templates (is_active) WHERE is_active = true;

CREATE INDEX IF NOT EXISTS idx_screen_instances_active
    ON ui_config.screen_instances (is_active) WHERE is_active = true;

CREATE INDEX IF NOT EXISTS idx_screen_instances_handler_key
    ON ui_config.screen_instances (handler_key) WHERE handler_key IS NOT NULL;

-- audit
CREATE INDEX IF NOT EXISTS idx_audit_events_severity
    ON audit.events (severity, created_at DESC) WHERE severity != 'info';

-- notifications
CREATE INDEX IF NOT EXISTS idx_notif_user_unread
    ON notifications.notifications (user_id, created_at DESC) WHERE is_read = FALSE;

CREATE INDEX IF NOT EXISTS idx_device_tokens_user_active
    ON notifications.device_tokens (user_id) WHERE revoked_at IS NULL;
