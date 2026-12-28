## What "Syntactic Object Resolution" Means

When Go's `go/parser` parses source code into an AST, it can optionally perform a basic pass to link identifiers (`*ast.Ident`) to their declarations (`*ast.Object`) and populate `f.Scope` and `f.Unresolved`.<https://pkg.go.dev/go/ast>

Because resolving identifiers accurately requires full type-checking (via `go/types`), `go/ast`'s built-in object resolution is deprecated. To save CPU and memory, modern tools and parsers pass the `parser.SkipObjectResolution` flag when calling `parser.ParseFile`, which leaves `f.Scope == nil`.<https://github.com/golang/go/issues/79802>

## Why It Panics

Functions like `astutil.AddImport` and `astutil.DeleteImport` rely on `f.Scope` and `f.Unresolved` to determine whether an imported package is referenced in the file. If you pass an `*ast.File` that was parsed with `parser.SkipObjectResolution` (or constructed manually without a scope), `f.Scope` is `nil`, triggering this explicit panic:

```go
if f.Scope == nil {
    panic("file f was not parsed with syntactic object resolution")
}
```
