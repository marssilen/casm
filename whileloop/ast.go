package whileloop

import "clearc64/ast"

// WhileStmt represents a while loop:  while (condition) { body }
type WhileStmt struct {
	Condition ast.Expr
	Body      ast.Stmt // will be a Block (or a single statement if we allow without braces)
}

func (w *WhileStmt) IsStmt() {}

// Block is a list of statements inside { } (reuses the same concept as forloop/ifblock)
type Block struct {
	Stmts []ast.Stmt
}

func (b *Block) IsStmt() {}
