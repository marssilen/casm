package enumpkg

import (
	"fmt"

	"clearc64/ast"
	"clearc64/codegen"
)

func init() {
	codegen.RegisterStmtHandler("*enumpkg.EnumDefStmt", func(gen codegen.CodeGen, stmt ast.Stmt) {
		// enum definitions are compile-time only — no code emitted
	})
	codegen.RegisterExprHandler("*enumpkg.EnumMemberExpr", genEnumMemberExpr)
}

// genEnumMemberExpr loads an enum constant.
//
// Unlike genStructMemberExpr/genUnionMemberExpr, this never touches
// memory: there's no base variable, no [rbp+offset] to compute. The
// value was fully resolved during parsing, so this is just an
// immediate load — the simplest possible codegen in the whole
// compiler, precisely because enum members carry no runtime state.
func genEnumMemberExpr(gen codegen.CodeGen, expr ast.Expr) {
	e := expr.(*EnumMemberExpr)
	gen.Emit(fmt.Sprintf("    mov eax, %d", e.Value))
}
