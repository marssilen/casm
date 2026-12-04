package arraypkg

import "clearc64/ast"

// ArrayDeclStmt — produced by `array <type> <name>[<size>];`.
//
// Codegen for this node is a no-op, same as StructDefStmt/UnionDefStmt/
// EnumDefStmt: by the time codegen runs, storage has already been
// reserved and the variable registered in the shared symbol table
// during parsing (see parser.go's DeclareVar hook).
type ArrayDeclStmt struct {
	Name     string
	ElemType string
	ElemSize int
	Count    int
}

func (a *ArrayDeclStmt) IsStmt() {}

// ArrayIndexExpr — reads `arr[index]` or `ptr[index]`.
//
// Index is an arbitrary expression, not necessarily a constant (per
// §4/§10 of the spec, pointer/array arithmetic is a runtime value), so
// codegen must recursively evaluate it rather than folding a static
// offset the way struct/union member access does.
type ArrayIndexExpr struct {
	BaseVar  string
	ElemSize int
	Signed   bool
	Index    ast.Expr

	// AggregateName is "" for scalar/pointer elements. When non-empty,
	// the element type is a struct or union (see structpkg/unionpkg's
	// StructInfo/UnionInfo), and this node must NOT be evaluated as a
	// bare value — codegen rejects that case explicitly. It exists only
	// to be chained into via '.member', which produces an
	// ArrayElemMemberExpr instead (see parser.go's
	// parseArrayElemMemberAccess).
	AggregateName string
	IsUnion       bool
}

func (a *ArrayIndexExpr) IsExpr() {}

// ArrayElemMemberExpr — reads `arr[index].member` where arr's element
// type is a struct or union. Composes array indexing (dynamic base +
// index*ElemSize) with a static member offset in one node, rather than
// routing through structpkg/unionpkg's own member-access codegen —
// theirs assumes a plain variable with a fixed rbp offset (see their
// genStructMemberExpr/genUnionMemberExpr), which doesn't fit an
// address that's only known at runtime.
type ArrayElemMemberExpr struct {
	BaseVar      string
	ElemSize     int
	Index        ast.Expr
	MemberOffset int // 0 for union members (all share offset 0)
	MemberSize   int
	Signed       bool
}

func (a *ArrayElemMemberExpr) IsExpr() {}

// ArrayElemMemberAssignStmt — writes `arr[index].member = expr;`
type ArrayElemMemberAssignStmt struct {
	BaseVar      string
	ElemSize     int
	Index        ast.Expr
	MemberOffset int
	MemberSize   int
	Op           string
	Expr         ast.Expr
}

func (a *ArrayElemMemberAssignStmt) IsStmt() {}

// ArrayIndexAssignStmt — writes `arr[index] = expr;` or `ptr[index] = expr;`
//
// Kept separate from struct/union's ast.AssignTarget/AssignStmt on
// purpose: that scheme is built around a *static* MemberOffset resolved
// at parse time. An array/pointer index is a runtime value, so this
// node carries the index expression itself instead of a fixed offset.
type ArrayIndexAssignStmt struct {
	BaseVar  string
	ElemSize int
	Index    ast.Expr
	Op       string
	Expr     ast.Expr
}

func (a *ArrayIndexAssignStmt) IsStmt() {}
