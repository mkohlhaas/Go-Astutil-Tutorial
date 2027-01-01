//go:build exercise

package main

import "go/ast"

// deletePrintlnCalls removes every *ast.ExprStmt that calls println with a
// single string literal equal to the quoted form of msg, using Cursor.Delete.
// It returns the number of statements deleted.
func deletePrintlnCalls(root *ast.File, msg string) int {
	// TODO: use astutil.Apply; in pre, detect the matching ExprStmt, call
	// c.Delete(), count it, and return false so its children are not walked.
	return 0
}
