// switchpkg/parser.go
package switchpkg

import (
	"fmt"

	"clearc64/ast"
	"clearc64/lexer"
	"clearc64/parser"
)

func init() {
	parser.RegisterStmtParser(parseSwitch)
	parser.RegisterStmtParser(parseBreak)
}

// ---------- soft keywords: "switch", "case", "default", "break" ----------
// Same technique as arraypkg's "array"/typedefpkg's "typedef": ordinary
// TOK_IDENT tokens with a specific spelling, no core lexer changes.

func isSwitchKeyword(tok lexer.Token) bool {
	return tok.Typ == lexer.TOK_IDENT && tok.Val == "switch"
}
func isCaseKeyword(tok lexer.Token) bool {
	return tok.Typ == lexer.TOK_IDENT && tok.Val == "case"
}
func isDefaultKeyword(tok lexer.Token) bool {
	return tok.Typ == lexer.TOK_IDENT && tok.Val == "default"
}
func isBreakKeyword(tok lexer.Token) bool {
	return tok.Typ == lexer.TOK_IDENT && tok.Val == "break"
}

// ---------- unique synthetic label/temp-var names ----------
//
// Label names for the if/goto chain this package lowers into aren't
// known until parse time (there's no codegen-side NewLabel() available
// to a parser extension), so we mint our own, guaranteed-unique via a
// package-level counter. "__" prefix is a convention to make collision
// with a user identifier vanishingly unlikely, not a reserved-word
// enforcement — same informal convention already implicit in how
// other packages name their generated symbols.
var labelCounter int

func nextName(prefix string) string {
	labelCounter++
	return fmt.Sprintf("__%s_%d", prefix, labelCounter)
}

// ---------- enclosing-switch tracking, for `break` ----------
//
// A simple stack: parseSwitch pushes its own end-label before parsing
// any case bodies (via ordinary recursive p.ParseStatement() calls,
// which is how nested switches naturally push/pop correctly too), and
// pops it when done. parseBreak reads the top of the stack.
//
// CAVEAT: if this codebase later gains a for/while-loop package that
// also wants `break`, the two packages need to share ONE such stack
// (e.g. in a tiny shared package), not each maintain their own —
// otherwise whichever registers its `break` parser first in Go's init
// order silently claims every `break` in the program, including ones
// meant for the other construct.
var enclosingSwitchLabels []string

func pushSwitchLabel(label string) { enclosingSwitchLabels = append(enclosingSwitchLabels, label) }
func popSwitchLabel()              { enclosingSwitchLabels = enclosingSwitchLabels[:len(enclosingSwitchLabels)-1] }
func currentSwitchLabel() (string, bool) {
	if len(enclosingSwitchLabels) == 0 {
		return "", false
	}
	return enclosingSwitchLabels[len(enclosingSwitchLabels)-1], true
}

// Statement parser: `break;` — only valid inside a switch (here).
// Lowers directly to a goto the enclosing switch's end label.
func parseBreak(p *parser.Parser) (ast.Stmt, bool) {
	if !isBreakKeyword(p.CurToken()) {
		return nil, false
	}
	label, inSwitch := currentSwitchLabel()
	if !inSwitch {
		panic("break used outside of a switch")
	}
	p.Advance() // consume 'break'
	p.Expect(lexer.TOK_SEMI)
	return ast.GotoStmt{Label: label}, true
}

// segment is one `case <const>:` or `default:` clause collected during
// the single forward pass over the switch body, before final lowering.
type segment struct {
	label     string
	isDefault bool
	val       int
	body      []ast.Stmt
}

// Statement parser:
//
//	switch (<expr>) {
//	    case <const>: <stmts>
//	    case <const>: <stmts>
//	    default: <stmts>
//	}
//
// Lowering strategy (all emitted as core primitives, not new codegen):
//  1. Evaluate <expr> exactly ONCE into a hidden stack temp — matches
//     real C switch semantics; comparing against the raw expression
//     per-case would re-evaluate it (and any side effects) once per
//     case, which is wrong if <expr> is e.g. a function call or a
//     volatile memory read.
//  2. Emit one `if (temp == caseVal) goto case_N;` per case, in source
//     order.
//  3. Emit `goto default_label;` (or `goto switch_end;` if there's no
//     default) as the fallback when no case matched.
//  4. Emit each case's label followed by its body, in source order,
//     with NO implicit jump inserted between segments — this is what
//     preserves real switch fall-through: a case body without an
//     explicit `break;` runs straight into the next case's code,
//     exactly like C.
//  5. Emit the switch-end label, which is what `break;` (and, if there
//     was no default, the case-miss fallback) targets.
func parseSwitch(p *parser.Parser) (ast.Stmt, bool) {
	if !isSwitchKeyword(p.CurToken()) {
		return nil, false
	}
	p.Advance() // consume 'switch'

	p.Expect(lexer.TOK_LPAREN)
	switchExpr := p.ParseExpr()
	p.Expect(lexer.TOK_RPAREN)
	p.Expect(lexer.TOK_LBRACE)

	switchEndLabel := nextName("switch_end")
	tempName := nextName("switch_tmp")

	// "int32"/4/signed=true — matches core ParseType()'s own
	// normalization for TOK_INT (the "integer"/int32 alias always
	// resolves to the literal string "int32"), so downstream codegen
	// that inspects VarInfo.Type sees exactly what it'd see for any
	// ordinary `stack integer x;` local.
	if p.DeclareVar("stack", "int32", tempName, "", 4, true) == nil {
		panic("switch: could not allocate temporary")
	}

	pushSwitchLabel(switchEndLabel)
	defer popSwitchLabel()

	var segments []segment
	haveDefault := false
	defaultLabel := ""

	for p.CurToken().Typ != lexer.TOK_RBRACE {
		switch {
		case isCaseKeyword(p.CurToken()):
			p.Advance() // consume 'case'

			// Case values must be constants — same restriction the core
			// parser already imposes on `memory ... at <addr>;`/io()
			// literals (see parseMemoryDecl): parse a full expression,
			// then require it collapsed to a bare NumExpr. Doesn't fold
			// e.g. `case -1:` (a UnaryExpr, not a NumExpr) — same known
			// gap as that core code, not something this package invents.
			valExpr := p.ParseExpr()
			numVal, ok := valExpr.(ast.NumExpr)
			if !ok {
				panic("switch: case value must be a constant")
			}
			p.Expect(lexer.TOK_COLON)

			label := nextName("case")
			var body []ast.Stmt
			for p.CurToken().Typ != lexer.TOK_RBRACE &&
				!isCaseKeyword(p.CurToken()) && !isDefaultKeyword(p.CurToken()) {
				body = append(body, p.ParseStatement())
			}
			segments = append(segments, segment{label: label, val: numVal.Val, body: body})

		case isDefaultKeyword(p.CurToken()):
			if haveDefault {
				panic("switch: multiple 'default' labels")
			}
			haveDefault = true
			p.Advance() // consume 'default'
			p.Expect(lexer.TOK_COLON)

			label := nextName("default")
			defaultLabel = label
			var body []ast.Stmt
			for p.CurToken().Typ != lexer.TOK_RBRACE &&
				!isCaseKeyword(p.CurToken()) && !isDefaultKeyword(p.CurToken()) {
				body = append(body, p.ParseStatement())
			}
			segments = append(segments, segment{label: label, isDefault: true, body: body})

		default:
			panic(fmt.Sprintf("switch: expected 'case' or 'default', got %s (%q)",
				lexer.TokenNames[p.CurToken().Typ], p.CurToken().Val))
		}
	}
	p.Advance() // consume '}'

	var stmts []ast.Stmt

	// 1. Evaluate the switch expression exactly once.
	stmts = append(stmts, ast.AssignStmt{
		Target: ast.AssignTarget{VarName: tempName},
		Op:     "=",
		Expr:   switchExpr,
	})

	// 2. Dispatch: one comparison per case, in source order.
	for _, seg := range segments {
		if seg.isDefault {
			continue
		}
		stmts = append(stmts, ast.IfGotoStmt{
			Left:  ast.VarExpr{Name: tempName},
			Op:    "==",
			Right: ast.NumExpr{Val: seg.val},
			Label: seg.label,
		})
	}

	// 3. Fallback when nothing matched.
	if defaultLabel != "" {
		stmts = append(stmts, ast.GotoStmt{Label: defaultLabel})
	} else {
		stmts = append(stmts, ast.GotoStmt{Label: switchEndLabel})
	}

	// 4. Bodies in source order, no implicit break — real fall-through.
	for _, seg := range segments {
		stmts = append(stmts, ast.LabelStmt{Name: seg.label})
		stmts = append(stmts, seg.body...)
	}

	// 5. End label — break's target, and the no-default fallback's.
	stmts = append(stmts, ast.LabelStmt{Name: switchEndLabel})

	return &SwitchBody{Stmts: stmts}, true
}
