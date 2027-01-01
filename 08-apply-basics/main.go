// Step 08: astutil.Apply and ApplyFunc
//
// Apply walks an AST in pre-order and post-order. The bool returned by a hook
// controls traversal:
//   - pre returning false skips the node's children AND its post call
//   - post returning false terminates the entire walk
//
// Apply returns the (possibly modified) root node.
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

func main() {
	x := 1 + 2
	_ = x
}
`

func shortType(n ast.Node) string {
	return strings.TrimPrefix(fmt.Sprintf("%T", n), "*ast.")
}

func interesting(n ast.Node) bool {
	switch n.(type) {
	case *ast.File, *ast.FuncDecl, *ast.BlockStmt, *ast.AssignStmt,
		*ast.BinaryExpr, *ast.Ident, *ast.BasicLit:
		return true
	}
	return false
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
	fmt.Println("--- input ---")
	fmt.Print(src)

	fmt.Println("--- 1. pre + post (full walk) ---")
	depth := 0
	astutil.Apply(parse(), func(c *astutil.Cursor) bool {
		if interesting(c.Node()) {
			fmt.Printf("%spre  %s\n", strings.Repeat("  ", depth), shortType(c.Node()))
		}
		depth++
		return true
	}, func(c *astutil.Cursor) bool {
		depth--
		if interesting(c.Node()) {
			fmt.Printf("%spost %s\n", strings.Repeat("  ", depth), shortType(c.Node()))
		}
		return true
	})

	fmt.Println("--- 2. pre returns false (prune a AssignStmt subtree) ---")
	astutil.Apply(parse(), func(c *astutil.Cursor) bool {
		if _, ok := c.Node().(*ast.AssignStmt); ok {
			fmt.Println("  prune", shortType(c.Node()))
			return false
		}
		if interesting(c.Node()) {
			fmt.Println("  visit", shortType(c.Node()))
		}
		return true
	}, nil)

	fmt.Println("--- 3. post returns false (stop the walk when encountering BasicLit) ---")
	f := parse()
	result := astutil.Apply(f, nil, func(c *astutil.Cursor) bool {
		if interesting(c.Node()) {
			fmt.Println("  post", shortType(c.Node()))
			if _, ok := c.Node().(*ast.BasicLit); ok {
				fmt.Println("  abort traversal")
				return false
			}
			return true
		}
		return true
	})
	fmt.Println("returned root is the original *ast.File:", result == f)
}
