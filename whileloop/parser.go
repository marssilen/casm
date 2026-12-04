package whileloop

import (
	"clearc64/ast"
	"clearc64/lexer"
	"clearc64/parser"
)

func init() {
	parser.RegisterStmtParser(parseWhile)
}

func parseWhile(p *parser.Parser) (ast.Stmt, bool) {
	// Must be the 'while' identifier
	if p.CurToken().Typ != lexer.TOK_IDENT || p.CurToken().Val != "while" {
		return nil, false
	}
	p.Advance() // consume 'while'

	// Expect '('
	p.Expect(lexer.TOK_LPAREN)

	// Parse condition (handles comparisons)
	cond := parseCondition(p)

	// Expect ')'
	p.Expect(lexer.TOK_RPAREN)

	// Parse body – must be a block { ... }
	var body ast.Stmt
	if p.CurToken().Typ == lexer.TOK_LBRACE {
		p.Advance() // consume '{'
		body = parseBlock(p)
	} else {
		// Allow single statement without braces (optional)
		body = p.ParseStatement()
	}

	return &WhileStmt{Condition: cond, Body: body}, true
}

// parseCondition – same logic as in ifblock/forloop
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
