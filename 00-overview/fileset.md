In Go's AST ecosystem, a **FileSet** (`*token.FileSet` from the standard library's `go/token` package) is a central coordinate map that translates compact integer positions inside AST nodes into human-readable file names, line numbers, and column offsets.

When you pass `fset` into functions in `astutil` (such as `AddImport`, `DeleteImport`, or `RewriteImport`), `astutil` uses it to understand where lines begin and end so it can accurately edit code and keep comments aligned.

## How It Works

- **Compact Node Positions.** Every node in a Go AST (`ast.Node`) stores its start and end locations as a `token.Pos`, which is just a single integer rather than a bulky struct containing filenames, line numbers, and columns.
- **Shared Address Space.** A `token.FileSet` acts like a virtual address space. As you parse one or more Go files using the same `FileSet`, each file is assigned a non-overlapping range of integers.
- **Position Resolution.** Calling `fset.Position(node.Pos())` looks up which file owns that integer range and calculates the exact file name, line number, and column number.

## Why `astutil` Requires It

Functions in `astutil` modify the structure of an `*ast.File` (for example, adding or grouping import statements). Because Go's AST stores comments separately from syntax nodes and associates them using `token.Pos` integers, `astutil` needs the `*token.FileSet` to:

- Determine line boundaries when grouping imports into paragraphs.
- Adjust or preserve line numbers so floating comments don't end up attached to the wrong lines of code after an edit.

## Minimal Example

```go
package main

import (
	"fmt"
	"go/format"
	"go/parser"
	"go/token"
	"os"

	"golang.org/x/tools/go/ast/astutil"
)

func main() {
	src := `package main

func main() {}
`
	// 1. Create a new FileSet to track positions
	fset := token.NewFileSet()

	// 2. Parse the source code using that FileSet
	file, err := parser.ParseFile(fset, "main.go", src,
		parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		panic(err)
	}

	// 3. Pass both fset and file to astutil
	astutil.AddImport(fset, file, "fmt")

	// 4. Use fset again when printing the modified AST back to code.
	//    format.Node (not go/printer) keeps imports and comments tidy after edits.
	if err := format.Node(os.Stdout, fset, file); err != nil {
		panic(err)
	}
}
```
