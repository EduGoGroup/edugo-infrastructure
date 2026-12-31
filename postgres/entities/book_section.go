package entities

import (
	"time"

	"github.com/google/uuid"
)

// BookSection representa la tabla 'content.book_sections': un tramo de páginas de un libro,
// con nombre y autor (ADR 0056 §1.1). Que las páginas sean válidas lo mira la API (AR-06.12): la base
// no lleva CHECK. Las claves foráneas y el disparador de updated_at están en post_gorm.sql.
type BookSection struct {
	ID              uuid.UUID `db:"id" gorm:"type:uuid;primaryKey;default:gen_random_uuid()" validate:"required,uuid"`
	BookID          uuid.UUID `db:"book_id" gorm:"type:uuid;index;not null;constraint:book_sections_book_fkey,OnDelete:CASCADE" validate:"required,uuid"`
	Name            string    `db:"name" gorm:"type:varchar(255);not null" validate:"required,max=255"`
	PageFrom        int       `db:"page_from" gorm:"type:integer;not null"`
	PageTo          int       `db:"page_to" gorm:"type:integer;not null"`
	CreatedByUserID uuid.UUID `db:"created_by_user_id" gorm:"type:uuid;not null;constraint:book_sections_created_by_fkey,OnDelete:RESTRICT" validate:"required,uuid"`
	CreatedAt       time.Time `db:"created_at" gorm:"not null;autoCreateTime" validate:"-"`
	UpdatedAt       time.Time `db:"updated_at" gorm:"not null;autoUpdateTime" validate:"-"`
}

// TableName retorna el nombre de la tabla en PostgreSQL
func (BookSection) TableName() string {
	return "content.book_sections"
}
