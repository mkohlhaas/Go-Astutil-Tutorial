# Step 09 — `Cursor` navigation

```go
func (c *Cursor) Node() ast.Node   // the current node (may be nil)
func (c *Cursor) Parent() ast.Node // the node containing it
func (c *Cursor) Name() string     // the parent's field name holding it
func (c *Cursor) Index() int       // slice index, or -1 if not in a slice
```

A `Cursor` tells you not just *what* node you are visiting, but *where it sits*
in its parent. The invariant verified by reflection in this example is:

```go
// if c.Index() < 0:
c.Parent().<c.Name()> == c.Node()
// if c.Index() >= 0:
c.Parent().<c.Name()>[c.Index()] == c.Node()
```

Special cases to know:

- For the root `*ast.File`, `Parent()` is an internal dummy wrapper
  `struct{ ast.Node }` with `Name() == "Node"` and `Index() == -1`.
- `Index() >= 0` means the node lives in a slice (`Decls`, `List`, `Specs`,
  `Args`, `Elts`, ...). That is exactly what `Delete`, `InsertBefore`, and
  `InsertAfter` require (steps 11–12).
- Traversal order follows struct field order: for `FuncDecl` it visits `Name`,
  then `Type`, then `Body`.

Run: `make run-09-cursor-navigation`

```text
--- input ---
package main

func main() {
	_ = []int{1, 2}
}
--- cursor navigation ---
Node          Parent                Name    Index  invariant
----          ------                ----    -----  ---------
File          *struct { ast.Node }  Node    -1     true
Ident         File                  Name    -1     true
FuncDecl      File                  Decls   0      true
Ident         FuncDecl              Name    -1     true
FuncType      FuncDecl              Type    -1     true
FieldList     FuncType              Params  -1     true
BlockStmt     FuncDecl              Body    -1     true
AssignStmt    BlockStmt             List    0      true
Ident         AssignStmt            Lhs     0      true
CompositeLit  AssignStmt            Rhs     0      true
ArrayType     CompositeLit          Type    -1     true
Ident         ArrayType             Elt     -1     true
BasicLit      CompositeLit          Elts    0      true
BasicLit      CompositeLit          Elts    1      true
```

## Things to try

- Log `c.Name()` and `c.Index()` for every node and match each row against its
  parent field.
- Observe what `Parent`, `Name`, and `Index` return when `c.Node()` is `nil`.

## Exercises

Implement `slotOf` in `exercise.go`: walk with `astutil.Apply`, find `target`,
and report its parent's concrete type, field name, and index. Run:

```sh
make exercise-09-cursor-navigation
```
