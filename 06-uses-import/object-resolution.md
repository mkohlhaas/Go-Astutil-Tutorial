# Syntactic Object Resolution and Why It Is Deprecated

When `go/parser` parses source code into an AST, it can optionally perform a
basic pass to link identifiers (`*ast.Ident`) to their declarations
(`*ast.Object`) and populate `f.Scope` and `f.Unresolved`.

Because resolving identifiers accurately requires full type checking,
`go/ast`'s built-in object resolution is **deprecated**. Modern tools and
parsers pass `parser.SkipObjectResolution` to `parser.ParseFile`, which skips
this pass and leaves `f.Scope == nil`, saving CPU and memory.

The deprecated `astutil.UsesImport` helper depended on this syntactic
resolution, which is why it could only approximate usage and panicked when
given a file parsed with `SkipObjectResolution`.

## The Modern Replacement

Use `go/types` instead. Parse with `parser.SkipObjectResolution`, type-check
the file, and inspect `types.Info`:

- `info.Defs` and `info.Uses` map identifiers to the `types.Object` they define
  or refer to.
- `info.Implicits` holds objects for unnamed constructs, such as the
  `*types.PkgName` of an unnamed import.

Step 06 shows this in practice: each import's `*types.PkgName` is used iff it
appears in `info.Uses`. See also
[`go/ast.Object`](https://pkg.go.dev/go/ast#Object) and
[`parser.SkipObjectResolution`](https://pkg.go.dev/go/parser#SkipObjectResolution).
