//go:build exercise

package main

import (
	"go/ast"
	"go/token"
)

// ensureImports adds each path that is not already imported and returns the
// number of imports actually added. Use astutil.AddImport.
func ensureImports(fset *token.FileSet, f *ast.File, paths ...string) int {
	// TODO: loop over paths and count how many AddImport calls return true.
	return 0
}
