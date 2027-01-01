# Step 03 — `DeleteImport`

```go
func DeleteImport(fset *token.FileSet, f *ast.File, path string) (deleted bool)
```

Deletes all **unnamed** imports of `path` across every import declaration in
`f`. It is shorthand for `DeleteNamedImport(fset, f, "", path)`.

What to notice:

- All matching specs are deleted, even if there are duplicates in several
  `import` blocks; the return value is `true` if at least one was removed.
- If the last spec of an import declaration is deleted, the whole declaration
  is removed.
- Aliased, blank (`_`), and dot (`.`) imports have a name, so `DeleteImport`
  **does not match them**. That is why the final
  `DeleteImport(fset, f, "net/http/pprof")` returns `false`, leaving
  `_ "net/http/pprof"` in place. Use `DeleteNamedImport` (step 04) for those.
- `fset` is used to clean up blank-line holes and trailing comments attached
  to deleted specs.

Run: `make run-03-delete-import`

```text
--- input ---
package main

import (
	"fmt"
	"log"
)

import (
	_ "net/http/pprof"
	"log"
)

func main() {
	fmt.Println("hello")
}
DeleteImport(fset, f, "log") -> true
DeleteImport(fset, f, "log") again -> false
DeleteImport(fset, f, "net/http/pprof") -> false
--- after ---
package main

import (
	"fmt"
)

import (
	_ "net/http/pprof"
)

func main() {
	fmt.Println("hello")
}
```

## Things to try

- Delete a path that is imported both unnamed and with an alias; observe which
  one survives.
- Look at the blank line left behind when an import declaration is removed.

## Exercises

Implement `pruneImports`: call `astutil.DeleteImport` for each path and return
how many paths reported a deletion. Run:

```sh
make exercise-03-delete-import
```
