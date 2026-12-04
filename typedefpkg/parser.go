// typedefpkg/parser.go
package typedefpkg

import (
	"fmt"

	"clearc64/ast"
	"clearc64/lexer"
	"clearc64/parser"
)

// typedefInfo is the fully-resolved underlying type an alias stands
// for. Resolution happens exactly once, when `typedef` itself is
// parsed, via p.ParseType() — which already dispatches through every
// registered type parser, including this package's own parseTypedefType
// below. That means aliasing another alias, a struct, a union, or a
// pointer type all "just work" for free: whatever p.ParseType() would
// normally resolve them to is what gets stored here.
type typedefInfo struct {
	ResolvedType string
	Size         int
	Signed       bool
}

var typedefs = map[string]typedefInfo{}

func init() {
	parser.RegisterStmtParser(parseTypedefDecl)
	parser.RegisterTypeParser(parseTypedefType)
}

// isTypedefKeyword — "typedef" as a soft keyword, same technique
// arraypkg uses for "array": no core lexer changes needed, since it's
// just an ordinary TOK_IDENT with a specific spelling.
func isTypedefKeyword(tok lexer.Token) bool {
	return tok.Typ == lexer.TOK_IDENT && tok.Val == "typedef"
}

// Declaration:  typedef <existing-type> <alias-name>;
//
// e.g.  typedef unsigned_int32 dword;
//       typedef unsigned_int8* byte_ptr;   // pointer types, if your
//                                          // build has a package that
//                                          // registers '*' handling
//       typedef point my_point;            // aliasing a struct name
//       typedef dword my_dword;            // aliasing another alias
//
// Works at top level (parseTopLevel already tries every registered
// stmt parser in its default branch) and inside function bodies
// (ParseStatement does the same) — same lack of scope restriction
// structpkg's StructDefStmt has.
func parseTypedefDecl(p *parser.Parser) (ast.Stmt, bool) {
	if !isTypedefKeyword(p.CurToken()) {
		return nil, false
	}
	p.Advance() // consume 'typedef'

	resolvedType, size, signed := p.ParseType()
	name := p.Expect(lexer.TOK_IDENT).Val
	p.Expect(lexer.TOK_SEMI)

	if _, exists := typedefs[name]; exists {
		panic(fmt.Sprintf("typedef %s: already defined", name))
	}
	typedefs[name] = typedefInfo{ResolvedType: resolvedType, Size: size, Signed: signed}

	return &TypedefStmt{Name: name, ResolvedType: resolvedType, Size: size, Signed: signed}, true
}

// parseTypedefType recognises a previously-defined alias name as a
// type. Fully transparent: it returns the ORIGINAL resolved type
// string, never "typedef <name>" or anything alias-shaped — so struct
// fields, function params, `array <alias> arr[N];` in arraypkg, plain
// var decls, everything, behaves exactly as if the alias had been
// spelled out as its underlying type all along. No other package needs
// to know typedefs exist.
func parseTypedefType(p *parser.Parser) (string, int, bool, bool) {
	tok := p.CurToken()
	if tok.Typ != lexer.TOK_IDENT {
		return "", 0, false, false
	}
	info, ok := typedefs[tok.Val]
	if !ok {
		return "", 0, false, false
	}
	p.Advance()
	return info.ResolvedType, info.Size, info.Signed, true
}
