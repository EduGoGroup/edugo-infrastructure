package entities

import (
	"time"

	"github.com/google/uuid"
)

// Book representa la tabla 'content.books': un PDF que se sube una vez y del que salen
// secciones (ADR 0056 §1). Es de una escuela y de la persona que lo subió.
//
// upload_status es `pending` o `confirmed`, y lo valida la API (AR-06.11): la base no lleva CHECK.
// file_name y file_size_bytes son nulos hasta que se pide la subida, y page_count, hasta
// que alguien lo sabe. Las claves foráneas y el disparador de updated_at están en post_gorm.sql.
type Book struct {
	ID               uuid.UUID `db:"id" gorm:"type:uuid;primaryKey;default:gen_random_uuid()" validate:"required,uuid"`
	SchoolID         uuid.UUID `db:"school_id" gorm:"type:uuid;index;not null;constraint:books_school_fkey,OnDelete:CASCADE" validate:"required,uuid"`
	UploadedByUserID uuid.UUID `db:"uploaded_by_user_id" gorm:"type:uuid;index;not null;constraint:books_uploaded_by_fkey,OnDelete:RESTRICT" validate:"required,uuid"`
	Title            string    `db:"title" gorm:"type:varchar(255);not null" validate:"required,max=255"`
	FileName         *string   `db:"file_name" gorm:"type:text"`
	ObjectKey        string    `db:"object_key" gorm:"type:text;not null" validate:"required"`
	FileSizeBytes    *int64    `db:"file_size_bytes"`
	PageCount        *int      `db:"page_count" gorm:"type:integer"`
	IsShared         bool      `db:"is_shared" gorm:"not null;default:false"`
	UploadStatus     string    `db:"upload_status" gorm:"type:varchar(20);not null;default:'pending'"`
	CreatedAt        time.Time `db:"created_at" gorm:"not null;autoCreateTime" validate:"-"`
	UpdatedAt        time.Time `db:"updated_at" gorm:"not null;autoUpdateTime" validate:"-"`
}

// TableName retorna el nombre de la tabla en PostgreSQL
func (Book) TableName() string {
	return "content.books"
}
