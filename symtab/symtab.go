// symtab/symtab.go
package symtab

import (
	"clearc64/ast"
	"fmt"
)

type VarInfo struct {
	Name        string
	Type        string
	Size        int
	Signed      bool
	Volatile    bool
	Storage     string // register, stack, memory, io, string, extern
	Reg         string
	Offset      int
	SpillOffset int
	Addr        string
	StrContent  string
}

type ParamDecl struct {
	Type   string
	Size   int
	Signed bool
	Name   string
	// filled in by DeclareParam once the enclosing function is known:
	IsRegisterArg bool
	ArgReg        string
	SpillOffset   int
	StackOffset   int
}

type FuncInfo struct {
	Name                     string
	IsInterrupt              bool
	IsInterruptWithErrorCode bool
	IsDefined                bool
	IsExternSymbol           bool
	ReturnType               string
	Params                   []*ParamDecl
	Vars                     map[string]*VarInfo
	StackSize                int
	RegVars                  []*VarInfo
	Body                     []ast.Stmt // function body statements, nil for forward declarations
}

type SymbolTable struct {
	Globals     map[string]*VarInfo
	Funcs       map[string]*FuncInfo
	CurrentFunc *FuncInfo
	// interrupts
	IDTEntries    map[int]string
	LabelCount    int
	ExternSymbols []string
	ExternSeen    map[string]bool
	UsesPrintInt  bool
	UsesPrintStr  bool
}

func NewTable() *SymbolTable {
	return &SymbolTable{
		Globals:    make(map[string]*VarInfo),
		Funcs:      make(map[string]*FuncInfo),
		IDTEntries: make(map[int]string),
		ExternSeen: make(map[string]bool),
	}
}

func (t *SymbolTable) LookupVar(name string) *VarInfo {
	// interrupt_error_code special case
	if name == "interrupt_error_code" {
		if t.CurrentFunc == nil || !t.CurrentFunc.IsInterruptWithErrorCode {
			panic("interrupt_error_code is only valid inside an interrupt_with_error_code handler")
		}
		return &VarInfo{Name: name, Type: "unsigned_int64", Size: 8, Signed: false, Storage: "stack", Offset: 128}
	}
	if t.CurrentFunc != nil {
		if v, ok := t.CurrentFunc.Vars[name]; ok {
			return v
		}
	}
	if v, ok := t.Globals[name]; ok {
		return v
	}
	panic(fmt.Sprintf("undefined variable %s", name))
}

// Helper to declare a variable (global or local). The parser will call this.
func (t *SymbolTable) DeclareVar(class, typeName, name, addr string, size int, signed bool) *VarInfo {
	if t.CurrentFunc != nil {
		if _, exists := t.CurrentFunc.Vars[name]; exists {
			panic(fmt.Sprintf("redefined variable '%s'", name))
		}
	} else {
		if _, exists := t.Globals[name]; exists {
			panic(fmt.Sprintf("redefined global '%s'", name))
		}
	}
	v := &VarInfo{Name: name, Type: typeName, Size: size, Signed: signed, Storage: class}
	switch class {
	case "register":
		if t.CurrentFunc == nil {
			panic("register inside function only")
		}
		regs := []string{"r12", "r13", "r14"}
		if t.CurrentFunc.IsInterrupt || len(t.CurrentFunc.RegVars) >= len(regs) {
			v.Storage = "stack"
			t.CurrentFunc.StackSize += size
			if t.CurrentFunc.StackSize%8 != 0 {
				t.CurrentFunc.StackSize += 8 - (t.CurrentFunc.StackSize % 8)
			}
			v.Offset = -t.CurrentFunc.StackSize
		} else {
			v.Reg = regs[len(t.CurrentFunc.RegVars)]
			t.CurrentFunc.StackSize += 8
			v.SpillOffset = -t.CurrentFunc.StackSize
			t.CurrentFunc.RegVars = append(t.CurrentFunc.RegVars, v)
		}
	case "stack":
		if t.CurrentFunc == nil {
			panic("stack inside function only")
		}
		t.CurrentFunc.StackSize += size
		if t.CurrentFunc.StackSize%8 != 0 {
			t.CurrentFunc.StackSize += 8 - (t.CurrentFunc.StackSize % 8)
		}
		v.Offset = -t.CurrentFunc.StackSize
	case "memory", "extern":
		v.Addr = addr
	case "io":
		v.Addr = addr
	case "string":
		// nothing
	}
	if t.CurrentFunc != nil {
		t.CurrentFunc.Vars[name] = v
	} else {
		t.Globals[name] = v
	}
	return v
}

func (t *SymbolTable) DeclareParam(f *FuncInfo, p *ParamDecl, index int) {
	if _, exists := f.Vars[p.Name]; exists {
		panic(fmt.Sprintf("parameter '%s' redefined", p.Name))
	}
	v := &VarInfo{Name: p.Name, Type: p.Type, Size: p.Size, Signed: p.Signed, Storage: "stack"}
	if index < 4 {
		p.IsRegisterArg = true
		p.ArgReg = []string{"rdi", "rsi", "rdx", "rcx"}[index]
		f.StackSize += p.Size
		if f.StackSize%8 != 0 {
			f.StackSize += 8 - (f.StackSize % 8)
		}
		v.Offset = -f.StackSize
		p.SpillOffset = v.Offset
	} else {
		p.IsRegisterArg = false
		v.Offset = 16 + 8*(index-4)
		p.StackOffset = v.Offset
	}
	f.Vars[p.Name] = v
}

func (t *SymbolTable) NewLabel() string {
	t.LabelCount++
	return fmt.Sprintf(".L%d", t.LabelCount)
}
