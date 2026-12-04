// structpkg/parser.go
package structpkg

import (
	"fmt"
	"strings"

	"clearc64/ast"
	"clearc64/lexer"
	"clearc64/parser"
)

var structLayouts = map[string][]StructMember{}

// safeLookupVar wraps a p.LookupVar-shaped call so that looking up a
// name that isn't a declared variable never crashes the whole parse.
//
// This package doesn't know (and shouldn't assume) whether p.LookupVar
// returns nil or panics for an unknown name — e.g. when some other
// package's keyword (like "while") comes through as TOK_IDENT before
// that package's own statement parser gets a turn, and this package's
// applicability check tries to look it up as if it were a variable.
// Either way, "not a known variable" just means "this isn't struct
// syntax", so we recover and report that cleanly instead of panicking.
//
// The type parameter is inferred from the lookup func passed in (e.g.
// p.LookupVar itself), so this package never needs to name the actual
// VarInfo type.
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
	parser.RegisterStmtParser(parseStructDef)
	parser.RegisterTypeParser(parseStructType)
	parser.RegisterPostfixParser(parseMemberAccess)
	parser.RegisterStmtParser(parseStructAssign)
}

// Top‑level struct definition
func parseStructDef(p *parser.Parser) (ast.Stmt, bool) {
	if p.CurToken().Typ != lexer.TOK_STRUCT {
		return nil, false
	}
	p.Advance()
	name := p.Expect(lexer.TOK_IDENT).Val
	p.Expect(lexer.TOK_LBRACE)

	var members []StructMember
	for p.CurToken().Typ != lexer.TOK_RBRACE {
		typ, sz, _ := p.ParseType()
		memberName := p.Expect(lexer.TOK_IDENT).Val
		p.Expect(lexer.TOK_SEMI)
		members = append(members, StructMember{Name: memberName, Type: typ, Size: sz})
	}
	p.Advance() // consume '}'
	p.Expect(lexer.TOK_SEMI)

	structLayouts[name] = members
	return &StructDefStmt{Name: name, Members: members}, true
}

// Recognise a struct name as a type
func parseStructType(p *parser.Parser) (string, int, bool, bool) {
	tok := p.CurToken()
	if tok.Typ != lexer.TOK_IDENT {
		return "", 0, false, false
	}
	name := tok.Val
	if members, ok := structLayouts[name]; ok {
		p.Advance()
		total := 0
		for _, m := range members {
			total += m.Size
		}
		return "struct " + name, total, false, true
	}
	return "", 0, false, false
}

// Postfix handler:  var.member  →  StructMemberExpr
//
// IMPORTANT: this must return (nil, false) — never panic — whenever the
// base variable is not actually a struct. Multiple packages (structpkg,
// unionpkg, and possibly others) register postfix parsers for the same
// `.` syntax, and they're tried in registration order. If this parser
// panics instead of declining, it breaks parsing for every other
// package's member-access syntax on non-struct variables, regardless of
// which package happened to register first.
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
		// Not our problem to diagnose an undefined variable here — let
		// whichever parser is actually applicable (or the top-level
		// error handling) deal with it. Declining keeps this parser
		// side-effect-free when it doesn't apply. safeLookupVar also
		// absorbs any panic LookupVar raises on an unknown name (e.g.
		// a keyword like "while" that reaches us as TOK_IDENT).
		return nil, false
	}
	if !strings.HasPrefix(varInfo.Type, "struct ") {
		return nil, false
	}

	// We've now confirmed this is our syntax — safe to consume tokens.
	p.Advance() // consume '.'
	memberName := p.Expect(lexer.TOK_IDENT).Val

	structName := varInfo.Type[7:] // remove "struct " prefix
	members := structLayouts[structName]
	offset := 0
	var member *StructMember
	for i := range members {
		if members[i].Name == memberName {
			member = &members[i]
			break
		}
		offset += members[i].Size
	}
	if member == nil {
		panic(fmt.Sprintf("struct %s has no member %s", structName, memberName))
	}

	return &StructMemberExpr{
		BaseVar: baseVar.Name,
		Offset:  offset,
		Size:    member.Size,
		Signed:  member.Size < 8 && member.Type[0] != 'u',
	}, true
}

// Statement parser:  var.member = expr;
//
// Must verify the variable is actually a struct BEFORE claiming this
// statement. Previously this only checked "is the next token a dot?",
// which meant it would also swallow `union_var.member = expr;`,
// mis-slice the type string (assuming a "struct " prefix that wasn't
// there), and corrupt the member lookup instead of letting unionpkg's
// parser handle it.
func parseStructAssign(p *parser.Parser) (ast.Stmt, bool) {
	if p.CurToken().Typ != lexer.TOK_IDENT {
		return nil, false
	}
	// Only handle if the NEXT token is a dot
	if p.Peek().Typ != lexer.TOK_DOT {
		return nil, false
	}

	// Check the variable's type BEFORE consuming anything. If it's not
	// a struct (e.g. it's a union, or a keyword like "while" that
	// LookupVar doesn't recognize as a variable at all), decline so
	// another registered statement parser can try. safeLookupVar
	// absorbs any panic LookupVar raises on an unrecognized name.
	varInfo, looked := safeLookupVar(p.LookupVar, p.CurToken().Val)
	if !looked || varInfo == nil || !strings.HasPrefix(varInfo.Type, "struct ") {
		return nil, false
	}

	// Safe to consume – we've confirmed it's a struct assignment.
	varName := p.Expect(lexer.TOK_IDENT).Val
	p.Advance() // consume the dot
	memberName := p.Expect(lexer.TOK_IDENT).Val

	if p.CurToken().Typ != lexer.TOK_ASSIGN {
		panic("expected '=' after struct member")
	}
	op := lexer.TokenNames[p.CurToken().Typ]
	p.Advance()

	expr := p.ParseExpr()
	p.Expect(lexer.TOK_SEMI)

	// Compute offset and size
	structName := varInfo.Type[7:]
	members := structLayouts[structName]
	offset := 0
	var memberSize int
	found := false
	for _, m := range members {
		if m.Name == memberName {
			memberSize = m.Size
			found = true
			break
		}
		offset += m.Size
	}
	if !found {
		panic(fmt.Sprintf("struct %s has no member '%s'", structName, memberName))
	}

	target := ast.AssignTarget{
		VarName:      varName,
		MemberName:   memberName,
		MemberSize:   memberSize,
		MemberOffset: offset,
	}
	return ast.AssignStmt{Target: target, Op: op, Expr: expr}, true
}
