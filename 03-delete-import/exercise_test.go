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

import (
	"log"
	"fmt"
)

import (
	_ "net/http/pprof"
	"log"
)
`

func TestExercisePruneImports(t *testing.T) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "sample.go", exerciseSrc,
		parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}

	if got := pruneImports(fset, f, "log", "net/http/pprof"); got != 1 {
		t.Errorf("pruneImports = %d, want 1 (only unnamed log)", got)
	}
	if got := pruneImports(fset, f, "log"); got != 0 {
		t.Errorf("second pruneImports(log) = %d, want 0", got)
	}

	var buf bytes.Buffer
	if err := format.Node(&buf, fset, f); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	if strings.Contains(out, `"log"`) {
		t.Errorf("log import still present:\n%s", out)
	}
	if !strings.Contains(out, `_ "net/http/pprof"`) {
		t.Errorf("named import was removed:\n%s", out)
	}
	if !strings.Contains(out, `"fmt"`) {
		t.Errorf("unrelated import was removed:\n%s", out)
	}
}
