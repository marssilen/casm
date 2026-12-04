package sectionctrl

import (
	"clearc64/ast"
	"clearc64/lexer"
	"clearc64/parser"
)

const TOK_SECTION lexer.TokenType = 207

var sections []*SectionStmt // global list of section directives

func init() {
	lexer.RegisterKeyword("section", TOK_SECTION)
	parser.RegisterStmtParser(parseSection)
}

func ResetSections()              { sections = nil }
func GetSections() []*SectionStmt { return sections }

func parseSection(p *parser.Parser) (ast.Stmt, bool) {
	if p.CurToken().Typ != TOK_SECTION {
		return nil, false
	}
	p.Advance() // consume 'section'

	var name string
	tok := p.CurToken()
	if tok.Typ == lexer.TOK_STRING {
		name = tok.Val
		p.Advance()
	} else if tok.Typ == lexer.TOK_IDENT {
		name = tok.Val
		p.Advance()
	} else {
		panic("expected section name (string or identifier)")
	}

	p.Expect(lexer.TOK_SEMI)
	stmt := &SectionStmt{Name: name}
	sections = append(sections, stmt) // <-- store it globally
	return stmt, true
}
