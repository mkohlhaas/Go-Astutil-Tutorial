//go:build exercise

package main

import (
	"go/ast"
	"go/token"
)

// rewriteImportPrefix rewrites every import whose path starts with oldPrefix
// so that the prefix becomes newPrefix, preserving aliases and comments. It
// reports how many astutil.RewriteImport calls changed something.
func rewriteImportPrefix(fset *token.FileSet, f *ast.File, oldPrefix, newPrefix string) int {
	// TODO: collect matching paths first, then call astutil.RewriteImport for
	// each distinct path.
	return 0
}
