# A Step-by-Step Tutorial on `golang.org/x/tools/go/ast/astutil`

`astutil` is the companion to Go's `go/ast` package. It makes two things easy that
are painful with `go/ast` alone: **managing imports** and **rewriting a syntax
tree** (plus a couple of helpers for source positions and parentheses).

This tutorial walks through **every non-deprecated exported symbol** of the
package, one concept per directory. Each directory is a small, self-contained
`main` program with its own `README.md` explaining the API and showing the
expected output, plus `exercise.go` / `exercise_test.go` for practice. Exercise
files use the `exercise` build tag: `make test` skips them until you opt in with
`make exercises` or `make exercise-<step>` (though `make check` still vets
them). No solutions are committed; the exercise tests define the expected
behavior. The two deprecated
helpers (`UsesImport` and `Unparen`) are covered only as migration notes
pointing to `go/types` and `go/ast.Unparen`.

## Layout

| Step | Directory | API covered |
| --- | --- | --- |
| 00 | `00-overview` | The parse → transform → format pipeline |
| 01 | `01-add-import` | `AddImport` |
| 02 | `02-add-named-import` | `AddNamedImport` |
| 03 | `03-delete-import` | `DeleteImport` |
| 04 | `04-delete-named-import` | `DeleteNamedImport` |
| 05 | `05-rewrite-import` | `RewriteImport` |
| 06 | `06-uses-import` | Checking import usage with `go/types` (replaces deprecated `UsesImport`) |
| 07 | `07-imports-grouping` | `Imports` |
| 08 | `08-apply-basics` | `Apply`, `ApplyFunc` |
| 09 | `09-cursor-navigation` | `Cursor.Node`, `Parent`, `Name`, `Index` |
| 10 | `10-cursor-replace` | `Cursor.Replace` |
| 11 | `11-cursor-delete` | `Cursor.Delete` |
| 12 | `12-cursor-insert` | `Cursor.InsertBefore`, `InsertAfter` |
| 13 | `13-path-enclosing-interval` | `PathEnclosingInterval` |
| 14 | `14-node-description` | `NodeDescription` |
| 15 | `15-unparen` | `ast.Unparen` (replaces deprecated `astutil.Unparen`) |

### Chapter 1 — Imports (01–07)
Adding, naming, deleting, rewriting, and grouping imports with `astutil`,
plus a `go/types` recipe for checking whether an import is used. Steps 01–05
and 07 take a `*token.FileSet` and a `*ast.File`, and return a `bool` telling
you whether anything changed (except `Imports`).

### Chapter 2 — Rewriting a tree (08–12)
`Apply` walks an AST and hands you a `*Cursor` for each node so you can inspect
its position in the tree and replace, delete, or insert nodes safely.

### Chapter 3 — Source positions (13–14)
Map a byte/character range back to the chain of AST nodes enclosing it, and
describe nodes in human-readable form (the basis of editor tooling).

### Chapter 4 — Parenthesis removal (15)
`go/ast.Unparen`, the standard-library replacement for the deprecated
`astutil.Unparen`.

See [`API-REFERENCE.md`](API-REFERENCE.md) for a complete inventory of the
`astutil` functions, types, and `Cursor` methods used in the tutorial, with
links to the step that demonstrates each one.

## How to run

From this directory:

```sh
make help                     # list all targets and steps
make run                      # run every step in order
make run-00-overview          # run a single step
make run-03-delete-import
make check                    # fmtcheck, vet, build, and test (verifies README outputs)
make exercises                # run all exercise tests
make exercise-01-add-import   # run one step's exercise tests
```

`make run-<step>` and `make exercise-<step>` accept any step name from the list
in `make help`.

`go.mod` pins `golang.org/x/tools v0.54.0`. Every example uses the same basic
pipeline:

```go
fset := token.NewFileSet()
f, err := parser.ParseFile(fset, "sample.go", src,
    parser.ParseComments|parser.SkipObjectResolution)
// ... call astutil ...
var buf bytes.Buffer
format.Node(&buf, fset, f)
```

`format.Node` is used to print the resulting AST; unlike `go/printer` alone it
keeps import positions and comments consistent with the edits `astutil` makes.

## Go version

Verified with the installed Go 1.27.5 (`go1.27.5-X:nodwarf5 linux/amd64`):
`make check` succeeds and `make run` executes all 16 steps with output
matching each step's `README.md`.

`go.mod` declares `go 1.26.0` because `golang.org/x/tools v0.54.0` itself
requires Go 1.26.0. Go 1.26.x and newer — including 1.27.5 — build with no
toolchain download (`GOTOOLCHAIN=auto` keeps the local Go). The examples use
only stable `go/parser`, `go/ast`, `go/format`, `go/token`, and `astutil` APIs,
with no 1.27-only features; on an older Go installation with
`GOTOOLCHAIN=auto`, Go will fetch 1.26.0 automatically.
