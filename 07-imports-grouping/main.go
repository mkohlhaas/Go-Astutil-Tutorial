// Step 07: astutil.Imports
//
// Imports returns the file's imports as groups ("paragraphs") separated by
// blank lines, following the same visual grouping that gofmt/goimports use.
// It walks consecutive import declarations starting at f.Decls[0] and stops
// at the first non-import declaration.
package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"

	"golang.org/x/tools/go/ast/astutil"
)

const src = `package main

import "fmt"

import (
	"log"
	"os"

	"example.com/a"
	"example.com/b"

	"golang.org/x/tools/go/ast/astutil"
)

func main() {
	fmt.Println(log.Flags(), os.Args, a.X, b.Y, astutil.Apply)
}
`

func specString(s *ast.ImportSpec) string {
	if s.Name != nil {
		return s.Name.Name + " " + s.Path.Value
	}
	return s.Path.Value
}

func main() {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "sample.go", src, parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		panic(err)
	}

	fmt.Println("--- input ---")
	fmt.Print(src)

	groups := astutil.Imports(fset, f)
	fmt.Printf("Imports(fset, f) -> %d groups\n", len(groups)) // 4 groups
	for i, group := range groups {
		fmt.Printf("group %d:\n", i)
		for _, spec := range group {
			fmt.Printf("  %s (line %d)\n", specString(spec), fset.Position(spec.Path.ValuePos).Line)
		}
	}
}
