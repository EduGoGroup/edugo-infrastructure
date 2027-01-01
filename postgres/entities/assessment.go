package entities

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Assessment representa la tabla 'assessment.assessment' en PostgreSQL.
// Esta entity es el reflejo exacto del schema de BD (N4 / ADR 0019).
//
// Evaluacion como artefacto autoral, reutilizable:
//   - created_by_user_id (→auth.users): el autor es la persona, dentro de su escuela, no
//     su membresia en un aula (ADR 0056 §5, AR-06.4)
//   - subject/grade texto → subject_id FK (→academic.subjects, catalogo de escuela; ADR 0016)
//   - school_id pasa a NOT NULL (tenant del JWT)
//
// FKs cross-schema (school_id, created_by_user_id, subject_id) se
// materializan en migrations/sql/post_gorm.sql (GORM no crea FK desde el tag
// `constraint:` sin campo de relacion).
// Los valores de source_type, status y purpose los fija o valida learning: la base no
// lleva CHECK (AR-06.4).
// ShowCorrectAnswers se guarda tal cual, también un false. Su valor por defecto en la base, true, lo
// pone post_gorm.sql: en la etiqueta, GORM lo escribiría en lugar del false (AR-06.7c).
type Assessment struct {
	ID              uuid.UUID `db:"id" gorm:"type:uuid;primaryKey;default:gen_random_uuid()" validate:"required,uuid"`
	SchoolID        uuid.UUID `db:"school_id" gorm:"type:uuid;not null;index;constraint:assessment_school_fkey,OnDelete:CASCADE" validate:"required,uuid"`
	CreatedByUserID uuid.UUID `db:"created_by_user_id" gorm:"type:uuid;not null;index;constraint:assessment_created_by_fkey,OnDelete:RESTRICT" validate:"required,uuid"`
	SubjectID       uuid.UUID `db:"subject_id" gorm:"type:uuid;not null;index;constraint:assessment_subject_fkey,OnDelete:RESTRICT" validate:"required,uuid"`
	Title           string    `db:"title" gorm:"not null;size:255" validate:"required,min=1,max=255"`
	Description     *string   `db:"description" gorm:"default:null" validate:"omitempty"`
	SourceType      string    `db:"source_type" gorm:"not null;type:varchar(20);default:'manual'" validate:"required,oneof=manual ai_generated imported"`
	Status          string    `db:"status" gorm:"not null;type:varchar(20);default:'draft';index" validate:"required,oneof=draft published archived"`
	// Purpose declara el proposito de la evaluacion (plan 035 D-035.1): 'practice'
	// (solo runtime de practica, ilimitado, sin nota), 'exam' (runtime de examen
	// con max_attempts + pass_threshold, nota al expediente) o 'both' (conviven
	// ambos puntos de entrada; el modo efectivo se DERIVA del punto de entrada, no
	// se persiste en el intento). Reemplaza al viejo 'kind' (D-035.2: seed = verdad,
	// sin columnas muertas).
	Purpose        string `db:"purpose" gorm:"not null;type:varchar(20);default:'exam'" validate:"required,oneof=practice exam both"`
	QuestionsCount int    `db:"questions_count" gorm:"not null;default:0"`
	// PassThreshold es la nota de corte, en % (R-220): decide si aprueba y si puede
	// repetir. Sin valor por defecto: la pone learning, y vale de 1 a 100 (AR-06.7).
	PassThreshold    int  `db:"pass_threshold" gorm:"not null" validate:"min=1,max=100"`
	MaxAttempts      *int `db:"max_attempts" gorm:"default:null" validate:"omitempty"`
	TimeLimitMinutes *int `db:"time_limit_minutes" gorm:"default:null" validate:"omitempty"`
	IsTimed          bool `db:"is_timed" gorm:"not null;default:false"`
	// IsPublic marca la evaluacion como disponible en el catalogo (plan 032 B2a).
	// Distingue disponibilidad/catalogo vs distribucion por grupos (subject_offering).
	IsPublic           bool       `db:"is_public" gorm:"not null;default:false"`
	ShuffleQuestions   bool       `db:"shuffle_questions" gorm:"not null;default:false"`
	ShowCorrectAnswers bool       `db:"show_correct_answers" gorm:"not null"`
	AvailableFrom      *time.Time `db:"available_from" gorm:"default:null"`
	AvailableUntil     *time.Time `db:"available_until" gorm:"default:null"`
	CreatedAt          time.Time  `db:"created_at" gorm:"not null;autoCreateTime" validate:"-"`
	UpdatedAt          time.Time  `db:"updated_at" gorm:"not null;autoUpdateTime" validate:"-"`
	// NOTE: indice parcial idx_assessment_active (WHERE deleted_at IS NULL) en post_gorm.sql
	DeletedAt gorm.DeletedAt `db:"deleted_at" gorm:"index" validate:"-"`
}

// TableName retorna el nombre de la tabla en PostgreSQL
func (Assessment) TableName() string {
	return "assessment.assessment"
}
