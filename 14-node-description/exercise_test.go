//go:build exercise

package main

import (
	"go/parser"
	"go/token"
	"strings"
	"testing"
)

const exerciseSrc = "package main\n\nvar _ = 42\n"

func TestExerciseDescribeAt(t *testing.T) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "sample.go", exerciseSrc,
		parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}

	offset := strings.Index(exerciseSrc, "42")
	got, ok := describeAt(fset, f, offset)
	if !ok {
		t.Fatal("describeAt(42) returned ok=false")
	}
	if got != "basic literal" {
		t.Errorf("describeAt(42) = %q, want \"basic literal\"", got)
	}
}
