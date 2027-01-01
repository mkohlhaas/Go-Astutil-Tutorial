//go:build exercise

package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"testing"
)

const exerciseSrc = `package main

func main() {
	_ = []int{7, 8}
}
`

func TestExerciseSlotOf(t *testing.T) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "sample.go", exerciseSrc,
		parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}

	var target ast.Node
	ast.Inspect(f, func(n ast.Node) bool {
		if lit, ok := n.(*ast.BasicLit); ok && lit.Value == "7" {
			target = lit
		}
		return true
	})
	if target == nil {
		t.Fatal("could not find BasicLit 7")
	}

	parentType, field, index, ok := slotOf(f, target)
	if !ok {
		t.Fatal("slotOf did not find target")
	}
	if parentType != fmt.Sprintf("%T", &ast.CompositeLit{}) {
		t.Errorf("parentType = %q, want %q", parentType, "*ast.CompositeLit")
	}
	if field != "Elts" || index != 0 {
		t.Errorf("field, index = %q, %d; want Elts, 0", field, index)
	}
	if _, _, _, ok := slotOf(f, &ast.Ident{Name: "not-in-tree"}); ok {
		t.Error("slotOf found a node that is not in the tree")
	}
}
