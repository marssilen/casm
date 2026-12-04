// ast/ast.go
package ast

type Expr interface {
	IsExpr()
}

type Stmt interface {
	IsStmt()
}

// ----- core expression nodes -----
type VarExpr struct{ Name string }

func (VarExpr) IsExpr() {}

type NumExpr struct{ Val int }

func (NumExpr) IsExpr() {}

type UnaryExpr struct {
	Op  string
	Arg Expr
}

func (UnaryExpr) IsExpr() {}

type BinaryExpr struct {
	Op    string
	Left  Expr
	Right Expr
}

func (BinaryExpr) IsExpr() {}

type DerefExpr struct{ Ptr Expr }

func (DerefExpr) IsExpr() {}

type BuiltinCallExpr struct {
	Name string
	Args []Expr
}

func (BuiltinCallExpr) IsExpr() {}

type FuncCallExpr struct {
	Name string
	Args []Expr
}

func (FuncCallExpr) IsExpr() {}

// ----- core statement nodes -----
type LabelStmt struct{ Name string }

func (LabelStmt) IsStmt() {}

type GotoStmt struct{ Label string }

func (GotoStmt) IsStmt() {}

type IfGotoStmt struct {
	Left, Right Expr
	Op          string
	Label       string
}

func (IfGotoStmt) IsStmt() {}

type FlagJumpStmt struct {
	Cond  string
	Label string
}

func (FlagJumpStmt) IsStmt() {}

type CompareStmt struct{ Left, Right Expr }

func (CompareStmt) IsStmt() {}

type AssignStmt struct {
	Target AssignTarget
	Op     string
	Expr   Expr
}

func (AssignStmt) IsStmt() {}

type AssignTarget struct {
	IsDeref      bool
	DerefPtr     Expr
	VarName      string
	MemberName   string // struct member name (e.g., "x")
	MemberSize   int    // byte size of the member
	MemberOffset int    // byte offset inside the struct
}

type ExprStatement struct{ Expr Expr }

func (ExprStatement) IsStmt() {}

type ReturnStmt struct{}

func (ReturnStmt) IsStmt() {}

type PushStmt struct{ Expr Expr }

func (PushStmt) IsStmt() {}

type PopStmt struct{ Var string }

func (PopStmt) IsStmt() {}

type SetSPStmt struct{ Addr Expr }

func (SetSPStmt) IsStmt() {}

type IDTEntryStmt struct {
	Num     int
	Handler string
}

func (IDTEntryStmt) IsStmt() {}

type LoadIDTStmt struct{ Table string }

func (LoadIDTStmt) IsStmt() {}

type PrintIntStmt struct{ Expr Expr }

func (PrintIntStmt) IsStmt() {}

type PrintStringStmt struct{ Expr Expr }

func (PrintStringStmt) IsStmt() {}
