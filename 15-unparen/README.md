# Step 15 — `Unparen`

```go
// Deprecated: use [ast.Unparen].
func Unparen(e ast.Expr) ast.Expr
```

Strips any number of enclosing `*ast.ParenExpr` nodes from `e` and returns the
innermost expression (`(((1 + 2)))` → `*ast.BinaryExpr` → `1 + 2`).

This is the entire "miscellaneous helpers" part of `astutil`, and it is
**deprecated**: it just delegates to `go/ast.Unparen`, which was added to the
standard library. New code should call `ast.Unparen` directly and let the
`//go:fix inline` directive migrate old call sites automatically.

It is still useful to understand when writing rewrites: parenthesized
expressions appear as `*ast.ParenExpr` wrappers, so pattern-matching code often
calls `ast.Unparen` before checking whether an expression is a `*ast.BinaryExpr`
or `*ast.CallExpr`.

Run: `go run ./15-unparen`

```text
--- input ---
package main

func main() {
	x := (((1 + 2)))
	_ = x
}
RHS before: *ast.ParenExpr
RHS after:  *ast.BinaryExpr
same as ast.Unparen(rhs): true
formatted expression: 1 + 2
```
