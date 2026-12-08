package steam

import "encoding/binary"

// loadAddress writes code at code[at:] that loads the address of target, with
// an unrelated instruction between the adrp and its add as compilers schedule.
func loadAddress(code []byte, at int, pc, target uintptr) {
	page := int64(target&^0xfff-pc&^0xfff) >> 12
	adrp := uint32(0x90000001) | uint32(page&3)<<29 | uint32(page>>2&0x7ffff)<<5 // adrp x1
	binary.LittleEndian.PutUint32(code[at:], adrp)
	binary.LittleEndian.PutUint32(code[at+4:], 0xaa1303e0)                          // mov x0, x19
	binary.LittleEndian.PutUint32(code[at+8:], 0x91000021|uint32(target&0xfff)<<10) // add x1, x1, #lo12
}
