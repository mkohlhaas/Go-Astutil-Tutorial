//go:build exercise

package main

import (
	"go/parser"
	"go/token"
	"testing"
)

const exerciseSrc = `package main

import myhttp "net/http"

var _ = myhttp.StatusOK
`

func TestExerciseRenameImportAlias(t *testing.T) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "sample.go", exerciseSrc,
		parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}

	if !renameImportAlias(fset, f, "myhttp", "http", "net/http") {
		t.Fatal("renameImportAlias(myhttp -> http) = false, want true")
	}
	if len(f.Imports) != 1 {
		t.Fatalf("len(f.Imports) = %d, want 1", len(f.Imports))
	}
	spec := f.Imports[0]
	if spec.Name == nil || spec.Name.Name != "http" || spec.Path.Value != `"net/http"` {
		t.Errorf("import = %+v, want alias http for net/http", spec)
	}

	if renameImportAlias(fset, f, "http", "http", "net/http") {
		t.Error("renameImportAlias to the same name = true, want false")
	}
	if renameImportAlias(fset, f, "missing", "x", "net/http") {
		t.Error("renameImportAlias of missing alias = true, want false")
	}
	if len(f.Imports) != 1 || f.Imports[0].Name.Name != "http" {
		t.Errorf("imports changed unexpectedly: %v", f.Imports)
	}
}
