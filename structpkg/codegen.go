package structpkg

import (
	"fmt"

	"clearc64/ast"
	"clearc64/codegen"
)

func init() {
	codegen.RegisterStmtHandler("*structpkg.StructDefStmt", func(gen codegen.CodeGen, stmt ast.Stmt) {
		// struct definitions produce no code
	})
	codegen.RegisterExprHandler("*structpkg.StructMemberExpr", genStructMemberExpr)
}

func genStructMemberExpr(gen codegen.CodeGen, expr ast.Expr) {
	e := expr.(*StructMemberExpr)
	v := gen.Table().LookupVar(e.BaseVar)
	offset := v.Offset + e.Offset
	switch e.Size {
	case 1:
		gen.Emit(fmt.Sprintf("    movzx eax, byte [rbp%+d]", offset))
	case 2:
		gen.Emit(fmt.Sprintf("    movzx eax, word [rbp%+d]", offset))
	case 4:
		gen.Emit(fmt.Sprintf("    mov eax, [rbp%+d]", offset))
	case 8:
		gen.Emit(fmt.Sprintf("    mov rax, [rbp%+d]", offset))
	default:
		panic("unsupported struct member size")
	}
	if e.Signed {
		switch e.Size {
		case 1:
			gen.Emit("    movsx rax, al")
		case 2:
			gen.Emit("    movsx rax, ax")
		case 4:
			gen.Emit("    movsxd rax, eax")
		}
	}
}
