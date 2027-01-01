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

func main() {
	println("keep")
	println("drop")
	println("keep too")
}
`

func TestExerciseDeletePrintlnCalls(t *testing.T) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "sample.go", exerciseSrc,
		parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}

	if got := deletePrintlnCalls(f, "drop"); got != 1 {
		t.Fatalf("deletePrintlnCalls = %d, want 1", got)
	}
	if got := deletePrintlnCalls(f, "drop"); got != 0 {
		t.Errorf("second deletePrintlnCalls = %d, want 0", got)
	}

	var buf bytes.Buffer
	if err := format.Node(&buf, fset, f); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	if strings.Contains(out, `"drop"`) {
		t.Errorf("deleted call still present:\n%s", out)
	}
	if !strings.Contains(out, `println("keep")`) || !strings.Contains(out, `println("keep too")`) {
		t.Errorf("kept calls missing:\n%s", out)
	}
}
