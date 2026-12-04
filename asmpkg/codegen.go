// asmpkg/codegen.go
package asmpkg

import (
	"strings"

	"clearc64/ast"
	"clearc64/codegen"
)

func init() {
	codegen.RegisterStmtHandler("*asmpkg.AsmStmt", genAsm)
}

func genAsm(gen codegen.CodeGen, stmt ast.Stmt) {
	a := stmt.(*AsmStmt)
	// Trim leading/trailing whitespace and split into lines
	text := strings.TrimSpace(a.Text)
	if text == "" {
		return
	}
	// Emit each line with the same indentation as surrounding code
	for _, line := range strings.Split(text, "\n") {
		// The indentation of the codegen is already 4 spaces (added by Emit),
		// so we just emit the line content.
		gen.Emit("    " + strings.TrimSpace(line))
	}
}
