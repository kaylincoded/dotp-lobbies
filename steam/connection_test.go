package steam

import (
	"encoding/binary"
	"runtime"
	"testing"
	"unsafe"
)

// fakeInterface lays out an object the way Steam's internal interfaces are: a
// pointer to a table of methods, each of which embeds the id it sends over IPC.
type fakeInterface struct {
	code  []byte
	table []uintptr
	vptr  uintptr
}

func newFakeInterface(ids ...uint32) *fakeInterface {
	f := &fakeInterface{
		code:  make([]byte, len(ids)*scannedCode),
		table: make([]uintptr, scannedMethods),
	}
	for slot, id := range ids {
		method := f.code[slot*scannedCode:]
		binary.LittleEndian.PutUint32(method[100:], id)
		f.table[slot] = uintptr(unsafe.Pointer(&method[0]))
	}
	f.vptr = uintptr(unsafe.Pointer(&f.table[0]))

	return f
}

func (f *fakeInterface) object() uintptr {
	return uintptr(unsafe.Pointer(&f.vptr))
}

func TestMethodSendingFindsAMethodWhereverItSitsInTheTable(t *testing.T) {
	steam := newFakeInterface(0x11111111, 0x22222222, 0x33333333, setAppIDForCurrentPipe, 0x44444444)
	defer runtime.KeepAlive(steam)

	method, ok := methodSending(steam.object(), setAppIDForCurrentPipe)

	if !ok || method != steam.table[3] {
		t.Fatalf("methodSending = %#x, %v; want the fourth method, %#x", method, ok, steam.table[3])
	}
}

func TestMethodSendingReportsAMethodSteamNoLongerHas(t *testing.T) {
	steam := newFakeInterface(0x11111111, 0x22222222, 0x33333333)
	defer runtime.KeepAlive(steam)

	if method, ok := methodSending(steam.object(), setAppIDForCurrentPipe); ok {
		t.Fatalf("methodSending found %#x in a table without the method", method)
	}
}

func TestMethodSendingSurvivesSomethingThatIsNotAnInterface(t *testing.T) {
	notAPointer := uintptr(3640200)
	pointsNowhere := uintptr(unsafe.Pointer(&notAPointer))

	for _, object := range []uintptr{0, notAPointer, pointsNowhere} {
		if method, ok := methodSending(object, setAppIDForCurrentPipe); ok {
			t.Fatalf("methodSending(%#x) found %#x", object, method)
		}
	}
}
