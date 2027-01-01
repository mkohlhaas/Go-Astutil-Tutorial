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

var x = (((1 + 2)))
var y = (3)
`

func TestExerciseStripAllParens(t *testing.T) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "sample.go", exerciseSrc,
		parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}

	if got := stripAllParens(f); got != 2 {
		t.Fatalf("stripAllParens = %d, want 2", got)
	}

	var buf bytes.Buffer
	if err := format.Node(&buf, fset, f); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	if strings.Contains(out, "(") {
		t.Errorf("parentheses remain:\n%s", out)
	}
	if !strings.Contains(out, "var x = 1 + 2") || !strings.Contains(out, "var y = 3") {
		t.Errorf("unexpected output:\n%s", out)
	}
}
