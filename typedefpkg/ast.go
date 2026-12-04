package typedefpkg

// TypedefStmt — produced by `typedef <type> <name>;`. Codegen is a
// no-op: by the time codegen runs, every consumer of the alias has
// already seen the fully-resolved underlying type instead (see
// parseTypedefType in parser.go), so there's nothing left for this
// node to emit — same role as StructDefStmt/UnionDefStmt/
// ArrayDeclStmt.
type TypedefStmt struct {
	Name         string
	ResolvedType string
	Size         int
	Signed       bool
}

func (t *TypedefStmt) IsStmt() {}
