//go:build exercise

package main

import "go/ast"

// countIdentifiers counts every *ast.Ident in f, including the package name
// and declaration names. Use ast.Inspect or astutil.Apply.
func countIdentifiers(f *ast.File) int {
	// TODO: walk f and count *ast.Ident nodes.
	return 0
}
