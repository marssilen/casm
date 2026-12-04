package arraypkg

import (
	"fmt"
	"strings"

	"clearc64/ast"
	"clearc64/codegen"
)

func init() {
	codegen.RegisterStmtHandler("*arraypkg.ArrayDeclStmt", func(gen codegen.CodeGen, stmt ast.Stmt) {
		// storage was already reserved when the declaration was parsed
		// — nothing to emit here, same as struct/union definitions.
	})
	codegen.RegisterExprHandler("*arraypkg.ArrayIndexExpr", genArrayIndexExpr)
	codegen.RegisterStmtHandler("*arraypkg.ArrayIndexAssignStmt", genArrayIndexAssignStmt)
	codegen.RegisterExprHandler("*arraypkg.ArrayElemMemberExpr", genArrayElemMemberExpr)
	codegen.RegisterStmtHandler("*arraypkg.ArrayElemMemberAssignStmt", genArrayElemMemberAssignStmt)
}

// loadElemAddress emits code that leaves the effective address of
// arr[index] (or ptr[index]) in rcx. Handles both:
//
//   - our own `array T name[N];` storage — the variable's stack slot
//     IS the base address, so we take its address directly (lea).
//   - a plain pointer variable `T* p;` — its stored VALUE is the base
//     to index from (real pointer arithmetic, §4), so we load through
//     it (mov) rather than taking its own slot's address.
//
// Distinguishing the two is a plain string check on the declared type
// ("array " prefix vs "*" suffix) rather than a dedicated flag on
// VarInfo, since this package doesn't know that struct's exact shape.
//
// gen.GenExpr(expr) is the CodeGen interface's own recursive dispatch
// method (see codegen.CodeGen) — it generates code for an arbitrary
// sub-expression, leaving its result in eax/rax, same convention
// structpkg/unionpkg's handlers rely on.
func loadElemAddress(gen codegen.CodeGen, baseVar string, elemSize int, index ast.Expr) {
	v := gen.Table().LookupVar(baseVar)

	if strings.HasSuffix(v.Type, "*") {
		gen.Emit(fmt.Sprintf("    mov rcx, [rbp%+d]", v.Offset))
	} else {
		gen.Emit(fmt.Sprintf("    lea rcx, [rbp%+d]", v.Offset))
	}

	gen.GenExpr(index)
	gen.Emit("    movsxd rax, eax") // sign-extend index to 64 bits
	gen.Emit(fmt.Sprintf("    imul rax, rax, %d", elemSize))
	gen.Emit("    add rcx, rax") // rcx now holds &arr[index]
}

func genArrayIndexExpr(gen codegen.CodeGen, expr ast.Expr) {
	e := expr.(*ArrayIndexExpr)
	if e.AggregateName != "" {
		// arr[i] alone, with no '.member', would otherwise fall through
		// to the scalar switch below and load raw bytes as if it were an
		// integer — silently wrong for anything but a coincidentally
		// scalar-sized struct. Same limitation structpkg/unionpkg already
		// have for bare struct/union variables (no genStructVarExpr
		// exists either), just stated explicitly here instead of
		// producing bad codegen.
		panic("array element is a struct/union — access a member instead, e.g. arr[i].member")
	}
	loadElemAddress(gen, e.BaseVar, e.ElemSize, e.Index)

	switch e.ElemSize {
	case 1:
		gen.Emit("    movzx eax, byte [rcx]")
	case 2:
		gen.Emit("    movzx eax, word [rcx]")
	case 4:
		gen.Emit("    mov eax, [rcx]")
	case 8:
		gen.Emit("    mov rax, [rcx]")
	default:
		panic("unsupported array element size")
	}
	if e.Signed {
		switch e.ElemSize {
		case 1:
			gen.Emit("    movsx rax, al")
		case 2:
			gen.Emit("    movsx rax, ax")
		case 4:
			gen.Emit("    movsxd rax, eax")
		}
	}
}

func genArrayIndexAssignStmt(gen codegen.CodeGen, stmt ast.Stmt) {
	s := stmt.(*ArrayIndexAssignStmt)

	// Evaluate the RHS first and stash it — loadElemAddress below also
	// evaluates the index expression, which would otherwise clobber
	// eax/rax before we get to store it.
	gen.GenExpr(s.Expr)
	gen.Emit("    push rax")

	loadElemAddress(gen, s.BaseVar, s.ElemSize, s.Index)
	gen.Emit("    pop rax")

	switch s.ElemSize {
	case 1:
		gen.Emit("    mov [rcx], al")
	case 2:
		gen.Emit("    mov [rcx], ax")
	case 4:
		gen.Emit("    mov [rcx], eax")
	case 8:
		gen.Emit("    mov [rcx], rax")
	default:
		panic("unsupported array element size")
	}
}

// genArrayElemMemberExpr reads `arr[index].member`. Reuses
// loadElemAddress to get &arr[index] into rcx (same as a plain scalar
// element), then adds the member's static byte offset on top — a
// struct/union member sitting inside an array element is exactly
// "array base + index*elemSize + memberOffset", so this is the natural
// composition of arraypkg's own index addressing with the offset
// structpkg/unionpkg already compute for a plain variable's member.
func genArrayElemMemberExpr(gen codegen.CodeGen, expr ast.Expr) {
	e := expr.(*ArrayElemMemberExpr)
	loadElemAddress(gen, e.BaseVar, e.ElemSize, e.Index)
	if e.MemberOffset != 0 {
		gen.Emit(fmt.Sprintf("    add rcx, %d", e.MemberOffset))
	}

	switch e.MemberSize {
	case 1:
		gen.Emit("    movzx eax, byte [rcx]")
	case 2:
		gen.Emit("    movzx eax, word [rcx]")
	case 4:
		gen.Emit("    mov eax, [rcx]")
	case 8:
		gen.Emit("    mov rax, [rcx]")
	default:
		panic("unsupported struct/union member size in array element")
	}
	if e.Signed {
		switch e.MemberSize {
		case 1:
			gen.Emit("    movsx rax, al")
		case 2:
			gen.Emit("    movsx rax, ax")
		case 4:
			gen.Emit("    movsxd rax, eax")
		}
	}
}

// genArrayElemMemberAssignStmt writes `arr[index].member = expr;`.
func genArrayElemMemberAssignStmt(gen codegen.CodeGen, stmt ast.Stmt) {
	s := stmt.(*ArrayElemMemberAssignStmt)

	// Same ordering rationale as genArrayIndexAssignStmt: evaluate and
	// stash the RHS before loadElemAddress runs, since that also
	// evaluates the index expression and would otherwise clobber rax.
	gen.GenExpr(s.Expr)
	gen.Emit("    push rax")

	loadElemAddress(gen, s.BaseVar, s.ElemSize, s.Index)
	if s.MemberOffset != 0 {
		gen.Emit(fmt.Sprintf("    add rcx, %d", s.MemberOffset))
	}
	gen.Emit("    pop rax")

	switch s.MemberSize {
	case 1:
		gen.Emit("    mov [rcx], al")
	case 2:
		gen.Emit("    mov [rcx], ax")
	case 4:
		gen.Emit("    mov [rcx], eax")
	case 8:
		gen.Emit("    mov [rcx], rax")
	default:
		panic("unsupported struct/union member size in array element")
	}
}
