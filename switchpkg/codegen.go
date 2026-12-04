package switchpkg

import (
	"clearc64/ast"
	"clearc64/codegen"
)

func init() {
	codegen.RegisterStmtHandler("*switchpkg.SwitchBody", genSwitchBody)
}

func genSwitchBody(gen codegen.CodeGen, stmt ast.Stmt) {
	b := stmt.(*SwitchBody)
	for _, s := range b.Stmts {
		gen.GenStmt(s)
	}
}
