// codegen/codegen.go
package codegen

import (
	"clearc64/ast"
	"clearc64/symtab"
)

type CodeGen interface {
	Emit(s string)
	NewLabel() string
	GenExpr(expr ast.Expr)
	GenStmt(stmt ast.Stmt)
	Table() *symtab.SymbolTable
}

// For registering custom handlers (used by extensions)
type ExprHandler func(gen CodeGen, expr ast.Expr)
type StmtHandler func(gen CodeGen, stmt ast.Stmt)

var (
	exprHandlers = map[string]ExprHandler{} // keyed by reflect.Type.String()
	stmtHandlers = map[string]StmtHandler{}
)

func RegisterExprHandler(typeName string, handler ExprHandler) {
	exprHandlers[typeName] = handler
}
func RegisterStmtHandler(typeName string, handler StmtHandler) {
	stmtHandlers[typeName] = handler
}

// HelperFuncs is a list of assembly strings that will be emitted as global
// helper routines in the .text section, before the program entry point.
// Extension packages can append to this slice during init().
var HelperFuncs []string
