// pointerpkg/codegen.go
package pointerpkg

import (
	"fmt"
	"strings"

	"clearc64/ast"
	"clearc64/codegen"
	"clearc64/symtab"
)

func init() {
	codegen.RegisterExprHandler("*pointerpkg.AddressOfExpr", genAddressOf)
	codegen.RegisterExprHandler("*pointerpkg.AtExpr", genAtRead)
	codegen.RegisterStmtHandler("*pointerpkg.AtAssignStmt", genAtAssign)
}

// --- helper: look up a variable and verify it is a pointer ---
func getPointerInfo(gen codegen.CodeGen, varName string) (*symtab.VarInfo, int, bool) {
	v := gen.Table().LookupVar(varName)
	if v == nil {
		panic("undefined variable: " + varName)
	}
	if !strings.HasPrefix(v.Type, "pointer ") {
		panic(varName + " is not a pointer")
	}
	pointedName := v.Type[8:] // remove "pointer " prefix
	sz, signed := pointedTypeInfo(pointedName)
	return v, sz, signed
}

// --- helper: size and signedness of a known type name ---
func pointedTypeInfo(name string) (int, bool) {
	switch name {
	case "int8":
		return 1, true
	case "unsigned_int8":
		return 1, false
	case "int16":
		return 2, true
	case "unsigned_int16":
		return 2, false
	case "int32", "int":
		return 4, true
	case "unsigned_int32":
		return 4, false
	case "int64":
		return 8, true
	case "unsigned_int64":
		return 8, false
	default:
		panic("unknown pointed type: " + name)
	}
}

// ----- pointer.addressof(variable) -----
func genAddressOf(gen codegen.CodeGen, expr ast.Expr) {
	e := expr.(*AddressOfExpr)
	v := gen.Table().LookupVar(e.VarName)
	if v == nil {
		panic("undefined variable: " + e.VarName)
	}
	switch v.Storage {
	case "stack":
		gen.Emit(fmt.Sprintf("    lea rax, [rbp%+d]", v.Offset))
	case "register":
		panic("cannot take address of register variable " + e.VarName)
	case "memory", "extern":
		gen.Emit(fmt.Sprintf("    mov rax, %s", v.Addr))
	case "io":
		panic("cannot take address of io variable")
	default:
		panic("cannot take address of this storage class")
	}
}

// ----- pointer.at(ptr)  (reading) -----
func genAtRead(gen codegen.CodeGen, expr ast.Expr) {
	e := expr.(*AtExpr)
	v, pointedSize, pointedSigned := getPointerInfo(gen, e.VarName)

	// load the address stored in the pointer variable into RAX
	gen.Emit(fmt.Sprintf("    mov rax, [rbp%+d]", v.Offset))

	// dereference according to pointed type
	switch pointedSize {
	case 1:
		if pointedSigned {
			gen.Emit("    movsx rax, byte [rax]")
		} else {
			gen.Emit("    movzx eax, byte [rax]")
		}
	case 2:
		if pointedSigned {
			gen.Emit("    movsx rax, word [rax]")
		} else {
			gen.Emit("    movzx eax, word [rax]")
		}
	case 4:
		if pointedSigned {
			gen.Emit("    movsxd rax, dword [rax]")
		} else {
			gen.Emit("    mov eax, [rax]")
		}
	case 8:
		gen.Emit("    mov rax, [rax]")
	default:
		panic("unsupported pointed type size")
	}
}

// ----- pointer.at(ptr) = value; -----
func genAtAssign(gen codegen.CodeGen, stmt ast.Stmt) {
	s := stmt.(*AtAssignStmt)
	v, pointedSize, _ := getPointerInfo(gen, s.VarName)

	// evaluate RHS into RAX
	gen.GenExpr(s.Expr)

	// save value in RCX
	gen.Emit("    push rax")

	// load the address from the pointer variable
	gen.Emit(fmt.Sprintf("    mov rax, [rbp%+d]", v.Offset))

	// pop value into RCX
	gen.Emit("    pop rcx")

	// store with correct size
	switch pointedSize {
	case 1:
		gen.Emit("    mov [rax], cl")
	case 2:
		gen.Emit("    mov [rax], cx")
	case 4:
		gen.Emit("    mov [rax], ecx")
	case 8:
		gen.Emit("    mov [rax], rcx")
	default:
		panic("unsupported pointed type size")
	}
}
