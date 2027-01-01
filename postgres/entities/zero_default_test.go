package entities

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// Los que ya llevaban la trampa el 2026-12-31. No crece: un campo que sale de aquí, no vuelve.
var knownNonZeroDefaults = []string{
	"AcademicUnit.IsActive", "ConceptType.IsActive", "GuardianRelation.IsActive", "IdentitySyncOutbox.Generation",
	"Permission.IsActive", "Resource.IsActive", "Resource.IsMenuVisible", "ResourceScreen.IsActive", "Role.IsActive",
	"School.IsActive", "SchoolInvitation.IsActive", "ScreenInstance.IsActive", "ScreenTemplate.IsActive", "ScreenTemplate.Version",
	"ServiceClient.IsActive", "Subject.IsActive", "SubjectOffering.IsActive", "Unit.IsActive", "User.IsActive", "UserRole.IsActive",
}

var defaultValue = regexp.MustCompile(`(?i)default:([^;]+)`)

// TestNumbersAndBooleansDefaultToZero (AR-06.7c): al insertar, GORM cambia un 0 o un false por el valor por
// defecto de la etiqueta, y lo que se quiso guardar se pierde en silencio. El valor por defecto de la base va en
// post_gorm.sql. Lee el código, y no una lista de entidades: así no se le escapa una nueva.
func TestNumbersAndBooleansDefaultToZero(t *testing.T) {
	files, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	var found []string
	fields := 0
	for _, file := range files {
		if !strings.HasSuffix(file.Name(), ".go") || strings.HasSuffix(file.Name(), "_test.go") {
			continue
		}
		tree, err := parser.ParseFile(token.NewFileSet(), file.Name(), nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		ast.Inspect(tree, func(node ast.Node) bool {
			entity, isType := node.(*ast.TypeSpec)
			if !isType {
				return true
			}
			if body, isStruct := entity.Type.(*ast.StructType); isStruct {
				for _, field := range body.Fields.List {
					fields++
					if losesZero(t, field) {
						found = append(found, entity.Name.Name+"."+field.Names[0].Name)
					}
				}
			}
			return false
		})
	}
	if fields == 0 {
		t.Fatal("no se leyó ningún campo")
	}
	slices.Sort(found)
	if !slices.Equal(found, knownNonZeroDefaults) {
		t.Errorf("números y booleanos con un valor por defecto que no es cero:\n hay       %v\n se espera %v", found, knownNonZeroDefaults)
	}
}

// losesZero dice si el campo es un número o un booleano, sin puntero, con un valor por defecto que no es cero.
func losesZero(t *testing.T, field *ast.Field) bool {
	t.Helper()
	kind, isPlain := field.Type.(*ast.Ident)
	if !isPlain || field.Tag == nil || len(field.Names) == 0 || !regexp.MustCompile(`^(bool|u?int\d*|float\d+)$`).MatchString(kind.Name) {
		return false
	}
	tag, err := strconv.Unquote(field.Tag.Value)
	if err != nil {
		t.Fatal(err)
	}
	value := defaultValue.FindStringSubmatch(reflect.StructTag(tag).Get("gorm"))
	return value != nil && !slices.Contains([]string{"0", "false", "null"}, strings.ToLower(strings.Trim(value[1], "' ")))
}
