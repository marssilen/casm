// switchpkg/ast.go
package switchpkg

import "clearc64/ast"

// SwitchBody groups the statement sequence produced by lowering
// `switch`/`case`/`default`/`break` into this language's existing
// goto/label primitives (ast.LabelStmt, ast.GotoStmt, ast.IfGotoStmt)
// at PARSE time (see parser.go). Codegen for this node is trivial —
// run each statement in order — since all the real control-flow logic
// was already expressed using primitives the core compiler already
// knows how to generate correctly. Kept as our own type (rather than
// importing ifblock.Block, which plays the identical "sequence
// wrapper" role) so this package has no dependency on ifblock.
type SwitchBody struct {
	Stmts []ast.Stmt
}

func (s *SwitchBody) IsStmt() {}
