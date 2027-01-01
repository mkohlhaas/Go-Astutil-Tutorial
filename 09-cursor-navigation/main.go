// Step 09: Cursor navigation (Node, Parent, Name, Index)
//
// Every Apply callback receives a *Cursor describing the current node's slot
// in its parent. If p is c.Parent() and f is c.Name(), then
//
//	p.f            == c.Node()   when c.Index() < 0
//	p.f[c.Index()] == c.Node()   when c.Index() >= 0
//
// Index() is >= 0 only when the node lives in a slice (e.g. Decls, List,
// Specs, Args, Elts); it is -1 for single-node fields (e.g. Body, X, Fun).
package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"reflect"
	"strings"
	"text/tabwriter"

	"golang.org/x/tools/go/ast/astutil"
)

const src = `package main

func main() {
	_ = []int{1, 2}
}
`

func shortType(n ast.Node) string {
	if n == nil {
		return "<nil>"
	}
	return strings.TrimPrefix(fmt.Sprintf("%T", n), "*ast.")
}

// invariantOK verifies the Cursor's parent/field/index contract by reflection.
func invariantOK(c *astutil.Cursor) bool {
	parent := reflect.Indirect(reflect.ValueOf(c.Parent()))
	field := parent.FieldByName(c.Name())
	if !field.IsValid() {
		return false
	}
	if i := c.Index(); i >= 0 {
		if field.Kind() != reflect.Slice || i >= field.Len() {
			return false
		}
		field = field.Index(i)
	}
	return field.IsValid() && !field.IsNil() && field.Interface() == c.Node()
}

func main() {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "sample.go", src, parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		panic(err)
	}

	fmt.Println("--- input ---")
	fmt.Print(src)
	fmt.Println("--- cursor navigation ---")

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	_, _ = fmt.Fprintln(w, "Node\tParent\tName\tIndex\tinvariant")
	_, _ = fmt.Fprintln(w, "----\t------\t----\t-----\t---------")
	astutil.Apply(f, func(c *astutil.Cursor) bool {
		if c.Node() == nil {
			return true
		}
		_, _ = fmt.Fprintf(w, "%s\t%s\t%s\t%d\t%v\n",
			shortType(c.Node()), shortType(c.Parent()), c.Name(), c.Index(), invariantOK(c))
		return true
	}, nil)
	_ = w.Flush()
}
