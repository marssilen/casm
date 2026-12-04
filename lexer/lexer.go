// lexer/lexer.go
package lexer

import (
	"fmt"
	"strconv"
	"strings"
	"unicode"
)

// TokenType identifies every kind of token.
type TokenType int

const (
	TOK_EOF TokenType = iota
	TOK_IDENT
	TOK_NUMBER
	TOK_STRING
	TOK_LPAREN
	TOK_RPAREN
	TOK_LBRACE
	TOK_RBRACE
	TOK_SEMI
	TOK_COLON
	TOK_COMMA
	TOK_DOT
	TOK_ASSIGN
	TOK_PLUS
	TOK_MINUS
	TOK_STAR
	TOK_SLASH
	TOK_PERCENT
	TOK_AMP
	TOK_PIPE
	TOK_CARET
	TOK_TILDE
	TOK_LSHIFT
	TOK_RSHIFT
	TOK_EQ
	TOK_NEQ
	TOK_LT
	TOK_LE
	TOK_GT
	TOK_GE
	TOK_PLUS_ASSIGN
	TOK_MINUS_ASSIGN
	TOK_STAR_ASSIGN
	TOK_SLASH_ASSIGN
	TOK_PERCENT_ASSIGN
	TOK_AMP_ASSIGN
	TOK_PIPE_ASSIGN
	TOK_CARET_ASSIGN
	TOK_LSHIFT_ASSIGN
	TOK_RSHIFT_ASSIGN
	// keywords
	TOK_VOID
	TOK_INT8
	TOK_UINT8
	TOK_INT16
	TOK_UINT16
	TOK_INT
	TOK_UINT32
	TOK_INT64
	TOK_UINT64
	TOK_REGISTER
	TOK_STACK
	TOK_MEMORY
	TOK_AT
	TOK_IO
	TOK_EXTERN
	TOK_VOLATILE
	TOK_INTERRUPT
	TOK_INTERRUPT_WITH_ERROR_CODE
	TOK_LABEL
	TOK_GOTO
	TOK_IF
	TOK_RETURN
	TOK_PUSH
	TOK_POP
	TOK_SETSTACKPOINTER
	TOK_COMPARE
	TOK_READPORT8
	TOK_READPORT16
	TOK_READPORT32
	TOK_WRITEPORT8
	TOK_WRITEPORT16
	TOK_WRITEPORT32
	TOK_READCR0
	TOK_WRITECR0
	TOK_READCR3
	TOK_WRITECR3
	TOK_READFLAGS
	TOK_WRITEFLAGS
	TOK_ATOMIC_ADD
	TOK_ATOMIC_CAS
	TOK_ATOMIC_LOAD
	TOK_ATOMIC_STORE
	TOK_ATOMIC_XCHG
	TOK_MEMORY_FENCE
	TOK_IDTENTRY
	TOK_LOADIDT
	TOK_IF_ZERO
	TOK_IF_NOTZERO
	TOK_IF_CARRY
	TOK_IF_NOTCARRY
	TOK_IF_SIGN
	TOK_IF_NOTSIGN
	TOK_STRING_DECL
	TOK_PRINT_INT
	TOK_PRINT_STRING
	TOK_STRUCT
	TOK_UNION
	TOK_FLOAT32
	TOK_FLOAT64
	TOK_LBRACKET
	TOK_RBRACKET
)

var TokenNames = map[TokenType]string{
	TOK_EOF: "EOF", TOK_IDENT: "IDENT", TOK_NUMBER: "NUMBER", TOK_STRING: "STRING",
	TOK_LPAREN: "(", TOK_RPAREN: ")", TOK_LBRACE: "{", TOK_RBRACE: "}", TOK_SEMI: ";",
	TOK_COLON: ":", TOK_COMMA: ",", TOK_DOT: ".", TOK_ASSIGN: "=", TOK_PLUS: "+", TOK_MINUS: "-",
	TOK_STAR: "*", TOK_SLASH: "/", TOK_PERCENT: "%", TOK_AMP: "&", TOK_PIPE: "|",
	TOK_CARET: "^", TOK_TILDE: "~", TOK_LSHIFT: "<<", TOK_RSHIFT: ">>", TOK_EQ: "==",
	TOK_NEQ: "!=", TOK_LT: "<", TOK_LE: "<=", TOK_GT: ">", TOK_GE: ">=",
	TOK_PLUS_ASSIGN: "+=", TOK_MINUS_ASSIGN: "-=", TOK_STAR_ASSIGN: "*=",
	TOK_SLASH_ASSIGN: "/=", TOK_PERCENT_ASSIGN: "%=", TOK_AMP_ASSIGN: "&=",
	TOK_PIPE_ASSIGN: "|=", TOK_CARET_ASSIGN: "^=", TOK_LSHIFT_ASSIGN: "<<=",
	TOK_RSHIFT_ASSIGN: ">>=", TOK_VOID: "void",
	TOK_INT8: "int8", TOK_UINT8: "unsigned_int8",
	TOK_INT16: "int16", TOK_UINT16: "unsigned_int16",
	TOK_INT: "int32", TOK_UINT32: "unsigned_int32",
	TOK_INT64: "int64", TOK_UINT64: "unsigned_int64",
	TOK_REGISTER: "register", TOK_STACK: "stack", TOK_MEMORY: "memory", TOK_AT: "at",
	TOK_IO: "io", TOK_EXTERN: "extern", TOK_VOLATILE: "volatile",
	TOK_INTERRUPT: "interrupt", TOK_INTERRUPT_WITH_ERROR_CODE: "interrupt_with_error_code",
	TOK_LABEL: "label", TOK_GOTO: "goto",
	TOK_IF: "if", TOK_RETURN: "return", TOK_PUSH: "push", TOK_POP: "pop",
	TOK_SETSTACKPOINTER: "setstackpointer", TOK_COMPARE: "compare",
	TOK_READPORT8: "readport8", TOK_READPORT16: "readport16", TOK_READPORT32: "readport32",
	TOK_WRITEPORT8: "writeport8", TOK_WRITEPORT16: "writeport16", TOK_WRITEPORT32: "writeport32",
	TOK_READCR0: "readcr0", TOK_WRITECR0: "writecr0", TOK_READCR3: "readcr3", TOK_WRITECR3: "writecr3",
	TOK_READFLAGS: "readflags", TOK_WRITEFLAGS: "writeflags",
	TOK_ATOMIC_ADD: "atomic_add", TOK_ATOMIC_CAS: "atomic_compare_and_swap",
	TOK_ATOMIC_LOAD: "atomic_load", TOK_ATOMIC_STORE: "atomic_store",
	TOK_ATOMIC_XCHG: "atomic_exchange", TOK_MEMORY_FENCE: "memory_fence",
	TOK_IDTENTRY: "idtentry", TOK_LOADIDT: "loadidt",
	TOK_IF_ZERO: "if_zero", TOK_IF_NOTZERO: "ifnotzero", TOK_IF_CARRY: "if_carry",
	TOK_IF_NOTCARRY: "ifnotcarry", TOK_IF_SIGN: "if_sign", TOK_IF_NOTSIGN: "ifnotsign",
	TOK_STRING_DECL: "string", TOK_PRINT_INT: "print_int", TOK_PRINT_STRING: "print_string",
	TOK_STRUCT: "struct", TOK_UNION: "union", TOK_FLOAT32: "float32", TOK_FLOAT64: "float64",
	TOK_LBRACKET: "[", TOK_RBRACKET: "]",
}

// Keywords maps identifier strings to their token types.
// Extensions can add new keywords via RegisterKeyword.
var Keywords = map[string]TokenType{
	"void":                             TOK_VOID,
	"int8":                             TOK_INT8,
	"uint8_t":                          TOK_UINT8,
	"unsigned_int8":                    TOK_UINT8,
	"int16":                            TOK_INT16,
	"uint16_t":                         TOK_UINT16,
	"unsigned_int16":                   TOK_UINT16,
	"int":                              TOK_INT,
	"int32":                            TOK_INT,
	"integer":                          TOK_INT,
	"uint32_t":                         TOK_UINT32,
	"unsigned_int32":                   TOK_UINT32,
	"int64":                            TOK_INT64,
	"uint64":                           TOK_UINT64,
	"unsigned_int64":                   TOK_UINT64,
	"register":                         TOK_REGISTER,
	"stack":                            TOK_STACK,
	"memory":                           TOK_MEMORY,
	"at":                               TOK_AT,
	"io":                               TOK_IO,
	"extern":                           TOK_EXTERN,
	"volatile":                         TOK_VOLATILE,
	"interrupt":                        TOK_INTERRUPT,
	"interrupt_with_error_code":        TOK_INTERRUPT_WITH_ERROR_CODE,
	"label":                            TOK_LABEL,
	"goto":                             TOK_GOTO,
	"if":                               TOK_IF,
	"return":                           TOK_RETURN,
	"push":                             TOK_PUSH,
	"pop":                              TOK_POP,
	"setstackpointer":                  TOK_SETSTACKPOINTER,
	"set_stack_pointer":                TOK_SETSTACKPOINTER,
	"compare":                          TOK_COMPARE,
	"readport8":                        TOK_READPORT8,
	"readport16":                       TOK_READPORT16,
	"readport32":                       TOK_READPORT32,
	"writeport8":                       TOK_WRITEPORT8,
	"writeport16":                      TOK_WRITEPORT16,
	"writeport32":                      TOK_WRITEPORT32,
	"readcr0":                          TOK_READCR0,
	"writecr0":                         TOK_WRITECR0,
	"readcr3":                          TOK_READCR3,
	"writecr3":                         TOK_WRITECR3,
	"readflags":                        TOK_READFLAGS,
	"writeflags":                       TOK_WRITEFLAGS,
	"atomic_add":                       TOK_ATOMIC_ADD,
	"atomic_compare_and_swap":          TOK_ATOMIC_CAS,
	"atomic_load":                      TOK_ATOMIC_LOAD,
	"atomic_store":                     TOK_ATOMIC_STORE,
	"atomic_exchange":                  TOK_ATOMIC_XCHG,
	"memory_fence":                     TOK_MEMORY_FENCE,
	"idtentry":                         TOK_IDTENTRY,
	"interrupt_descriptor_table_entry": TOK_IDTENTRY,
	"loadidt":                          TOK_LOADIDT,
	"load_interrupt_descriptor_table":  TOK_LOADIDT,
	"if_zero":                          TOK_IF_ZERO,
	"ifnotzero":                        TOK_IF_NOTZERO,
	"if_not_zero":                      TOK_IF_NOTZERO,
	"if_carry":                         TOK_IF_CARRY,
	"ifnotcarry":                       TOK_IF_NOTCARRY,
	"if_not_carry":                     TOK_IF_NOTCARRY,
	"if_sign":                          TOK_IF_SIGN,
	"ifnotsign":                        TOK_IF_NOTSIGN,
	"if_not_sign":                      TOK_IF_NOTSIGN,
	"string":                           TOK_STRING_DECL,
	"print_int":                        TOK_PRINT_INT,
	"print_string":                     TOK_PRINT_STRING,
	"struct":                           TOK_STRUCT,
	"union":                            TOK_UNION,
	"float32":                          TOK_FLOAT32,
	"float64":                          TOK_FLOAT64,
}

// RegisterKeyword allows extension packages to add new keyword tokens at init time.
func RegisterKeyword(word string, typ TokenType) {
	Keywords[word] = typ
}

type Token struct {
	Typ TokenType
	Val string
}

type Lexer struct {
	input []rune
	pos   int
}

func NewLexer(input string) *Lexer { return &Lexer{input: []rune(input), pos: 0} }

func (l *Lexer) peek() rune {
	if l.pos >= len(l.input) {
		return 0
	}
	return l.input[l.pos]
}
func (l *Lexer) advance() rune {
	ch := l.peek()
	if ch != 0 {
		l.pos++
	}
	return ch
}
func (l *Lexer) skipWhitespace() {
	for l.pos < len(l.input) && unicode.IsSpace(l.peek()) {
		l.advance()
	}
	if l.pos < len(l.input) && l.peek() == '/' {
		if l.pos+1 < len(l.input) && l.input[l.pos+1] == '/' {
			for l.pos < len(l.input) && l.peek() != '\n' {
				l.advance()
			}
			l.skipWhitespace()
		}
	}
}
func (l *Lexer) readNumber() string {
	start := l.pos
	if l.peek() == '0' && l.pos+1 < len(l.input) && (l.input[l.pos+1] == 'x' || l.input[l.pos+1] == 'X') {
		l.advance()
		l.advance()
		for l.pos < len(l.input) && (unicode.IsDigit(l.peek()) || (l.peek() >= 'a' && l.peek() <= 'f') || (l.peek() >= 'A' && l.peek() <= 'F')) {
			l.advance()
		}
	} else {
		for l.pos < len(l.input) && unicode.IsDigit(l.peek()) {
			l.advance()
		}
	}
	return string(l.input[start:l.pos])
}
func (l *Lexer) readString() string {
	var buf strings.Builder
	for {
		if l.pos >= len(l.input) {
			panic("unterminated string")
		}
		ch := l.advance()
		if ch == '"' {
			break
		}
		if ch == '\\' {
			next := l.advance()
			switch next {
			case 'n':
				buf.WriteByte('\n')
			case '0':
				buf.WriteByte(0)
			case '\\':
				buf.WriteByte('\\')
			case '"':
				buf.WriteByte('"')
			default:
				panic("unknown escape")
			}
		} else {
			buf.WriteRune(ch)
		}
	}
	return buf.String()
}
func (l *Lexer) readIdent() string {
	start := l.pos
	for l.pos < len(l.input) && (unicode.IsLetter(l.peek()) || unicode.IsDigit(l.peek()) || l.peek() == '_') {
		l.advance()
	}
	return string(l.input[start:l.pos])
}

func (l *Lexer) Next() Token {
	l.skipWhitespace()
	if l.pos >= len(l.input) {
		return Token{TOK_EOF, ""}
	}
	ch := l.peek()
	switch {
	case ch == '(':
		l.advance()
		return Token{TOK_LPAREN, "("}
	case ch == ')':
		l.advance()
		return Token{TOK_RPAREN, ")"}
	case ch == '{':
		l.advance()
		return Token{TOK_LBRACE, "{"}
	case ch == '}':
		l.advance()
		return Token{TOK_RBRACE, "}"}
	case ch == '[':
		l.advance()
		return Token{TOK_LBRACKET, "["}
	case ch == ']':
		l.advance()
		return Token{TOK_RBRACKET, "]"}
	case ch == ';':
		l.advance()
		return Token{TOK_SEMI, ";"}
	case ch == ':':
		l.advance()
		return Token{TOK_COLON, ":"}
	case ch == ',':
		l.advance()
		return Token{TOK_COMMA, ","}
	case ch == '~':
		l.advance()
		return Token{TOK_TILDE, "~"}
	case ch == '+':
		l.advance()
		if l.peek() == '=' {
			l.advance()
			return Token{TOK_PLUS_ASSIGN, "+="}
		}
		return Token{TOK_PLUS, "+"}
	case ch == '-':
		l.advance()
		if l.peek() == '=' {
			l.advance()
			return Token{TOK_MINUS_ASSIGN, "-="}
		}
		return Token{TOK_MINUS, "-"}
	case ch == '*':
		l.advance()
		if l.peek() == '=' {
			l.advance()
			return Token{TOK_STAR_ASSIGN, "*="}
		}
		return Token{TOK_STAR, "*"}
	case ch == '/':
		l.advance()
		if l.peek() == '=' {
			l.advance()
			return Token{TOK_SLASH_ASSIGN, "/="}
		}
		return Token{TOK_SLASH, "/"}
	case ch == '%':
		l.advance()
		if l.peek() == '=' {
			l.advance()
			return Token{TOK_PERCENT_ASSIGN, "%="}
		}
		return Token{TOK_PERCENT, "%"}
	case ch == '&':
		l.advance()
		if l.peek() == '=' {
			l.advance()
			return Token{TOK_AMP_ASSIGN, "&="}
		}
		return Token{TOK_AMP, "&"}
	case ch == '|':
		l.advance()
		if l.peek() == '=' {
			l.advance()
			return Token{TOK_PIPE_ASSIGN, "|="}
		}
		return Token{TOK_PIPE, "|"}
	case ch == '^':
		l.advance()
		if l.peek() == '=' {
			l.advance()
			return Token{TOK_CARET_ASSIGN, "^="}
		}
		return Token{TOK_CARET, "^"}
	case ch == '=':
		l.advance()
		if l.peek() == '=' {
			l.advance()
			return Token{TOK_EQ, "=="}
		}
		return Token{TOK_ASSIGN, "="}
	case ch == '!':
		l.advance()
		if l.peek() == '=' {
			l.advance()
			return Token{TOK_NEQ, "!="}
		}
		panic("unexpected !")
	case ch == '<':
		l.advance()
		if l.peek() == '=' {
			l.advance()
			return Token{TOK_LE, "<="}
		}
		if l.peek() == '<' {
			l.advance()
			if l.peek() == '=' {
				l.advance()
				return Token{TOK_LSHIFT_ASSIGN, "<<="}
			}
			return Token{TOK_LSHIFT, "<<"}
		}
		return Token{TOK_LT, "<"}
	case ch == '>':
		l.advance()
		if l.peek() == '=' {
			l.advance()
			return Token{TOK_GE, ">="}
		}
		if l.peek() == '>' {
			l.advance()
			if l.peek() == '=' {
				l.advance()
				return Token{TOK_RSHIFT_ASSIGN, ">>="}
			}
			return Token{TOK_RSHIFT, ">>"}
		}
		return Token{TOK_GT, ">"}
	case ch == '.':
		l.advance()
		return Token{TOK_DOT, "."}
	case ch == '\'':
		l.advance()
		var charVal int
		escaped := false
		if l.peek() == '\\' {
			l.advance()
			escaped = true
		}
		ch := l.advance()
		if escaped {
			switch ch {
			case 'n':
				charVal = '\n'
			case '0':
				charVal = 0
			case '\\':
				charVal = '\\'
			case '\'':
				charVal = '\''
			default:
				panic("unknown escape")
			}
		} else {
			charVal = int(ch)
		}
		if l.peek() != '\'' {
			panic("unterminated character literal")
		}
		l.advance()
		return Token{TOK_NUMBER, strconv.Itoa(charVal)}
	case ch == '"':
		l.advance()
		val := l.readString()
		return Token{TOK_STRING, val}
	case unicode.IsDigit(ch):
		return Token{TOK_NUMBER, l.readNumber()}
	case unicode.IsLetter(ch) || ch == '_':
		ident := l.readIdent()
		if typ, ok := Keywords[ident]; ok {
			return Token{typ, ident}
		}
		return Token{TOK_IDENT, ident}
	}
	panic(fmt.Sprintf("unexpected character: %c", ch))
}

// ReadRawBlock reads raw source text from the current position until a
// balanced closing delimiter. open and close are the delimiter runes (e.g. '{', '}').
// Nesting of the same delimiters is respected.
func (l *Lexer) ReadRawBlock(open, close rune) string {
	depth := 1
	start := l.pos
	for depth > 0 && l.pos < len(l.input) {
		ch := l.input[l.pos]
		if ch == close {
			depth--
			if depth == 0 {
				text := string(l.input[start:l.pos])
				l.pos++ // consume closing delimiter
				return text
			}
		} else if ch == open {
			depth++
		}
		l.pos++
	}
	panic("unterminated raw block")
}

// SavePos returns the current position (for speculative parsing).
func (l *Lexer) SavePos() int {
	return l.pos
}

// RestorePos sets the position back to a previously saved value.
func (l *Lexer) RestorePos(pos int) {
	l.pos = pos
}
