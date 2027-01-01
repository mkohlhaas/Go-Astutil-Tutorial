// Step 10: Cursor.Replace
//
// Replace swaps the node at the cursor's slot for another ast.Node. It works
// for single-node fields AND slice elements, including replacing the root
// *ast.File (with another *ast.File). Important: Apply does NOT walk the
// replacement node. Always assign the return value of Apply.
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
	x := 1 + 2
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

	replacements := 0
	sawReplacement := 0
	f = astutil.Apply(f, func(c *astutil.Cursor) bool {
		lit, ok := c.Node().(*ast.BasicLit)
		if !ok {
			return true
		}
		if lit.Value == "40" {
			sawReplacement++
		}
		if lit.Value != "2" {
			return true
		}
		fmt.Printf("replacing %s in %s.%s[%d]\n", lit.Value,
			shortType(c.Parent()), c.Name(), c.Index())
		c.Replace(&ast.BasicLit{Kind: token.INT, Value: "40"})
		replacements++
		return false // do not walk the removed node
	}, nil).(*ast.File)

	fmt.Println("replacements:", replacements)
	fmt.Println("times Apply walked the replacement node:", sawReplacement)

	var buf bytes.Buffer
	if err := format.Node(&buf, fset, f); err != nil {
		panic(err)
	}
	fmt.Println("--- after ---")
	fmt.Print(buf.String())
}

func shortType(n ast.Node) string {
	return fmt.Sprintf("%T", n)
}
