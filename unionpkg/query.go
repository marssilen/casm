package unionpkg

// UnionInfo reports the total size (the largest member) of a defined
// union, and whether name is a known union. Exported for the same
// reason as structpkg.StructInfo — arraypkg needs correct element
// sizes for `array <union> name[N];` without duplicating layout logic.
func UnionInfo(name string) (size int, ok bool) {
	members, exists := unionLayouts[name]
	if !exists {
		return 0, false
	}
	max := 0
	for _, m := range members {
		if m.Size > max {
			max = m.Size
		}
	}
	return max, true
}

// UnionMemberInfo reports a member's size and signedness. All union
// members share offset 0, so there's no offset to report. ok is false
// if unionName isn't known or has no such member.
func UnionMemberInfo(unionName, memberName string) (size int, signed, ok bool) {
	members, exists := unionLayouts[unionName]
	if !exists {
		return 0, false, false
	}
	for _, m := range members {
		if m.Name == memberName {
			return m.Size, m.Size < 8 && m.Type[0] != 'u', true
		}
	}
	return 0, false, false
}
