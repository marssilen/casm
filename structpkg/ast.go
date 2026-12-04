package structpkg

type StructDefStmt struct {
	Name    string
	Members []StructMember
}

func (s *StructDefStmt) IsStmt() {}

type StructMember struct {
	Name string
	Type string
	Size int
}

type StructMemberExpr struct {
	BaseVar string
	Offset  int
	Size    int
	Signed  bool
}

func (s *StructMemberExpr) IsExpr() {}
