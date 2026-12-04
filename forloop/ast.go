// forloop/ast.go
package forloop

import "clearc64/ast"

type ForStmt struct {
	Init      ast.Stmt
	Condition ast.Expr
	Increment ast.Stmt
	Body      ast.Stmt
}

func (f *ForStmt) IsStmt() {} // exported method

type Block struct {
	Stmts []ast.Stmt
}

func (b *Block) IsStmt() {} // exported method
