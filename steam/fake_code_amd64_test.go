package steam

import "encoding/binary"

// loadAddress writes code at code[at:] that loads the address of target.
func loadAddress(code []byte, at int, pc, target uintptr) {
	copy(code[at:], []byte{0x48, 0x8d, 0x35}) // lea rsi, [rip+offset]
	binary.LittleEndian.PutUint32(code[at+3:], uint32(target-(pc+7)))
}
