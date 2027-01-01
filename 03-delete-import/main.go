// Step 03: astutil.DeleteImport
//
// DeleteImport removes all unnamed imports of a given path, across every
// import declaration in the file. An empty import declaration is removed too.
// Named imports (alias, "_", ".") are NOT matched; use DeleteNamedImport.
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
	"fmt"
	"log"
)

import (
	_ "net/http/pprof"
	"log"
)

func main() {
	fmt.Println("hello")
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

	fmt.Println("DeleteImport(fset, f, \"log\") ->", astutil.DeleteImport(fset, f, "log"))       // true
	fmt.Println("DeleteImport(fset, f, \"log\") again ->", astutil.DeleteImport(fset, f, "log")) // false
	// "_ \"net/http/pprof\"" has a name, so DeleteImport does not touch it.
	fmt.Println("DeleteImport(fset, f, \"net/http/pprof\") ->",
		astutil.DeleteImport(fset, f, "net/http/pprof")) // false

	var buf bytes.Buffer
	if err := format.Node(&buf, fset, f); err != nil {
		panic(err)
	}
	fmt.Println("--- after ---")
	fmt.Print(buf.String())
}
