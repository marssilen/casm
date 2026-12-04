// parser/hooks.go
package parser

import "clearc64/ast"

type TypeParser func(p *Parser) (string, int, bool, bool) // (typeName, size, signed, handled)
type StmtParser func(p *Parser) (ast.Stmt, bool)
type PrefixParser func(p *Parser) (ast.Expr, bool)

var (
	typeParsers   []TypeParser
	stmtParsers   []StmtParser
	prefixParsers []PrefixParser
)

func RegisterTypeParser(tp TypeParser)     { typeParsers = append(typeParsers, tp) }
func RegisterStmtParser(sp StmtParser)     { stmtParsers = append(stmtParsers, sp) }
func RegisterPrefixParser(pp PrefixParser) { prefixParsers = append(prefixParsers, pp) }

type PostfixParser func(p *Parser, left ast.Expr) (ast.Expr, bool)

var postfixParsers []PostfixParser

func RegisterPostfixParser(pp PostfixParser) {
	postfixParsers = append(postfixParsers, pp)
}
