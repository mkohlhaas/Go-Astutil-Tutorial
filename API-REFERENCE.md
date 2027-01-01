# `golang.org/x/tools/go/ast/astutil` API Reference

A complete inventory of the `astutil` symbols used in this tutorial, with links
to the step that exercises each one. All 9 non-deprecated package-level
functions, both types, and all 8 `Cursor` methods are covered. The two
deprecated helpers (`UsesImport` and `Unparen`) are listed only with their
modern replacements.

## Package-level functions

| Function | What it does | Step(s) |
| --- | --- | --- |
| [`AddImport`](https://pkg.go.dev/golang.org/x/tools/go/ast/astutil#AddImport) | Adds an unaliased import path to a file if absent; returns whether anything changed | [01](01-add-import/README.md) |
| [`AddNamedImport`](https://pkg.go.dev/golang.org/x/tools/go/ast/astutil#AddNamedImport) | Adds an import with an explicit name (alias, `_`, `.`), or unnamed if `name == ""` | [02](02-add-named-import/README.md) |
| [`DeleteImport`](https://pkg.go.dev/golang.org/x/tools/go/ast/astutil#DeleteImport) | Deletes all unnamed imports of a path across all import declarations | [03](03-delete-import/README.md) |
| [`DeleteNamedImport`](https://pkg.go.dev/golang.org/x/tools/go/ast/astutil#DeleteNamedImport) | Deletes all imports matching both name and path | [04](04-delete-named-import/README.md) |
| [`RewriteImport`](https://pkg.go.dev/golang.org/x/tools/go/ast/astutil#RewriteImport) | Rewrites every import spec of `oldPath` to `newPath`, preserving aliases and comments | [05](05-rewrite-import/README.md) |
| [`UsesImport`](https://pkg.go.dev/golang.org/x/tools/go/ast/astutil#UsesImport) | **Deprecated in practice:** relies on `go/parser`'s deprecated syntactic object resolution; step 06 shows the `go/types` replacement instead | [06](06-uses-import/README.md) |
| [`Imports`](https://pkg.go.dev/golang.org/x/tools/go/ast/astutil#Imports) | Returns the file's imports grouped by blank-line paragraph | [07](07-imports-grouping/README.md) |
| [`Apply`](https://pkg.go.dev/golang.org/x/tools/go/ast/astutil#Apply) | Walks an AST with `pre`/`post` hooks and returns the (possibly modified) root | [00](00-overview/README.md), [08](08-apply-basics/README.md)–[12](12-cursor-insert/README.md) |
| [`PathEnclosingInterval`](https://pkg.go.dev/golang.org/x/tools/go/ast/astutil#PathEnclosingInterval) | Returns the ancestor chain of nodes enclosing `[start, end)` plus an `exact` flag | [13](13-path-enclosing-interval/README.md), [14](14-node-description/README.md) |
| [`NodeDescription`](https://pkg.go.dev/golang.org/x/tools/go/ast/astutil#NodeDescription) | Returns a short human-readable description of a node's concrete type | [14](14-node-description/README.md) |
| [`Unparen`](https://pkg.go.dev/golang.org/x/tools/go/ast/astutil#Unparen) | **Deprecated:** strips enclosing `*ast.ParenExpr` wrappers; step 15 uses the replacement `go/ast.Unparen` instead | [15](15-unparen/README.md) |

## Types

| Type | Kind | What it is | Step(s) |
| --- | --- | --- | --- |
| [`ApplyFunc`](https://pkg.go.dev/golang.org/x/tools/go/ast/astutil#ApplyFunc) | function type | `func(*Cursor) bool`, the `pre`/`post` callback passed to `Apply`; its return value controls traversal | [00](00-overview/README.md), [08](08-apply-basics/README.md)–[12](12-cursor-insert/README.md) |
| [`Cursor`](https://pkg.go.dev/golang.org/x/tools/go/ast/astutil#Cursor) | struct | Describes a node's slot during `Apply`; provides navigation and mutation methods | [08](08-apply-basics/README.md)–[12](12-cursor-insert/README.md) |

## `Cursor` methods

| Method | What it does | Step(s) |
| --- | --- | --- |
| [`Node`](https://pkg.go.dev/golang.org/x/tools/go/ast/astutil#Cursor.Node) | Returns the current `ast.Node` (may be `nil`) | [00](00-overview/README.md), [08](08-apply-basics/README.md)–[12](12-cursor-insert/README.md) |
| [`Parent`](https://pkg.go.dev/golang.org/x/tools/go/ast/astutil#Cursor.Parent) | Returns the node containing the current node | [09](09-cursor-navigation/README.md), [10](10-cursor-replace/README.md), [11](11-cursor-delete/README.md) |
| [`Name`](https://pkg.go.dev/golang.org/x/tools/go/ast/astutil#Cursor.Name) | Returns the parent's field name holding the current node (or the filename for a package file) | [09](09-cursor-navigation/README.md), [10](10-cursor-replace/README.md), [11](11-cursor-delete/README.md) |
| [`Index`](https://pkg.go.dev/golang.org/x/tools/go/ast/astutil#Cursor.Index) | Returns the index in the containing slice, or `-1` for a single-node field | [09](09-cursor-navigation/README.md)–[12](12-cursor-insert/README.md) |
| [`Replace`](https://pkg.go.dev/golang.org/x/tools/go/ast/astutil#Cursor.Replace) | Replaces the current node; the replacement is not walked by `Apply` | [10](10-cursor-replace/README.md) |
| [`Delete`](https://pkg.go.dev/golang.org/x/tools/go/ast/astutil#Cursor.Delete) | Removes the current node from its containing slice; panics on non-slice nodes | [11](11-cursor-delete/README.md) |
| [`InsertBefore`](https://pkg.go.dev/golang.org/x/tools/go/ast/astutil#Cursor.InsertBefore) | Inserts a node before the current one in its slice; panics on non-slice nodes; inserted node is not walked | [12](12-cursor-insert/README.md) |
| [`InsertAfter`](https://pkg.go.dev/golang.org/x/tools/go/ast/astutil#Cursor.InsertAfter) | Inserts a node after the current one in its slice; panics on non-slice nodes; inserted node is not walked | [12](12-cursor-insert/README.md) |

Every example parses its input with `token.NewFileSet` and `parser.ParseFile`
from the standard library (with `parser.SkipObjectResolution`); examples that
print transformed source use `format.Node`.
