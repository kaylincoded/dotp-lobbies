package steam

import (
	"encoding/binary"
	"runtime"
	"testing"
	"unsafe"
)

// fakeInterface lays out an object the way Steam's internal interfaces are: a
// pointer to a table of methods, each of which loads the address of its name.
// The methods are short and back to back, as some of Steam's are.
type fakeInterface struct {
	memory []byte
	table  []uintptr
	vptr   uintptr
}

const fakeMethodSize = 64

func newFakeInterface(names ...string) *fakeInterface {
	f := &fakeInterface{
		memory: make([]byte, len(names)*fakeMethodSize*2),
		table:  make([]uintptr, scannedMethods),
	}
	text := len(names) * fakeMethodSize
	for slot, name := range names {
		code := f.memory[slot*fakeMethodSize:]
		lea := 16
		copy(code[lea:], []byte{0x48, 0x8d, 0x35}) // lea rsi, [rip+offset]
		binary.LittleEndian.PutUint32(code[lea+3:], uint32(text-(slot*fakeMethodSize+lea+7)))
		text += copy(f.memory[text:], name) + 1

		f.table[slot] = uintptr(unsafe.Pointer(&code[0]))
	}
	f.vptr = uintptr(unsafe.Pointer(&f.table[0]))

	return f
}

func (f *fakeInterface) object() uintptr {
	return uintptr(unsafe.Pointer(&f.vptr))
}

func TestMethodNamedFindsAMethodWhereverItSitsInTheTable(t *testing.T) {
	steam := newFakeInterface("GetOfflineMode", "SetOfflineMode", "GetAppID", setAppIDForCurrentPipe, "SetAPIDebuggingActive")
	defer runtime.KeepAlive(steam)

	method, ok := methodNamed(steam.object(), setAppIDForCurrentPipe)

	if !ok || method != steam.table[3] {
		t.Fatalf("methodNamed = %#x, %v; want the fourth method, %#x", method, ok, steam.table[3])
	}
}

func TestMethodNamedIsNotFooledByALongerName(t *testing.T) {
	steam := newFakeInterface(setAppIDForCurrentPipe+"Ex", setAppIDForCurrentPipe)
	defer runtime.KeepAlive(steam)

	method, ok := methodNamed(steam.object(), setAppIDForCurrentPipe)

	if !ok || method != steam.table[1] {
		t.Fatalf("methodNamed = %#x, %v; want the second method, %#x", method, ok, steam.table[1])
	}
}

func TestMethodNamedReportsAMethodSteamNoLongerHas(t *testing.T) {
	steam := newFakeInterface("GetOfflineMode", "SetOfflineMode", "GetAppID")
	defer runtime.KeepAlive(steam)

	if method, ok := methodNamed(steam.object(), setAppIDForCurrentPipe); ok {
		t.Fatalf("methodNamed found %#x in a table without the method", method)
	}
}

func TestMethodNamedSurvivesSomethingThatIsNotAnInterface(t *testing.T) {
	notAPointer := uintptr(3640200)
	pointsNowhere := uintptr(unsafe.Pointer(&notAPointer))

	for _, object := range []uintptr{0, notAPointer, pointsNowhere} {
		if method, ok := methodNamed(object, setAppIDForCurrentPipe); ok {
			t.Fatalf("methodNamed(%#x) found %#x", object, method)
		}
	}
}
