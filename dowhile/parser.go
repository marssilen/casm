package dowhile

import (
	"clearc64/ast"
	"clearc64/lexer"
	"clearc64/parser"
)

func init() {
	parser.RegisterStmtParser(parseDoWhile)
}

func parseDoWhile(p *parser.Parser) (ast.Stmt, bool) {
	// must start with 'do'
	if p.CurToken().Typ != lexer.TOK_IDENT || p.CurToken().Val != "do" {
		return nil, false
	}
	p.Advance() // consume 'do'

	// body must be a block { ... }
	var body ast.Stmt
	if p.CurToken().Typ == lexer.TOK_LBRACE {
		p.Advance() // consume '{'
		body = parseBlock(p)
	} else {
		// single statement (optional)
		body = p.ParseStatement()
	}

	// expect 'while'
	if p.CurToken().Typ != lexer.TOK_IDENT || p.CurToken().Val != "while" {
		panic("expected 'while' after do block")
	}
	p.Advance() // consume 'while'

	// expect '('
	p.Expect(lexer.TOK_LPAREN)

	// parse condition
	cond := parseCondition(p)

	// expect ')'
	p.Expect(lexer.TOK_RPAREN)

	// semicolon
	p.Expect(lexer.TOK_SEMI)

	return &DoWhileStmt{Body: body, Condition: cond}, true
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

func parseBlock(p *parser.Parser) *Block {
	var stmts []ast.Stmt
	for p.CurToken().Typ != lexer.TOK_RBRACE {
		stmts = append(stmts, p.ParseStatement())
	}
	p.Advance() // consume '}'
	return &Block{Stmts: stmts}
}
