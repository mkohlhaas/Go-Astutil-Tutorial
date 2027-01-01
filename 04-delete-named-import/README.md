# Step 04 — `DeleteNamedImport`

```go
func DeleteNamedImport(fset *token.FileSet, f *ast.File, name, path string) (deleted bool)
```

Deletes all import specs whose **name and path both match**. Pass `""` as
`name` for an unaliased import, `"_"` for a blank import, `"."` for a dot
import, or the alias itself.

What to notice:

- This is the general form of `DeleteImport`; `DeleteImport(f, path)` is
  literally `DeleteNamedImport(fset, f, "", path)`.
- Only the spec with `myhttp "net/http"` is removed by the first call; the
  unnamed `"net/http"` stays until the third call.
- Comments and empty declarations belonging to the removed spec are cleaned
  up, and `fset` line information is adjusted so `format.Node` does not leave
  a blank-line hole.

Run: `make run-04-delete-named-import`

```text
--- input ---
package main

import (
	"fmt"
	"net/http"
	_ "net/http/pprof"
	myhttp "net/http"
)

func main() {
	fmt.Println(myhttp.StatusOK)
}
DeleteNamedImport(fset, f, "myhttp", "net/http") -> true
DeleteNamedImport(fset, f, "_", "net/http/pprof") -> true
DeleteNamedImport(fset, f, "", "net/http") -> true
DeleteNamedImport(fset, f, "myhttp", "net/http") again -> false
--- after ---
package main

import (
	"fmt"
)

func main() {
	fmt.Println(myhttp.StatusOK)
}
```

(The printed body `myhttp.StatusOK` is now broken code — `astutil` edits only
the AST, leaving it to you to keep references and imports consistent.)

## Things to try

- Delete `myhttp "net/http"` and verify the unnamed `"net/http"` survives.
- Delete a name/path pair that is not present and confirm nothing changes.

## Exercises

Implement `deleteImports` for a list of `importKey` values using
`astutil.DeleteNamedImport`, counting how many reported a change. Run:

```sh
make exercise-04-delete-named-import
```
