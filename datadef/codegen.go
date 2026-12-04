// datadef/codegen.go
package datadef

import (
	"fmt"
	"strings"

	"clearc64/ast"
	"clearc64/codegen"
)

func init() {
	codegen.RegisterStmtHandler("*datadef.DataDefStmt", genDataDef)
	codegen.RegisterStmtHandler("*datadef.TimesDataStmt", genTimesDataDef)
}

func genDataDef(gen codegen.CodeGen, stmt ast.Stmt) {
	d := stmt.(*DataDefStmt)
	parts := flattenValues(d.Values)
	line := fmt.Sprintf("    %s %s", d.Type, strings.Join(parts, ", "))
	if d.Label != "" {
		gen.Emit(d.Label + ":")
	}
	gen.Emit(line)
}

func genTimesDataDef(gen codegen.CodeGen, stmt ast.Stmt) {
	t := stmt.(*TimesDataStmt)
	parts := flattenValues(t.Data.Values)
	line := fmt.Sprintf("    times %d %s %s", t.Count, t.Data.Type, strings.Join(parts, ", "))
	if t.Label != "" {
		gen.Emit(t.Label + ":")
	}
	gen.Emit(line)
}

// flattenValues converts the parsed values into strings suitable for NASM.
// Numbers -> decimal representation.
// Strings -> decimal byte list (no quotes).
// Identifiers -> kept as is (they refer to labels or constants).
func flattenValues(vals []interface{}) []string {
	var out []string
	for _, v := range vals {
		switch val := v.(type) {
		case int64:
			out = append(out, fmt.Sprintf("%d", val))
		case string:
			// If the string looks like a label (no spaces, etc.) we could keep it,
			// but the only strings from the parser are either double‑quoted string literals
			// or identifiers. We’ll treat any string that starts with a letter as a label,
			// otherwise we expand it as bytes (this covers double‑quoted literals).
			if len(val) > 0 && isLetter(val[0]) {
				// likely a label or symbol name
				out = append(out, val)
			} else {
				// literal string – expand to bytes
				for _, b := range []byte(val) {
					out = append(out, fmt.Sprintf("%d", b))
				}
			}
		}
	}
	return out
}

func isLetter(c byte) bool {
	return (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') || c == '_'
}
