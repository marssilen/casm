// registers/ast.go
package registers

import "clearc64/ast"

// RegExpr represents a register used as an expression (rvalue).
type RegExpr struct {
	Name string // e.g., "rax", "xmm0"
}

func (r *RegExpr) IsExpr() {}

// RegAssignStmt represents an assignment to a register (lvalue).
type RegAssignStmt struct {
	Reg  string
	Op   string // "=" for now; later "+=" etc.
	Expr ast.Expr
}

func (r *RegAssignStmt) IsStmt() {}
