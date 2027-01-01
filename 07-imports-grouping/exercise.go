//go:build exercise

package main

import (
	"go/ast"
	"go/token"
)

// flattenImportPaths returns the unquoted import paths in the order returned
// by astutil.Imports, flattened across groups.
func flattenImportPaths(fset *token.FileSet, f *ast.File) []string {
	// TODO: use astutil.Imports and strconv.Unquote.
	return nil
}
