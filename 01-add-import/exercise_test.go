//go:build exercise

package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"strconv"
	"testing"
)

func parseExerciseSrc(t *testing.T, source string) (*token.FileSet, *ast.File) {
	t.Helper()
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "sample.go", source,
		parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	return fset, f
}

func importPaths(f *ast.File) map[string]bool {
	got := make(map[string]bool)
	for _, spec := range f.Imports {
		path, err := strconv.Unquote(spec.Path.Value)
		if err == nil {
			got[path] = true
		}
	}
	return got
}

func TestExerciseEnsureImports(t *testing.T) {
	fset, f := parseExerciseSrc(t, src)
	if got := ensureImports(fset, f, "fmt", "os", "fmt"); got != 2 {
		t.Errorf("first ensureImports = %d, want 2", got)
	}
	if got := ensureImports(fset, f, "fmt", "os", "log"); got != 0 {
		t.Errorf("second ensureImports = %d, want 0", got)
	}
	paths := importPaths(f)
	for _, want := range []string{"fmt", "os", "log", "example.com/app"} {
		if !paths[want] {
			t.Errorf("missing import %q in %v", want, paths)
		}
	}
}
