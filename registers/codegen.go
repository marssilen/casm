// registers/codegen.go
package registers

import (
	"fmt"

	"clearc64/ast"
	"clearc64/codegen"
)

func init() {
	codegen.RegisterExprHandler("*registers.RegExpr", genRegExpr)
	codegen.RegisterStmtHandler("*registers.RegAssignStmt", genRegAssign)
}

func genRegExpr(gen codegen.CodeGen, expr ast.Expr) {
	r := expr.(*RegExpr)
	gen.Emit(fmt.Sprintf("    mov rax, %s", r.Name))
}

func genRegAssign(gen codegen.CodeGen, stmt ast.Stmt) {
	s := stmt.(*RegAssignStmt)
	// Evaluate RHS into RAX
	gen.GenExpr(s.Expr)
	if s.Op == "=" {
		gen.Emit(fmt.Sprintf("    mov %s, rax", s.Reg))
		return
	}
	// Compound assignment: we need the old register value
	// Save new value (in RAX) temporarily in r8
	gen.Emit("    mov r8, rax")
	// Load old value of the register into rcx
	gen.Emit(fmt.Sprintf("    mov rcx, %s", s.Reg))
	// Perform rcx = rcx OP r8  (old = old OP new)
	switch s.Op {
	case "+=":
		gen.Emit("    add rcx, r8")
	case "-=":
		gen.Emit("    sub rcx, r8")
	case "*=":
		gen.Emit("    imul rcx, r8")
	case "/=":
		gen.Emit("    mov rax, rcx")
		gen.Emit("    cqo")
		gen.Emit("    idiv r8")
		gen.Emit("    mov rcx, rax")
	case "%=":
		gen.Emit("    mov rax, rcx")
		gen.Emit("    cqo")
		gen.Emit("    idiv r8")
		gen.Emit("    mov rcx, rdx")
	case "&=":
		gen.Emit("    and rcx, r8")
	case "|=":
		gen.Emit("    or rcx, r8")
	case "^=":
		gen.Emit("    xor rcx, r8")
	case "<<=":
		gen.Emit("    mov cl, r8b")
		gen.Emit(fmt.Sprintf("    shl %s, cl", s.Reg))
		return
	case ">>=":
		gen.Emit("    mov cl, r8b")
		gen.Emit(fmt.Sprintf("    shr %s, cl", s.Reg))
		return
	default:
		panic("unsupported compound operator on register")
	}
	// Store the result from rcx back to the register
	gen.Emit(fmt.Sprintf("    mov %s, rcx", s.Reg))
}
