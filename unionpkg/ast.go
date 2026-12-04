package unionpkg

// UnionDefStmt – top‑level union definition
type UnionDefStmt struct {
	Name    string
	Members []UnionMember
}

func (u *UnionDefStmt) IsStmt() {}

type UnionMember struct {
	Name string
	Type string
	Size int
}

// UnionMemberExpr – access to a union member (e.g., u.x)
type UnionMemberExpr struct {
	BaseVar string
	Size    int
	Signed  bool
}

func (u *UnionMemberExpr) IsExpr() {}
