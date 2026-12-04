package floatpkg

import "clearc64/ast"

// FloatLiteralExpr – a floating‑point literal (e.g. 3.14)
type FloatLiteralExpr struct {
	Val float64
}

func (f *FloatLiteralExpr) IsExpr() {}

// FloatBuiltinExpr – a float operation (e.g. float32_add(x, y))
type FloatBuiltinExpr struct {
	Name string // "float32_add", "float64_mod", etc.
	Args []ast.Expr
}

func (f *FloatBuiltinExpr) IsExpr() {}
