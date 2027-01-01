//go:build exercise

package main

import "go/ast"

// replaceIntLits replaces every integer literal whose value is from with a new
// literal whose value is to, using Cursor.Replace, and returns the number of
// replacements. The replacement must not be walked again.
func replaceIntLits(root ast.Node, from, to string) int {
	// TODO: use astutil.Apply; in pre, replace *ast.BasicLit with Kind
	// token.INT and Value == from, and return false after replacing.
	return 0
}
