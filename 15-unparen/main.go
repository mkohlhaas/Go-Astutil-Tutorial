// Step 15: astutil.Unparen
//
// Unparen strips any number of enclosing *ast.ParenExpr wrappers from an
// expression. It is a deprecated thin wrapper around go/ast.Unparen, kept in
// astutil for compatibility; new code should call ast.Unparen directly.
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

func main() {
	x := (((1 + 2)))
	_ = x
}
`

func main() {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "sample.go", src, parser.ParseComments)
	if err != nil {
		panic(err)
	}

	fmt.Println("--- input ---")
	fmt.Print(src)

	assign := f.Decls[0].(*ast.FuncDecl).Body.List[0].(*ast.AssignStmt)
	rhs := assign.Rhs[0]
	fmt.Printf("RHS before: %T\n", rhs)

	unwrapped := astutil.Unparen(rhs)
	fmt.Printf("RHS after:  %T\n", unwrapped)
	fmt.Println("same as ast.Unparen(rhs):", unwrapped == ast.Unparen(rhs))

	var buf bytes.Buffer
	if err := format.Node(&buf, fset, unwrapped); err != nil {
		panic(err)
	}
	fmt.Println("formatted expression:", buf.String())
}
