package next

import "github.com/EduGoGroup/edugo-infrastructure/postgres/entities"

// Permisos y recursos que separan los temas del alumno de los del docente, y la
// lectura de lo que el docente dicta (AR-06.3).
const (
	// Las dos del alumno: leer sus temas asignados y pedir la URL de un archivo.
	PermMaterialsStudentRead     = "content.materials_student.read"
	PermMaterialsStudentDownload = "content.materials_student.download"
	// PermMyTeachingReadOwn abre `GET /me/teaching` y `GET /me/subjects`.
	PermMyTeachingReadOwn = "academic.my_teaching.read:own"

	ResourceMaterialsStudentKey = "materials_student"
	ResourceMyTeachingKey       = "my_teaching"
)

// appendStudentTopicsContract suma el recurso de los temas del alumno, con el
// nombre, el icono y el orden que ya tenía en el menú; el recurso «Mis clases»
// del docente, fuera del menú porque no tiene pantalla; sus tres permisos y el
// grant del docente. Los dos grants del alumno están en roleGrants, en el hueco
// de los que sustituyen. El recurso `materials` se queda con sus permisos, sin
// grants ni pantallas: es del docente y lo recoge la AR-06.13b.
func appendStudentTopicsContract(c *Contract) {
	c.Resources = append(c.Resources,
		entities.Resource{
			ID: id(ResourceMaterialsStudentID), Key: ResourceMaterialsStudentKey, DisplayName: "Materiales",
			Description: ptr("Temas asignados al estudiante"), Icon: ptr(iconMaterials),
			ParentID:  ptr(id(ResourceContentID)),
			SortOrder: 1, IsMenuVisible: true, Scope: "unit", IsActive: true,
		},
		entities.Resource{
			ID: id(ResourceMyTeachingID), Key: ResourceMyTeachingKey, DisplayName: "Mis clases",
			Description: ptr("Clases y materias que dicta el docente"), Icon: ptr(iconMaterials),
			ParentID:  ptr(id(ResourceAcademicID)),
			SortOrder: 99, IsMenuVisible: false, Scope: "unit", IsActive: true,
		},
	)
	c.Permissions = append(c.Permissions,
		entities.Permission{
			ID: id(PermMaterialsStudentReadID), Name: PermMaterialsStudentRead, DisplayName: "Ver mis temas",
			ResourceID: id(ResourceMaterialsStudentID), Action: "read", Scope: "unit", IsActive: true, IsSystem: true,
		},
		entities.Permission{
			ID: id(PermMaterialsStudentDownloadID), Name: PermMaterialsStudentDownload, DisplayName: "Descargar mis temas",
			ResourceID: id(ResourceMaterialsStudentID), Action: "download", Scope: "unit", IsActive: true, IsSystem: true,
		},
		entities.Permission{
			ID: id(PermMyTeachingReadOwnID), Name: PermMyTeachingReadOwn, DisplayName: "Ver lo que dicto",
			ResourceID: id(ResourceMyTeachingID), Action: "read:own", Scope: "unit", IsActive: true, IsSystem: true,
		},
	)
	c.Grants = append(c.Grants, entities.RoleGrant{
		ID:      derivedID(domRoleGrant, len(c.Grants)+1),
		RoleID:  id(RoleTeacherID),
		Pattern: PermMyTeachingReadOwn,
		Effect:  "allow",
	})
}
