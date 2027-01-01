//go:build exercise

package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"testing"
)

func parseExerciseSrc(t *testing.T, source string) *ast.File {
	t.Helper()
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "sample.go", source,
		parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	return f
}

func TestExerciseCountIdentifiers(t *testing.T) {
	if got := countIdentifiers(parseExerciseSrc(t, src)); got != 4 {
		t.Errorf("countIdentifiers(sample) = %d, want 4", got)
	}
	if got := countIdentifiers(parseExerciseSrc(t, "package p\n")); got != 1 {
		t.Errorf("countIdentifiers(package p) = %d, want 1", got)
	}
}
