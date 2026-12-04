# clearc64 – A Modular CASM v5 to x86‑64 Compiler (Go)

**clearc64** is an extensible compiler for the **CASM v5** language (a simplified, C‑like assembly dialect) targeting x86‑64 with the System V calling convention. It is written in Go and designed so that new language features can be added as **separate packages** without modifying the existing core.

---

## Table of Contents

1. [Quick Start](#quick-start)
2. [Project Architecture](#project-architecture)
   - [Core Packages](#core-packages)
   - [Extension Packages](#extension-packages)
3. [The CASM Language](#the-casm-language)
   - [Basic Syntax](#basic-syntax)
   - [Types & Variables](#types--variables)
   - [Functions & Interrupts](#functions--interrupts)
   - [Control Flow](#control-flow)
   - [Built‑in I/O & Helpers](#built-in-io--helpers)
4. [Extending the Compiler](#extending-the-compiler)
   - [Registration Hooks](#registration-hooks)
   - [Example 1: Adding `for` Loops](#example-1-adding-for-loops)
   - [Example 2: Adding Block‑scoped `if/else`](#example-2-adding-block-scoped-ifelse)
   - [Example 3: Adding `struct` Support (Planned)](#example-3-adding-struct-support-planned)
5. [Current Limitations & Future Work](#current-limitations--future-work)
6. [Building & Running](#building--running)
7. [Contributing](#contributing)

---

## Quick Start

1. **Build** the compiler:
   ```bash
   go build -o clearc64 ./cmd/clearc64
   ```

2. **Write** a simple CASM program `hello.casm`:
   ```c
   string msg = "Hello, CASM!\n";
   void main() {
       print_string(msg);
       return;
   }
   ```

3. **Compile** to x86‑64 NASM assembly:
   ```bash
   ./clearc64 hello.casm          # produces hello.asm
   ```

4. **Assemble & link** (requires NASM and a linker):
   ```bash
   nasm -f elf64 hello.asm -o hello.o
   ld hello.o -o hello
   ./hello                        # prints "Hello, CASM!"
   ```

---

## Project Architecture

The compiler is split into **core packages** and **extension packages**.  
Each extension is a self‑contained Go package that registers its own parser and code‑generation hooks during initialisation.  
No core files are ever modified after the initial design – new features are purely additive.

### Core Packages

| Package | Purpose |
|---------|---------|
| `lexer` | Tokenisation, keyword map (extensible via `RegisterKeyword`) |
| `ast` | Interfaces `Expr`, `Stmt` and all core AST node types |
| `parser` | Recursive‑descent parser with registries for custom type parsers, statement parsers, and prefix expression parsers |
| `symtab` | Symbol table (variables, functions, interrupts) |
| `codegen` | Code‑generation interface + x86‑64 implementation. Handles built‑in nodes, and dispatches unknown nodes to registered handlers |
| `compiler` | Glue: runs lexer → parser → codegen, emits final assembly |

### Extension Packages

Each feature lives in its own directory and registers itself via `init()` functions.

| Package | What it adds |
|---------|--------------|
| `forloop` | `for (init; cond; incr) { … }` loops |
| `ifblock` | `if (cond) { … } else { … }` with block bodies |

*(Future: `struct`, `union`, `float`, `asm`, `arrays`, …)*

---

## The CASM Language

CASM (C‑style Assembly) is a low‑level language designed to look like C but map almost 1:1 to x86‑64 instructions. It is intended for kernels, bootloaders, and bare‑metal projects where you want control but hate writing boilerplate.

### Basic Syntax

- Statements end with `;`.
- Comments: `//` to end of line.
- Labels: `labelname:` (used with `goto` and interrupts).
- Blocks: `{ … }` in `for`, `if` (when using extension packages).

### Types & Variables

| Type | Size | Signed? | Example |
|------|------|---------|---------|
| `void` | 0 | – | function return only |
| `int8` | 1 | yes | `register int8 c;` |
| `unsigned_int8` | 1 | no | `stack uint8_t byte;` (alias) |
| `int16` | 2 | yes | `stack int16 s;` |
| `unsigned_int16` | 2 | no | `stack uint16_t u;` |
| `int32` / `int` | 4 | yes | `stack int32 i;` |
| `unsigned_int32` | 4 | no | `stack uint32_t u;` |
| `int64` | 8 | yes | `stack int64 big;` |
| `unsigned_int64` | 8 | no | `stack uint64_t u;` |
| `float32` / `float64` | 4/8 | – | **parsed but no codegen yet** |
| `struct` / `union` | – | – | **parsed but no codegen yet** |

**Storage classes** control where a variable lives:

- `stack int32 i;` – local, stored in the function’s stack frame.
- `register int8 c;` – maps to one of `r12`, `r13`, `r14` (up to three per function).  
  Spills to stack if all registers are exhausted.
- `memory int32* at 0xB8000;` – global, at a fixed address.
- `io int8 at io(0x3F8);` – I/O port.
- `volatile memory …` – accepted, but always un‑cached anyway in this unoptimised backend.
- `string msg = "Hello";` – global zero‑terminated string.

### Functions & Interrupts

```c
void myfunc(int32 a, unsigned_int8 b) {
    stack int32 result;
    result = a + (int32)b;
    return;
}
```

- Parameters up to 4 are passed in registers `rdi`, `rsi`, `rdx`, `rcx` (System V).  
  Extra parameters go on the stack.
- `extern` declares a function defined elsewhere.
- `interrupt { … }` and `interrupt_with_error_code { … }` automatically save/restore all registers and use `iretq`.  
  Inside an `interrupt_with_error_code` handler, the special variable `interrupt_error_code` is available.

### Control Flow

**Bare‑bones (core language)**

- `if (cond) goto label;`
- `goto label;`
- `return;`
- `compare(a, b);` sets flags, then `if_zero goto …`, etc.

**Extensions (provided by `forloop` and `ifblock` packages)**

- `for (init; cond; incr) { … }`
- `if (cond) { … } else { … }`

Both extensions coexist with the original single‑line `if/goto`.

### Built‑in I/O & Helpers

| Function | Description |
|----------|-------------|
| `print_int(expr)` | Prints a signed integer (helper `__print_int`) |
| `print_string(str_var)` | Prints a null‑terminated string (helper `__print_string`) |
| `readport8/16/32(port)` | Read from I/O port |
| `writeport8/16/32(port, val)` | Write to I/O port |
| `readcr0() / writecr0(val)` | Control registers |
| `readcr3() / writecr3(val)` | |
| `readflags() / writeflags(val)` | RFLAGS register |
| `setstackpointer(addr)` | Directly set `rsp` |
| `push(expr)` / `pop(var)` | Stack primitives |
| `atomic_add(ptr, val)` etc. | Full atomics set |
| `memory_fence()` | `mfence` |

---

## Extending the Compiler

The compiler was designed to be **open for extension** without modifying the core.  
Every extension follows the same pattern:

1. **Define** new AST node types (implement `ast.Stmt` or `ast.Expr`).
2. **Register a parser hook** that recognises the new syntax.
3. **Register a codegen handler** that emits the correct x86‑64 instructions.
4. **Import** the package in `compiler/compiler.go` to trigger its `init()`.

### Registration Hooks

All hooks are in `parser/hooks.go` and `codegen/codegen.go`:

- `parser.RegisterStmtParser(func(p *Parser) (ast.Stmt, bool))`  
  – Tries to parse a statement. Return `(stmt, true)` on success.
- `parser.RegisterPrefixParser(func(p *Parser) (ast.Expr, bool))`  
  – Tries to parse a prefix expression (like `*ptr`).
- `parser.RegisterTypeParser(func(p *Parser) (string,int,bool, bool))`  
  – Custom type parser (for `struct` etc.).
- `codegen.RegisterExprHandler(typeName string, handler ExprHandler)`  
  – Handles expression nodes by their `reflect.Type().String()`.
- `codegen.RegisterStmtHandler(typeName string, handler StmtHandler)`  
  – Handles statement nodes.

### Example 1: Adding `for` Loops

**Packages:** `forloop/ast.go`, `forloop/parser.go`, `forloop/codegen.go`.

**Step‑by‑step:**

1. **AST node:**  
   ```go
   type ForStmt struct {
       Init, Increment ast.Stmt
       Condition ast.Expr
       Body      ast.Stmt
   }
   func (f *ForStmt) IsStmt() {}
   ```

2. **Parser:**  
   - Check current token for `"for"` (requires `CurToken()`).
   - Expect `( init ; cond ; incr )`.
   - Parse body as a block or single statement.
   - Register: `parser.RegisterStmtParser(parseForLoop)` inside `init()`.

3. **Codegen:**  
   - Generate labels for condition, increment, and exit.
   - Emit jumps accordingly.
   - Register: `codegen.RegisterStmtHandler("*forloop.ForStmt", genForLoop)`.

4. **Activate:**  
   In `compiler/compiler.go`: `import _ "clearc64/forloop"`.

That’s all – no core files changed.

### Example 2: Adding Block‑scoped `if/else`

The `ifblock` package works exactly like the `forloop`, but intercepts the `if` keyword before the core’s own `if` handler.  
The core was modified with a single line (`for _, sp := range stmtParsers { … }` at the top of `ParseStatement`) to let extensions override any keyword.

### Example 3: Adding `struct` Support (Planned)

To add `struct`:

- **Lexer:** `struct` is already a keyword (`TOK_STRUCT`). No change needed.
- **Parser:**  
  - Register a `TypeParser` that, upon seeing `struct`, reads the member list, builds a `StructType` node.
  - Register a `StmtParser` or `PrefixParser` for member access (`.` operator).
- **AST:** Add `StructType`, `StructMemberExpr`, `StructFieldLoad` nodes.
- **Symbol table:** Store struct layout in `VarInfo.Extra` (an `interface{}`).
- **Codegen:**  
  - `StructType` layout: assign offsets, align members.
  - Member load/store: compute `[base + offset]`.
- **Activate:** `import _ "clearc64/struct"`.

The same pattern applies to `union`, `arrays`, `float`, and `asm` blocks.

---

## Current Limitations & Future Work

This compiler is a **reference backend** for a subset of CASM v5. It intentionally does not implement:

- `struct` / `union` / bit‑fields (can be added as extension)
- `float32` / `float64` code generation (parsed, but no codegen yet)
- Arrays and pointer types (`T*`, `T[]`) – raw `*(expr)` byte deref is supported
- `asm { … }` inline assembly blocks
- `align(N)` / `section(...)` directives
- Full signed/unsigned division/cmp for 64‑bit top‑bit–set values (uses signed instructions)

All of these can be added **without modifying existing code** using the extension system.

---

## Building & Running

**Requirements:** Go 1.18+, NASM, and a linker (`ld` or `gcc`).

```bash
git clone https://github.com/yourusername/clearc64.git
cd clearc64
go build ./cmd/clearc64

# Compile a CASM file
./clearc64 examples/hello.casm

# Build the resulting assembly
nasm -f elf64 examples/hello.asm -o hello.o
ld hello.o -o hello
./hello
```

---

## Contributing

Contributions are welcome!  
To add a new language feature:

1. Create a new folder, e.g., `whileloop/`.
2. Implement `ast`, `parser`, `codegen`.
3. Import it in `compiler/compiler.go`.
4. Open a pull request.

Keep the core unchanged. See the [Extending the Compiler](#extending-the-compiler) section for details.

---

**clearc64** – *Because writing bootloaders shouldn't require a PhD in x86 mnemonics.*
