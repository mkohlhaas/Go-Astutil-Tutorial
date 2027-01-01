// Step 13: astutil.PathEnclosingInterval
//
// Given a [start, end) range of token.Pos, PathEnclosingInterval returns the
// chain of AST nodes enclosing it: path[0] is the innermost node and the last
// element is always the *ast.File root. The 'exact' result tells you whether
// the interval contains only path[0] and adjacent whitespace.
//
// Token nodes are considered when finding the innermost node, but they never
// appear in the returned path: selecting just "+" gives the *ast.BinaryExpr.
package main

import (
	"fmt"
	"go/parser"
	"go/token"
	"strings"

	"golang.org/x/tools/go/ast/astutil"
)

const src = `package main

import "fmt"

func main() {
	x := 1 + 2
	fmt.Println(x)
}
`

func main() {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "sample.go", src, parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		panic(err)
	}
	// token.File.Pos converts a byte offset in the source to a token.Pos.
	file := fset.File(f.Package)
	pos := func(offset int) token.Pos { return file.Pos(offset) }

	fmt.Println("--- input ---")
	fmt.Print(src)

	plus := strings.Index(src, "+")
	cases := []struct {
		name       string
		start, end int
	}{
		{"exact expression `1 + 2`", strings.Index(src, "1 + 2"), strings.Index(src, "1 + 2") + len("1 + 2")},
		{"single token `+`", plus, plus + 1},
		{"zero-width at `+`", plus, plus},
		{"spans `:= 1` (multiple children)", strings.Index(src, ":="), plus},
		{"blank line between decls", strings.Index(src, "\n\nfunc main"), strings.Index(src, "\n\nfunc main") + 1},
	}

	for _, tc := range cases {
		path, exact := astutil.PathEnclosingInterval(f, pos(tc.start), pos(tc.end))
		fmt.Printf("\n%s [%d:%d) -> exact=%v\n", tc.name, tc.start, tc.end, exact)
		for i, n := range path {
			fmt.Printf("  %d: %T\n", i, n)
		}
	}
}
