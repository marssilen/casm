// forloop/parser.go
package forloop

import (
	"clearc64/ast"
	"clearc64/lexer"
	"clearc64/parser"
)

func init() {
	parser.RegisterStmtParser(parseForLoop)
}

func parseForLoop(p *parser.Parser) (ast.Stmt, bool) {
	if p.CurToken().Typ != lexer.TOK_IDENT || p.CurToken().Val != "for" {
		return nil, false
	}
	p.Advance()
	p.Expect(lexer.TOK_LPAREN)

	// init
	var init ast.Stmt
	if p.CurToken().Typ == lexer.TOK_SEMI {
		p.Advance() // empty init
	} else {
		init = p.ParseStatement()
	}

	// condition
	var cond ast.Expr
	if p.CurToken().Typ != lexer.TOK_SEMI {
		cond = parseCondition(p)
	}
	p.Expect(lexer.TOK_SEMI)

	// increment
	var incr ast.Stmt
	if p.CurToken().Typ != lexer.TOK_RPAREN {
		incr = parseAssignmentWithoutSemicolon(p)
	}
	p.Expect(lexer.TOK_RPAREN)

	// body
	var body ast.Stmt
	if p.CurToken().Typ == lexer.TOK_LBRACE {
		body = parseBlock(p)
	} else {
		body = p.ParseStatement()
	}
	return &ForStmt{Init: init, Condition: cond, Increment: incr, Body: body}, true
}

func parseCondition(p *parser.Parser) ast.Expr {
	left := p.ParseExpr()
	opTok := p.CurToken().Typ
	if opTok == lexer.TOK_EQ || opTok == lexer.TOK_NEQ ||
		opTok == lexer.TOK_LT || opTok == lexer.TOK_LE ||
		opTok == lexer.TOK_GT || opTok == lexer.TOK_GE {
		p.Advance()
		right := p.ParseExpr()
		return ast.BinaryExpr{Op: lexer.TokenNames[opTok], Left: left, Right: right}
	}
	return left
}

func parseAssignmentWithoutSemicolon(p *parser.Parser) ast.Stmt {
	if p.CurToken().Typ != lexer.TOK_IDENT {
		panic("expected variable for increment")
	}
	target := ast.AssignTarget{VarName: p.Expect(lexer.TOK_IDENT).Val}
	opTok := p.CurToken().Typ
	switch opTok {
	case lexer.TOK_ASSIGN, lexer.TOK_PLUS_ASSIGN, lexer.TOK_MINUS_ASSIGN,
		lexer.TOK_STAR_ASSIGN, lexer.TOK_SLASH_ASSIGN, lexer.TOK_PERCENT_ASSIGN,
		lexer.TOK_AMP_ASSIGN, lexer.TOK_PIPE_ASSIGN, lexer.TOK_CARET_ASSIGN,
		lexer.TOK_LSHIFT_ASSIGN, lexer.TOK_RSHIFT_ASSIGN:
		// ok
	default:
		panic("expected assignment operator in for increment")
	}
	op := lexer.TokenNames[opTok]
	p.Advance()
	expr := p.ParseExpr()
	return ast.AssignStmt{Target: target, Op: op, Expr: expr}
}

func parseBlock(p *parser.Parser) *Block {
	p.Expect(lexer.TOK_LBRACE)
	var stmts []ast.Stmt
	for p.CurToken().Typ != lexer.TOK_RBRACE {
		stmts = append(stmts, p.ParseStatement())
	}
	p.Advance() // consume '}'
	return &Block{Stmts: stmts}
}
