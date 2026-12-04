package enumpkg

import (
	"fmt"
	"strconv"

	"clearc64/ast"
	"clearc64/lexer"
	"clearc64/parser"
)

var enumLayouts = map[string][]EnumMember{}

func init() {
	parser.RegisterStmtParser(parseEnumDef)
	parser.RegisterTypeParser(parseEnumType)
	parser.RegisterPostfixParser(parseEnumMemberAccess)
}

// isEnumKeyword reports whether the current token is the *word* "enum"
// used as a keyword, without requiring a dedicated lexer.TOK_ENUM
// token type. Any word the lexer's keyword table doesn't already
// recognize lexes as a plain TOK_IDENT carrying that word as its Val —
// so checking Val == "enum" here works without touching the shared
// lexer at all. This makes "enum" a soft keyword: it can't sensibly be
// used as an ordinary variable name anymore, but no core lexer changes
// are required to add it.
func isEnumKeyword(tok lexer.Token) bool {
	return tok.Typ == lexer.TOK_IDENT && tok.Val == "enum"
}

// Top‑level enum definition:
//
//	enum color {
//	    RED,
//	    GREEN,
//	    BLUE = 5,
//	    YELLOW,
//	};
//
// Members default to the previous member's value + 1, starting at 0,
// unless given an explicit `= <integer literal>`. Trailing comma
// before the closing brace is allowed.
func parseEnumDef(p *parser.Parser) (ast.Stmt, bool) {
	if !isEnumKeyword(p.CurToken()) {
		return nil, false
	}
	p.Advance()
	name := p.Expect(lexer.TOK_IDENT).Val
	p.Expect(lexer.TOK_LBRACE)

	var members []EnumMember
	var next int64 = 0
	for p.CurToken().Typ != lexer.TOK_RBRACE {
		memberName := p.Expect(lexer.TOK_IDENT).Val
		value := next

		if p.CurToken().Typ == lexer.TOK_ASSIGN {
			p.Advance()
			// Deliberately no check on the literal token's Typ here —
			// we don't need to know what your lexer calls its integer
			// literal token. Whatever sits here, we consume it and
			// try to parse its text as an integer; if that fails,
			// it's a genuine error in the enum definition, not a case
			// we should silently decline (we're already committed to
			// parsing this as an enum def).
			tok := p.CurToken()
			p.Advance()
			v, err := strconv.ParseInt(tok.Val, 0, 64)
			if err != nil {
				panic(fmt.Sprintf("enum %s: invalid constant for member %s: %v", name, memberName, err))
			}
			value = v
		}

		members = append(members, EnumMember{Name: memberName, Value: value})
		next = value + 1

		if p.CurToken().Typ == lexer.TOK_COMMA {
			p.Advance()
			continue
		}
		break
	}
	p.Expect(lexer.TOK_RBRACE)
	p.Expect(lexer.TOK_SEMI)

	enumLayouts[name] = members
	return &EnumDefStmt{Name: name, Members: members}, true
}

// Recognise an enum name as a type. Underlying storage is always a
// 4-byte value in v1 of this package (matching unsigned_int32) — there
// is no support yet for a user-specified underlying width.
func parseEnumType(p *parser.Parser) (string, int, bool, bool) {
	tok := p.CurToken()
	if tok.Typ != lexer.TOK_IDENT {
		return "", 0, false, false
	}
	name := tok.Val
	if _, ok := enumLayouts[name]; ok {
		p.Advance()
		return "enum " + name, 4, false, true
	}
	return "", 0, false, false
}

// Postfix handler:  EnumName.MEMBER  →  EnumMemberExpr
//
// This is structurally different from structpkg/unionpkg's member
// access, and deliberately so: the identifier on the left names an
// *enum type*, not a declared variable. There is no LookupVar call
// here at all — we only ever check enumLayouts, a plain package-local
// map — so there's nothing that can panic on an unrecognized name and
// no dependency on however the shared parser's variable table behaves
// for unknown identifiers (the exact issue that bit structpkg/unionpkg
// with "while"). Declining is a simple, safe map miss: (nil, false).
func parseEnumMemberAccess(p *parser.Parser, left ast.Expr) (ast.Expr, bool) {
	if p.CurToken().Typ != lexer.TOK_DOT {
		return nil, false
	}
	baseVar, ok := left.(ast.VarExpr)
	if !ok {
		return nil, false
	}

	members, isEnum := enumLayouts[baseVar.Name]
	if !isEnum {
		return nil, false
	}

	// Confirmed this is enum-constant syntax — safe to consume tokens.
	p.Advance() // consume '.'
	memberName := p.Expect(lexer.TOK_IDENT).Val

	var member *EnumMember
	for i := range members {
		if members[i].Name == memberName {
			member = &members[i]
			break
		}
	}
	if member == nil {
		panic(fmt.Sprintf("enum %s has no member %s", baseVar.Name, memberName))
	}

	return &EnumMemberExpr{
		EnumName:   baseVar.Name,
		MemberName: memberName,
		Value:      member.Value,
		Size:       4,
	}, true
}
