//go:build exercise

package main

import (
	"bytes"
	"go/format"
	"go/parser"
	"go/token"
	"strings"
	"testing"
)

const exerciseSrc = `package main

var x = []int{2, 3, 2}
var y = 2
`

func TestExerciseReplaceIntLits(t *testing.T) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "sample.go", exerciseSrc,
		parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}

	if got := replaceIntLits(f, "2", "40"); got != 3 {
		t.Fatalf("replaceIntLits = %d, want 3", got)
	}

	var buf bytes.Buffer
	if err := format.Node(&buf, fset, f); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	if !strings.Contains(out, "[]int{40, 3, 40}") {
		t.Errorf("formatted output missing replacements:\n%s", out)
	}
	if !strings.Contains(out, "var y = 40") {
		t.Errorf("formatted output missing top-level replacement:\n%s", out)
	}
}
