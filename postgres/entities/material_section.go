package entities

import (
	"time"

	"github.com/google/uuid"
)

// MaterialSection representa la tabla N:N 'content.material_section': las secciones de libro
// que usa un tema, y su orden (ADR 0056 §2). La clave primaria de dos columnas impide repetir
// una sección en el mismo tema.
//
// La clave hacia la sección es RESTRICT: una sección que usa un tema no se borra, y su libro
// tampoco, porque el borrado en cascada del libro se corta ahí.
type MaterialSection struct {
	MaterialID uuid.UUID `db:"material_id" gorm:"type:uuid;primaryKey;constraint:material_section_material_fkey,OnDelete:CASCADE" validate:"required,uuid"`
	SectionID  uuid.UUID `db:"section_id" gorm:"type:uuid;primaryKey;index;constraint:material_section_section_fkey,OnDelete:RESTRICT" validate:"required,uuid"`
	SortOrder  int       `db:"sort_order" gorm:"type:integer;not null;default:0"`
	CreatedAt  time.Time `db:"created_at" gorm:"not null;autoCreateTime" validate:"-"`
}

// TableName retorna el nombre de la tabla en PostgreSQL
func (MaterialSection) TableName() string {
	return "content.material_section"
}
