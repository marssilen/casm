// datadef/parser.go
package datadef

import (
	"fmt"
	"strconv"

	"clearc64/ast"
	"clearc64/lexer"
	"clearc64/parser"
)

const (
	TOK_DB    lexer.TokenType = 202
	TOK_DW    lexer.TokenType = 203
	TOK_DD    lexer.TokenType = 204
	TOK_DQ    lexer.TokenType = 205
	TOK_TIMES lexer.TokenType = 206
)

var defs []ast.Stmt

func init() {
	lexer.RegisterKeyword("db", TOK_DB)
	lexer.RegisterKeyword("dw", TOK_DW)
	lexer.RegisterKeyword("dd", TOK_DD)
	lexer.RegisterKeyword("dq", TOK_DQ)
	lexer.RegisterKeyword("times", TOK_TIMES)
	parser.RegisterStmtParser(parseDataDef)
}

func AddDef(s ast.Stmt)   { defs = append(defs, s) }
func GetDefs() []ast.Stmt { return defs }
func ResetDefs()          { defs = nil }

func parseDataDef(p *parser.Parser) (ast.Stmt, bool) {
	tok := p.CurToken()

	var label string
	if tok.Typ == lexer.TOK_IDENT {
		if p.Peek().Typ == lexer.TOK_COLON {
			label = tok.Val
			p.Advance() // label
			p.Advance() // colon
			tok = p.CurToken()
		}
	}

	if tok.Typ == TOK_TIMES {
		p.Advance() // 'times'
		count := parseNumber(p)

		typTok := p.CurToken()
		var dataType string
		switch typTok.Typ {
		case TOK_DB:
			dataType = "db"
		case TOK_DW:
			dataType = "dw"
		case TOK_DD:
			dataType = "dd"
		case TOK_DQ:
			dataType = "dq"
		default:
			panic("expected db/dw/dd/dq after times")
		}
		p.Advance() // consume type
		vals := parseDataValues(p, dataType)
		inner := &DataDefStmt{Type: dataType, Values: vals}
		stmt := &TimesDataStmt{Label: label, Count: count, Data: inner}
		AddDef(stmt)
		return stmt, true
	}

	var dataType string
	switch tok.Typ {
	case TOK_DB:
		dataType = "db"
	case TOK_DW:
		dataType = "dw"
	case TOK_DD:
		dataType = "dd"
	case TOK_DQ:
		dataType = "dq"
	default:
		return nil, false
	}
	p.Advance() // consume type
	stmt := &DataDefStmt{Label: label, Type: dataType, Values: parseDataValues(p, dataType)}
	AddDef(stmt)
	return stmt, true
}

func parseDataValues(p *parser.Parser, dtype string) []interface{} {
	var vals []interface{}
	for {
		tok := p.CurToken()
		switch tok.Typ {
		case lexer.TOK_NUMBER:
			n, err := strconv.ParseInt(tok.Val, 0, 64)
			if err != nil {
				panic(fmt.Sprintf("invalid number: %s", tok.Val))
			}
			vals = append(vals, n)
			p.Advance()
		case lexer.TOK_STRING:
			vals = append(vals, tok.Val)
			p.Advance()
		case lexer.TOK_IDENT:
			vals = append(vals, tok.Val)
			p.Advance()
		default:
			panic(fmt.Sprintf("unexpected token in data value: %s", tok.Val))
		}
		if p.CurToken().Typ == lexer.TOK_COMMA {
			p.Advance()
		} else if p.CurToken().Typ == lexer.TOK_SEMI {
			p.Advance()
			break
		} else {
			panic("expected , or ; after data value")
		}
	}
	return vals
}

func parseNumber(p *parser.Parser) int {
	t := p.Expect(lexer.TOK_NUMBER)
	n, _ := strconv.ParseInt(t.Val, 0, 64)
	return int(n)
}
