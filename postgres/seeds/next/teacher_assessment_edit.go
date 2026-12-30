package next

import "github.com/EduGoGroup/edugo-infrastructure/postgres/entities"

// Los dos permisos con los que el docente cambia sus evaluaciones (AR-06.7). El primero
// abre también sus preguntas, archivar y el catálogo. Sobre qué evaluación, lo dice la
// regla de autoría de learning (ADR 0056 §4).
const (
	PermAssessmentsUpdate = "content.assessments.update"
	PermAssessmentsDelete = "content.assessments.delete"
)

// appendTeacherAssessmentEditContract suma los dos permisos y su grant al docente. Va el
// último, para no mover el id de ningún otro grant.
func appendTeacherAssessmentEditContract(c *Contract) {
	for _, p := range []struct{ id, name, displayName, action string }{
		{PermAssessmentsUpdateID, PermAssessmentsUpdate, "Editar evaluaciones", "update"},
		{PermAssessmentsDeleteID, PermAssessmentsDelete, "Eliminar evaluaciones", "delete"},
	} {
		c.Permissions = append(c.Permissions, entities.Permission{
			ID: id(p.id), Name: p.name, DisplayName: p.displayName,
			ResourceID: id(ResourceAssessmentsID), Action: p.action, Scope: "unit", IsActive: true, IsSystem: true,
		})
		c.Grants = append(c.Grants, entities.RoleGrant{
			ID: derivedID(domRoleGrant, len(c.Grants)+1), RoleID: id(RoleTeacherID), Pattern: p.name, Effect: "allow",
		})
	}
}
