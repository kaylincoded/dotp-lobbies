package steam

import (
	"bytes"
	"encoding/binary"
)

// adrpReach is how many instructions after an adrp its add is looked for: the
// compiler schedules other work between the two.
const adrpReach = 8

// refersTo reports whether the code at address loads the address of text, which
// arm64 compilers do with adrp reg, page then add reg, reg, #offset, or with a
// single adr for text close by.
func refersTo(code []byte, address uintptr, text []byte) bool {
	for i := 0; i+4 <= len(code); i += 4 {
		ins := binary.LittleEndian.Uint32(code[i:])
		if ins&0x1f000000 != 0x10000000 { // adr or adrp
			continue
		}

		imm := int64(ins>>5&0x7ffff)<<2 | int64(ins>>29&3)
		imm = imm << 43 >> 43 // sign-extend the 21-bit immediate
		pc := address + uintptr(i)

		var target uintptr
		if ins&0x80000000 == 0 {
			target = pc + uintptr(imm)
		} else {
			var ok bool
			if target, ok = pageOffset(code[i+4:], ins&31); !ok {
				continue
			}
			target += pc&^0xfff + uintptr(imm<<12)
		}

		if bytes.Equal(peek(target, len(text)), text) {
			return true
		}
	}

	return false
}

// pageOffset finds the add that completes an adrp into register reg.
func pageOffset(code []byte, reg uint32) (uintptr, bool) {
	for i := 0; i+4 <= len(code) && i < adrpReach*4; i += 4 {
		ins := binary.LittleEndian.Uint32(code[i:])
		if ins&0xff800000 == 0x91000000 && ins>>5&31 == reg { // add xd, xn, #imm
			offset := uintptr(ins >> 10 & 0xfff)
			if ins&(1<<22) != 0 {
				offset <<= 12
			}
			return offset, true
		}
	}

	return 0, false
}
