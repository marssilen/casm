package unionpkg

import (
	"fmt"
	"strings"

	"clearc64/ast"
	"clearc64/lexer"
	"clearc64/parser"
)

var unionLayouts = map[string][]UnionMember{}

// safeLookupVar wraps a p.LookupVar-shaped call so that looking up a
// name that isn't a declared variable never crashes the whole parse
// (e.g. a keyword like "while" reaching this package's applicability
// check as TOK_IDENT before that package's own parser gets a turn).
// The type parameter is inferred from the lookup func passed in, so
// this package never needs to name the actual VarInfo type.
func safeLookupVar[T any](lookup func(string) T, name string) (result T, ok bool) {
	defer func() {
		if r := recover(); r != nil {
			var zero T
			result, ok = zero, false
		}
	}()
	result = lookup(name)
	ok = true
	return
}

func init() {
	parser.RegisterStmtParser(parseUnionDef)
	parser.RegisterTypeParser(parseUnionType)
	parser.RegisterPostfixParser(parseMemberAccess)
	parser.RegisterStmtParser(parseUnionAssign)
}

// Top‑level union definition
func parseUnionDef(p *parser.Parser) (ast.Stmt, bool) {
	if p.CurToken().Typ != lexer.TOK_UNION {
		return nil, false
	}
	p.Advance()
	name := p.Expect(lexer.TOK_IDENT).Val
	p.Expect(lexer.TOK_LBRACE)

	var members []UnionMember
	for p.CurToken().Typ != lexer.TOK_RBRACE {
		typ, sz, _ := p.ParseType()
		memberName := p.Expect(lexer.TOK_IDENT).Val
		p.Expect(lexer.TOK_SEMI)
		members = append(members, UnionMember{Name: memberName, Type: typ, Size: sz})
	}
	p.Advance()
	p.Expect(lexer.TOK_SEMI)

	unionLayouts[name] = members
	return &UnionDefStmt{Name: name, Members: members}, true
}

// Recognise a union name as a type
func parseUnionType(p *parser.Parser) (string, int, bool, bool) {
	tok := p.CurToken()
	if tok.Typ != lexer.TOK_IDENT {
		return "", 0, false, false
	}
	name := tok.Val
	if members, ok := unionLayouts[name]; ok {
		p.Advance()
		maxSz := 0
		for _, m := range members {
			if m.Size > maxSz {
				maxSz = m.Size
			}
		}
		return "union " + name, maxSz, false, true
	}
	return "", 0, false, false
}

// Postfix handler:  var.member  →  UnionMemberExpr
//
// Must return (nil, false) — never panic — for any variable that isn't
// a union. structpkg registers a postfix parser for the same `.`
// syntax; whichever runs first in the shared parser list must decline
// cleanly on inputs it doesn't own, or the other package's syntax
// breaks depending on registration order.
func parseMemberAccess(p *parser.Parser, left ast.Expr) (ast.Expr, bool) {
	if p.CurToken().Typ != lexer.TOK_DOT {
		return nil, false
	}
	baseVar, ok := left.(ast.VarExpr)
	if !ok {
		return nil, false
	}

	varInfo, looked := safeLookupVar(p.LookupVar, baseVar.Name)
	if !looked || varInfo == nil {
		// Decline rather than panic — an undefined variable isn't
		// necessarily this package's problem to report, and panicking
		// here would prevent any other postfix parser from getting a
		// chance to run (or from the caller producing a clearer
		// error). safeLookupVar also absorbs any panic LookupVar
		// raises on an unrecognized name (e.g. "while").
		return nil, false
	}
	if !strings.HasPrefix(varInfo.Type, "union ") {
		return nil, false
	}

	// Confirmed union — safe to consume tokens now.
	p.Advance() // consume '.'
	memberName := p.Expect(lexer.TOK_IDENT).Val

	unionName := varInfo.Type[6:]
	members := unionLayouts[unionName]
	var member *UnionMember
	for i := range members {
		if members[i].Name == memberName {
			member = &members[i]
			break
		}
	}
	if member == nil {
		panic(fmt.Sprintf("union %s has no member %s", unionName, memberName))
	}

	return &UnionMemberExpr{
		BaseVar: baseVar.Name,
		Size:    member.Size,
		Signed:  member.Size < 8 && member.Type[0] != 'u',
	}, true
}

// Statement parser:  var.member = expr;
func parseUnionAssign(p *parser.Parser) (ast.Stmt, bool) {
	if p.CurToken().Typ != lexer.TOK_IDENT {
		return nil, false
	}

	// Check type before consuming — declines cleanly for structs,
	// undefined variables, or names LookupVar doesn't recognize at all
	// (e.g. a keyword like "while"), so another registered parser gets
	// the chance instead. safeLookupVar absorbs any panic LookupVar
	// raises on an unrecognized name.
	varInfo, looked := safeLookupVar(p.LookupVar, p.CurToken().Val)
	if !looked || varInfo == nil || !strings.HasPrefix(varInfo.Type, "union ") {
		return nil, false
	}

	if p.Peek().Typ != lexer.TOK_DOT {
		return nil, false
	}

	varName := p.Expect(lexer.TOK_IDENT).Val
	p.Advance() // consume '.'
	memberName := p.Expect(lexer.TOK_IDENT).Val

	if p.CurToken().Typ != lexer.TOK_ASSIGN {
		panic("expected '=' after union member")
	}
	op := lexer.TokenNames[p.CurToken().Typ]
	p.Advance()

	expr := p.ParseExpr()
	p.Expect(lexer.TOK_SEMI)

	unionName := varInfo.Type[6:]
	members := unionLayouts[unionName]
	var memberSize int
	found := false
	for _, m := range members {
		if m.Name == memberName {
			memberSize = m.Size
			found = true
			break
		}
	}
	if !found {
		panic(fmt.Sprintf("union %s has no member '%s'", unionName, memberName))
	}

	target := ast.AssignTarget{
		VarName:      varName,
		MemberName:   memberName,
		MemberSize:   memberSize,
		MemberOffset: 0,
	}
	return ast.AssignStmt{Target: target, Op: op, Expr: expr}, true
}
