//go:build exercise

package main

import (
	"go/parser"
	"go/token"
	"strings"
	"testing"
)

const exerciseSrc = "package main\n\nvar x = y + 1\n"

func TestExerciseIdentAt(t *testing.T) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "sample.go", exerciseSrc,
		parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}

	y := strings.Index(exerciseSrc, "y +")
	ident, ok := identAt(fset, f, y)
	if !ok {
		t.Fatal("identAt(y) did not find an identifier")
	}
	if ident.Name != "y" {
		t.Errorf("identAt(y).Name = %q, want \"y\"", ident.Name)
	}

	one := strings.Index(exerciseSrc, "1")
	if ident, ok := identAt(fset, f, one); ok {
		t.Errorf("identAt(1) = %q, want no identifier", ident.Name)
	}
}
