package arraypkg

import (
	"fmt"
	"strconv"
	"strings"

	"clearc64/ast"
	"clearc64/lexer"
	"clearc64/parser"
	"clearc64/structpkg"
	"clearc64/unionpkg"
)

func init() {
	parser.RegisterStmtParser(parseArrayDecl)
	parser.RegisterPostfixParser(parseArrayIndexAccess)
	parser.RegisterPostfixParser(parseArrayElemMemberAccess)
	parser.RegisterStmtParser(parseArrayIndexAssign)

	// Default wiring: uses the now-exported Parser.DeclareVar to reserve
	// real stack-frame storage and register the array in the shared
	// symbol table, the same way `stack`/`register` locals do internally.
	// "stack" here is just the storage-class label passed to the symbol
	// table — an implementation detail of WHERE the array lives, not
	// something that appears in or affects the `array T name[N];` syntax.
	// Left as a package var (not a hardcoded call) so a host application
	// can still override it if it wants array storage to live somewhere
	// other than the stack.
	DeclareVar = func(p *parser.Parser, name, typeString string, totalSize int, storageClass string) (ok bool) {
		defer func() {
			if r := recover(); r != nil {
				ok = false
			}
		}()
		v := p.DeclareVar(storageClass, typeString, name, "", totalSize, false)
		return v != nil
	}
}

// safeLookupVar — same pattern/rationale as structpkg, unionpkg, and
// enumpkg: never let a lookup on an unrecognized name (e.g. some other
// package's soft keyword) crash the parse.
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

// isArrayKeyword — "array" as a soft keyword, same technique as
// enumpkg's isEnumKeyword: no core lexer changes needed.
func isArrayKeyword(tok lexer.Token) bool {
	return tok.Typ == lexer.TOK_IDENT && tok.Val == "array"
}

// DeclareVar has a default implementation wired up in init() above,
// using the exported Parser.DeclareVar. A host application may still
// override this var before parsing begins if it wants different
// storage-allocation behavior.
var DeclareVar func(p *parser.Parser, name, typeString string, totalSize int, storageClass string) bool

// Declaration:  [register|stack] array <type> <name>[<size>];
//
// e.g.  array int32 arr[10];              (defaults to stack)
//
//	stack array int32 arr[10];        (explicit, same as above)
//	register array int32 small[4];    (register-class array; subject
//	                                   to the same §3 spilling rule
//	                                   as any other over-budget
//	                                   register var)
func parseArrayDecl(p *parser.Parser) (ast.Stmt, bool) {
	storageClass := "stack" // default, unchanged from before this prefix existed
	if p.CurToken().Typ == lexer.TOK_REGISTER || p.CurToken().Typ == lexer.TOK_STACK {
		// Only claim this token if it's actually followed by our "array"
		// soft keyword — otherwise it's an ordinary register/stack scalar
		// decl and we must decline (ok=false) so the core parser handles it.
		if !(p.Peek().Typ == lexer.TOK_IDENT && p.Peek().Val == "array") {
			return nil, false
		}
		if p.CurToken().Typ == lexer.TOK_REGISTER {
			storageClass = "register"
		}
		p.Advance() // consume 'register' or 'stack'
	}
	if !isArrayKeyword(p.CurToken()) {
		return nil, false
	}
	p.Advance()

	elemType, elemSize, _ := p.ParseType()
	name := p.Expect(lexer.TOK_IDENT).Val
	p.Expect(lexer.TOK_LBRACKET)

	// Deliberately no check on the size literal's token Typ — same
	// reasoning as enumpkg's constant parsing: we don't need to know
	// what your lexer calls its integer-literal token, we just consume
	// whatever is here and parse its text.
	sizeTok := p.CurToken()
	p.Advance()
	count, err := strconv.Atoi(sizeTok.Val)
	if err != nil || count <= 0 {
		panic(fmt.Sprintf("array %s: invalid size '%s'", name, sizeTok.Val))
	}
	p.Expect(lexer.TOK_RBRACKET)
	p.Expect(lexer.TOK_SEMI)

	totalSize := elemSize * count
	typeString := "array " + elemType

	if DeclareVar == nil {
		panic("arraypkg.DeclareVar hook is not wired up — see arraypkg/parser.go")
	}
	if !DeclareVar(p, name, typeString, totalSize, storageClass) {
		panic(fmt.Sprintf("array %s: could not declare (name already in use?)", name))
	}

	return &ArrayDeclStmt{Name: name, ElemType: elemType, ElemSize: elemSize, Count: count}, true
}

// elemTypeOf reports the element type/size for a variable's declared
// type string, for the two forms this package indexes into:
//
//   - "array <elem>"  — our own declarations (parseArrayDecl above)
//   - "<elem>*"        — an ordinary pointer variable, indexed via
//     real pointer arithmetic (§4): ptr[i] == *(ptr + i)
//
// Any other type string (including the core compiler's own built-in
// `T[N]` array type, if it has one distinct from this package's) is
// declined — ok=false — so this package never double-handles syntax
// that belongs to something else.
func elemTypeOf(varType string) (elemType string, size int, ok bool) {
	if strings.HasPrefix(varType, "array ") {
		et := varType[len("array "):]
		return et, sizeOfBaseType(et), true
	}
	if strings.HasSuffix(varType, "*") {
		et := strings.TrimSuffix(varType, "*")
		return et, sizeOfBaseType(et), true
	}
	return "", 0, false
}

// aggregateInfo detects whether an element type string produced by
// p.ParseType() — e.g. "struct point" or "union register_view", per
// structpkg's/unionpkg's parseStructType/parseUnionType — names a
// struct or union, and if so returns its bare name (for querying
// structpkg.StructMemberInfo/unionpkg.UnionMemberInfo) plus whether
// it's a union rather than a struct. ok=false for any scalar/pointer
// type, or a name neither package recognizes.
func aggregateInfo(elemType string) (name string, isUnion bool, ok bool) {
	if strings.HasPrefix(elemType, "struct ") {
		return elemType[len("struct "):], false, true
	}
	if strings.HasPrefix(elemType, "union ") {
		return elemType[len("union "):], true, true
	}
	return "", false, false
}

// sizeOfBaseType covers the scalar base types from §2, plus struct/
// union element types via structpkg.StructInfo/unionpkg.UnionInfo —
// this used to silently fall back to 4 bytes for those (a real bug:
// wrong element size means wrong stride on every arr[i] beyond i=0),
// now fixed by asking the owning package for the real size instead of
// guessing.
func sizeOfBaseType(t string) int {
	switch t {
	case "int8", "unsigned_int8":
		return 1
	case "int16", "unsigned_int16":
		return 2
	case "int32", "unsigned_int32", "integer", "float32":
		return 4
	case "int64", "unsigned_int64", "float64":
		return 8
	}
	if strings.HasSuffix(t, "*") {
		return 8
	}
	if name, isUnion, ok := aggregateInfo(t); ok {
		if isUnion {
			if sz, found := unionpkg.UnionInfo(name); found {
				return sz
			}
		} else {
			if sz, found := structpkg.StructInfo(name); found {
				return sz
			}
		}
	}
	return 4
}

func isSignedBaseType(t string) bool {
	return t != "" && t[0] != 'u' && !strings.HasSuffix(t, "*")
}

// Postfix handler:  arr[index]  or  ptr[index]  →  ArrayIndexExpr
func parseArrayIndexAccess(p *parser.Parser, left ast.Expr) (ast.Expr, bool) {
	if p.CurToken().Typ != lexer.TOK_LBRACKET {
		return nil, false
	}
	baseVar, ok := left.(ast.VarExpr)
	if !ok {
		return nil, false
	}

	varInfo, looked := safeLookupVar(p.LookupVar, baseVar.Name)
	if !looked || varInfo == nil {
		return nil, false
	}
	elemType, elemSize, applicable := elemTypeOf(varInfo.Type)
	if !applicable {
		return nil, false
	}

	// Confirmed applicable — safe to consume tokens now.
	p.Advance() // consume '['
	indexExpr := p.ParseExpr()
	p.Expect(lexer.TOK_RBRACKET)

	aggName, isUnion, isAgg := aggregateInfo(elemType)

	return &ArrayIndexExpr{
		BaseVar:       baseVar.Name,
		ElemSize:      elemSize,
		Signed:        !isAgg && elemSize < 8 && isSignedBaseType(elemType),
		Index:         indexExpr,
		AggregateName: aggName,
		IsUnion:       isUnion,
	}, true
}

// Postfix handler:  arr[index].member  →  ArrayElemMemberExpr
//
// Runs on the SECOND pass through the postfix loop in parseUnary — the
// first pass turns `arr[index]` into an *ArrayIndexExpr via
// parseArrayIndexAccess above, then the loop retries all postfix
// parsers with that as `left`. structpkg's/unionpkg's own '.' parsers
// only accept a plain ast.VarExpr on the left and decline here, which
// is exactly why this package needs its own '.' handler rather than
// relying on theirs to pick this up.
func parseArrayElemMemberAccess(p *parser.Parser, left ast.Expr) (ast.Expr, bool) {
	if p.CurToken().Typ != lexer.TOK_DOT {
		return nil, false
	}
	idx, ok := left.(*ArrayIndexExpr)
	if !ok || idx.AggregateName == "" {
		return nil, false
	}

	p.Advance() // consume '.'
	memberName := p.Expect(lexer.TOK_IDENT).Val

	var memberOffset, memberSize int
	var signed, found bool
	if idx.IsUnion {
		memberSize, signed, found = unionpkg.UnionMemberInfo(idx.AggregateName, memberName)
	} else {
		memberOffset, memberSize, signed, found = structpkg.StructMemberInfo(idx.AggregateName, memberName)
	}
	if !found {
		kind := "struct"
		if idx.IsUnion {
			kind = "union"
		}
		panic(fmt.Sprintf("%s %s has no member '%s'", kind, idx.AggregateName, memberName))
	}

	return &ArrayElemMemberExpr{
		BaseVar:      idx.BaseVar,
		ElemSize:     idx.ElemSize,
		Index:        idx.Index,
		MemberOffset: memberOffset,
		MemberSize:   memberSize,
		Signed:       signed,
	}, true
}

// Statement parser:  arr[index] = expr;  or  ptr[index] = expr;
//
//	arr[index].member = expr;  (struct/union elements)
func parseArrayIndexAssign(p *parser.Parser) (ast.Stmt, bool) {
	if p.CurToken().Typ != lexer.TOK_IDENT {
		return nil, false
	}

	varInfo, looked := safeLookupVar(p.LookupVar, p.CurToken().Val)
	if !looked || varInfo == nil {
		return nil, false
	}
	elemType, elemSize, applicable := elemTypeOf(varInfo.Type)
	if !applicable {
		return nil, false
	}
	if p.Peek().Typ != lexer.TOK_LBRACKET {
		return nil, false
	}

	varName := p.Expect(lexer.TOK_IDENT).Val
	p.Advance() // consume '['
	indexExpr := p.ParseExpr()
	p.Expect(lexer.TOK_RBRACKET)

	aggName, isUnion, isAgg := aggregateInfo(elemType)

	if p.CurToken().Typ == lexer.TOK_DOT {
		if !isAgg {
			panic(fmt.Sprintf("%s[...] is not an array of struct/union elements — '.' is not valid here", varName))
		}
		p.Advance() // consume '.'
		memberName := p.Expect(lexer.TOK_IDENT).Val

		var memberOffset, memberSize int
		var found bool
		if isUnion {
			memberSize, _, found = unionpkg.UnionMemberInfo(aggName, memberName)
		} else {
			memberOffset, memberSize, _, found = structpkg.StructMemberInfo(aggName, memberName)
		}
		if !found {
			kind := "struct"
			if isUnion {
				kind = "union"
			}
			panic(fmt.Sprintf("%s %s has no member '%s'", kind, aggName, memberName))
		}

		if p.CurToken().Typ != lexer.TOK_ASSIGN {
			panic("expected '=' after array element member access")
		}
		op := lexer.TokenNames[p.CurToken().Typ]
		p.Advance()

		expr := p.ParseExpr()
		p.Expect(lexer.TOK_SEMI)

		return &ArrayElemMemberAssignStmt{
			BaseVar:      varName,
			ElemSize:     elemSize,
			Index:        indexExpr,
			MemberOffset: memberOffset,
			MemberSize:   memberSize,
			Op:           op,
			Expr:         expr,
		}, true
	}

	if isAgg {
		// Whole-struct/union assignment isn't supported anywhere in this
		// compiler (structpkg/unionpkg don't support it for plain
		// variables either) — reject explicitly rather than letting the
		// generic scalar path below silently truncate/misread it.
		panic(fmt.Sprintf("cannot assign to %s[...] as a whole value — assign to a member instead, e.g. %s[i].member = ...", varName, varName))
	}

	if p.CurToken().Typ != lexer.TOK_ASSIGN {
		panic("expected '=' after array index")
	}
	op := lexer.TokenNames[p.CurToken().Typ]
	p.Advance()

	expr := p.ParseExpr()
	p.Expect(lexer.TOK_SEMI)

	return &ArrayIndexAssignStmt{
		BaseVar:  varName,
		ElemSize: elemSize,
		Index:    indexExpr,
		Op:       op,
		Expr:     expr,
	}, true
}
