// ifblock/parser.go
package ifblock

import (
	"clearc64/ast"
	"clearc64/lexer"
	"clearc64/parser"
)

func init() {
	parser.RegisterStmtParser(parseIf)
}

func parseIf(p *parser.Parser) (ast.Stmt, bool) {
	if p.CurToken().Typ != lexer.TOK_IF {
		return nil, false
	}
	p.Advance() // consume 'if'

	p.Expect(lexer.TOK_LPAREN)
	left := p.ParseExpr()
	opTok := p.CurToken().Typ
	if opTok != lexer.TOK_EQ && opTok != lexer.TOK_NEQ &&
		opTok != lexer.TOK_LT && opTok != lexer.TOK_LE &&
		opTok != lexer.TOK_GT && opTok != lexer.TOK_GE {
		panic("expected comparison operator")
	}
	op := lexer.TokenNames[opTok]
	p.Advance()
	right := p.ParseExpr()
	p.Expect(lexer.TOK_RPAREN)

	// Block form: { ... } [ else { ... } ]
	if p.CurToken().Typ == lexer.TOK_LBRACE {
		p.Advance() // consume '{'
		thenBody := parseBlock(p)
		var elseBody *Block
		if p.CurToken().Typ == lexer.TOK_IDENT && p.CurToken().Val == "else" {
			p.Advance()
			p.Expect(lexer.TOK_LBRACE)
			elseBody = parseBlock(p)
		}
		return &IfBlockStmt{
			Condition: ast.BinaryExpr{Op: op, Left: left, Right: right},
			ThenBody:  thenBody,
			ElseBody:  elseBody,
		}, true
	}

	// Old‑style: goto label ;
	p.Expect(lexer.TOK_GOTO)
	label := p.Expect(lexer.TOK_IDENT).Val
	p.Expect(lexer.TOK_SEMI)
	// Return a VALUE, not a pointer, so the core codegen can match it.
	return ast.IfGotoStmt{Left: left, Op: op, Right: right, Label: label}, true
}

func parseBlock(p *parser.Parser) *Block {
	var stmts []ast.Stmt
	for p.CurToken().Typ != lexer.TOK_RBRACE {
		stmts = append(stmts, p.ParseStatement())
	}
	p.Advance() // consume '}'
	return &Block{Stmts: stmts}
}
