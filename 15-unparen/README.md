# Step 15 — Parenthesis removal with `ast.Unparen`

```go
func Unparen(e ast.Expr) ast.Expr
```

Strips any number of enclosing `*ast.ParenExpr` nodes from `e` and returns the
innermost expression (`(((1 + 2)))` → `*ast.BinaryExpr` → `1 + 2`).

Use **`go/ast.Unparen`** (standard library): `astutil.Unparen` is a deprecated
alias that just delegates to it. New code should call `ast.Unparen` directly.

It is useful when writing rewrites: parenthesized expressions appear as
`*ast.ParenExpr` wrappers, so pattern-matching code often calls `ast.Unparen`
before checking whether an expression is a `*ast.BinaryExpr` or a
`*ast.CallExpr`.

Run: `make run-15-unparen`

```text
--- input ---
package main

func main() {
	x := (((1 + 2)))
	_ = x
}
RHS before: *ast.ParenExpr
RHS after:  *ast.BinaryExpr
formatted expression: 1 + 2
```

## Things to try

- Wrap an identifier as `(x)` and observe that `ast.Unparen` returns an
  `*ast.Ident`, not a `*ast.ParenExpr`.
- Call `ast.Unparen` on an expression with no parentheses and confirm it
  returns the same node.

## Exercises

Implement `stripAllParens`: use `astutil.Apply` to replace each `*ast.ParenExpr`
with `ast.Unparen(pe)`, returning how many were replaced. Run:

```sh
make exercise-15-unparen
```
