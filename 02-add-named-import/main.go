// Step 02: astutil.AddNamedImport
//
// AddNamedImport adds an import with an explicit name: an alias, a blank
// import ("_"), or a dot import ("."). An empty name behaves like AddImport.
// Identity is the (name, path) pair, so the same path can be imported twice
// under different names.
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

import "fmt"

func main() {
	fmt.Println(pathpkg.Join("a", "b"))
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

	fmt.Println("AddNamedImport(fset, f, \"pathpkg\", \"path\") ->",
		astutil.AddNamedImport(fset, f, "pathpkg", "path")) // true
	fmt.Println("AddNamedImport(fset, f, \"pathpkg\", \"path\") again ->",
		astutil.AddNamedImport(fset, f, "pathpkg", "path")) // false
	fmt.Println("AddNamedImport(fset, f, \"_\", \"net/http/pprof\") ->",
		astutil.AddNamedImport(fset, f, "_", "net/http/pprof")) // true
	fmt.Println("AddNamedImport(fset, f, \".\", \"math\") ->",
		astutil.AddNamedImport(fset, f, ".", "math")) // true
	// Same path, different name: considered a distinct import.
	fmt.Println("AddNamedImport(fset, f, \"\", \"path\") ->",
		astutil.AddNamedImport(fset, f, "", "path")) // true

	var buf bytes.Buffer
	if err := format.Node(&buf, fset, f); err != nil {
		panic(err)
	}
	fmt.Println("--- after ---")
	fmt.Print(buf.String())
}
