// Step 15: go/ast.Unparen
//
// Unparen strips any number of enclosing *ast.ParenExpr wrappers from an
// expression. astutil.Unparen is a deprecated alias for the standard library
// function, so this step uses ast.Unparen directly.
package main

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
)

const src = `package main

func main() {
	x := (((1 + 2)))
	_ = x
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

	assign := f.Decls[0].(*ast.FuncDecl).Body.List[0].(*ast.AssignStmt)
	rhs := assign.Rhs[0]
	fmt.Printf("RHS before: %T\n", rhs)

	unwrapped := ast.Unparen(rhs)
	fmt.Printf("RHS after:  %T\n", unwrapped)

	var buf bytes.Buffer
	if err := format.Node(&buf, fset, unwrapped); err != nil {
		panic(err)
	}
	fmt.Println("formatted expression:", buf.String())
}
