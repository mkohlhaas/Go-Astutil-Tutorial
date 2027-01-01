//go:build exercise

package main

import (
	"go/ast"
	"go/token"
)

// importKey identifies an import by its name ("" for unnamed) and path.
type importKey struct {
	Name string
	Path string
}

// deleteImports deletes each matching (name, path) import with
// astutil.DeleteNamedImport and returns how many entries reported a change.
func deleteImports(fset *token.FileSet, f *ast.File, keys ...importKey) int {
	// TODO: loop over keys and count how many DeleteNamedImport calls return true.
	return 0
}
