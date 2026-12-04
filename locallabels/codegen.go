package locallabels

import (
	"fmt"

	"clearc64/ast"
	"clearc64/codegen"
)

func init() {
	codegen.RegisterStmtHandler("*locallabels.LocalLabelDef", genLocalLabelDef)
	codegen.RegisterStmtHandler("*locallabels.LocalGoto", genLocalGoto)
}

func genLocalLabelDef(gen codegen.CodeGen, stmt ast.Stmt) {
	l := stmt.(*LocalLabelDef)
	gen.Emit(fmt.Sprintf(".Llocal%d:", l.Number))
}

func genLocalGoto(gen codegen.CodeGen, stmt ast.Stmt) {
	g := stmt.(*LocalGoto)
	gen.Emit(fmt.Sprintf("    jmp .Llocal%d", g.Number))
}
