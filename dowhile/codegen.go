package dowhile

import (
	"fmt"

	"clearc64/ast"
	"clearc64/codegen"
)

func init() {
	codegen.RegisterStmtHandler("*dowhile.DoWhileStmt", genDoWhile)
	codegen.RegisterStmtHandler("*dowhile.Block", genBlock)
}

func genDoWhile(gen codegen.CodeGen, stmt ast.Stmt) {
	d := stmt.(*DoWhileStmt)

	startLabel := gen.NewLabel()
	endLabel := gen.NewLabel()

	// Body (executed at least once)
	gen.Emit(startLabel + ":")
	gen.GenStmt(d.Body)

	// Condition check
	if d.Condition != nil {
		if bin, ok := d.Condition.(ast.BinaryExpr); ok && isComparison(bin.Op) {
			gen.GenExpr(bin.Left)
			gen.Emit("    push rax")
			gen.GenExpr(bin.Right)
			gen.Emit("    pop rcx")
			gen.Emit("    cmp rcx, rax")
			// if condition true, jump back to start
			gen.Emit(fmt.Sprintf("    %s %s", comparisonJump(bin.Op), startLabel))
		} else {
			gen.GenExpr(d.Condition)
			gen.Emit("    test rax, rax")
			gen.Emit(fmt.Sprintf("    jnz %s", startLabel))
		}
	}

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

func comparisonJump(op string) string {
	// For do‑while we jump back if the condition is TRUE
	switch op {
	case "==":
		return "je"
	case "!=":
		return "jne"
	case "<":
		return "jl"
	case "<=":
		return "jle"
	case ">":
		return "jg"
	case ">=":
		return "jge"
	}
	return "jmp"
}
