package next

import "github.com/EduGoGroup/edugo-infrastructure/postgres/entities"

// PermMaterialsAssign abre las tres rutas de las clases de un tema: asignarlo, ver a cuáles va y
// quitarlo (AR-06.14). Editar un tema no basta. Sobre qué tema y a qué clases, lo dice la regla de
// autoría de learning (ADR 0056 §4).
const PermMaterialsAssign = "content.materials.assign"

// appendTeacherTopicAssignContract suma el permiso y su grant al docente, y a nadie más. Va el último,
// para no mover el id de ningún otro grant.
func appendTeacherTopicAssignContract(c *Contract) {
	c.Permissions = append(c.Permissions, entities.Permission{
		ID: id(PermMaterialsAssignID), Name: PermMaterialsAssign, DisplayName: "Asignar Materiales",
		ResourceID: id(ResourceMaterialsID), Action: "assign", Scope: "unit", IsActive: true, IsSystem: true,
	})
	c.Grants = append(c.Grants, entities.RoleGrant{
		ID: derivedID(domRoleGrant, len(c.Grants)+1), RoleID: id(RoleTeacherID), Pattern: PermMaterialsAssign, Effect: "allow",
	})
}
