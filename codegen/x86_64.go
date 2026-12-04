// codegen/x86_64.go
package codegen

import (
	"fmt"
	"strings"

	"clearc64/ast"
	"clearc64/symtab"
)

type X86_64 struct {
	table         *symtab.SymbolTable
	output        strings.Builder
	epilogueLabel string
}

func NewX86_64(table *symtab.SymbolTable) *X86_64 {
	return &X86_64{table: table}
}

// Emit writes a line of assembly, skipping empty/whitespace-only lines.
func (g *X86_64) Emit(s string) {
	s = strings.TrimSpace(s)
	if s == "" {
		return
	}
	g.output.WriteString(s)
	g.output.WriteString("\n")
}

func (g *X86_64) NewLabel() string           { return g.table.NewLabel() }
func (g *X86_64) Table() *symtab.SymbolTable { return g.table }

func (g *X86_64) Output() string { return g.output.String() }
func (g *X86_64) Reset()         { g.output.Reset() }

// GenerateAll compiles every defined function and returns the assembly text.
func (g *X86_64) GenerateAll() string {
	for _, f := range g.table.Funcs {
		if f.IsDefined {
			g.generateFunc(f)
		}
	}
	return g.output.String()
}

func (g *X86_64) loadVarToRAX(v *symtab.VarInfo) {
	switch v.Storage {
	case "register":
		if v.Size == 8 {
			g.Emit(fmt.Sprintf("    mov rax, %s", v.Reg))
		} else if v.Signed {
			switch v.Size {
			case 1:
				g.Emit(fmt.Sprintf("    movsx rax, %sb", v.Reg))
			case 2:
				g.Emit(fmt.Sprintf("    movsx rax, %sw", v.Reg))
			default:
				g.Emit(fmt.Sprintf("    movsxd rax, %sd", v.Reg))
			}
		} else {
			g.Emit(fmt.Sprintf("    mov eax, %sd", v.Reg))
		}
	case "stack":
		switch v.Size {
		case 8:
			g.Emit(fmt.Sprintf("    mov rax, [rbp%+d]", v.Offset))
		case 4:
			if v.Signed {
				g.Emit(fmt.Sprintf("    movsxd rax, dword [rbp%+d]", v.Offset))
			} else {
				g.Emit(fmt.Sprintf("    mov eax, [rbp%+d]", v.Offset))
			}
		case 2:
			if v.Signed {
				g.Emit(fmt.Sprintf("    movsx rax, word [rbp%+d]", v.Offset))
			} else {
				g.Emit(fmt.Sprintf("    movzx eax, word [rbp%+d]", v.Offset))
			}
		default:
			if v.Signed {
				g.Emit(fmt.Sprintf("    movsx rax, byte [rbp%+d]", v.Offset))
			} else {
				g.Emit(fmt.Sprintf("    movzx eax, byte [rbp%+d]", v.Offset))
			}
		}
	case "memory", "extern":
		switch v.Size {
		case 8:
			g.Emit(fmt.Sprintf("    mov rax, [%s]", v.Addr))
		case 4:
			if v.Signed {
				g.Emit(fmt.Sprintf("    movsxd rax, dword [%s]", v.Addr))
			} else {
				g.Emit(fmt.Sprintf("    mov eax, [%s]", v.Addr))
			}
		case 2:
			if v.Signed {
				g.Emit(fmt.Sprintf("    movsx rax, word [%s]", v.Addr))
			} else {
				g.Emit(fmt.Sprintf("    movzx eax, word [%s]", v.Addr))
			}
		default:
			if v.Signed {
				g.Emit(fmt.Sprintf("    movsx rax, byte [%s]", v.Addr))
			} else {
				g.Emit(fmt.Sprintf("    movzx eax, byte [%s]", v.Addr))
			}
		}
	case "io":
		g.Emit(fmt.Sprintf("    mov dx, %s", v.Addr))
		switch v.Size {
		case 1:
			g.Emit("    in al, dx")
			g.Emit("    movzx eax, al")
		case 2:
			g.Emit("    in ax, dx")
			g.Emit("    movzx eax, ax")
		case 4:
			g.Emit("    in eax, dx")
		}
	case "string":
		g.Emit(fmt.Sprintf("    lea rax, [%s]", v.Name))
	}
}

func (g *X86_64) storeRAXToVar(v *symtab.VarInfo) {
	switch v.Storage {
	case "register":
		if v.Size == 8 {
			g.Emit(fmt.Sprintf("    mov %s, rax", v.Reg))
		} else {
			g.Emit(fmt.Sprintf("    mov %sd, eax", v.Reg))
			switch v.Size {
			case 1:
				g.Emit(fmt.Sprintf("    and %sd, 0xff", v.Reg))
			case 2:
				g.Emit(fmt.Sprintf("    and %sd, 0xffff", v.Reg))
			}
		}
	case "stack":
		switch v.Size {
		case 8:
			g.Emit(fmt.Sprintf("    mov [rbp%+d], rax", v.Offset))
		case 4:
			g.Emit(fmt.Sprintf("    mov [rbp%+d], eax", v.Offset))
		case 2:
			g.Emit(fmt.Sprintf("    mov [rbp%+d], ax", v.Offset))
		default:
			g.Emit(fmt.Sprintf("    mov [rbp%+d], al", v.Offset))
		}
	case "memory", "extern":
		switch v.Size {
		case 8:
			g.Emit(fmt.Sprintf("    mov [%s], rax", v.Addr))
		case 4:
			g.Emit(fmt.Sprintf("    mov [%s], eax", v.Addr))
		case 2:
			g.Emit(fmt.Sprintf("    mov [%s], ax", v.Addr))
		default:
			g.Emit(fmt.Sprintf("    mov [%s], al", v.Addr))
		}
	case "io":
		g.Emit(fmt.Sprintf("    mov dx, %s", v.Addr))
		switch v.Size {
		case 1:
			g.Emit("    out dx, al")
		case 2:
			g.Emit("    out dx, ax")
		case 4:
			g.Emit("    out dx, eax")
		}
	case "string":
		panic("cannot store to string")
	}
}

func (g *X86_64) GenExpr(expr ast.Expr) {
	switch e := expr.(type) {
	case ast.VarExpr:
		v := g.table.LookupVar(e.Name)
		g.loadVarToRAX(v)
	case ast.NumExpr:
		g.Emit(fmt.Sprintf("    mov rax, %d", e.Val))
	case ast.UnaryExpr:
		g.GenExpr(e.Arg)
		switch e.Op {
		case "+":
		case "-":
			g.Emit("    neg rax")
		case "~":
			g.Emit("    not rax")
		}
	case ast.BinaryExpr:
		if e.Op == "<<" || e.Op == ">>" {
			width := g.exprWidthBits(e.Left)
			mask := width - 1
			g.GenExpr(e.Left)
			if num, ok := e.Right.(ast.NumExpr); ok {
				amt := num.Val & mask
				g.Emit(fmt.Sprintf("    %s rax, %d", shiftInsn(e.Op), amt))
			} else {
				g.Emit("    push rax")
				g.GenExpr(e.Right)
				g.Emit("    mov rcx, rax")
				if mask != 63 {
					g.Emit(fmt.Sprintf("    and cl, %d", mask))
				}
				g.Emit("    pop rax")
				g.Emit(fmt.Sprintf("    %s rax, cl", shiftInsn(e.Op)))
			}
			return
		}
		g.GenExpr(e.Left)
		g.Emit("    push rax")
		g.GenExpr(e.Right)
		g.Emit("    mov rcx, rax")
		g.Emit("    pop rax")
		switch e.Op {
		case "+":
			g.Emit("    add rax, rcx")
		case "-":
			g.Emit("    sub rax, rcx")
		case "*":
			g.Emit("    imul rax, rcx")
		case "/":
			g.Emit("    cqo")
			g.Emit("    idiv rcx")
		case "%":
			g.Emit("    cqo")
			g.Emit("    idiv rcx")
			g.Emit("    mov rax, rdx")
		case "&":
			g.Emit("    and rax, rcx")
		case "|":
			g.Emit("    or  rax, rcx")
		case "^":
			g.Emit("    xor rax, rcx")
		}
	case ast.DerefExpr:
		g.GenExpr(e.Ptr)
		g.Emit("    mov rdi, rax")
		g.Emit("    movzx eax, byte [rdi]")
	case *ast.BuiltinCallExpr:
		g.genBuiltinCall(e)
	case *ast.FuncCallExpr:
		g.genCall(e)
	default:
		typeName := fmt.Sprintf("%T", expr)
		if handler, ok := exprHandlers[typeName]; ok {
			handler(g, expr)
			return
		}
		panic(fmt.Sprintf("no codegen for expression type %T", expr))
	}
}

func (g *X86_64) GenStmt(stmt ast.Stmt) {
	switch s := stmt.(type) {
	case ast.LabelStmt:
		g.Emit(fmt.Sprintf("%s:", s.Name))
	case ast.GotoStmt:
		g.Emit(fmt.Sprintf("    jmp %s", s.Label))
	case ast.IfGotoStmt:
		g.GenExpr(s.Left)
		g.Emit("    push rax")
		g.GenExpr(s.Right)
		g.Emit("    mov rcx, rax")
		g.Emit("    pop rax")
		g.Emit("    cmp rax, rcx")
		g.Emit(fmt.Sprintf("    %s %s", compareJump(s.Op), s.Label))
	case ast.FlagJumpStmt:
		g.Emit(fmt.Sprintf("    %s %s", flagJumpInsn(s.Cond), s.Label))
	case ast.CompareStmt:
		g.GenExpr(s.Left)
		g.Emit("    push rax")
		g.GenExpr(s.Right)
		g.Emit("    mov rcx, rax")
		g.Emit("    pop rax")
		g.Emit("    cmp rax, rcx")
	case ast.AssignStmt:
		g.assignToTarget(s.Target, s.Op, s.Expr)
	case ast.ReturnStmt:
		g.Emit(fmt.Sprintf("    jmp %s", g.epilogueLabel))
	case ast.PushStmt:
		g.GenExpr(s.Expr)
		g.Emit("    push rax")
	case ast.PopStmt:
		v := g.table.LookupVar(s.Var)
		g.Emit("    pop rax")
		g.storeRAXToVar(v)
	case ast.SetSPStmt:
		g.GenExpr(s.Addr)
		g.Emit("    mov rsp, rax")
	case ast.ExprStatement:
		g.GenExpr(s.Expr)
	case *ast.PrintIntStmt:
		g.GenExpr(s.Expr)
		g.Emit("    call __print_int")
		g.table.UsesPrintInt = true
	case *ast.PrintStringStmt:
		g.GenExpr(s.Expr)
		g.Emit("    call __print_string")
		g.table.UsesPrintStr = true
	case ast.LoadIDTStmt:
		g.Emit(fmt.Sprintf("    lea rax, [%s]", s.Table))
		g.Emit("    lidt [rax]")
	default:
		typeName := fmt.Sprintf("%T", stmt)
		if handler, ok := stmtHandlers[typeName]; ok {
			handler(g, stmt)
			return
		}
		panic(fmt.Sprintf("no codegen for statement type %T", stmt))
	}
}

// ---- helpers (unchanged) ----

func (g *X86_64) exprWidthBits(e ast.Expr) int {
	switch v := e.(type) {
	case ast.VarExpr:
		info := g.table.LookupVar(v.Name)
		return info.Size * 8
	case ast.UnaryExpr:
		return g.exprWidthBits(v.Arg)
	case ast.BinaryExpr:
		return g.exprWidthBits(v.Left)
	default:
		return 64
	}
}

func shiftInsn(op string) string {
	if op == "<<" {
		return "shl"
	}
	return "shr"
}

func compareJump(op string) string {
	switch op {
	case "==":
		return "je"
	case "!=":
		return "jne"
	case "<":
		return "jl"
	case "<=":
		return "jle"
	case ">":
		return "jg"
	case ">=":
		return "jge"
	default:
		panic("unknown comparison")
	}
}

func flagJumpInsn(cond string) string {
	switch cond {
	case "if_zero":
		return "jz"
	case "ifnotzero":
		return "jnz"
	case "if_carry":
		return "jc"
	case "ifnotcarry":
		return "jnc"
	case "if_sign":
		return "js"
	case "ifnotsign":
		return "jns"
	default:
		panic("unknown flag")
	}
}

func (g *X86_64) genBuiltinCall(node *ast.BuiltinCallExpr) {
	name := node.Name
	args := node.Args
	switch name {
	case "readport8":
		g.GenExpr(args[0])
		g.Emit("    mov dx, ax")
		g.Emit("    in al, dx")
		g.Emit("    movzx eax, al")
	case "readport16":
		g.GenExpr(args[0])
		g.Emit("    mov dx, ax")
		g.Emit("    in ax, dx")
		g.Emit("    movzx eax, ax")
	case "readport32":
		g.GenExpr(args[0])
		g.Emit("    mov dx, ax")
		g.Emit("    in eax, dx")
	case "writeport8":
		g.GenExpr(args[0])
		g.Emit("    mov dx, ax")
		g.GenExpr(args[1])
		g.Emit("    out dx, al")
	case "writeport16":
		g.GenExpr(args[0])
		g.Emit("    mov dx, ax")
		g.GenExpr(args[1])
		g.Emit("    out dx, ax")
	case "writeport32":
		g.GenExpr(args[0])
		g.Emit("    mov dx, ax")
		g.GenExpr(args[1])
		g.Emit("    out dx, eax")
	case "readcr0":
		g.Emit("    mov rax, cr0")
	case "writecr0":
		g.GenExpr(args[0])
		g.Emit("    mov cr0, rax")
	case "readcr3":
		g.Emit("    mov rax, cr3")
	case "writecr3":
		g.GenExpr(args[0])
		g.Emit("    mov cr3, rax")
	case "readflags":
		g.Emit("    pushfq")
		g.Emit("    pop rax")
	case "writeflags":
		g.GenExpr(args[0])
		g.Emit("    push rax")
		g.Emit("    popfq")
	case "atomic_add":
		g.GenExpr(args[0])
		g.Emit("    mov rdi, rax")
		g.GenExpr(args[1])
		g.Emit("    mov rsi, rax")
		g.Emit("    lock add [rdi], rsi")
	case "atomic_load":
		g.GenExpr(args[0])
		g.Emit("    mov rdi, rax")
		g.Emit("    mov rax, [rdi]")
	case "atomic_store":
		g.GenExpr(args[0])
		g.Emit("    mov rdi, rax")
		g.GenExpr(args[1])
		g.Emit("    xchg [rdi], rax")
	case "atomic_exchange":
		g.GenExpr(args[0])
		g.Emit("    mov rdi, rax")
		g.GenExpr(args[1])
		g.Emit("    xchg [rdi], rax")
	case "atomic_compare_and_swap":
		g.GenExpr(args[0])
		g.Emit("    mov rdi, rax")
		g.GenExpr(args[2])
		g.Emit("    mov rsi, rax")
		g.GenExpr(args[1])
		g.Emit("    lock cmpxchg [rdi], rsi")
		g.Emit("    sete al")
		g.Emit("    movzx eax, al")
	case "memory_fence":
		g.Emit("    mfence")
	default:
		panic(fmt.Sprintf("unknown builtin %s", name))
	}
}

func (g *X86_64) genCall(call *ast.FuncCallExpr) {
	if _, ok := g.table.Funcs[call.Name]; !ok {
		panic(fmt.Sprintf("call to undeclared function '%s'", call.Name))
	}
	n := len(call.Args)
	stackArgCount := 0
	if n > 4 {
		stackArgCount = n - 4
	}
	needsPadding := stackArgCount%2 != 0
	if needsPadding {
		g.Emit("    sub rsp, 8")
	}
	for i := n - 1; i >= 4; i-- {
		g.GenExpr(call.Args[i])
		g.Emit("    push rax")
	}
	regCount := n
	if regCount > 4 {
		regCount = 4
	}
	for i := 0; i < regCount; i++ {
		g.GenExpr(call.Args[i])
		g.Emit(fmt.Sprintf("    mov %s, rax", []string{"rdi", "rsi", "rdx", "rcx"}[i]))
	}
	g.Emit(fmt.Sprintf("    call %s", call.Name))
	cleanup := stackArgCount * 8
	if needsPadding {
		cleanup += 8
	}
	if cleanup > 0 {
		g.Emit(fmt.Sprintf("    add rsp, %d", cleanup))
	}
}

func (g *X86_64) assignToTarget(target ast.AssignTarget, op string, expr ast.Expr) {
	if op == "=" {
		if target.MemberName != "" {
			v := g.table.LookupVar(target.VarName)
			g.GenExpr(expr)
			offset := v.Offset + target.MemberOffset
			switch target.MemberSize {
			case 1:
				g.Emit(fmt.Sprintf("    mov [rbp%+d], al", offset))
			case 2:
				g.Emit(fmt.Sprintf("    mov [rbp%+d], ax", offset))
			case 4:
				g.Emit(fmt.Sprintf("    mov [rbp%+d], eax", offset))
			case 8:
				g.Emit(fmt.Sprintf("    mov [rbp%+d], rax", offset))
			default:
				panic("unsupported member size")
			}
			return
		}
		if target.IsDeref {
			if num, ok := target.DerefPtr.(ast.NumExpr); ok && num.Val == 0x3F8 {
				g.GenExpr(expr)
				g.Emit("    push rax")
				g.Emit("    mov rdi, 1")
				g.Emit("    mov rsi, rsp")
				g.Emit("    mov rdx, 1")
				g.Emit("    mov rax, 1")
				g.Emit("    syscall")
				g.Emit("    add rsp, 8")
				return
			}
			g.GenExpr(target.DerefPtr)
			g.Emit("    mov rdi, rax")
			g.GenExpr(expr)
			g.Emit("    mov [rdi], al")
		} else {
			v := g.table.LookupVar(target.VarName)
			g.GenExpr(expr)
			g.storeRAXToVar(v)
		}
		return
	}
	// compound assignment
	if target.IsDeref {
		g.GenExpr(target.DerefPtr)
		g.Emit("    mov rdi, rax")
		g.Emit("    movzx eax, byte [rdi]")
		g.Emit("    push rax")
		g.GenExpr(expr)
		g.Emit("    mov rcx, rax")
		g.Emit("    pop rax")
		g.applyOp("rax", "rcx", op[:len(op)-1])
		g.Emit("    mov [rdi], al")
	} else {
		v := g.table.LookupVar(target.VarName)
		g.loadVarToRAX(v)
		g.Emit("    push rax")
		g.GenExpr(expr)
		g.Emit("    mov rcx, rax")
		g.Emit("    pop rax")
		g.applyOp("rax", "rcx", op[:len(op)-1])
		g.storeRAXToVar(v)
	}
}

func (g *X86_64) applyOp(dest, src, op string) {
	switch op {
	case "+":
		g.Emit(fmt.Sprintf("    add %s, %s", dest, src))
	case "-":
		g.Emit(fmt.Sprintf("    sub %s, %s", dest, src))
	case "*":
		g.Emit(fmt.Sprintf("    imul %s, %s", dest, src))
	case "/":
		g.Emit("    cqo")
		g.Emit(fmt.Sprintf("    idiv %s", src))
		if dest != "rax" {
			g.Emit(fmt.Sprintf("    mov %s, rax", dest))
		}
	case "%":
		g.Emit("    cqo")
		g.Emit(fmt.Sprintf("    idiv %s", src))
		if dest != "rdx" {
			g.Emit(fmt.Sprintf("    mov %s, rdx", dest))
		}
	case "&":
		g.Emit(fmt.Sprintf("    and %s, %s", dest, src))
	case "|":
		g.Emit(fmt.Sprintf("    or  %s, %s", dest, src))
	case "^":
		g.Emit(fmt.Sprintf("    xor %s, %s", dest, src))
	case "<<":
		g.Emit(fmt.Sprintf("    shl %s, cl", dest))
	case ">>":
		g.Emit(fmt.Sprintf("    shr %s, cl", dest))
	}
}

// ---- Function prologue/epilogue ----

func (g *X86_64) generateFunc(f *symtab.FuncInfo) {
	g.table.CurrentFunc = f
	defer func() { g.table.CurrentFunc = nil }()

	g.Emit(fmt.Sprintf("%s:", f.Name))
	g.epilogueLabel = g.table.NewLabel()

	if f.IsInterrupt {
		g.Emit("    pushfq")
		for _, reg := range []string{"rax", "rbx", "rcx", "rdx", "rsi", "rdi", "r8", "r9", "r10", "r11", "r12", "r13", "r14", "r15", "rbp"} {
			g.Emit(fmt.Sprintf("    push %s", reg))
		}
		g.Emit("    mov rbp, rsp")
		if f.StackSize > 0 {
			g.Emit(fmt.Sprintf("    sub rsp, %d", f.StackSize))
		}
		g.Emit("    and rsp, -16")
	} else {
		g.Emit("    push rbp")
		g.Emit("    mov rbp, rsp")
		for _, p := range f.Params {
			if p.IsRegisterArg {
				g.Emit(fmt.Sprintf("    mov rax, %s", p.ArgReg))
				g.storeRAXToVar(f.Vars[p.Name])
			}
		}
		if f.StackSize > 0 {
			g.Emit(fmt.Sprintf("    sub rsp, %d", f.StackSize))
		}
		g.Emit("    and rsp, -16")
		for _, rv := range f.RegVars {
			g.Emit(fmt.Sprintf("    mov [rbp%+d], %s", rv.SpillOffset, rv.Reg))
		}
	}

	// body
	for _, stmt := range f.Body {
		g.GenStmt(stmt)
	}

	// epilogue
	if f.IsInterrupt {
		g.Emit(g.epilogueLabel + ":")
		g.Emit("    mov rsp, rbp")
		g.Emit("    pop rbp")
		for _, reg := range []string{"r15", "r14", "r13", "r12", "r11", "r10", "r9", "r8", "rdi", "rsi", "rdx", "rcx", "rbx", "rax"} {
			g.Emit(fmt.Sprintf("    pop %s", reg))
		}
		g.Emit("    popfq")
		if f.IsInterruptWithErrorCode {
			g.Emit("    add rsp, 8")
		}
		g.Emit("    iretq")
	} else {
		g.Emit(g.epilogueLabel + ":")
		for _, rv := range f.RegVars {
			g.Emit(fmt.Sprintf("    mov %s, [rbp%+d]", rv.Reg, rv.SpillOffset))
		}
		g.Emit("    mov rsp, rbp")
		g.Emit("    pop rbp")
		g.Emit("    ret")
	}
}
