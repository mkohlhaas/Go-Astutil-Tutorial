// Step 06: checking whether an import is used with go/types
//
// astutil.UsesImport answers this question syntactically, but it relies on
// go/parser's syntactic object resolution (ast.Object, ast.Scope), which is
// deprecated. The reliable replacement is to type-check the file with
// go/types and inspect the *types.PkgName objects: every import declares a
// PkgName, and the import is used iff that PkgName appears in types.Info.Uses.
package main

import (
	"fmt"
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"strconv"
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

// A local variable named fmt shadows the import; the type checker resolves
// fmt.Println to that variable, so the import is unused.
const shadowed = `package main

import "fmt"

func main() {
	fmt := 42
	fmt.Println("hi")
}
`

// importStatuses type-checks f and returns the status of each imported path:
// "used", "unused", or "indeterminate" (for blank and dot imports, where usage
// cannot be decided from selector expressions).
func importStatuses(fset *token.FileSet, f *ast.File) map[string]string {
	info := &types.Info{
		Defs:      make(map[*ast.Ident]types.Object),
		Uses:      make(map[*ast.Ident]types.Object),
		Implicits: make(map[ast.Node]types.Object),
	}
	conf := types.Config{
		Importer: importer.Default(),
		// Type errors such as "imported and not used" are expected here; keep
		// going so Info is still populated.
		Error: func(error) {},
	}
	_, _ = conf.Check("sample", fset, []*ast.File{f}, info)

	// Collect every import's PkgName. Unnamed imports are recorded in Implicits.
	pkgNames := make(map[*ast.ImportSpec]*types.PkgName)
	for _, spec := range f.Imports {
		var obj types.Object
		if spec.Name != nil {
			obj = info.Defs[spec.Name]
		} else {
			obj = info.Implicits[spec]
		}
		if pn, ok := obj.(*types.PkgName); ok {
			pkgNames[spec] = pn
		}
	}

	statuses := make(map[string]string)
	for _, spec := range f.Imports {
		path, err := strconv.Unquote(spec.Path.Value)
		if err != nil {
			continue
		}
		if spec.Name != nil && (spec.Name.Name == "_" || spec.Name.Name == ".") {
			statuses[path] = "indeterminate"
			continue
		}
		pn := pkgNames[spec]
		if pn == nil {
			statuses[path] = "unresolved"
			continue
		}
		status := "unused"
		for _, obj := range info.Uses {
			if obj == pn {
				status = "used"
				break
			}
		}
		statuses[path] = status
	}
	return statuses
}

// parse uses parser.SkipObjectResolution: the deprecated object resolution is
// not needed because go/types computes what actually gets referenced.
func parse(fset *token.FileSet, name, source string) *ast.File {
	f, err := parser.ParseFile(fset, name, source, parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		panic(err)
	}
	return f
}

func main() {
	fset := token.NewFileSet()
	f := parse(fset, "sample.go", src)

	fmt.Println("--- input ---")
	fmt.Print(src)

	statuses := importStatuses(fset, f)
	for _, path := range []string{
		"fmt", "log", "net/http/pprof", "math", "path", "strings", "os",
	} {
		status, ok := statuses[path]
		if !ok {
			status = "not imported"
		}
		fmt.Printf("status(f, %q) -> %s\n", path, status)
	}

	shadowFile := parse(fset, "shadow.go", shadowed)
	fmt.Println("--- shadowed name ---")
	fmt.Print(shadowed)
	fmt.Println("status(shadowFile, \"fmt\") ->", importStatuses(fset, shadowFile)["fmt"])
}
