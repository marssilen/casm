package whileloop

import (
	"fmt"

	"clearc64/ast"
	"clearc64/codegen"
)

func init() {
	codegen.RegisterStmtHandler("*whileloop.WhileStmt", genWhile)
	codegen.RegisterStmtHandler("*whileloop.Block", genBlock)
}

func genWhile(gen codegen.CodeGen, stmt ast.Stmt) {
	w := stmt.(*WhileStmt)

	startLabel := gen.NewLabel()
	endLabel := gen.NewLabel()

	// Jump to condition check (avoids executing the body before the first check)
	gen.Emit(fmt.Sprintf("    jmp %s", startLabel))

	// Body label
	gen.Emit(startLabel + ":")
	if w.Condition != nil {
		// If condition is a comparison
		if bin, ok := w.Condition.(ast.BinaryExpr); ok && isComparison(bin.Op) {
			gen.GenExpr(bin.Left)
			gen.Emit("    push rax")
			gen.GenExpr(bin.Right)
			gen.Emit("    pop rcx")
			gen.Emit("    cmp rcx, rax")
			// If condition false, jump to end (negate the comparison)
			gen.Emit(fmt.Sprintf("    %s %s", negateJump(bin.Op), endLabel))
		} else {
			// Plain expression – test for zero
			gen.GenExpr(w.Condition)
			gen.Emit("    test rax, rax")
			gen.Emit(fmt.Sprintf("    jz %s", endLabel))
		}
	}

	// Body
	gen.GenStmt(w.Body)

	// Jump back to condition check
	gen.Emit(fmt.Sprintf("    jmp %s", startLabel))

	// End label
	gen.Emit(endLabel + ":")
}

func genBlock(gen codegen.CodeGen, stmt ast.Stmt) {
	b := stmt.(*Block)
	for _, s := range b.Stmts {
		gen.GenStmt(s)
	}
}

func isComparison(op string) bool {
	switch op {
	case "==", "!=", "<", "<=", ">", ">=":
		return true
	}
	return false
}

func negateJump(op string) string {
	switch op {
	case "==":
		return "jne"
	case "!=":
		return "je"
	case "<":
		return "jge"
	case "<=":
		return "jg"
	case ">":
		return "jle"
	case ">=":
		return "jl"
	}
	return "jmp"
}
