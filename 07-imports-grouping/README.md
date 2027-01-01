# Step 07 — `Imports`

```go
func Imports(fset *token.FileSet, f *ast.File) [][]*ast.ImportSpec
```

Returns the file's imports split into visual **groups** (paragraphs), the way
`gofmt` / `goimports` think about import blocks.

How grouping works:

- It iterates consecutive `*ast.GenDecl` import declarations starting at
  `f.Decls[0]` and **stops at the first declaration that is not an import**.
- A new group starts whenever the line difference between consecutive specs
  (according to `fset`) is greater than 1, i.e. there is a blank line.
- A new group also starts at each new `import` declaration, even without a
  blank line.

In the example, `import "fmt"` is group 0, the first two specs of the
parenthesized block are group 1, and the two blank-line-separated paragraphs
are groups 2 and 3. This is the grouping that `AddImport` tries to respect
when choosing where to insert a new import (step 01).

`Imports` is read-only: it never changes the AST.

Run: `make run-07-imports-grouping`

```text
--- input ---
package main

import "fmt"

import (
	"log"
	"os"

	"example.com/a"
	"example.com/b"

	"golang.org/x/tools/go/ast/astutil"
)

func main() {
	fmt.Println(log.Flags(), os.Args, a.X, b.Y, astutil.Apply)
}
Imports(fset, f) -> 4 groups
group 0:
  "fmt" (line 3)
group 1:
  "log" (line 6)
  "os" (line 7)
group 2:
  "example.com/a" (line 9)
  "example.com/b" (line 10)
group 3:
  "golang.org/x/tools/go/ast/astutil" (line 12)
```

## Things to try

- Add another import declaration and observe how `Imports` groups paragraphs.
- Call `Imports` after `AddImport` and see which group the new import joins.

## Exercises

Implement `flattenImportPaths`: use `astutil.Imports` and `strconv.Unquote` to
return all imported paths in group order. Run:

```sh
make exercise-07-imports-grouping
```
