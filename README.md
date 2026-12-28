# A Step-by-Step Tutorial on `golang.org/x/tools/go/ast/astutil`

`astutil` is the companion to Go's `go/ast` package. It makes two things easy that
are painful with `go/ast` alone: **managing imports** and **rewriting a syntax
tree** (plus a couple of helpers for source positions and parentheses).

This tutorial walks through **every exported symbol** of the package, one
concept per directory. Each directory is a small, self-contained `main` program
with its own `README.md` explaining the API and showing the expected output.
There are no exercises or solutions — just runnable examples to read and run.

## Layout

| Step | Directory | API covered |
| --- | --- | --- |
| 00 | `00-overview` | The parse → transform → format pipeline |
| 01 | `01-add-import` | `AddImport` |
| 02 | `02-add-named-import` | `AddNamedImport` |
| 03 | `03-delete-import` | `DeleteImport` |
| 04 | `04-delete-named-import` | `DeleteNamedImport` |
| 05 | `05-rewrite-import` | `RewriteImport` |
| 06 | `06-uses-import` | `UsesImport` |
| 07 | `07-imports-grouping` | `Imports` |
| 08 | `08-apply-basics` | `Apply`, `ApplyFunc` |
| 09 | `09-cursor-navigation` | `Cursor.Node`, `Parent`, `Name`, `Index` |
| 10 | `10-cursor-replace` | `Cursor.Replace` |
| 11 | `11-cursor-delete` | `Cursor.Delete` |
| 12 | `12-cursor-insert` | `Cursor.InsertBefore`, `InsertAfter` |
| 13 | `13-path-enclosing-interval` | `PathEnclosingInterval` |
| 14 | `14-node-description` | `NodeDescription` |
| 15 | `15-unparen` | `Unparen` |

### Chapter 1 — Imports (01–07)
Adding, naming, deleting, rewriting, checking usage, and grouping imports.
All of these take a `*token.FileSet` (except `UsesImport`) and a `*ast.File`,
and return a `bool` telling you whether anything changed (except `Imports`).

### Chapter 2 — Rewriting a tree (08–12)
`Apply` walks an AST and hands you a `*Cursor` for each node so you can inspect
its position in the tree and replace, delete, or insert nodes safely.

### Chapter 3 — Source positions (13–14)
Map a byte/character range back to the chain of AST nodes enclosing it, and
describe nodes in human-readable form (the basis of editor tooling).

### Chapter 4 — Small helper (15)
`Unparen`, a thin deprecated wrapper around `go/ast.Unparen`.

## How to run

From this directory:

```sh
go run ./00-overview
go run ./01-add-import
# ... or run every step in order
for d in [0-9][0-9]-*; do echo "== $d"; go run "./$d"; done
```

The `Makefile` wraps these commands: `make run` runs all steps,
`make step STEP=03-delete-import` runs one, `make check` runs `fmtcheck`,
`vet`, `build`, and `test`, and `make help` lists all targets.

`go.mod` pins `golang.org/x/tools v0.54.0`. Every example uses the same basic
pipeline:

```go
fset := token.NewFileSet()
f, err := parser.ParseFile(fset, "sample.go", src, parser.ParseComments)
// ... call astutil ...
var buf bytes.Buffer
format.Node(&buf, fset, f)
```

`format.Node` is used to print the resulting AST; unlike `go/printer` alone it
keeps import positions and comments consistent with the edits `astutil` makes.

## Go version

Verified with the installed Go 1.27.5 (`go1.27.5-X:nodwarf5 linux/amd64`):
`go build ./...`, `go vet ./...`, and all 16 `go run ./NN-*` programs succeed,
and each step's actual output matches the expected output in its `README.md`.

`go.mod` declares `go 1.26.0` because `golang.org/x/tools v0.54.0` itself
requires Go 1.26.0. Go 1.26.x and newer — including 1.27.5 — build with no
toolchain download (`GOTOOLCHAIN=auto` keeps the local Go). The examples use
only stable `go/parser`, `go/ast`, `go/format`, `go/token`, and `astutil` APIs,
with no 1.27-only features; on an older Go installation with
`GOTOOLCHAIN=auto`, Go will fetch 1.26.0 automatically.
