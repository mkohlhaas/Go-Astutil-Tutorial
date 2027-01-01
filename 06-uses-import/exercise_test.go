//go:build exercise

package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"testing"
)

const exerciseSrc = `package main

import (
	"fmt"
	"log"
	_ "net/http/pprof"
	. "math"
	mypath "path"
	"strings"
)

func main() {
	fmt.Println("hi")
	_ = mypath.Join
	_ = Pi
	_ = strings.TrimSpace
}
`

const exerciseShadowed = `package main

import "fmt"

func main() {
	fmt := 42
	fmt.Println("hi")
}
`

func parseExerciseSrc(t *testing.T, name, source string) (*token.FileSet, *ast.File) {
	t.Helper()
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, name, source,
		parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	return fset, f
}

func TestExerciseImportInUse(t *testing.T) {
	fset, f := parseExerciseSrc(t, "sample.go", exerciseSrc)
	cases := []struct {
		path string
		want bool
	}{
		{"fmt", true},
		{"log", false},
		{"net/http/pprof", false},
		{"math", false},
		{"path", true},
		{"strings", true},
		{"os", false},
	}
	for _, tc := range cases {
		if got := importInUse(fset, f, tc.path); got != tc.want {
			t.Errorf("importInUse(f, %q) = %v, want %v", tc.path, got, tc.want)
		}
	}

	shadowedFset, shadowed := parseExerciseSrc(t, "shadow.go", exerciseShadowed)
	if got := importInUse(shadowedFset, shadowed, "fmt"); got {
		t.Error("importInUse(shadowFile, \"fmt\") = true, want false")
	}
}
