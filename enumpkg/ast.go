package enumpkg

// EnumDefStmt – top‑level enum definition, e.g.
//
//	enum color {
//	    RED,
//	    GREEN,
//	    BLUE = 5,
//	    YELLOW,
//	};
type EnumDefStmt struct {
	Name    string
	Members []EnumMember
}

func (e *EnumDefStmt) IsStmt() {}

// EnumMember – one entry in an enum, with its resolved constant value.
// Value is always fully resolved at parse time (no forward references,
// no runtime expressions) — enums are compile-time-only in this
// package, unlike struct/union which describe runtime storage layout.
type EnumMember struct {
	Name  string
	Value int64
}

// EnumMemberExpr – reference to an enum constant, e.g. `color.RED`.
//
// This is deliberately NOT modeled like StructMemberExpr/UnionMemberExpr:
// there is no BaseVar, no Offset, no runtime memory access at all. An
// enum member is a compile-time integer constant; codegen for this
// node just materializes Value as an immediate load. It has no
// dependency on anything declared with `stack`/`register`/`memory`.
type EnumMemberExpr struct {
	EnumName   string
	MemberName string
	Value      int64
	Size       int // underlying storage size in bytes (always 4 in v1)
}

func (e *EnumMemberExpr) IsExpr() {}
