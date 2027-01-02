package next

import (
	"time"

	"github.com/EduGoGroup/edugo-infrastructure/postgres/entities"
)

// Los permisos de los temas que nacen con la AR-06.13b; el de leer y el de descargar ya estaban
// en el catálogo. Sobre qué tema, lo dice la regla de autoría de learning (ADR 0056 §4).
const (
	PermMaterialsCreate = "content.materials.create"
	PermMaterialsUpdate = "content.materials.update"
	PermMaterialsDelete = "content.materials.delete"
)

// appendTeacherTopicsContract suma esos tres permisos y le da al docente los cinco de esta ficha; el de
// asignar está en teacher_topic_assign.go. Va detrás de los que ya había, para no mover el id de ningún
// otro grant. El alumno no lleva ninguno: los suyos son
// content.materials_student.*.
func appendTeacherTopicsContract(c *Contract) {
	for _, p := range []struct{ id, name, displayName, action string }{
		{PermMaterialsCreateID, PermMaterialsCreate, "Crear Materiales", "create"},
		{PermMaterialsUpdateID, PermMaterialsUpdate, "Editar Materiales", "update"},
		{PermMaterialsDeleteID, PermMaterialsDelete, "Eliminar Materiales", "delete"},
	} {
		c.Permissions = append(c.Permissions, entities.Permission{
			ID: id(p.id), Name: p.name, DisplayName: p.displayName,
			ResourceID: id(ResourceMaterialsID), Action: p.action, Scope: "unit", IsActive: true, IsSystem: true,
		})
	}
	for _, name := range []string{PermMaterialsRead, PermMaterialsCreate, PermMaterialsUpdate, PermMaterialsDelete, PermMaterialsDownload} {
		c.Grants = append(c.Grants, entities.RoleGrant{
			ID: derivedID(domRoleGrant, len(c.Grants)+1), RoleID: id(RoleTeacherID), Pattern: name, Effect: "allow",
		})
	}
}

// buildTeacherTopicsWorld pone en «Fracciones equivalentes» las dos secciones del libro sembrado, una
// de cada docente. «Repaso de fracciones» se queda sin ninguna: así no se puede publicar.
func buildTeacherTopicsWorld(w *World) {
	at := utc(2026, time.March, 10, 9)
	for i, section := range []string{BookSectionFractionsID, BookSectionExercisesID} {
		w.MaterialSections = append(w.MaterialSections, entities.MaterialSection{
			MaterialID: id(MaterialFractionsID), SectionID: id(section), SortOrder: i + 1, CreatedAt: at,
		})
	}
}
