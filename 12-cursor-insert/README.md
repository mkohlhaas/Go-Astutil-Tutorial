# Step 12 — `Cursor.InsertBefore` and `Cursor.InsertAfter`

```go
func (c *Cursor) InsertBefore(n ast.Node)
func (c *Cursor) InsertAfter(n ast.Node)
```

Insert a node immediately before or after the current node in its containing
slice — for example, adding statements to a `BlockStmt.List`, fields to a
`FieldList.List`, or specs to a `GenDecl.Specs`.

Key behaviors:

- **Slice-only.** Both panic if `c.Index() < 0`. The last part of the example
  calls `InsertAfter` on `(*ast.FuncDecl).Body` and shows
  `panic: InsertAfter node not contained in slice`.
- **Index shifts.** `InsertBefore` increments `c.Index()` so subsequent
  `InsertBefore` calls stack in order; `InsertAfter` adjusts the iterator so
  the inserted node is skipped. Notice the index changing from `0` to `1`.
- **Inserted nodes are not walked**, which is what lets you insert statements
  containing the same node types you are matching without recursing forever.
- As with `Replace`, inserted nodes carry zero `token.Pos` values;
  `format.Node` formats them in place.

Run: `make run-12-cursor-insert`

```text
--- input ---
package main

func main() {
	println("target")
}
index before InsertBefore: 0
index after  InsertBefore: 1
times Apply walked an inserted node: 0
--- after ---
package main

func main() {
	println("before")
	println("target")
	println("after")
}
--- InsertAfter on a non-slice node ---
calling InsertAfter on (*ast.BlockStmt), index -1
panic: InsertAfter node not contained in slice
```

## Things to try

- Insert after the last statement in the block and inspect the result.
- Call `InsertBefore` on a single-node field (such as `FuncDecl.Body`) to see
  the panic.

## Exercises

Implement `insertAfterPrintln`: use `Cursor.InsertAfter` (and `printlnStmt`) to
insert a `println(msg)` statement after every `println(target)` statement,
returning the number inserted. Run:

```sh
make exercise-12-cursor-insert
```
