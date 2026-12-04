// datadef/ast.go
package datadef

// DataDefStmt represents a db/dw/dd/dq directive, optionally with a label.
type DataDefStmt struct {
	Label  string
	Type   string        // "db", "dw", "dd", "dq"
	Values []interface{} // each element: int64, string (quoted), or string (identifier)
}

func (d *DataDefStmt) IsStmt() {}

// TimesDataStmt represents a "times <count> <directive>", e.g., times 4 db 0x90.
type TimesDataStmt struct {
	Label string
	Count int
	Data  *DataDefStmt // inner data definition (type + values)
}

func (t *TimesDataStmt) IsStmt() {}
