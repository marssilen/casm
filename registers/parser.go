// registers/parser.go
package registers

import (
	"clearc64/ast"
	"clearc64/lexer"
	"clearc64/parser"
)

func init() {
	parser.RegisterPrefixParser(parseRegExpr)
	parser.RegisterStmtParser(parseRegAssign)
}

// parseRegExpr intercepts TOK_REG when used as an expression.
func parseRegExpr(p *parser.Parser) (ast.Expr, bool) {
	if p.CurToken().Typ != TOK_REG {
		return nil, false
	}
	name := p.CurToken().Val
	p.Advance() // consume the register token
	return &RegExpr{Name: name}, true
}

// parseRegAssign intercepts statements that start with a register token
// followed by an assignment operator (e.g., "rax = expr;").
func parseRegAssign(p *parser.Parser) (ast.Stmt, bool) {
	if p.CurToken().Typ != TOK_REG {
		return nil, false
	}
	regName := p.CurToken().Val
	// Look ahead to see if an assignment operator follows
	opTok := p.Peek().Typ
	if opTok != lexer.TOK_ASSIGN &&
		opTok != lexer.TOK_PLUS_ASSIGN &&
		opTok != lexer.TOK_MINUS_ASSIGN &&
		opTok != lexer.TOK_STAR_ASSIGN &&
		opTok != lexer.TOK_SLASH_ASSIGN &&
		opTok != lexer.TOK_PERCENT_ASSIGN &&
		opTok != lexer.TOK_AMP_ASSIGN &&
		opTok != lexer.TOK_PIPE_ASSIGN &&
		opTok != lexer.TOK_CARET_ASSIGN &&
		opTok != lexer.TOK_LSHIFT_ASSIGN &&
		opTok != lexer.TOK_RSHIFT_ASSIGN {
		return nil, false // not an assignment, might be used as expression statement
	}
	p.Advance() // consume the register token
	opStr := lexer.TokenNames[opTok]
	p.Advance() // consume the assignment operator
	rhs := p.ParseExpr()
	p.Expect(lexer.TOK_SEMI)
	return &RegAssignStmt{Reg: regName, Op: opStr, Expr: rhs}, true
}
