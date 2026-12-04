// asmpkg/parser.go
package asmpkg

import (
	"clearc64/ast"
	"clearc64/lexer"
	"clearc64/parser"
)

const TOK_ASM lexer.TokenType = 200

func init() {
	lexer.RegisterKeyword("asm", TOK_ASM)
	parser.RegisterStmtParser(parseAsm)
}

func parseAsm(p *parser.Parser) (ast.Stmt, bool) {
	if p.CurToken().Typ != TOK_ASM {
		return nil, false
	}
	p.Advance() // consume 'asm'

	// Check for '{' **without** advancing the lexer
	if p.CurToken().Typ != lexer.TOK_LBRACE {
		panic("expected '{' after asm")
	}
	// Lexer's position is already right after '{' (because it was tokenised).
	// Read raw text until matching '}'.
	raw := p.Lexer().ReadRawBlock('{', '}')

	// Resync parser state to the first token after '}'
	p.Advance()

	return &AsmStmt{Text: raw}, true
}
