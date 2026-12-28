// Step 06: astutil.UsesImport
//
// UsesImport reports whether an import appears to be used, based purely on
// syntax: it looks for selector expressions whose X is an unresolved top-level
// identifier matching the import's name. The file must be parsed WITH object
// resolution (the default) or UsesImport panics.
package main

import (
	"fmt"
	"go/parser"
	"go/token"

	"golang.org/x/tools/go/ast/astutil"
)

const src = `package main

import (
	"fmt"
	"log"
	_ "net/http/pprof"
	. "math"
	mypath "path"
	"strings"
)

func main() {
	fmt.Println("hi")
	_ = mypath.Join
	_ = Pi
	_ = strings.TrimSpace
}
`

// A local variable named fmt shadows the import, so fmt.Println refers to the
// resolved local object rather than the package (go/parser does no type check).
const shadowed = `package main

import "fmt"

func main() {
	fmt := 42
	fmt.Println("hi")
}
`

func main() {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "sample.go", src, parser.ParseComments)
	if err != nil {
		panic(err)
	}

	fmt.Println("--- input ---")
	fmt.Print(src)
	for _, path := range []string{
		"fmt", "log", "net/http/pprof", "math", "path", "strings", "os",
	} {
		fmt.Printf("UsesImport(f, %q) -> %v\n", path, astutil.UsesImport(f, path))
	} // true false true true true true false

	shadowFile, err := parser.ParseFile(fset, "shadow.go", shadowed, 0)
	if err != nil {
		panic(err)
	}
	fmt.Println("--- shadowed name ---")
	fmt.Print(shadowed)
	fmt.Println("UsesImport(shadowFile, \"fmt\") ->", astutil.UsesImport(shadowFile, "fmt")) // false

	// With SkipObjectResolution, f.Scope is nil and UsesImport panics.
	noObjects, err := parser.ParseFile(fset, "skip.go", src, parser.SkipObjectResolution)
	if err != nil {
		panic(err)
	}
	fmt.Println("--- without object resolution ---")
	func() {
		defer func() {
			if r := recover(); r != nil {
				fmt.Println("panic:", r)
			}
		}()
		astutil.UsesImport(noObjects, "fmt") // panics
	}()
}
