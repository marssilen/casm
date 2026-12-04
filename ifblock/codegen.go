// ifblock/codegen.go
package ifblock

import (
	"fmt"

	"clearc64/ast"
	"clearc64/codegen"
)

func init() {
	codegen.RegisterStmtHandler("*ifblock.IfBlockStmt", genIfBlock)
	codegen.RegisterStmtHandler("*ifblock.Block", genBlock)
}

func genIfBlock(gen codegen.CodeGen, stmt ast.Stmt) {
	f := stmt.(*IfBlockStmt)

	elseLabel := gen.NewLabel()
	endLabel := gen.NewLabel()

	// Evaluate condition
	gen.GenExpr(f.Condition)
	gen.Emit("    test rax, rax")

	if f.ElseBody != nil {
		gen.Emit(fmt.Sprintf("    jz %s", elseLabel)) // jump to else if false
	} else {
		gen.Emit(fmt.Sprintf("    jz %s", endLabel)) // jump to end if false
	}

	// Then body
	genBlock(gen, f.ThenBody)

	if f.ElseBody != nil {
		gen.Emit(fmt.Sprintf("    jmp %s", endLabel))
		gen.Emit(elseLabel + ":")
		genBlock(gen, f.ElseBody)
	}

	gen.Emit(endLabel + ":")
}

func genBlock(gen codegen.CodeGen, stmt ast.Stmt) {
	b := stmt.(*Block)
	for _, s := range b.Stmts {
		gen.GenStmt(s)
	}
}
