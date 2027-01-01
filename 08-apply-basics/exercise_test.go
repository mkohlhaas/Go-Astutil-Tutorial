//go:build exercise

package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"testing"
)

const exerciseSrc = `package main

func f() {
	println("a")
	println(g())
}

func g() int { return 1 }
`

func parseExerciseSrc(t *testing.T) *ast.File {
	t.Helper()
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "sample.go", exerciseSrc,
		parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	return f
}

func TestExerciseCountCallsTo(t *testing.T) {
	f := parseExerciseSrc(t)
	for _, tc := range []struct {
		name string
		want int
	}{
		{"println", 2},
		{"g", 1},
		{"missing", 0},
	} {
		if got := countCallsTo(f, tc.name); got != tc.want {
			t.Errorf("countCallsTo(%q) = %d, want %d", tc.name, got, tc.want)
		}
	}
}
