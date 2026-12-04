package unionpkg

import (
	"fmt"

	"clearc64/ast"
	"clearc64/codegen"
)

func init() {
	codegen.RegisterStmtHandler("*unionpkg.UnionDefStmt", func(gen codegen.CodeGen, stmt ast.Stmt) {
		// no codegen needed for definition
	})
	codegen.RegisterExprHandler("*unionpkg.UnionMemberExpr", genUnionMemberExpr)
}

func genUnionMemberExpr(gen codegen.CodeGen, expr ast.Expr) {
	e := expr.(*UnionMemberExpr)
	v := gen.Table().LookupVar(e.BaseVar)
	// union members are at offset 0 of the variable
	offset := v.Offset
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
		panic("unsupported union member size")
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
