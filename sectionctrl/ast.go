package sectionctrl

type SectionStmt struct {
	Name string // e.g. ".data", ".rodata"
}

func (s *SectionStmt) IsStmt() {}
