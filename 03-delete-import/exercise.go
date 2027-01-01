//go:build exercise

package main

import (
	"go/ast"
	"go/token"
)

// pruneImports deletes each unnamed import path with astutil.DeleteImport and
// returns the number of paths for which something was deleted.
func pruneImports(fset *token.FileSet, f *ast.File, paths ...string) int {
	// TODO: loop over paths and count how many DeleteImport calls return true.
	return 0
}
