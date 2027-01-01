//go:build exercise

package main

import "go/ast"

// countCallsTo counts *ast.CallExpr nodes whose Fun is an *ast.Ident named
// name, using astutil.Apply.
func countCallsTo(root ast.Node, name string) int {
	// TODO: walk with astutil.Apply and inspect c.Node(); ignore nil nodes.
	return 0
}
