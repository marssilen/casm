// ifblock/ast.go
package ifblock

import "clearc64/ast"

// IfBlockStmt represents an if‑else with block bodies.
type IfBlockStmt struct {
	Condition ast.Expr
	ThenBody  *Block
	ElseBody  *Block // nil if no else
}

func (s *IfBlockStmt) IsStmt() {}

// Block reused from forloop? We'll define our own to avoid dependency.
type Block struct {
	Stmts []ast.Stmt
}

func (b *Block) IsStmt() {}
