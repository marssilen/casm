// parser/parser.go
package parser

import (
	"fmt"
	"strconv"

	"clearc64/ast"
	"clearc64/lexer"
	"clearc64/symtab"
)

type Parser struct {
	lexer    *lexer.Lexer
	tok      lexer.Token
	nextTok  lexer.Token
	haveNext bool
	table    *symtab.SymbolTable
}

func NewParser(input string, table *symtab.SymbolTable) *Parser {
	p := &Parser{
		lexer: lexer.NewLexer(input),
		table: table,
	}
	p.advance()
	return p
}

func (p *Parser) advance() {
	if p.haveNext {
		p.tok = p.nextTok
		p.haveNext = false
	} else {
		p.tok = p.lexer.Next()
	}
}

func (p *Parser) Advance() { p.advance() }

func (p *Parser) Peek() lexer.Token {
	if !p.haveNext {
		p.nextTok = p.lexer.Next()
		p.haveNext = true
	}
	return p.nextTok
}

// ResetPeek discards any peeked token so the next Advance() will fetch a fresh
// token from the lexer at its current position.
func (p *Parser) ResetPeek() {
	p.haveNext = false
}

// SetToken forcefully sets the current token and clears the peek buffer.
// Used by extensions that restore lexer state.
func (p *Parser) SetToken(tok lexer.Token) {
	p.tok = tok
	p.haveNext = false
}

func (p *Parser) CurToken() lexer.Token { return p.tok }

func (p *Parser) expect(typ lexer.TokenType) lexer.Token {
	if p.tok.Typ != typ {
		panic(fmt.Sprintf("expected %s, got %s (%q)", lexer.TokenNames[typ], lexer.TokenNames[p.tok.Typ], p.tok.Val))
	}
	t := p.tok
	p.advance()
	return t
}

func (p *Parser) Expect(typ lexer.TokenType) lexer.Token { return p.expect(typ) }

func (p *Parser) Lexer() *lexer.Lexer { return p.lexer }

// LookupVar exposes the symbol table lookup for extensions (e.g., struct member access).
func (p *Parser) LookupVar(name string) *symtab.VarInfo {
	return p.table.LookupVar(name)
}

// DeclareVar exposes symbol registration for extensions (e.g. arraypkg's
// `array T name[N];`) that need to reserve real storage and register a
// name in the shared symbol table themselves, the same way `stack`/
// `register`/`memory` declarations do internally (see parseLocalVarDecl,
// parseMemoryDecl above). storageClass is typically "stack" for an
// extension-owned local; typ is whatever free-form type string the
// extension wants stored (e.g. "array int32"); extra carries a fixed
// address string for memory-class vars ("" otherwise); size is in bytes.
func (p *Parser) DeclareVar(storageClass, typ, name, extra string, size int, signed bool) *symtab.VarInfo {
	return p.table.DeclareVar(storageClass, typ, name, extra, size, signed)
}

func (p *Parser) parseNumber() int {
	t := p.expect(lexer.TOK_NUMBER)
	n, _ := strconv.ParseInt(t.Val, 0, 64)
	return int(n)
}

// ---------- Type parsing ----------
func (p *Parser) ParseType() (typeName string, size int, signed bool) {
	switch p.tok.Typ {
	case lexer.TOK_VOID:
		p.advance()
		return "void", 0, false
	case lexer.TOK_INT8:
		p.advance()
		return "int8", 1, true
	case lexer.TOK_UINT8:
		p.advance()
		return "unsigned_int8", 1, false
	case lexer.TOK_INT16:
		p.advance()
		return "int16", 2, true
	case lexer.TOK_UINT16:
		p.advance()
		return "unsigned_int16", 2, false
	case lexer.TOK_INT:
		p.advance()
		return "int32", 4, true
	case lexer.TOK_UINT32:
		p.advance()
		return "unsigned_int32", 4, false
	case lexer.TOK_INT64:
		p.advance()
		return "int64", 8, true
	case lexer.TOK_UINT64:
		p.advance()
		return "unsigned_int64", 8, false
	case lexer.TOK_STRUCT, lexer.TOK_UNION:
		panic("struct/union types not implemented")
	case lexer.TOK_FLOAT32, lexer.TOK_FLOAT64:
		panic("float types not implemented")
	}
	for _, tp := range typeParsers {
		t, s, sg, handled := tp(p)
		if handled {
			return t, s, sg
		}
	}
	panic(fmt.Sprintf("expected a type, got %s (%q)", lexer.TokenNames[p.tok.Typ], p.tok.Val))
}

// ---------- Expression parsing ----------
func (p *Parser) ParseExpr() ast.Expr { return p.parseBinary(0) }

func prec(op lexer.TokenType) int {
	switch op {
	case lexer.TOK_STAR, lexer.TOK_SLASH, lexer.TOK_PERCENT:
		return 5
	case lexer.TOK_PLUS, lexer.TOK_MINUS:
		return 4
	case lexer.TOK_LSHIFT, lexer.TOK_RSHIFT:
		return 3
	case lexer.TOK_AMP:
		return 2
	case lexer.TOK_CARET:
		return 2
	case lexer.TOK_PIPE:
		return 2
	default:
		return -1
	}
}

func (p *Parser) parseBinary(minPrec int) ast.Expr {
	left := p.parseUnary()
	for {
		op := p.tok.Typ
		pr := prec(op)
		if pr < minPrec {
			break
		}
		p.advance()
		right := p.parseBinary(pr + 1)
		left = ast.BinaryExpr{Op: lexer.TokenNames[op], Left: left, Right: right}
	}
	return left
}

func (p *Parser) parseUnary() ast.Expr {
	var expr ast.Expr
	switch p.tok.Typ {
	case lexer.TOK_PLUS, lexer.TOK_MINUS, lexer.TOK_TILDE:
		op := p.tok.Val
		p.advance()
		expr = ast.UnaryExpr{Op: op, Arg: p.parseUnary()}
	case lexer.TOK_STAR:
		p.advance()
		p.expect(lexer.TOK_LPAREN)
		ptr := p.ParseExpr()
		p.expect(lexer.TOK_RPAREN)
		expr = ast.DerefExpr{Ptr: ptr}
	case lexer.TOK_IDENT:
		// ------------------------------------------------------------
		// Give extensions a chance to handle identifiers before the
		// built‑in logic (var lookups / function calls).  This allows
		// packages like floatpkg to intercept float32_add(...) as an
		// expression.
		// ------------------------------------------------------------
		for _, pp := range prefixParsers {
			e, handled := pp(p)
			if handled {
				expr = e
				break
			}
		}
		if expr != nil {
			break
		}
		// Built‑in handling for ordinary identifiers.
		name := p.tok.Val
		p.advance()
		if p.tok.Typ == lexer.TOK_LPAREN {
			expr = p.parseCallExpr(name)
		} else {
			expr = ast.VarExpr{Name: name}
		}
	case lexer.TOK_NUMBER:
		expr = ast.NumExpr{Val: p.parseNumber()}
	case lexer.TOK_LPAREN:
		p.advance()
		expr = p.ParseExpr()
		p.expect(lexer.TOK_RPAREN)
	default:
		// extension prefix parsers for non‑identifier tokens
		for _, pp := range prefixParsers {
			e, handled := pp(p)
			if handled {
				expr = e
				break
			}
		}
		if expr == nil {
			if isBuiltinCallToken(p.tok.Typ) {
				name := p.tok.Val
				p.advance()
				p.expect(lexer.TOK_LPAREN)
				args := p.parseArgList()
				p.expect(lexer.TOK_RPAREN)
				expr = &ast.BuiltinCallExpr{Name: name, Args: args}
			} else {
				panic(fmt.Sprintf("unexpected token in expression: %s (%q)", lexer.TokenNames[p.tok.Typ], p.tok.Val))
			}
		}
	}

	// Allow extensions to transform the expression (postfix operators, member access, etc.)
	for {
		handled := false
		for _, pp := range postfixParsers {
			next, ok := pp(p, expr)
			if ok {
				expr = next
				handled = true
				break
			}
		}
		if !handled {
			break
		}
	}
	return expr
}

func (p *Parser) parseCallExpr(name string) ast.Expr {
	p.expect(lexer.TOK_LPAREN)
	args := p.parseArgList()
	p.expect(lexer.TOK_RPAREN)
	return &ast.FuncCallExpr{Name: name, Args: args}
}

func (p *Parser) parseArgList() []ast.Expr {
	args := []ast.Expr{}
	if p.tok.Typ != lexer.TOK_RPAREN {
		args = append(args, p.ParseExpr())
		for p.tok.Typ == lexer.TOK_COMMA {
			p.advance()
			args = append(args, p.ParseExpr())
		}
	}
	return args
}

func isBuiltinCallToken(t lexer.TokenType) bool {
	switch t {
	case lexer.TOK_READPORT8, lexer.TOK_READPORT16, lexer.TOK_READPORT32,
		lexer.TOK_WRITEPORT8, lexer.TOK_WRITEPORT16, lexer.TOK_WRITEPORT32,
		lexer.TOK_READCR0, lexer.TOK_WRITECR0, lexer.TOK_READCR3, lexer.TOK_WRITECR3,
		lexer.TOK_READFLAGS, lexer.TOK_WRITEFLAGS,
		lexer.TOK_ATOMIC_ADD, lexer.TOK_ATOMIC_CAS, lexer.TOK_ATOMIC_LOAD,
		lexer.TOK_ATOMIC_STORE, lexer.TOK_ATOMIC_XCHG, lexer.TOK_MEMORY_FENCE:
		return true
	}
	return false
}

// ---------- Statement parsing ----------
func (p *Parser) ParseStatement() ast.Stmt {
	// try extensions first (they may override built‑in keywords)
	for _, sp := range stmtParsers {
		s, handled := sp(p)
		if handled {
			return s
		}
	}

	switch p.tok.Typ {
	case lexer.TOK_LABEL:
		p.advance()
		name := p.expect(lexer.TOK_IDENT).Val
		p.expect(lexer.TOK_COLON)
		return ast.LabelStmt{Name: name}
	case lexer.TOK_GOTO:
		p.advance()
		label := p.expect(lexer.TOK_IDENT).Val
		p.expect(lexer.TOK_SEMI)
		return ast.GotoStmt{Label: label}
	case lexer.TOK_IF:
		p.advance()
		p.expect(lexer.TOK_LPAREN)
		left := p.ParseExpr()
		opTok := p.tok.Typ
		if opTok != lexer.TOK_EQ && opTok != lexer.TOK_NEQ && opTok != lexer.TOK_LT &&
			opTok != lexer.TOK_LE && opTok != lexer.TOK_GT && opTok != lexer.TOK_GE {
			panic("expected comparison operator")
		}
		op := lexer.TokenNames[opTok]
		p.advance()
		right := p.ParseExpr()
		p.expect(lexer.TOK_RPAREN)
		p.expect(lexer.TOK_GOTO)
		label := p.expect(lexer.TOK_IDENT).Val
		p.expect(lexer.TOK_SEMI)
		return ast.IfGotoStmt{Left: left, Op: op, Right: right, Label: label}
	case lexer.TOK_IF_ZERO, lexer.TOK_IF_NOTZERO, lexer.TOK_IF_CARRY, lexer.TOK_IF_NOTCARRY, lexer.TOK_IF_SIGN, lexer.TOK_IF_NOTSIGN:
		cond := lexer.TokenNames[p.tok.Typ]
		p.advance()
		p.expect(lexer.TOK_GOTO)
		label := p.expect(lexer.TOK_IDENT).Val
		p.expect(lexer.TOK_SEMI)
		return ast.FlagJumpStmt{Cond: cond, Label: label}
	case lexer.TOK_COMPARE:
		p.advance()
		p.expect(lexer.TOK_LPAREN)
		left := p.ParseExpr()
		p.expect(lexer.TOK_COMMA)
		right := p.ParseExpr()
		p.expect(lexer.TOK_RPAREN)
		p.expect(lexer.TOK_SEMI)
		return ast.CompareStmt{Left: left, Right: right}
	case lexer.TOK_RETURN:
		p.advance()
		p.expect(lexer.TOK_SEMI)
		return ast.ReturnStmt{}
	case lexer.TOK_PUSH:
		p.advance()
		p.expect(lexer.TOK_LPAREN)
		expr := p.ParseExpr()
		p.expect(lexer.TOK_RPAREN)
		p.expect(lexer.TOK_SEMI)
		return ast.PushStmt{Expr: expr}
	case lexer.TOK_POP:
		p.advance()
		p.expect(lexer.TOK_LPAREN)
		varName := p.expect(lexer.TOK_IDENT).Val
		p.expect(lexer.TOK_RPAREN)
		p.expect(lexer.TOK_SEMI)
		return ast.PopStmt{Var: varName}
	case lexer.TOK_SETSTACKPOINTER:
		p.advance()
		p.expect(lexer.TOK_LPAREN)
		addr := p.ParseExpr()
		p.expect(lexer.TOK_RPAREN)
		p.expect(lexer.TOK_SEMI)
		return ast.SetSPStmt{Addr: addr}
	case lexer.TOK_IDTENTRY:
		p.advance()
		num := p.parseNumber()
		p.expect(lexer.TOK_IDENT) // "is"
		handler := p.expect(lexer.TOK_IDENT).Val
		p.expect(lexer.TOK_SEMI)
		return ast.IDTEntryStmt{Num: num, Handler: handler}
	case lexer.TOK_LOADIDT:
		p.advance()
		p.expect(lexer.TOK_LPAREN)
		table := p.expect(lexer.TOK_IDENT).Val
		p.expect(lexer.TOK_RPAREN)
		p.expect(lexer.TOK_SEMI)
		return ast.LoadIDTStmt{Table: table}
	case lexer.TOK_READPORT8, lexer.TOK_READPORT16, lexer.TOK_READPORT32,
		lexer.TOK_WRITEPORT8, lexer.TOK_WRITEPORT16, lexer.TOK_WRITEPORT32,
		lexer.TOK_READCR0, lexer.TOK_WRITECR0, lexer.TOK_READCR3, lexer.TOK_WRITECR3,
		lexer.TOK_READFLAGS, lexer.TOK_WRITEFLAGS,
		lexer.TOK_ATOMIC_ADD, lexer.TOK_ATOMIC_CAS, lexer.TOK_ATOMIC_LOAD,
		lexer.TOK_ATOMIC_STORE, lexer.TOK_ATOMIC_XCHG, lexer.TOK_MEMORY_FENCE:
		name := p.tok.Val
		p.advance()
		p.expect(lexer.TOK_LPAREN)
		args := p.parseArgList()
		p.expect(lexer.TOK_RPAREN)
		p.expect(lexer.TOK_SEMI)
		return ast.ExprStatement{Expr: &ast.BuiltinCallExpr{Name: name, Args: args}}
	case lexer.TOK_IDENT:
		if p.Peek().Typ == lexer.TOK_LPAREN {
			name := p.expect(lexer.TOK_IDENT).Val
			p.expect(lexer.TOK_LPAREN)
			args := p.parseArgList()
			p.expect(lexer.TOK_RPAREN)
			p.expect(lexer.TOK_SEMI)
			return ast.ExprStatement{Expr: &ast.FuncCallExpr{Name: name, Args: args}}
		}
		return p.parseAssignOrExprStmt()
	case lexer.TOK_PRINT_INT:
		p.advance()
		p.expect(lexer.TOK_LPAREN)
		expr := p.ParseExpr()
		p.expect(lexer.TOK_RPAREN)
		p.expect(lexer.TOK_SEMI)
		return &ast.PrintIntStmt{Expr: expr}
	case lexer.TOK_PRINT_STRING:
		p.advance()
		p.expect(lexer.TOK_LPAREN)
		expr := p.ParseExpr()
		p.expect(lexer.TOK_RPAREN)
		p.expect(lexer.TOK_SEMI)
		return &ast.PrintStringStmt{Expr: expr}
	default:
		return p.parseAssignOrExprStmt()
	}
}

func (p *Parser) parseAssignOrExprStmt() ast.Stmt {
	if p.tok.Typ == lexer.TOK_IDENT {
		if p.Peek().Typ == lexer.TOK_LPAREN {
			name := p.expect(lexer.TOK_IDENT).Val
			p.expect(lexer.TOK_LPAREN)
			args := p.parseArgList()
			p.expect(lexer.TOK_RPAREN)
			p.expect(lexer.TOK_SEMI)
			return ast.ExprStatement{Expr: &ast.FuncCallExpr{Name: name, Args: args}}
		}
	}
	var target ast.AssignTarget
	if p.tok.Typ == lexer.TOK_STAR {
		p.advance()
		p.expect(lexer.TOK_LPAREN)
		ptr := p.ParseExpr()
		p.expect(lexer.TOK_RPAREN)
		target = ast.AssignTarget{IsDeref: true, DerefPtr: ptr}
	} else if p.tok.Typ == lexer.TOK_IDENT {
		target = ast.AssignTarget{VarName: p.expect(lexer.TOK_IDENT).Val}
	} else {
		panic(fmt.Sprintf("expected lvalue, got %s (%q)", lexer.TokenNames[p.tok.Typ], p.tok.Val))
	}
	opTok := p.tok.Typ
	switch opTok {
	case lexer.TOK_ASSIGN, lexer.TOK_PLUS_ASSIGN, lexer.TOK_MINUS_ASSIGN,
		lexer.TOK_STAR_ASSIGN, lexer.TOK_SLASH_ASSIGN, lexer.TOK_PERCENT_ASSIGN,
		lexer.TOK_AMP_ASSIGN, lexer.TOK_PIPE_ASSIGN, lexer.TOK_CARET_ASSIGN,
		lexer.TOK_LSHIFT_ASSIGN, lexer.TOK_RSHIFT_ASSIGN:
		op := lexer.TokenNames[opTok]
		p.advance()
		expr := p.ParseExpr()
		p.expect(lexer.TOK_SEMI)
		return ast.AssignStmt{Target: target, Op: op, Expr: expr}
	default:
		panic("expected assignment operator")
	}
}

// ---------- Top-level parsing ----------
func (p *Parser) ParseProgram() {
	for p.tok.Typ != lexer.TOK_EOF {
		p.parseTopLevel()
	}
}

func (p *Parser) parseTopLevel() {
	switch p.tok.Typ {
	case lexer.TOK_VOID, lexer.TOK_INT8, lexer.TOK_UINT8, lexer.TOK_INT16,
		lexer.TOK_UINT16, lexer.TOK_INT, lexer.TOK_UINT32, lexer.TOK_INT64, lexer.TOK_UINT64:
		p.parseFunction()
	case lexer.TOK_MEMORY, lexer.TOK_VOLATILE:
		p.parseMemoryDecl()
	case lexer.TOK_INTERRUPT, lexer.TOK_INTERRUPT_WITH_ERROR_CODE:
		p.parseFunction()
	case lexer.TOK_EXTERN:
		p.parseExternDecl()
	case lexer.TOK_IDTENTRY:
		stmt := p.ParseStatement().(ast.IDTEntryStmt)
		p.table.IDTEntries[stmt.Num] = stmt.Handler
	case lexer.TOK_LOADIDT:
		p.ParseStatement()
	case lexer.TOK_STRING_DECL:
		p.parseStringDecl()
	default:
		// try extension parsers for top-level statements (section, data, etc.)
		for _, sp := range stmtParsers {
			_, handled := sp(p)
			if handled {
				return
			}
		}
		panic(fmt.Sprintf("unexpected top-level token %s (%q)", lexer.TokenNames[p.tok.Typ], p.tok.Val))
	}
}

func (p *Parser) parseStringDecl() {
	p.expect(lexer.TOK_STRING_DECL)
	name := p.expect(lexer.TOK_IDENT).Val
	p.expect(lexer.TOK_ASSIGN)
	str := p.expect(lexer.TOK_STRING).Val
	p.expect(lexer.TOK_SEMI)
	v := p.table.DeclareVar("string", "unsigned_int8", name, "", 1, false)
	v.StrContent = str
}

func (p *Parser) parseExternDecl() {
	p.expect(lexer.TOK_EXTERN)
	t, s, signed := p.ParseType()
	name := p.expect(lexer.TOK_IDENT).Val
	if p.tok.Typ == lexer.TOK_LPAREN {
		p.advance()
		params := p.parseParamList()
		p.expect(lexer.TOK_RPAREN)
		p.expect(lexer.TOK_SEMI)
		if existing, exists := p.table.Funcs[name]; exists {
			existing.Params = params
			existing.ReturnType = t
			existing.IsExternSymbol = true
		} else {
			p.table.Funcs[name] = &symtab.FuncInfo{Name: name, Params: params, ReturnType: t, IsDefined: false, IsExternSymbol: true, Vars: make(map[string]*symtab.VarInfo)}
		}
		p.table.ExternSeen[name] = true
		p.table.ExternSymbols = append(p.table.ExternSymbols, name)
		return
	}
	p.expect(lexer.TOK_SEMI)
	p.table.DeclareVar("extern", t, name, name, s, signed)
	p.table.ExternSeen[name] = true
	p.table.ExternSymbols = append(p.table.ExternSymbols, name)
}

func (p *Parser) parseParamList() []*symtab.ParamDecl {
	params := []*symtab.ParamDecl{}
	if p.tok.Typ != lexer.TOK_RPAREN {
		for {
			t, s, signed := p.ParseType()
			n := p.expect(lexer.TOK_IDENT).Val
			params = append(params, &symtab.ParamDecl{Type: t, Size: s, Signed: signed, Name: n})
			if p.tok.Typ == lexer.TOK_COMMA {
				p.advance()
				continue
			}
			break
		}
	}
	return params
}

func (p *Parser) parseFunction() {
	isInterrupt := false
	isInterruptWithErrorCode := false
	switch p.tok.Typ {
	case lexer.TOK_INTERRUPT:
		isInterrupt = true
		p.advance()
	case lexer.TOK_INTERRUPT_WITH_ERROR_CODE:
		isInterrupt = true
		isInterruptWithErrorCode = true
		p.advance()
	}
	retType, _, _ := p.ParseType()
	name := p.expect(lexer.TOK_IDENT).Val
	p.expect(lexer.TOK_LPAREN)
	params := p.parseParamList()
	p.expect(lexer.TOK_RPAREN)

	if isInterrupt && len(params) > 0 {
		panic(fmt.Sprintf("interrupt handler '%s' must take no parameters", name))
	}

	if existing, exists := p.table.Funcs[name]; exists && existing.IsDefined {
		panic(fmt.Sprintf("function '%s' redefined", name))
	}

	if p.tok.Typ == lexer.TOK_SEMI {
		p.advance()
		if existing, exists := p.table.Funcs[name]; exists {
			existing.Params = params
			existing.ReturnType = retType
		} else {
			p.table.Funcs[name] = &symtab.FuncInfo{Name: name, Params: params, ReturnType: retType, IsDefined: false, Vars: make(map[string]*symtab.VarInfo)}
		}
		return
	}

	p.expect(lexer.TOK_LBRACE)
	f := &symtab.FuncInfo{
		Name: name, IsInterrupt: isInterrupt, IsInterruptWithErrorCode: isInterruptWithErrorCode,
		Vars: make(map[string]*symtab.VarInfo), Params: params, ReturnType: retType, IsDefined: true,
	}
	p.table.Funcs[name] = f
	p.table.CurrentFunc = f
	for i, param := range params {
		p.table.DeclareParam(f, param, i)
	}
	body := []ast.Stmt{}
	for p.tok.Typ != lexer.TOK_RBRACE {
		isArrayPrefix := (p.tok.Typ == lexer.TOK_REGISTER || p.tok.Typ == lexer.TOK_STACK) &&
			p.Peek().Typ == lexer.TOK_IDENT && p.Peek().Val == "array"
		if (p.tok.Typ == lexer.TOK_REGISTER || p.tok.Typ == lexer.TOK_STACK) && !isArrayPrefix {
			p.parseLocalVarDecl()
		} else {
			body = append(body, p.ParseStatement())
		}
	}
	p.expect(lexer.TOK_RBRACE)
	f.Body = body
	p.table.CurrentFunc = nil
}

func (p *Parser) parseLocalVarDecl() {
	switch p.tok.Typ {
	case lexer.TOK_REGISTER:
		p.advance()
		t, s, signed := p.ParseType()
		n := p.expect(lexer.TOK_IDENT).Val
		p.expect(lexer.TOK_SEMI)
		p.table.DeclareVar("register", t, n, "", s, signed)
	case lexer.TOK_STACK:
		p.advance()
		t, s, signed := p.ParseType()
		n := p.expect(lexer.TOK_IDENT).Val
		p.expect(lexer.TOK_SEMI)
		p.table.DeclareVar("stack", t, n, "", s, signed)
	}
}

func (p *Parser) parseMemoryDecl() {
	isVolatile := false
	if p.tok.Typ == lexer.TOK_VOLATILE {
		isVolatile = true
		p.advance()
	}
	p.expect(lexer.TOK_MEMORY)
	t, s, signed := p.ParseType()
	n := p.expect(lexer.TOK_IDENT).Val
	p.expect(lexer.TOK_AT)
	var v *symtab.VarInfo
	if p.tok.Typ == lexer.TOK_IO {
		p.advance()
		p.expect(lexer.TOK_LPAREN)
		port := p.ParseExpr()
		p.expect(lexer.TOK_RPAREN)
		num, ok := port.(ast.NumExpr)
		if !ok {
			panic("io port must be a constant")
		}
		v = p.table.DeclareVar("io", t, n, fmt.Sprintf("0x%x", num.Val), s, signed)
	} else {
		addrExpr := p.ParseExpr()
		num, ok := addrExpr.(ast.NumExpr)
		if !ok {
			panic("memory address must be a constant")
		}
		v = p.table.DeclareVar("memory", t, n, fmt.Sprintf("0x%x", num.Val), s, signed)
	}
	v.Volatile = isVolatile
	p.expect(lexer.TOK_SEMI)
}
