//go:build exercise

package main

import (
	"go/ast"
	"go/token"
)

// describeAt returns astutil.NodeDescription of the innermost node enclosing
// the byte offset, using astutil.PathEnclosingInterval.
func describeAt(fset *token.FileSet, f *ast.File, offset int) (string, bool) {
	// TODO: convert offset to token.Pos, query PathEnclosingInterval, and
	// describe path[0]. Return ok=false if the path is empty.
	return "", false
}
