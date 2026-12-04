package sectionctrl

import (
	"clearc64/ast"
	"clearc64/codegen"
	"fmt"
)

func init() {
	codegen.RegisterStmtHandler("*sectionctrl.SectionStmt", genSection)
}

func genSection(gen codegen.CodeGen, stmt ast.Stmt) {
	s := stmt.(*SectionStmt)
	gen.Emit(fmt.Sprintf("section %s", s.Name))
}
