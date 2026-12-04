package structpkg

// StructInfo reports the total size in bytes of a defined struct, and
// whether name is actually a known struct. Exported so other packages
// (e.g. arraypkg, for `array point pts[N];`) can compute correct
// element sizes/strides without duplicating structpkg's own layout
// logic or reaching into its unexported structLayouts map.
func StructInfo(name string) (size int, ok bool) {
	members, exists := structLayouts[name]
	if !exists {
		return 0, false
	}
	total := 0
	for _, m := range members {
		total += m.Size
	}
	return total, true
}

// StructMemberInfo reports a member's byte offset (from the struct's
// base address), its size, and whether it's a signed type. ok is false
// if structName isn't a known struct or has no such member. Mirrors
// the exact offset-accumulation logic in parseMemberAccess/
// parseStructAssign so callers never get an offset that disagrees with
// structpkg's own codegen.
func StructMemberInfo(structName, memberName string) (offset, size int, signed, ok bool) {
	members, exists := structLayouts[structName]
	if !exists {
		return 0, 0, false, false
	}
	off := 0
	for _, m := range members {
		if m.Name == memberName {
			return off, m.Size, m.Size < 8 && m.Type[0] != 'u', true
		}
		off += m.Size
	}
	return 0, 0, false, false
}
