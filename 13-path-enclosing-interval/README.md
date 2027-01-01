# Step 13 — `PathEnclosingInterval`

```go
func PathEnclosingInterval(root *ast.File, start, end token.Pos) (path []ast.Node, exact bool)
```

Given a source interval `[start, end)`, returns the chain of AST nodes that
enclose it: `path[0]` is the innermost node and the final element is always
`root` (the `*ast.File`). This is the core primitive behind "what is under the
cursor?" in editors and linters.

How to feed it positions: convert byte offsets in your source string to
`token.Pos` with `fset.File(f.Package).Pos(offset)` (see `pos` in the example).

Behavior to notice:

- **Whitespace tolerance.** Adjacent whitespace counts as part of a node, so
  selecting `1 + 2` yields `*ast.BinaryExpr` with `exact=true`.
- **Token-aware.** Tokens participate in the search but never appear in
  `path`: selecting just `+` yields the enclosing `*ast.BinaryExpr`.
- **Zero-width selections.** If `start == end`, the 1-character interval
  following `start` is used, so placing the caret on `+` also gives
  `*ast.BinaryExpr`.
- **`exact`** is `true` when the interval contains only `path[0]` and perhaps
  adjacent whitespace; it is `false` when the interval overlaps multiple
  children of `path[0]` (`:= 1` spans several children of `AssignStmt`) or
  covers only interior whitespace (the blank line between declarations gives
  just `*ast.File`, `exact=false`).
- The path is never empty.

Run: `make run-13-path-enclosing-interval`

```text
--- input ---
package main

import "fmt"

func main() {
	x := 1 + 2
	fmt.Println(x)
}

exact expression `1 + 2` [48:53) -> exact=true
  0: *ast.BinaryExpr
  1: *ast.AssignStmt
  2: *ast.BlockStmt
  3: *ast.FuncDecl
  4: *ast.File

single token `+` [50:51) -> exact=true
  0: *ast.BinaryExpr
  1: *ast.AssignStmt
  2: *ast.BlockStmt
  3: *ast.FuncDecl
  4: *ast.File

zero-width at `+` [50:50) -> exact=true
  0: *ast.BinaryExpr
  1: *ast.AssignStmt
  2: *ast.BlockStmt
  3: *ast.FuncDecl
  4: *ast.File

spans `:= 1` (multiple children) [45:50) -> exact=false
  0: *ast.AssignStmt
  1: *ast.BlockStmt
  2: *ast.FuncDecl
  3: *ast.File

blank line between decls [26:27) -> exact=false
  0: *ast.File
```

## Things to try

- Query an offset inside a comment or whitespace and inspect the path and
  `exact`.
- Compare `exact` for a zero-width interval and a one-byte interval.

## Exercises

Implement `identAt` in `exercise.go`: convert the byte offset with
`fset.File(f.Package).Pos(offset)`, query `astutil.PathEnclosingInterval`, and
return the innermost `*ast.Ident` if the path contains one. Run:

```sh
make exercise-13-path-enclosing-interval
```
