// floatpkg/parser.go
package floatpkg

import (
	"strconv"

	"clearc64/ast"
	"clearc64/lexer"
	"clearc64/parser"
)

// Dedicated keyword token types, same pattern as pointerpkg's TOK_POINTER.
// This is the key fix: float32/float64 must be their own token type so the
// method-call syntax can be parsed as three separate tokens (base, dot,
// method) instead of trying to match a compound string like "float32.add"
// against a single token's Val, which can never happen since the lexer
// never emits a token containing the dot.
const (
	TOK_FLOAT32 lexer.TokenType = 230
	TOK_FLOAT64 lexer.TokenType = 231
)

func init() {
	lexer.RegisterKeyword("float32", TOK_FLOAT32)
	lexer.RegisterKeyword("float64", TOK_FLOAT64)

	parser.RegisterTypeParser(parseFloatType)
	parser.RegisterPostfixParser(parseFloatLiteral)
	parser.RegisterPrefixParser(parseFloatBuiltinExpr)
	parser.RegisterStmtParser(parseFloatStmt)
}

// ---------- type parser ----------
func parseFloatType(p *parser.Parser) (string, int, bool, bool) {
	switch p.CurToken().Typ {
	case TOK_FLOAT32:
		p.Advance()
		return "float32", 4, false, true
	case TOK_FLOAT64:
		p.Advance()
		return "float64", 8, false, true
	}
	return "", 0, false, false
}

// ---------- float literal (postfix number . number) ----------
// Unrelated to the keyword change above — this still works on TOK_NUMBER /
// TOK_DOT sequences and doesn't touch float32/float64 tokens at all.
func parseFloatLiteral(p *parser.Parser, left ast.Expr) (ast.Expr, bool) {
	num, ok := left.(ast.NumExpr)
	if !ok {
		return nil, false
	}
	if p.CurToken().Typ != lexer.TOK_DOT {
		return nil, false
	}
	if p.Peek().Typ != lexer.TOK_NUMBER {
		return nil, false
	}
	p.Advance()
	fracTok := p.CurToken()
	p.Advance()
	frac, _ := strconv.ParseInt(fracTok.Val, 0, 64)
	val, _ := strconv.ParseFloat(strconv.Itoa(num.Val)+"."+strconv.FormatInt(frac, 10), 64)
	return &FloatLiteralExpr{Val: val}, true
}

// ---------- built‑ins ----------
// Keys stay as the combined "base.method" strings — we just build that
// string ourselves now instead of expecting the lexer to hand it to us
// as one token.
var floatBuiltins = map[string]bool{
	"float32.add": true, "float32.sub": true, "float32.mul": true, "float32.div": true,
	"float32.neg": true, "float32.cmp": true, "float32.sqrt": true,
	"float32.mod":       true,
	"float32.toInteger": true, "float32.print": true,
	"float32.toFloat64":       true,
	"float32.set":             true,
	"float32.print_precision": true,
	"float64.add":             true, "float64.sub": true, "float64.mul": true, "float64.div": true,
	"float64.neg": true, "float64.cmp": true, "float64.sqrt": true,
	"float64.mod":       true,
	"float64.toInteger": true, "float64.print": true,
	"float64.toFloat32":       true,
	"float64.set":             true,
	"float64.print_precision": true,
}

// ---------- expression parser ----------
func parseFloatBuiltinExpr(p *parser.Parser) (ast.Expr, bool) {
	tok := p.CurToken()

	var base string
	switch tok.Typ {
	case TOK_FLOAT32:
		base = "float32"
	case TOK_FLOAT64:
		base = "float64"
	default:
		return nil, false
	}
	p.Advance() // consume float32 / float64

	if p.CurToken().Typ != lexer.TOK_DOT {
		return nil, false
	}
	p.Advance() // consume '.'

	methodTok := p.CurToken()
	if methodTok.Typ != lexer.TOK_IDENT {
		return nil, false
	}
	name := base + "." + methodTok.Val
	if !floatBuiltins[name] {
		return nil, false
	}
	p.Advance() // consume method name

	p.Expect(lexer.TOK_LPAREN)
	var args []ast.Expr
	if p.CurToken().Typ != lexer.TOK_RPAREN {
		args = append(args, p.ParseExpr())
		for p.CurToken().Typ == lexer.TOK_COMMA {
			p.Advance()
			args = append(args, p.ParseExpr())
		}
	}
	p.Expect(lexer.TOK_RPAREN)
	return &FloatBuiltinExpr{Name: name, Args: args}, true
}

// ---------- statement parser ----------
func parseFloatStmt(p *parser.Parser) (ast.Stmt, bool) {
	if p.CurToken().Typ != TOK_FLOAT32 && p.CurToken().Typ != TOK_FLOAT64 {
		return nil, false
	}
	expr, ok := parseFloatBuiltinExpr(p)
	if !ok {
		return nil, false
	}
	p.Expect(lexer.TOK_SEMI)
	return ast.ExprStatement{Expr: expr}, true
}
