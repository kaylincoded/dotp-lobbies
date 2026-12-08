package steam

import (
	"bytes"
	"encoding/binary"
)

// refersTo reports whether the code at address loads the address of text, which
// x86-64 compilers do with lea reg, [rip+offset].
func refersTo(code []byte, address uintptr, text []byte) bool {
	for i := 0; i+7 <= len(code); i++ {
		if (code[i] != 0x48 && code[i] != 0x4c) || code[i+1] != 0x8d || code[i+2]&0xc7 != 0x05 {
			continue
		}

		offset := int32(binary.LittleEndian.Uint32(code[i+3:]))
		if bytes.Equal(peek(address+uintptr(i+7)+uintptr(offset), len(text)), text) {
			return true
		}
	}

	return false
}
