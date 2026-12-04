package locallabels

import (
	"strconv"

	"clearc64/ast"
	"clearc64/lexer"
	"clearc64/parser"
)

func init() {
	parser.RegisterStmtParser(parseLocalLabelOrGoto)
}

func parseLocalLabelOrGoto(p *parser.Parser) (ast.Stmt, bool) {
	tok := p.CurToken()

	// label <number>:
	if tok.Typ == lexer.TOK_LABEL {
		if p.Peek().Typ == lexer.TOK_NUMBER {
			p.Advance() // consume 'label'
			numTok := p.CurToken()
			p.Advance() // consume number
			if p.CurToken().Typ != lexer.TOK_COLON {
				panic("expected ':' after numeric label")
			}
			p.Advance() // consume ':'
			if p.CurToken().Typ == lexer.TOK_SEMI {
				p.Advance()
			}
			num, _ := strconv.Atoi(numTok.Val)
			return &LocalLabelDef{Number: num}, true
		}
		return nil, false
	}

	// goto <number> [forward/backward] ;
	if tok.Typ == lexer.TOK_GOTO {
		if p.Peek().Typ == lexer.TOK_NUMBER {
			p.Advance() // consume 'goto'
			numTok := p.CurToken()
			p.Advance() // consume number

			// optional direction word
			if p.CurToken().Typ == lexer.TOK_IDENT &&
				(p.CurToken().Val == "forward" || p.CurToken().Val == "backward") {
				p.Advance() // skip it
			}

			p.Expect(lexer.TOK_SEMI)
			num, _ := strconv.Atoi(numTok.Val)
			return &LocalGoto{Number: num}, true
		}
		return nil, false
	}

	return nil, false
}
