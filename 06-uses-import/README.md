# Step 06 — `UsesImport`

```go
func UsesImport(f *ast.File, path string) (used bool)
```

Reports whether an import appears to be used. Unlike the other import
functions, it takes **no `*token.FileSet`**, and it is purely syntactic:

1. Find the first `ImportSpec` with the given path (so duplicate specs for the
   same path are not all checked).
2. Derive the local name: the explicit alias, or — if unnamed — the last
   segment of `path` as an educated guess.
3. For `_` and `.` imports, always return `true` (usage cannot be determined
   syntactically).
4. Walk the AST for `*ast.SelectorExpr` nodes whose `X` is an `*ast.Ident`
   with that name and `Obj == nil` (an unresolved, top-level identifier).

Consequences shown in the example:

- `"fmt"`, `"path"` (aliased `mypath`), and `"strings"` are used; `"log"` is
  not; `"os"` is not imported so it returns `false`.
- `_ "net/http/pprof"` and `. "math"` always report `true`.
- A local variable named `fmt` shadows the import: `fmt.Println` resolves to
  that local `ast.Object`, so `UsesImport` returns `false`.
- Parsing with `parser.SkipObjectResolution` leaves `f.Scope == nil`, which
  makes `UsesImport` **panic** with
  `file f was not parsed with syntactic object resolution`.

`UsesImport` is not a substitute for `go/types`; it is what tools like
`goimports` use for a fast syntactic check.

Run: `go run ./06-uses-import`

```text
--- input ---
package main

import (
	"fmt"
	"log"
	_ "net/http/pprof"
	. "math"
	mypath "path"
	"strings"
)

func main() {
	fmt.Println("hi")
	_ = mypath.Join
	_ = Pi
	_ = strings.TrimSpace
}
UsesImport(f, "fmt") -> true
UsesImport(f, "log") -> false
UsesImport(f, "net/http/pprof") -> true
UsesImport(f, "math") -> true
UsesImport(f, "path") -> true
UsesImport(f, "strings") -> true
UsesImport(f, "os") -> false
--- shadowed name ---
package main

import "fmt"

func main() {
	fmt := 42
	fmt.Println("hi")
}
UsesImport(shadowFile, "fmt") -> false
--- without object resolution ---
panic: file f was not parsed with syntactic object resolution
```
