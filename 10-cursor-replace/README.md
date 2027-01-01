# Step 10 — `Cursor.Replace`

```go
func (c *Cursor) Replace(n ast.Node)
```

Replaces the node at `c`'s slot with `n`, whether that slot is a single field
(such as `*ast.BinaryExpr.Y`) or an element of a slice.

Key behaviors:

- **Assign the result of `Apply`.** If you replace the root `*ast.File` (which
  requires the replacement to also be a `*ast.File`), `Apply` returns that new
  root rather than mutating your original pointer.
- **The replacement is not walked.** `Apply` does not descend into `n`; this
  prevents infinite loops when a rewrite re-inserts a node of the same kind.
  The example counts how often `Apply` sees the inserted `"40"` literal: zero.
- Return `false` from `pre` after replacing a node so the traversal does not
  continue into the removed original node.
- Newly created nodes have zero `token.Pos` values; `format.Node` prints them
  using the surrounding positions. For complex edits, you may need to set
  positions or rely on `format.Node`/`go/printer` to place them.

Run: `make run-10-cursor-replace`

```text
--- input ---
package main

func main() {
	x := 1 + 2
	_ = x
}
replacing 2 in *ast.BinaryExpr.Y[-1]
replacements: 1
times Apply walked the replacement node: 0
--- after ---
package main

func main() {
	x := 1 + 40
	_ = x
}
```

## Things to try

- Replace an `*ast.Ident` instead of a literal and verify that only that node
  changes (cursor replacement is syntax-only).
- Return `true` after replacing and watch whether the old node's children are
  walked.

## Exercises

Implement `replaceIntLits`: replace every `token.INT` literal with value `from`
by a new literal with value `to` using `Cursor.Replace`, returning the number
of replacements. Return `false` after replacing so the replacement is not
walked. Run:

```sh
make exercise-10-cursor-replace
```
