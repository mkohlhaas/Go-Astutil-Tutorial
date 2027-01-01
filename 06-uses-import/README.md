# Step 06 — Checking whether an import is used (`go/types`)

`astutil.UsesImport` reports whether an import appears to be used, but it does
so through `go/parser`'s syntactic object resolution (`ast.Object`,
`ast.Scope`), which is **deprecated**. It is only an approximation and panics
if the file was parsed with `parser.SkipObjectResolution`.

The modern, correct approach is to type-check the file with `go/types`:

1. Parse with `parser.SkipObjectResolution` (no deprecated object resolution).
2. Type-check with `types.Config{Importer: importer.Default()}` into a
   `types.Info`. Ignore the "imported and not used" errors it reports; the
   `Info` is still filled in.
3. Every import declares a `*types.PkgName`: an explicit name is in
   `info.Defs[spec.Name]`, an unnamed import is in `info.Implicits[spec]`.
4. The import is used iff its `PkgName` appears in `info.Uses`.

See [`object-resolution.md`](object-resolution.md) for why the old parser
mechanism is deprecated.

Consequences shown in the example:

- `"fmt"`, `"path"` (aliased `mypath`), and `"strings"` are used; `"log"` is
  unused; `"os"` is not imported.
- `_ "net/http/pprof"` and `. "math"` are reported `indeterminate`: blank and
  dot imports have no selector to inspect, so usage cannot be decided this way.
- A local variable named `fmt` shadows the import, so the type checker resolves
  `fmt.Println` to that local variable and the import is unused.
- Parsing with `parser.SkipObjectResolution` works fine because `go/types` does
  its own resolution using full type information.

Run: `make run-06-uses-import`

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
status(f, "fmt") -> used
status(f, "log") -> unused
status(f, "net/http/pprof") -> indeterminate
status(f, "math") -> indeterminate
status(f, "path") -> used
status(f, "strings") -> used
status(f, "os") -> not imported
--- shadowed name ---
package main

import "fmt"

func main() {
	fmt := 42
	fmt.Println("hi")
}
status(shadowFile, "fmt") -> unused
```

## Things to try

- Introduce a type error in the sample and see how the `Error` callback keeps
  type checking going so `Info` is still populated.
- Try a file that imports the same package under two names.

## Exercises

Implement `importInUse` in `exercise.go`: type-check the file with `go/types`
and report whether the named import is referenced by `types.Info.Uses`. Blank
imports, dot imports, and missing paths return `false`. Run:

```sh
make exercise-06-uses-import
```
