package next

import (
	"fmt"
	"time"

	"github.com/EduGoGroup/edugo-infrastructure/postgres/entities"
	"github.com/google/uuid"
)

// Los permisos de los libros y de sus secciones (AR-06.10, ADR 0056 §1). Se siembran antes que
// sus rutas: las traen la AR-06.11, la AR-06.11b y la AR-06.12. Sobre qué libro o qué sección, lo
// dice la regla de autoría de learning.
const (
	PermBooksRead     = "content.books.read"
	PermBooksCreate   = "content.books.create"
	PermBooksUpdate   = "content.books.update"
	PermBooksDelete   = "content.books.delete"
	PermBooksDownload = "content.books.download"
	PermBooksShare    = "content.books.share"

	PermBookSectionsRead   = "content.book_sections.read"
	PermBookSectionsCreate = "content.book_sections.create"
	PermBookSectionsUpdate = "content.book_sections.update"
	PermBookSectionsDelete = "content.book_sections.delete"

	ResourceBooksKey        = "books"
	ResourceBookSectionsKey = "book_sections"
)

// appendBooksContract suma los dos recursos, bajo «Contenido» y fuera del menú porque aún no
// tienen pantalla (la entrada la pone la AR-06.31), y sus diez permisos con su grant al docente.
// Va el último, para no mover el id de ningún otro grant.
func appendBooksContract(c *Contract) {
	for _, r := range []struct{ id, key, displayName, description string }{
		{ResourceBooksID, ResourceBooksKey, "Libros", "Libros en PDF que suben los docentes"},
		{ResourceBookSectionsID, ResourceBookSectionsKey, "Secciones de libros", "Tramos de páginas de un libro"},
	} {
		c.Resources = append(c.Resources, entities.Resource{
			ID: id(r.id), Key: r.key, DisplayName: r.displayName,
			Description: ptr(r.description), Icon: ptr(iconContent),
			ParentID:  ptr(id(ResourceContentID)),
			SortOrder: 99, IsMenuVisible: false, Scope: "unit", IsActive: true,
		})
	}
	for _, p := range []struct{ id, resourceID, name, displayName, action string }{
		{PermBooksReadID, ResourceBooksID, PermBooksRead, "Ver libros", "read"},
		{PermBooksCreateID, ResourceBooksID, PermBooksCreate, "Subir libros", "create"},
		{PermBooksUpdateID, ResourceBooksID, PermBooksUpdate, "Editar libros", "update"},
		{PermBooksDeleteID, ResourceBooksID, PermBooksDelete, "Eliminar libros", "delete"},
		{PermBooksDownloadID, ResourceBooksID, PermBooksDownload, "Descargar libros", "download"},
		{PermBooksShareID, ResourceBooksID, PermBooksShare, "Compartir libros", "share"},
		{PermBookSectionsReadID, ResourceBookSectionsID, PermBookSectionsRead, "Ver secciones de libros", "read"},
		{PermBookSectionsCreateID, ResourceBookSectionsID, PermBookSectionsCreate, "Crear secciones de libros", "create"},
		{PermBookSectionsUpdateID, ResourceBookSectionsID, PermBookSectionsUpdate, "Editar secciones de libros", "update"},
		{PermBookSectionsDeleteID, ResourceBookSectionsID, PermBookSectionsDelete, "Eliminar secciones de libros", "delete"},
	} {
		c.Permissions = append(c.Permissions, entities.Permission{
			ID: id(p.id), Name: p.name, DisplayName: p.displayName,
			ResourceID: id(p.resourceID), Action: p.action, Scope: "unit", IsActive: true, IsSystem: true,
		})
		c.Grants = append(c.Grants, entities.RoleGrant{
			ID: derivedID(domRoleGrant, len(c.Grants)+1), RoleID: id(RoleTeacherID), Pattern: p.name, Effect: "allow",
		})
	}
}

// BookFractionsTitle es el título del libro sembrado. Su PDF es el mismo del tema de Fracciones, de
// dos páginas; en el almacén es otro objeto, con la clave de los libros.
const (
	BookFractionsTitle = "Fracciones equivalentes (libro)"
	bookFractionsPages = 2
)

// seedPDFs son los PDF que hay en _demo/materials/ del raíz, con su tamaño: los guiones que los
// suben buscan cada libro por su nombre y comparan lo que pesa.
var seedPDFs = map[string]int64{MaterialFractionsFileName: MaterialFractionsFileSize}

// BookObjectKey es la clave del PDF de un libro en el almacén, la que learning firma.
func BookObjectKey(bookID string) string { return "books/" + bookID + "/original.pdf" }

// buildBooksWorld suma un libro de prof.martinez en San Ignacio, confirmado y compartido: así
// prof.gonzalez también lo ve.
func buildBooksWorld(w *World) {
	at := utc(2026, time.March, 9, 9)
	w.Books = []entities.Book{{
		ID: id(BookFractionsID), SchoolID: id(SchoolSanIgnacioID), UploadedByUserID: id(TeacherUserID),
		Title: BookFractionsTitle, FileName: ptr(MaterialFractionsFileName), FileSizeBytes: ptr(MaterialFractionsFileSize),
		ObjectKey: BookObjectKey(BookFractionsID), PageCount: ptr(bookFractionsPages),
		IsShared: true, UploadStatus: "confirmed", CreatedAt: at, UpdatedAt: at,
	}}
}

// validateBooks cruza cada libro con su mundo, con la clave que firma learning y con su PDF.
func validateBooks(w World) error {
	schools, users := map[uuid.UUID]bool{}, map[uuid.UUID]bool{}
	for _, s := range w.Schools {
		schools[s.ID] = true
	}
	for _, u := range w.Users {
		users[u.ID] = true
	}
	for _, b := range w.Books {
		if !schools[b.SchoolID] || !users[b.UploadedByUserID] {
			return fmt.Errorf("libro %q: su escuela o su persona no están en el mundo", b.Title)
		}
		if want := BookObjectKey(b.ID.String()); b.ObjectKey != want {
			return fmt.Errorf("libro %q: su clave %q no es %q", b.Title, b.ObjectKey, want)
		}
		if b.FileName == nil || b.FileSizeBytes == nil || seedPDFs[*b.FileName] != *b.FileSizeBytes {
			return fmt.Errorf("libro %q: su nombre y su tamaño no son los de un PDF de _demo/materials/", b.Title)
		}
	}
	return nil
}
