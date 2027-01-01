// Step 12: Cursor.InsertBefore and Cursor.InsertAfter
//
// Both insert a new node into the containing slice around the current node,
// and both require the current node to be in a slice (otherwise they panic).
// Inserted nodes are NOT walked by Apply. InsertBefore increments c.Index().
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
	println("target")
}
`

func printlnStmt(msg string) *ast.ExprStmt {
	return &ast.ExprStmt{X: &ast.CallExpr{
		Fun:  &ast.Ident{Name: "println"},
		Args: []ast.Expr{&ast.BasicLit{Kind: token.STRING, Value: fmt.Sprintf("%q", msg)}},
	}}
}

func isTarget(c *astutil.Cursor) bool {
	stmt, ok := c.Node().(*ast.ExprStmt)
	if !ok {
		return false
	}
	call, ok := stmt.X.(*ast.CallExpr)
	if !ok || len(call.Args) != 1 {
		return false
	}
	lit, ok := call.Args[0].(*ast.BasicLit)
	return ok && lit.Value == `"target"`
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

	seenInserted := 0
	f = astutil.Apply(f, func(c *astutil.Cursor) bool {
		if lit, ok := c.Node().(*ast.BasicLit); ok {
			if lit.Value == `"before"` || lit.Value == `"after"` {
				seenInserted++
			}
		}
		if !isTarget(c) {
			return true
		}
		fmt.Println("index before InsertBefore:", c.Index())
		c.InsertBefore(printlnStmt("before"))
		fmt.Println("index after  InsertBefore:", c.Index())
		c.InsertAfter(printlnStmt("after"))
		return true
	}, nil).(*ast.File)

	fmt.Println("times Apply walked an inserted node:", seenInserted)

	var buf bytes.Buffer
	if err := format.Node(&buf, fset, f); err != nil {
		panic(err)
	}
	fmt.Println("--- after ---")
	fmt.Print(buf.String())

	fmt.Println("--- InsertAfter on a non-slice node ---")
	func() {
		defer func() {
			fmt.Println("panic:", recover())
		}()
		astutil.Apply(parse(), func(c *astutil.Cursor) bool {
			if _, ok := c.Node().(*ast.BlockStmt); ok {
				fmt.Printf("calling InsertAfter on (%T), index %d\n", c.Node(), c.Index())
				c.InsertAfter(printlnStmt("illegal"))
			}
			return true
		}, nil)
	}()
}
