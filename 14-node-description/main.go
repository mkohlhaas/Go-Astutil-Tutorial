// Step 14: astutil.NodeDescription
//
// NodeDescription returns a short human-readable description of a node's
// concrete type, suitable for an editor tooltip or a "what is at the cursor?"
// feature. It is commonly paired with PathEnclosingInterval.
package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"strings"

	"golang.org/x/tools/go/ast/astutil"
)

const src = `package main

import "fmt"

type Point struct {
	X, Y int
}

func (p Point) String() string {
	return fmt.Sprint(p.X, p.Y)
}
`

func main() {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "sample.go", src, parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		panic(err)
	}

	fmt.Println("--- input ---")
	fmt.Print(src)

	fmt.Println("--- descriptions of concrete node types ---")
	seen := map[string]bool{}
	ast.Inspect(f, func(n ast.Node) bool {
		if n == nil {
			return true
		}
		t := fmt.Sprintf("%T", n)
		if !seen[t] {
			seen[t] = true
			fmt.Printf("%-22s -> %q\n", t, astutil.NodeDescription(n))
		}
		return true
	})

	// Combine with PathEnclosingInterval: describe the path at "p.X".
	file := fset.File(f.Package)
	start := strings.Index(src, "p.X")
	path, exact := astutil.PathEnclosingInterval(f, file.Pos(start), file.Pos(start+len("p.X")))
	fmt.Printf("\n--- path at %q (exact=%v), innermost first ---\n", "p.X", exact)
	for i, n := range path {
		fmt.Printf("  %d: %-22s -> %q\n", i, fmt.Sprintf("%T", n), astutil.NodeDescription(n))
	}
}
