// registers/reglist.go
package registers

import "clearc64/lexer"

const TOK_REG lexer.TokenType = 201

// List of x86-64 registers recognised by the compiler.
var regNames = []string{
	// General‑purpose 64‑bit
	"rax", "rbx", "rcx", "rdx", "rsi", "rdi", "rbp", "rsp",
	"r8", "r9", "r10", "r11", "r12", "r13", "r14", "r15",
	// 32‑bit
	"eax", "ebx", "ecx", "edx", "esi", "edi", "ebp", "esp",
	"r8d", "r9d", "r10d", "r11d", "r12d", "r13d", "r14d", "r15d",
	// 16‑bit
	"ax", "bx", "cx", "dx", "si", "di", "bp", "sp",
	"r8w", "r9w", "r10w", "r11w", "r12w", "r13w", "r14w", "r15w",
	// 8‑bit
	"al", "bl", "cl", "dl", "ah", "bh", "ch", "dh",
	"sil", "dil", "bpl", "spl",
	"r8b", "r9b", "r10b", "r11b", "r12b", "r13b", "r14b", "r15b",
	// segment registers
	"cs", "ds", "es", "fs", "gs", "ss",
	// SIMD registers (128‑bit xmm, 256‑bit ymm, 512‑bit zmm)
	// We'll add a few for demonstration; full set is large but can be extended.
	"xmm0", "xmm1", "xmm2", "xmm3", "xmm4", "xmm5", "xmm6", "xmm7",
	"ymm0", "ymm1", "ymm2", "ymm3", "ymm4", "ymm5", "ymm6", "ymm7",
	// FPU stack
	"st0", "st1", "st2", "st3", "st4", "st5", "st6", "st7",
	// mmx
	"mm0", "mm1", "mm2", "mm3", "mm4", "mm5", "mm6", "mm7",
}

func init() {
	for _, name := range regNames {
		lexer.RegisterKeyword(name, TOK_REG)
	}
}
