package asmpkg

// import "clearc64/ast"

// AsmStmt holds raw assembly text (contents of asm { ... }).
type AsmStmt struct {
	Text string
}

func (a *AsmStmt) IsStmt() {}
