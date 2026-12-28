# Step 00 — Overview: the parse → transform → format pipeline

`golang.org/x/tools/go/ast/astutil` is a utility package built on top of the
standard library's `go/ast`. It adds four groups of features:

1. **Import editing** — `AddImport`, `AddNamedImport`, `DeleteImport`,
   `DeleteNamedImport`, `RewriteImport`, `UsesImport`, `Imports`
2. **Tree rewriting** — `Apply`, `ApplyFunc`, `Cursor`
3. **Source-position queries** — `PathEnclosingInterval`, `NodeDescription`
4. **Parenthesis removal** — `Unparen`

`astutil` never touches files on disk. Every function operates on an `ast.Node`
you already parsed, so the workflow is always:

```go
fset := token.NewFileSet()
f, err := parser.ParseFile(fset, "sample.go", src, parser.ParseComments)
// change or query f with astutil
var buf bytes.Buffer
format.Node(&buf, fset, f)
```

Two things to remember throughout the tutorial:

- Most import functions need the `*token.FileSet` because they inspect line and
  column positions to decide where a new import belongs and how to group it.
- Printing with `format.Node` (rather than `go/printer.Fprint` directly) keeps
  import declarations and comments tidy after `astutil` has edited them.

This example uses `astutil.Apply` only to print and count `*ast.Ident` nodes,
without modifying the tree. Each identifier is printed with `fmt.Println(n)`,
which works because `*ast.Ident` implements `String()` by returning its name.
Run it with:

```sh
make run-00-overview
```

Expected output:

```text
main
main
fmt
Println
--- input ---
package main

import "fmt"

func main() {
	fmt.Println("hello", 42)
}
--- identifiers found: 4 ---
--- formatted output ---
package main

import "fmt"

func main() {
	fmt.Println("hello", 42)
}
```

The four identifiers, in traversal order, are `main` (the package name),
`main` (the function name), `fmt`, and `Println`. Next: adding imports.
