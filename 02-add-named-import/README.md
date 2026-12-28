# Step 02 — `AddNamedImport`

```go
func AddNamedImport(fset *token.FileSet, f *ast.File, name, path string) (added bool)
```

Adds an import spec with an explicit name, or an unnamed one if `name == ""`.
Typical uses:

| `name` | Result |
| --- | --- |
| `"pathpkg"` | `import pathpkg "path"` (alias) |
| `"_"` | `import _ "net/http/pprof"` (blank / side-effect import) |
| `"."` | `import . "math"` (dot import) |
| `""` | `import "path"` (same as `AddImport`) |

What to notice:

- Imports are identified by the **pair** `(name, path)`, not just the path.
  Calling `AddNamedImport(fset, f, "pathpkg", "path")` and then
  `AddNamedImport(fset, f, "", "path")` adds two specs for `"path"`, which is
  why the example ends up with both `"path"` and `pathpkg "path"`.
- Repeating the same `(name, path)` returns `false`.
- Like `AddImport`, it uses `fset` for placement and merges import declarations.

Run: `make run-02-add-named-import`

```text
--- input ---
package main

import "fmt"

func main() {
	fmt.Println(pathpkg.Join("a", "b"))
}
AddNamedImport(fset, f, "pathpkg", "path") -> true
AddNamedImport(fset, f, "pathpkg", "path") again -> false
AddNamedImport(fset, f, "_", "net/http/pprof") -> true
AddNamedImport(fset, f, ".", "math") -> true
AddNamedImport(fset, f, "", "path") -> true
--- after ---
package main

import (
	"fmt"
	. "math"
	_ "net/http/pprof"
	"path"
	pathpkg "path"
)

func main() {
	fmt.Println(pathpkg.Join("a", "b"))
}
```
