# Step 08 — `Apply` and `ApplyFunc`

```go
type ApplyFunc func(*Cursor) bool
func Apply(root ast.Node, pre, post ApplyFunc) (result ast.Node)
```

`Apply` walks an AST recursively, calling `pre` before a node's children and
`post` after them. Both hooks are optional (`nil` is fine), and both receive a
`*Cursor` describing the current node. `ApplyFunc`'s return value controls the
walk:

| Hook returns | Effect |
| --- | --- |
| `pre` → `true` | walk children, then call `post` |
| `pre` → `false` | skip children **and** skip `post` for this node |
| `post` → `true` | continue the walk |
| `post` → `false` | **terminate** the entire walk immediately |

Other details:

- Only fields holding AST nodes are treated as children; `token.Pos`, scopes,
  objects, and basic fields (strings, etc.) are ignored.
- Children are visited in the order their fields appear in the `go/ast` struct
  definitions.
- `pre` and `post` are called for **nil** children too, so check `c.Node() != nil`
  before type-asserting. (Run 1 in the example filters via `interesting()`.)
- `Apply` **returns the root**, which may differ from the input if the root was
  replaced. Always assign it back: `f = astutil.Apply(f, ...).(*ast.File)`.
- `Apply` uses reflection, so it is slower than `ast.Inspect` for read-only
  traversal; use `Apply` when you need `Cursor` edits.
- See [`ast-traversal.md`](ast-traversal.md) for a worked pre/post traversal
  trace and AST diagram.

The example shows three runs on the same source: a full pre/post walk, pruning
both `AssignStmt` subtrees from `pre`, and aborting at the first `*ast.BasicLit`
from `post`.

Run: `make run-08-apply-basics`

```text
--- input ---
package main

func main() {
	x := 1 + 2
	_ = x
}
--- 1. pre + post (full walk) ---
pre  File
  pre  Ident
  post Ident
  pre  FuncDecl
    pre  Ident
    post Ident
    pre  BlockStmt
      pre  AssignStmt
        pre  Ident
        post Ident
        pre  BinaryExpr
          pre  BasicLit
          post BasicLit
          pre  BasicLit
          post BasicLit
        post BinaryExpr
      post AssignStmt
      pre  AssignStmt
        pre  Ident
        post Ident
        pre  Ident
        post Ident
      post AssignStmt
    post BlockStmt
  post FuncDecl
post File
--- 2. pre returns false (prune a AssignStmt subtree) ---
  visit File
  visit Ident
  visit FuncDecl
  visit Ident
  visit BlockStmt
  prune AssignStmt
  prune AssignStmt
--- 3. post returns false (stop the walk when encountering BasicLit) ---
  post Ident
  post Ident
  post Ident
  post BasicLit
  abort traversal
returned root is the original *ast.File: true
```

## Things to try

- Count every node visited by `pre` and compare it with the number of
  interesting nodes.
- Return `false` from `post` on a different node type and observe where the
  walk stops.

## Exercises

Implement `countCallsTo` in `exercise.go`: use `astutil.Apply` to count
`*ast.CallExpr` nodes whose `Fun` is an `*ast.Ident` with the given name. Run:

```sh
make exercise-08-apply-basics
```
