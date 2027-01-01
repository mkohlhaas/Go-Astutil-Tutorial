//go:build exercise

package main

import (
	"go/ast"
	"go/token"
)

// renameImportAlias changes the alias of the import of path from oldName to
// newName and reports whether anything changed. If oldName == newName it is a
// no-op and returns false. If the old import is not present, nothing is added
// and it returns false. Use astutil.DeleteNamedImport and
// astutil.AddNamedImport.
func renameImportAlias(fset *token.FileSet, f *ast.File, oldName, newName, path string) bool {
	// TODO: delete the old import first; only add the new one if it existed.
	return false
}
