// Step 11: Cursor.Delete
//
// Delete removes the current node from its containing slice. Calling it on a
// non-slice node (one where c.Index() < 0) panics with
// "Delete node not contained in slice".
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
	println("keep")
	println("drop")
	println("keep too")
}
`

// target reports whether stmt is println("drop").
func target(stmt *ast.ExprStmt) bool {
	call, ok := stmt.X.(*ast.CallExpr)
	if !ok || len(call.Args) != 1 {
		return false
	}
	lit, ok := call.Args[0].(*ast.BasicLit)
	return ok && lit.Value == `"drop"`
}

func parse() *ast.File {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "sample.go", src, parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		panic(err)
	}
	return f
}

func main() {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "sample.go", src, parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		panic(err)
	}

	fmt.Println("--- input ---")
	fmt.Print(src)

	deleted := 0
	f = astutil.Apply(f, func(c *astutil.Cursor) bool {
		stmt, ok := c.Node().(*ast.ExprStmt)
		if !ok || !target(stmt) {
			return true
		}
		fmt.Printf("deleting (%T).%s[%d]\n", c.Parent(), c.Name(), c.Index())
		c.Delete()
		deleted++
		return false
	}, nil).(*ast.File)

	fmt.Println("deleted:", deleted)

	var buf bytes.Buffer
	if err := format.Node(&buf, fset, f); err != nil {
		panic(err)
	}
	fmt.Println("--- after ---")
	fmt.Print(buf.String())

	fmt.Println("--- Delete on a non-slice node ---")
	func() {
		defer func() {
			fmt.Println("panic:", recover())
		}()
		astutil.Apply(parse(), func(c *astutil.Cursor) bool {
			if _, ok := c.Node().(*ast.BlockStmt); ok {
				fmt.Printf("calling Delete on (%T), field %q, index %d\n",
					c.Node(), c.Name(), c.Index())
				c.Delete()
			}
			return true
		}, nil)
	}()
}
