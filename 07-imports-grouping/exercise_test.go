//go:build exercise

package main

import (
	"go/parser"
	"go/token"
	"reflect"
	"testing"
)

func TestExerciseFlattenImportPaths(t *testing.T) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "sample.go", src,
		parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}

	want := []string{
		"fmt",
		"log",
		"os",
		"example.com/a",
		"example.com/b",
		"golang.org/x/tools/go/ast/astutil",
	}
	if got := flattenImportPaths(fset, f); !reflect.DeepEqual(got, want) {
		t.Errorf("flattenImportPaths = %v, want %v", got, want)
	}
}
