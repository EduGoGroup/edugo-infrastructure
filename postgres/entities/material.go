package entities

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Material representa la tabla 'content.materials' en PostgreSQL
// (N4 / ADR 0019, rediseño F2 plan 018: maestro-detalle).
//
// F2 (plan 018): el material pasa a ser el TEMA (maestro). Los datos de
// archivo (file_url/file_type/file_size_bytes) BAJAN al hijo content.material_file
// (N archivos por tema, DEC-3). Se gana `summary` (markdown a mano del docente,
// DEC-2: el resumen manual del docente, no un artefacto generado).
// El `status` se queda en el tema (DEC-4): informativo, NO gatea abrir/descargar. Sus
// valores los valida learning; la base no lleva CHECK (AR-06.4).
//
// Cambio vs N4:
//   - subject_id (→academic.subjects SET NULL, nullable): tema general de la
//     escuela o atado a asignatura; la guia de una evaluacion valida subject en
//     la capa de aplicacion (decision F1).
//   - uploaded_by_user_id (→auth.users RESTRICT): el autor es la persona, dentro de
//     su escuela, no su membresía en un aula (ADR 0056 §5, AR-06.4).
//
// Se conservan school_id (NOT NULL, CASCADE), academic_unit_id (nullable, SET NULL),
// title/description/status/is_public/processing_*, deleted_at. FKs cross-schema
// (school_id, subject_id, academic_unit_id, uploaded_by_user_id) y el indice
// parcial idx_materials_status_active (WHERE deleted_at IS NULL) en post_gorm.sql.
type Material struct {
	ID                    uuid.UUID      `db:"id" gorm:"type:uuid;primaryKey;default:gen_random_uuid()" validate:"required,uuid"`
	SchoolID              uuid.UUID      `db:"school_id" gorm:"type:uuid;index;not null;constraint:materials_school_fkey,OnDelete:CASCADE" validate:"required,uuid"`
	UploadedByUserID      uuid.UUID      `db:"uploaded_by_user_id" gorm:"type:uuid;index;not null;constraint:materials_uploaded_by_fkey,OnDelete:RESTRICT" validate:"required,uuid"`
	SubjectID             *uuid.UUID     `db:"subject_id" gorm:"type:uuid;index;constraint:materials_subject_fkey,OnDelete:SET NULL" validate:"omitempty,uuid"`
	AcademicUnitID        *uuid.UUID     `db:"academic_unit_id" gorm:"type:uuid;index;constraint:materials_unit_fkey,OnDelete:SET NULL" validate:"omitempty,uuid"`
	Title                 string         `db:"title" gorm:"not null;size:255" validate:"required,min=2,max=255"`
	Description           *string        `db:"description" gorm:"default:null" validate:"omitempty"`
	Summary               *string        `db:"summary" gorm:"type:text;default:null" validate:"omitempty"`
	Status                string         `db:"status" gorm:"not null;type:varchar(50);index;default:'draft'" validate:"required,oneof=draft uploaded processing ready failed"`
	ProcessingStartedAt   *time.Time     `db:"processing_started_at" gorm:"default:null"`
	ProcessingCompletedAt *time.Time     `db:"processing_completed_at" gorm:"default:null"`
	IsPublic              bool           `db:"is_public" gorm:"not null;default:false"`
	CreatedAt             time.Time      `db:"created_at" gorm:"not null;autoCreateTime" validate:"-"`
	UpdatedAt             time.Time      `db:"updated_at" gorm:"not null;autoUpdateTime" validate:"-"`
	DeletedAt             gorm.DeletedAt `db:"deleted_at" gorm:"index" validate:"-"`
}

// TableName retorna el nombre de la tabla en PostgreSQL
func (Material) TableName() string {
	return "content.materials"
}
