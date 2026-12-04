package floatpkg

import (
	"fmt"
	"math"
	"strings"

	"clearc64/ast"
	"clearc64/codegen"
)

func init() {
	codegen.RegisterExprHandler("*floatpkg.FloatLiteralExpr", genFloatLiteral)
	codegen.RegisterExprHandler("*floatpkg.FloatBuiltinExpr", genFloatBuiltin)

	// Robust float‑printing helper (integer + fractional part)
	codegen.HelperFuncs = append(codegen.HelperFuncs,
		`__print_float:
    ; xmm0 = double to print
    push rbp
    mov  rbp, rsp
    sub  rsp, 48                ; buffer + scratch space
    movsd [rbp-8], xmm0         ; save original value

    ; ---- integer part ----
    cvttsd2si rax, xmm0
    call __print_int

    ; ---- decimal point ----
    mov  byte [rbp-32], '.'
    mov  rdi, 1
    lea  rsi, [rbp-32]
    mov  rdx, 1
    mov  rax, 1
    syscall

    ; ---- fractional part = abs(value - integer part) * 1_000_000 ----
    cvttsd2si rcx, [rbp-8]      ; integer part again
    cvtsi2sd xmm0, rcx
    movsd xmm1, [rbp-8]
    subsd xmm1, xmm0            ; frac = value - integer part
    mulsd xmm1, [.pf_one_million]
    cvttsd2si rax, xmm1         ; fractional integer
    test rax, rax
    jns  .pf_frac_ok
    neg  rax
.pf_frac_ok:
    ; convert to 6 digits (most significant first) in buffer at rbp-16
    mov  rcx, 6
    lea  rdi, [rbp-16+5]        ; point to last digit slot
    mov  rbx, 10
.pf_digit_loop:
    xor  rdx, rdx
    div  rbx                    ; rax = quotient, rdx = remainder
    add  rdx, '0'
    mov  [rdi], dl
    dec  rdi
    loop .pf_digit_loop

    ; print the 6 digits
    mov  rdi, 1
    lea  rsi, [rbp-16]
    mov  rdx, 6
    mov  rax, 1
    syscall

    leave
    ret
.pf_one_million: dq 0x412e848000000000  ; 1000000.0
`)

	// Optional precision‑controlled helper (loaded on demand when a
	// float32.print_precision statement appears; the statement handler
	// emits a call to this helper).
	codegen.HelperFuncs = append(codegen.HelperFuncs,
		`__print_float_prec:
    ; xmm0 = double, rcx = number of fractional digits
    push rbp
    mov  rbp, rsp
    sub  rsp, 48
    movsd [rbp-8], xmm0
    mov  [rbp-24], rcx          ; save digit count

    ; integer part
    cvttsd2si rax, xmm0
    call __print_int

    ; dot
    mov  byte [rbp-32], '.'
    mov  rdi, 1
    lea  rsi, [rbp-32]
    mov  rdx, 1
    mov  rax, 1
    syscall

    ; fractional part = abs(frac) * 10^digits
    cvttsd2si rcx, [rbp-8]
    cvtsi2sd xmm0, rcx
    movsd xmm1, [rbp-8]
    subsd xmm1, xmm0
    ; compute 10^digits using a loop
    mov  rcx, [rbp-24]
    mov  rax, 1
    cvtsi2sd xmm0, rax
.pf_pow_loop:
    mulsd xmm0, [.pf_ten]
    loop .pf_pow_loop
    mulsd xmm1, xmm0
    cvttsd2si rax, xmm1
    test rax, rax
    jns  .pf_frac_ok
    neg  rax
.pf_frac_ok:
    ; convert to digits in buffer
    mov  rcx, [rbp-24]
    lea  rdi, [rbp-16]
    add  rdi, rcx
    dec  rdi
    mov  rbx, 10
.pf_digit_loop:
    xor  rdx, rdx
    div  rbx
    add  rdx, '0'
    mov  [rdi], dl
    dec  rdi
    loop .pf_digit_loop

    ; print the digits
    mov  rdi, 1
    lea  rsi, [rbp-16]
    mov  rdx, [rbp-24]
    mov  rax, 1
    syscall

    leave
    ret
.pf_ten: dq 0x4024000000000000  ; 10.0
`)
}

// ---------- float literal ----------
func genFloatLiteral(gen codegen.CodeGen, expr ast.Expr) {
	f := expr.(*FloatLiteralExpr)
	bits := math.Float64bits(f.Val)
	dataLabel := gen.NewLabel()
	skipLabel := gen.NewLabel()
	gen.Emit(fmt.Sprintf("    jmp %s", skipLabel))
	gen.Emit(fmt.Sprintf("%s: dq 0x%x", dataLabel, bits))
	gen.Emit(skipLabel + ":")
	gen.Emit(fmt.Sprintf("    movsd xmm0, [%s]", dataLabel))
}

// ---------- float built‑in dispatch ----------
// NOTE: FloatBuiltinExpr.Name is dot-separated, e.g. "float32.add",
// "float32.set", "float64.print_precision" — matching what the parser
// builds via `base + "." + methodTok.Val`. Split on "." to get a clean
// base/method pair instead of pattern-matching an underscore convention
// the name never actually uses.
func genFloatBuiltin(gen codegen.CodeGen, expr ast.Expr) {
	e := expr.(*FloatBuiltinExpr)
	name := e.Name
	args := e.Args

	parts := strings.SplitN(name, ".", 2)
	if len(parts) != 2 {
		panic("malformed float builtin name: " + name)
	}
	base, method := parts[0], parts[1]

	sz := 8
	if base == "float32" {
		sz = 4
	}

	switch method {
	// ---- unary operations ----
	case "neg":
		loadFloatToXMM0(gen, args[0], sz)
		gen.Emit("    xorps xmm1, xmm1")
		if sz == 4 {
			gen.Emit("    subss xmm0, xmm1")
		} else {
			gen.Emit("    subsd xmm0, xmm1")
		}
		return

	case "sqrt":
		loadFloatToXMM0(gen, args[0], sz)
		if sz == 4 {
			gen.Emit("    sqrtss xmm0, xmm0")
		} else {
			gen.Emit("    sqrtsd xmm0, xmm0")
		}
		return

	case "toInteger":
		loadFloatToXMM0(gen, args[0], sz)
		if sz == 4 {
			gen.Emit("    cvttss2si rax, xmm0")
		} else {
			gen.Emit("    cvttsd2si rax, xmm0")
		}
		return

	case "toFloat64":
		loadFloatToXMM0(gen, args[0], 4)
		gen.Emit("    cvtss2sd xmm0, xmm0")
		return

	case "toFloat32":
		loadFloatToXMM0(gen, args[0], 8)
		gen.Emit("    cvtsd2ss xmm0, xmm0")
		return

	case "print":
		loadFloatToXMM0(gen, args[0], sz)
		if sz == 4 {
			gen.Emit("    cvtss2sd xmm0, xmm0")
		}
		gen.Emit("    call __print_float")
		return

	case "print_precision":
		// args[0] = value, args[1] = digits
		gen.GenExpr(args[1]) // digit count → RAX
		gen.Emit("    push rax")
		loadFloatToXMM0(gen, args[0], sz)
		if sz == 4 {
			gen.Emit("    cvtss2sd xmm0, xmm0")
		}
		gen.Emit("    pop rcx")
		gen.Emit("    call __print_float_prec")
		return

	case "set":
		destVar := args[0].(ast.VarExpr).Name
		loadFloatToXMM0(gen, args[1], sz)
		storeXMM0ToVar(gen, destVar, sz)
		return
	}

	// ---- binary operations ----
	if len(args) >= 2 {
		loadFloatToXMM0(gen, args[0], sz)
		gen.Emit("    movaps xmm2, xmm0")
		loadFloatToXMM0(gen, args[1], sz)
		gen.Emit("    movaps xmm1, xmm0")
		gen.Emit("    movaps xmm0, xmm2")

		switch method {
		case "add":
			if sz == 4 {
				gen.Emit("    addss xmm0, xmm1")
			} else {
				gen.Emit("    addsd xmm0, xmm1")
			}
		case "sub":
			if sz == 4 {
				gen.Emit("    subss xmm0, xmm1")
			} else {
				gen.Emit("    subsd xmm0, xmm1")
			}
		case "mul":
			if sz == 4 {
				gen.Emit("    mulss xmm0, xmm1")
			} else {
				gen.Emit("    mulsd xmm0, xmm1")
			}
		case "div":
			if sz == 4 {
				gen.Emit("    divss xmm0, xmm1")
			} else {
				gen.Emit("    divsd xmm0, xmm1")
			}
		case "cmp":
			if sz == 4 {
				gen.Emit("    ucomiss xmm0, xmm1")
			} else {
				gen.Emit("    ucomisd xmm0, xmm1")
			}
		case "mod":
			if sz == 4 {
				gen.Emit("    divss xmm0, xmm1")
				gen.Emit("    cvttss2si rax, xmm0")
				gen.Emit("    cvtsi2ss xmm0, rax")
				gen.Emit("    mulss xmm0, xmm1")
				gen.Emit("    subss xmm2, xmm0")
			} else {
				gen.Emit("    divsd xmm0, xmm1")
				gen.Emit("    cvttsd2si rax, xmm0")
				gen.Emit("    cvtsi2sd xmm0, rax")
				gen.Emit("    mulsd xmm0, xmm1")
				gen.Emit("    subsd xmm2, xmm0")
			}
			gen.Emit("    movaps xmm0, xmm2")
		default:
			panic("unknown float builtin method: " + method)
		}
	}
}

// ---- load any expression into xmm0 (handles int‑to‑float conversion) ----
func loadFloatToXMM0(gen codegen.CodeGen, expr ast.Expr, sz int) {
	switch e := expr.(type) {
	case *FloatLiteralExpr:
		genFloatLiteral(gen, e)
		if sz == 4 {
			gen.Emit("    cvtsd2ss xmm0, xmm0")
		}
	case *FloatBuiltinExpr:
		genFloatBuiltin(gen, e)
		if sz == 4 && strings.HasPrefix(e.Name, "float64.") {
			gen.Emit("    cvtsd2ss xmm0, xmm0")
		} else if sz == 8 && strings.HasPrefix(e.Name, "float32.") {
			gen.Emit("    cvtss2sd xmm0, xmm0")
		}
	case ast.VarExpr:
		v := gen.Table().LookupVar(e.Name)
		if v == nil {
			panic("undefined variable: " + e.Name)
		}
		if !strings.HasPrefix(v.Type, "float32") && !strings.HasPrefix(v.Type, "float64") {
			// integer → float
			gen.GenExpr(expr)
			if sz == 4 {
				gen.Emit("    cvtsi2ss xmm0, rax")
			} else {
				gen.Emit("    cvtsi2sd xmm0, rax")
			}
			return
		}
		switch v.Storage {
		case "stack":
			if sz == 4 {
				gen.Emit(fmt.Sprintf("    movss xmm0, [rbp%+d]", v.Offset))
			} else {
				gen.Emit(fmt.Sprintf("    movsd xmm0, [rbp%+d]", v.Offset))
			}
		case "memory", "extern":
			if sz == 4 {
				gen.Emit(fmt.Sprintf("    movss xmm0, [%s]", v.Addr))
			} else {
				gen.Emit(fmt.Sprintf("    movsd xmm0, [%s]", v.Addr))
			}
		default:
			panic("float register variables not supported")
		}
	default:
		gen.GenExpr(expr)
		if sz == 4 {
			gen.Emit("    cvtsi2ss xmm0, rax")
		} else {
			gen.Emit("    cvtsi2sd xmm0, rax")
		}
	}
}

// ---- store xmm0 to a float variable ----
func storeXMM0ToVar(gen codegen.CodeGen, varName string, sz int) {
	v := gen.Table().LookupVar(varName)
	if v == nil {
		panic("undefined variable: " + varName)
	}
	switch v.Storage {
	case "stack":
		if sz == 4 {
			gen.Emit(fmt.Sprintf("    movss [rbp%+d], xmm0", v.Offset))
		} else {
			gen.Emit(fmt.Sprintf("    movsd [rbp%+d], xmm0", v.Offset))
		}
	case "memory", "extern":
		if sz == 4 {
			gen.Emit(fmt.Sprintf("    movss [%s], xmm0", v.Addr))
		} else {
			gen.Emit(fmt.Sprintf("    movsd [%s], xmm0", v.Addr))
		}
	default:
		panic("float register variables not supported")
	}
}
