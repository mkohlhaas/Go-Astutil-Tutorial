# Step 14 — `NodeDescription`

```go
func NodeDescription(n ast.Node) string
```

Returns a short human-readable label for the concrete type of `n`, intended
for user interfaces (tooltips, status bars, hover text).

The first half of the example walks a small file with `ast.Inspect` and prints
the description of each distinct node type. The second half pairs
`NodeDescription` with `PathEnclosingInterval` (step 13) to describe the whole
ancestor chain at `p.X`, from the innermost `*ast.SelectorExpr` up to
`*ast.File` — the typical shape of an editor "describe node at cursor" feature.

The descriptions are generic by design: `NodeDescription` uses only the
concrete node type, not the surrounding path, so an `*ast.Field` is described
the same whether it is a struct field, parameter, or method.

Run: `make run-14-node-description`

```text
--- input ---
package main

import "fmt"

type Point struct {
	X, Y int
}

func (p Point) String() string {
	return fmt.Sprint(p.X, p.Y)
}
--- descriptions of concrete node types ---
*ast.File              -> "source file"
*ast.Ident             -> "identifier"
*ast.GenDecl           -> "import declaration"
*ast.ImportSpec        -> "import specification"
*ast.BasicLit          -> "basic literal"
*ast.TypeSpec          -> "type specification"
*ast.StructType        -> "struct type"
*ast.FieldList         -> "field/method/parameter list"
*ast.Field             -> "field/method/parameter"
*ast.FuncDecl          -> "function declaration"
*ast.FuncType          -> "function type"
*ast.BlockStmt         -> "block"
*ast.ReturnStmt        -> "return statement"
*ast.CallExpr          -> "function call"
*ast.SelectorExpr      -> "selector"

--- path at "p.X" (exact=true), innermost first ---
  0: *ast.SelectorExpr      -> "selector"
  1: *ast.CallExpr          -> "function call"
  2: *ast.ReturnStmt        -> "return statement"
  3: *ast.BlockStmt         -> "block"
  4: *ast.FuncDecl          -> "function declaration"
  5: *ast.File              -> "source file"
```

## Things to try

- Print `NodeDescription` for every node in the path, not just `path[0]`.
- Compare the description of different literal kinds.

## Exercises

Implement `describeAt`: combine `PathEnclosingInterval` and
`astutil.NodeDescription` to describe the innermost node at a byte offset. Run:

```sh
make exercise-14-node-description
```
