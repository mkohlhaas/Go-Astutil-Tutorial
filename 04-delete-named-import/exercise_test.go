//go:build exercise

package main

import (
	"go/parser"
	"go/token"
	"testing"
)

const exerciseSrc = `package main

import (
	"fmt"
	"net/http"
	_ "net/http/pprof"
	myhttp "net/http"
)
`

func TestExerciseDeleteImports(t *testing.T) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "sample.go", exerciseSrc,
		parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}

	got := deleteImports(fset, f,
		importKey{Name: "myhttp", Path: "net/http"},
		importKey{Name: "_", Path: "net/http/pprof"},
		importKey{Name: "", Path: "net/http"},
		importKey{Name: "myhttp", Path: "net/http"},
	)
	if got != 3 {
		t.Errorf("deleteImports = %d, want 3", got)
	}
	if len(f.Imports) != 1 {
		t.Fatalf("len(f.Imports) = %d, want 1", len(f.Imports))
	}
	if f.Imports[0].Path.Value != `"fmt"` {
		t.Errorf("remaining import = %s, want \"fmt\"", f.Imports[0].Path.Value)
	}
}
