// Step 01: astutil.AddImport
//
// AddImport adds an unaliased import path to a file if it is not already there.
// It returns true when it made a change, false when the import was present.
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
	"log"

	"example.com/app"
)

func main() {
	log.Println(app.Name())
	fmt.Println("done")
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

	added := astutil.AddImport(fset, f, "fmt")
	fmt.Println("AddImport(fset, f, \"fmt\") ->", added) // true

	// Calling it again is a no-op: the import already exists.
	addedAgain := astutil.AddImport(fset, f, "fmt")
	fmt.Println("AddImport(fset, f, \"fmt\") again ->", addedAgain) // false

	var buf bytes.Buffer
	if err := format.Node(&buf, fset, f); err != nil {
		panic(err)
	}
	fmt.Println("--- after ---")
	fmt.Print(buf.String())
}
