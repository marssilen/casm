package dowhile

import "clearc64/ast"

// DoWhileStmt –  do { body } while (condition);
type DoWhileStmt struct {
	Body      ast.Stmt
	Condition ast.Expr
}

func (d *DoWhileStmt) IsStmt() {}

// Block reused from other packages (identical)
type Block struct {
	Stmts []ast.Stmt
}

func (b *Block) IsStmt() {}
