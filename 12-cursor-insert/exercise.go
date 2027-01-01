//go:build exercise

package main

import "go/ast"

// insertAfterPrintln inserts a new println(msg) statement immediately after
// every println("target") statement, using Cursor.InsertAfter. It returns the
// number of statements inserted.
func insertAfterPrintln(root *ast.File, target, msg string) int {
	// TODO: use astutil.Apply; in pre, detect the target ExprStmt and call
	// c.InsertAfter(printlnStmt(msg)). Note that inserted nodes are not walked.
	return 0
}
