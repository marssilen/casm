package typedefpkg

import (
	"clearc64/ast"
	"clearc64/codegen"
)

func init() {
	codegen.RegisterStmtHandler("*typedefpkg.TypedefStmt", func(gen codegen.CodeGen, stmt ast.Stmt) {
		// No codegen — the alias was fully resolved away at parse time
		// (see parseTypedefType in parser.go), so nothing to emit here.
	})
}
