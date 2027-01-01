//go:build exercise

package main

import "go/ast"

// stripAllParens replaces every *ast.ParenExpr in root with the expression it
// wraps, using astutil.Apply and ast.Unparen, and returns the number of
// ParenExpr nodes replaced.
func stripAllParens(root *ast.File) int {
	// TODO: in pre, when c.Node() is *ast.ParenExpr, call
	// c.Replace(ast.Unparen(pe)), count it, and return false.
	return 0
}
