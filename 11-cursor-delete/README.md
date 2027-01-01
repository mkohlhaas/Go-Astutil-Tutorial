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
- It adjusts the iterator state so the walk continues with the next element.
  Return `false` from `pre` after deleting so the removed node's children are
  not visited.
- Because the original `token.FileSet` line numbers are unchanged, deleting a
  statement can leave a blank line in `format.Node`'s output (visible between
  the two `println` calls). Import deletion uses `fset.File(...).MergeLine`
  for this; `Cursor.Delete` does not.

Run: `make run-11-cursor-delete`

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

## Things to try

- Delete the first or last statement in the block and inspect the formatting.
- Call `Delete` on a node with `Index() < 0` to see the panic message.

## Exercises

Implement `deletePrintlnCalls`: use `Cursor.Delete` to remove every `println`
statement with the given message, returning the number deleted. Return `false`
after deleting so the removed node's children are not visited. Run:

```sh
make exercise-11-cursor-delete
```
