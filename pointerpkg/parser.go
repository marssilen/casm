// pointerpkg/parser.go
package pointerpkg

import (
	"clearc64/ast"
	"clearc64/lexer"
	"clearc64/parser"
)

const TOK_POINTER lexer.TokenType = 210

func init() {
	lexer.RegisterKeyword("pointer", TOK_POINTER)
	parser.RegisterTypeParser(parsePointerType)
	parser.RegisterPrefixParser(parsePointerExpr)
	parser.RegisterStmtParser(parsePointerStmt)
}

// ---------- type parser ----------
func parsePointerType(p *parser.Parser) (string, int, bool, bool) {
	if p.CurToken().Typ != TOK_POINTER {
		return "", 0, false, false
	}
	p.Advance()
	typ, _, _ := p.ParseType()
	return "pointer " + typ, 8, false, true
}

// ---------- prefix parser (expression) ----------
func parsePointerExpr(p *parser.Parser) (ast.Expr, bool) {
	if p.CurToken().Typ != TOK_POINTER {
		return nil, false
	}
	p.Advance() // skip "pointer"

	if p.CurToken().Typ != lexer.TOK_DOT {
		return nil, false
	}
	p.Advance() // skip '.'

	// Accept both identifiers and keywords that can be method names
	if !isIdentOrAt(p.CurToken()) {
		return nil, false
	}
	method := p.CurToken().Val
	p.Advance() // skip method name

	p.Expect(lexer.TOK_LPAREN)

	if method == "addressof" {
		varName := p.Expect(lexer.TOK_IDENT).Val
		p.Expect(lexer.TOK_RPAREN)
		return &AddressOfExpr{VarName: varName}, true
	}
	if method == "at" {
		varName := p.Expect(lexer.TOK_IDENT).Val
		p.Expect(lexer.TOK_RPAREN)
		return &AtExpr{VarName: varName}, true
	}

	return nil, false
}

// ---------- statement parser ----------
func parsePointerStmt(p *parser.Parser) (ast.Stmt, bool) {
	if p.CurToken().Typ != TOK_POINTER {
		return nil, false
	}
	p.Advance() // skip "pointer"

	if p.CurToken().Typ != lexer.TOK_DOT {
		return nil, false
	}
	p.Advance() // skip '.'

	// Accept both identifiers and keywords that can be method names
	if !isIdentOrAt(p.CurToken()) {
		return nil, false
	}
	method := p.CurToken().Val
	p.Advance() // skip method name

	p.Expect(lexer.TOK_LPAREN)
	varName := p.Expect(lexer.TOK_IDENT).Val
	p.Expect(lexer.TOK_RPAREN)

	// Assignment form: pointer.at(ptr) = expr ;
	if method == "at" && p.CurToken().Typ == lexer.TOK_ASSIGN {
		p.Advance()
		expr := p.ParseExpr()
		p.Expect(lexer.TOK_SEMI)
		return &AtAssignStmt{VarName: varName, Expr: expr}, true
	}

	// Stand‑alone expression statement
	p.Expect(lexer.TOK_SEMI)
	if method == "addressof" {
		return ast.ExprStatement{Expr: &AddressOfExpr{VarName: varName}}, true
	}
	if method == "at" {
		return ast.ExprStatement{Expr: &AtExpr{VarName: varName}}, true
	}

	return nil, false
}

// ----- helper: true if token is a regular identifier or the 'at' keyword -----
func isIdentOrAt(tok lexer.Token) bool {
	if tok.Typ == lexer.TOK_IDENT {
		return true
	}
	if tok.Typ == lexer.TOK_AT && tok.Val == "at" {
		return true
	}
	return false
}
