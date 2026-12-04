package pointerpkg

import "clearc64/ast"

// AddressOfExpr - result of pointer.addressof(variable)
type AddressOfExpr struct {
	VarName string
}

func (a *AddressOfExpr) IsExpr() {}

// AtExpr - result of pointer.at(variable)  (reading)
type AtExpr struct {
	VarName string // the pointer variable name
}

func (a *AtExpr) IsExpr() {}

// AtAssignStmt - pointer.at(variable) = expression;
type AtAssignStmt struct {
	VarName string // pointer variable
	Expr    ast.Expr
}

func (a *AtAssignStmt) IsStmt() {}
