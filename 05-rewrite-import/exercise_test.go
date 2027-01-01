//go:build exercise

package main

import (
	"go/parser"
	"go/token"
	"strconv"
	"testing"
)

const exerciseSrc = `package main

import (
	oldpkg "example.com/old/lib"
	"example.com/old/util"
	"fmt"
	"example.com/older/x"
)
`

func TestExerciseRewriteImportPrefix(t *testing.T) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "sample.go", exerciseSrc,
		parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}

	if got := rewriteImportPrefix(fset, f, "example.com/old/", "example.com/new/"); got != 2 {
		t.Fatalf("rewriteImportPrefix = %d, want 2", got)
	}
	if got := rewriteImportPrefix(fset, f, "example.com/old/", "example.com/new/"); got != 0 {
		t.Errorf("second rewriteImportPrefix = %d, want 0", got)
	}

	got := make(map[string]string)
	for _, spec := range f.Imports {
		path, err := strconv.Unquote(spec.Path.Value)
		if err != nil {
			t.Fatal(err)
		}
		name := ""
		if spec.Name != nil {
			name = spec.Name.Name
		}
		got[path] = name
	}
	want := map[string]string{
		"example.com/new/lib":  "oldpkg",
		"example.com/new/util": "",
		"fmt":                  "",
		"example.com/older/x":  "",
	}
	if len(got) != len(want) {
		t.Errorf("imports = %v, want %v", got, want)
	}
	for path, name := range want {
		if got[path] != name {
			t.Errorf("import %q alias = %q, want %q (all: %v)", path, got[path], name, got)
		}
	}
}
