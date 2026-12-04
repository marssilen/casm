package locallabels

type LocalLabelDef struct {
	Number int
}

func (l *LocalLabelDef) IsStmt() {}

type LocalGoto struct {
	Number int
}

func (l *LocalGoto) IsStmt() {}
