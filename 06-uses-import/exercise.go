//go:build exercise

package main

import (
	"go/ast"
	"go/token"
)

// importInUse reports whether the import with the given path is referenced by
// the type-checked file. Blank imports, dot imports, and paths not present
// return false. Use go/types; do not rely on parser object resolution.
func importInUse(fset *token.FileSet, f *ast.File, path string) bool {
	// TODO: type-check f, find the import's *types.PkgName, and check whether
	// it appears in types.Info.Uses.
	return false
}
