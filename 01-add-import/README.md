# Step 01 — `AddImport`

```go
func AddImport(fset *token.FileSet, f *ast.File, path string) (added bool)
```

Adds an unaliased import of `path` to `f` if it is not already present. Returns
`true` when it modified the file, `false` when the import was already there.
`AddImport` is shorthand for `AddNamedImport(fset, f, "", path)`.

What to notice:

- **Placement.** `astutil` picks the existing import declaration and position
  with the longest shared path prefix, using `fset` line numbers to keep
  blank-line-separated groups intact. For an unaliased stdlib path like `"fmt"`
  with no prefix match, it inserts into the first group.
- **Merging.** Multiple `import` declarations are merged into the first one,
  and parentheses are added or removed as needed (a single spec becomes
  `import "fmt"`).
- **Idempotency.** Calling it twice returns `true`, then `false`.
- It only updates the AST. It does not check whether `fmt` is used, nor does
  it sort imports; `format.Node` does the formatting for you.

Run: `go run ./01-add-import`

```text
--- input ---
package main

import (
	"log"

	"example.com/app"
)

func main() {
	log.Println(app.Name())
	fmt.Println("done")
}
AddImport(fset, f, "fmt") -> true
AddImport(fset, f, "fmt") again -> false
--- after ---
package main

import (
	"fmt"
	"log"

	"example.com/app"
)

func main() {
	log.Println(app.Name())
	fmt.Println("done")
}
```
