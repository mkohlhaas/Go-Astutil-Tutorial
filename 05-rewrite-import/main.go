// Step 05: astutil.RewriteImport
//
// RewriteImport changes every import spec with oldPath to newPath. Unlike
// DeleteImport, it matches by path regardless of the import's name, so aliases
// and comments stay intact. It returns true if at least one spec was rewritten.
package main

import (
	"bytes"
	"fmt"
	"go/format"
	"go/parser"
	"go/token"

	"golang.org/x/tools/go/ast/astutil"
)

const src = `package main

import (
	"fmt" // used for output
	oldpkg "example.com/old/lib"
)

func main() {
	fmt.Println(oldpkg.Value())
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

	fmt.Println("RewriteImport(fset, f, \"example.com/old/lib\", \"example.com/new/lib\") ->",
		astutil.RewriteImport(fset, f, "example.com/old/lib", "example.com/new/lib")) // true
	fmt.Println("RewriteImport(fset, f, \"example.com/old/lib\", \"example.com/new/lib\") again ->",
		astutil.RewriteImport(fset, f, "example.com/old/lib", "example.com/new/lib")) // false

	var buf bytes.Buffer
	if err := format.Node(&buf, fset, f); err != nil {
		panic(err)
	}
	fmt.Println("--- after ---")
	fmt.Print(buf.String())
}
