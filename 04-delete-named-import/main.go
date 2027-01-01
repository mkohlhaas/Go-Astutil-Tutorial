// Step 04: astutil.DeleteNamedImport
//
// DeleteNamedImport matches both the import name and the path. Pass "" as the
// name to delete an unaliased import ("\"log\""), or "_" / "." / an alias to
// delete a named one. All matching specs in all import declarations are
// deleted.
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
	"net/http"
	_ "net/http/pprof"
	myhttp "net/http"
)

func main() {
	fmt.Println(myhttp.StatusOK)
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

	fmt.Println("DeleteNamedImport(fset, f, \"myhttp\", \"net/http\") ->",
		astutil.DeleteNamedImport(fset, f, "myhttp", "net/http")) // true
	fmt.Println("DeleteNamedImport(fset, f, \"_\", \"net/http/pprof\") ->",
		astutil.DeleteNamedImport(fset, f, "_", "net/http/pprof")) // true
	fmt.Println("DeleteNamedImport(fset, f, \"\", \"net/http\") ->",
		astutil.DeleteNamedImport(fset, f, "", "net/http")) // true
	fmt.Println("DeleteNamedImport(fset, f, \"myhttp\", \"net/http\") again ->",
		astutil.DeleteNamedImport(fset, f, "myhttp", "net/http")) // false

	var buf bytes.Buffer
	if err := format.Node(&buf, fset, f); err != nil {
		panic(err)
	}
	fmt.Println("--- after ---")
	fmt.Print(buf.String())
}
