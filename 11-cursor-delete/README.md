# Step 11 — `Cursor.Delete`

```go
func (c *Cursor) Delete()
```

Deletes the current node from its containing slice.

Key behaviors:

- **Slice-only.** `Delete` calls `panic("Delete node not contained in slice")`
  when `c.Index() < 0`. The second half of the example calls it on the
  `*ast.BlockStmt` held by `(*ast.FuncDecl).Body` (a single field) and shows
  the panic.
- **Special case:** if the current node is an `*ast.File`, `Delete` removes it
  from its parent `*ast.Package.Files` map instead.
- It adjusts the iterator state so the walk continues with the next element.
  Return `false` from `pre` after deleting so the removed node's children are
  not visited.
- Because the original `token.FileSet` line numbers are unchanged, deleting a
  statement can leave a blank line in `format.Node`'s output (visible between
  the two `println` calls). Import deletion uses `fset.File(...).MergeLine`
  for this; `Cursor.Delete` does not.

Run: `go run ./11-cursor-delete`

```text
--- input ---
package main

func main() {
	println("keep")
	println("drop")
	println("keep too")
}
deleting (*ast.BlockStmt).List[1]
deleted: 1
--- after ---
package main

func main() {
	println("keep")

	println("keep too")
}
--- Delete on a non-slice node ---
calling Delete on (*ast.BlockStmt), field "Body", index -1
panic: Delete node not contained in slice
```
