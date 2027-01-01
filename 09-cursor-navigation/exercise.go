//go:build exercise

package main

import "go/ast"

// slotOf finds target during an Apply walk and reports its parent's concrete
// type name (e.g. "*ast.CompositeLit"), the parent field name, and its slice
// index. ok is false if target is not found.
func slotOf(root ast.Node, target ast.Node) (parentType, field string, index int, ok bool) {
	// TODO: use astutil.Apply and compare c.Node() with target.
	return "", "", 0, false
}
