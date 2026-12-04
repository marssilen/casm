// forloop/codegen.go
package forloop

import (
	"fmt"

	"clearc64/ast"
	"clearc64/codegen"
)

func init() {
	codegen.RegisterStmtHandler("*forloop.ForStmt", genForLoop)
	codegen.RegisterStmtHandler("*forloop.Block", genBlock)
}

func genForLoop(gen codegen.CodeGen, stmt ast.Stmt) {
	f := stmt.(*ForStmt)

	condLabel := gen.NewLabel()
	incrLabel := gen.NewLabel()
	endLabel := gen.NewLabel()

	// init
	if f.Init != nil {
		gen.GenStmt(f.Init)
	}
	gen.Emit(fmt.Sprintf("    jmp %s", condLabel))

	// increment label
	gen.Emit(incrLabel + ":")
	if f.Increment != nil {
		gen.GenStmt(f.Increment)
	}

	// condition label
	gen.Emit(condLabel + ":")
	if f.Condition != nil {
		// Check if condition is a comparison expression
		if bin, ok := f.Condition.(ast.BinaryExpr); ok && isComparison(bin.Op) {
			// generate compare and conditional jump
			gen.GenExpr(bin.Left)
			gen.Emit("    push rax")
			gen.GenExpr(bin.Right)
			gen.Emit("    pop rcx")
			gen.Emit("    cmp rcx, rax")
			// jump to end if condition is FALSE (opposite of the operator)
			gen.Emit(fmt.Sprintf("    %s %s", negateJump(bin.Op), endLabel))
		} else {
			// normal expression: test for zero
			gen.GenExpr(f.Condition)
			gen.Emit("    test rax, rax")
			gen.Emit(fmt.Sprintf("    jz %s", endLabel))
		}
	}

	// body
	gen.GenStmt(f.Body)

	gen.Emit(fmt.Sprintf("    jmp %s", incrLabel))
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
	return "jmp" // fallback
}
