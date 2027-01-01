# Step 05 — `RewriteImport`

```go
func RewriteImport(fset *token.FileSet, f *ast.File, oldPath, newPath string) (rewrote bool)
```

Rewrites every `ImportSpec.Path` equal to `oldPath` into `newPath`, regardless
of the import's name. Returns `true` if at least one spec matched.

What to notice:

- The alias (`oldpkg`) and trailing comment (`// used for output`) are
  preserved: only the quoted path literal's `Value` changes.
- `RewriteImport` also records the spec's old `EndPos` before changing the
  string length so positions stay consistent with the original source. Because
  it does **not** re-sort imports, `format.Node` keeps the spec at its old
  position; here `oldpkg "example.com/new/lib"` now appears before `"fmt"`.
  Run an import organizer (such as `golang.org/x/tools/imports`) afterwards if
  you need canonical ordering.
- Rewriting does not touch identifier usages in the code; renaming a package
  requires a separate AST rewrite (see steps 08–12).

Run: `make run-05-rewrite-import`

```text
--- input ---
package main

import (
	"fmt" // used for output
	oldpkg "example.com/old/lib"
)

func main() {
	fmt.Println(oldpkg.Value())
}
RewriteImport(fset, f, "example.com/old/lib", "example.com/new/lib") -> true
RewriteImport(fset, f, "example.com/old/lib", "example.com/new/lib") again -> false
--- after ---
package main

import (
	oldpkg "example.com/new/lib"
	"fmt" // used for output
)

func main() {
	fmt.Println(oldpkg.Value())
}
```

## Things to try

- Rewrite an import that has a trailing comment and check the comment survives.
- Rewrite a path that appears twice with different aliases.

## Exercises

Implement `rewriteImportPrefix` in `exercise.go`: collect the distinct imported
paths starting with `oldPrefix`, then call `astutil.RewriteImport` for each to
replace the prefix with `newPrefix`. Return the number of changed paths. Run:

```sh
make exercise-05-rewrite-import
```
