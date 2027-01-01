//go:build exercise

package main

import (
	"go/ast"
	"go/token"
)

// identAt returns the innermost *ast.Ident enclosing the byte offset in the
// parsed file, using astutil.PathEnclosingInterval. ok is false if no
// identifier encloses the offset.
func identAt(fset *token.FileSet, f *ast.File, offset int) (*ast.Ident, bool) {
	// TODO: convert offset to token.Pos with fset.File(f.Package).Pos(offset),
	// query PathEnclosingInterval, and scan the path for *ast.Ident.
	return nil, false
}
