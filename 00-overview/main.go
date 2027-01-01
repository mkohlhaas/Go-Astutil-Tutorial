// Step 00: the basic pipeline shared by every example in this tutorial.
//
// astutil works on an in-memory *ast.File produced by go/parser. It does not
// read or write files itself: you parse, call astutil, then print the result
// with go/format.
package main

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"

	"golang.org/x/tools/go/ast/astutil"
)

const src = `package main

import "fmt"

func main() {
	fmt.Println("hello", 42)
}
`

func main() {
	// 1. Parse. Keep the FileSet: astutil's import functions use it to find
	//    line/column information when inserting imports in the right place.
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "sample.go", src, parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		panic(err)
	}

	// 2. Inspect or transform via astutil. Here we only count identifiers;
	//    later steps show imports, Cursor edits, and position queries.
	idents := 0
	astutil.Apply(f, func(c *astutil.Cursor) bool {
		if _, ok := c.Node().(*ast.Ident); ok {
			idents++
		}
		return true // keep walking
	}, nil)

	// 3. Print the resulting AST. For tree-editing steps, astutil.Apply
	//    returns the (possibly new) root, so assign it back to f.
	var buf bytes.Buffer
	if err := format.Node(&buf, fset, f); err != nil {
		panic(err)
	}

	fmt.Println("--- input ---")
	fmt.Print(src)
	fmt.Println("--- identifiers found:", idents, "---")
	fmt.Println("--- formatted output ---")
	fmt.Print(buf.String())
}
