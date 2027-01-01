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
	println("before")
	println("target")
	println("after")
}
`

func TestExerciseInsertAfterPrintln(t *testing.T) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "sample.go", exerciseSrc,
		parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}

	if got := insertAfterPrintln(f, "target", "inserted"); got != 1 {
		t.Fatalf("insertAfterPrintln = %d, want 1", got)
	}

	var buf bytes.Buffer
	if err := format.Node(&buf, fset, f); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	before := strings.Index(out, `println("before")`)
	target := strings.Index(out, `println("target")`)
	inserted := strings.Index(out, `println("inserted")`)
	after := strings.Index(out, `println("after")`)
	if before < 0 || target < 0 || inserted < 0 || after < 0 {
		t.Fatalf("missing statement in output:\n%s", out)
	}
	if !(before < target && target < inserted && inserted < after) {
		t.Errorf("wrong order:\n%s", out)
	}
}
