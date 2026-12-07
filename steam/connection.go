package steam

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"os"
	"runtime/debug"
	"unsafe"

	"github.com/ebitengine/purego"
)

// Connecting the way SteamAPI_Init does has Steam track this process as the
// running game: it shows Stop instead of Play and tells friends you're playing,
// again on every query. Steam decides that in ConnectToGlobalUser, which names
// the SteamAppId environment variable's app on the pipe with process tracking
// on. So the connection is made by hand: connect naming no app, then name it
// with tracking off, as Steam's own helper processes do. That last call is in
// Steam's internal client interface, which steam_api doesn't expose.
const (
	clientVersion = "SteamClient020"
	engineVersion = "CLIENTENGINE_INTERFACE_VERSION005"
)

// Slots in Steam's interface tables. ISteamClient's are fixed for its version.
// IClientEngine's is internal and may move, so what it returns is checked.
const (
	clientCreateSteamPipe     = 0
	clientReleaseSteamPipe    = 1
	clientConnectToGlobalUser = 2
	clientReleaseUser         = 4
	clientUser                = 5
	clientFriends             = 8
	clientUtils               = 9
	clientMatchmaking         = 10

	engineClientUtils = 14
)

// setAppIDForCurrentPipe is the IClientUtils method that names the app. Its
// code hands this name to Steam's IPC for error reports, which finds the method
// in any Steam build: its slot and its IPC id both change between builds.
const setAppIDForCurrentPipe = "SetAppIDForCurrentPipe"

const (
	scannedMethods = 48
	scannedCode    = 512
	// A table's length isn't recorded, but its methods are compiled together.
	methodSpread = 16 << 20
)

type connection struct {
	client uintptr
	pipe   int32
	user   int32

	getCallback  func(pipe int32, msg *byte) bool
	freeCallback func(pipe int32)
}

func connect(appID int) (*connection, error) {
	// Inherited from a launch through Steam, these would be tracked after all.
	for _, name := range []string{"SteamAppId", "SteamGameId", "SteamOverlayGameId"} {
		os.Unsetenv(name)
	}

	handle, err := openClientLibrary()
	if err != nil {
		return nil, &Error{Problem: SteamNotRunning, Err: err}
	}

	c := &connection{}
	var createInterface func(version string, returnCode *int32) uintptr
	err = errors.Join(
		registerFrom(handle, &createInterface, "CreateInterface"),
		registerFrom(handle, &c.getCallback, "Steam_BGetCallback"),
		registerFrom(handle, &c.freeCallback, "Steam_FreeLastCallback"),
	)
	if err != nil {
		return nil, &Error{Problem: SteamUnsupported, Err: err}
	}

	engine := createInterface(engineVersion, nil)
	c.client = createInterface(clientVersion, nil)
	if engine == 0 || c.client == 0 {
		return nil, &Error{Problem: SteamUnsupported, Err: fmt.Errorf("Steam has no %s or %s", engineVersion, clientVersion)}
	}

	c.pipe = bind[func(uintptr) int32](c.client, clientCreateSteamPipe)(c.client)
	if c.pipe == 0 {
		return nil, &Error{Problem: SteamNotRunning, Err: errors.New("CreateSteamPipe found no Steam client")}
	}

	c.user = bind[func(uintptr, int32) int32](c.client, clientConnectToGlobalUser)(c.client, c.pipe)
	if c.user == 0 {
		c.close()
		return nil, &Error{Problem: SteamUnavailable, Err: errors.New("ConnectToGlobalUser found no signed-in user")}
	}

	if err := c.nameApp(engine, uint32(appID)); err != nil {
		c.close()
		return nil, err
	}

	return c, nil
}

func (c *connection) nameApp(engine uintptr, appID uint32) error {
	utils := bind[func(uintptr, int32) uintptr](engine, engineClientUtils)(engine, c.pipe)
	method, ok := methodNamed(utils, setAppIDForCurrentPipe)
	if !ok {
		return &Error{Problem: SteamUnsupported, Err: errors.New(setAppIDForCurrentPipe + " isn't where this version of the app looks for it")}
	}

	var setAppID func(utils uintptr, appID uint32, trackProcess bool) uint32
	purego.RegisterFunc(&setAppID, method)
	if named := setAppID(utils, appID, false); named != appID {
		return &Error{Problem: SteamUnavailable, Err: fmt.Errorf("Steam named app %d on the connection instead of %d", named, appID)}
	}

	return nil
}

// userInterface gets one of the Steamworks interfaces that belong to a user.
func (c *connection) userInterface(slot int, version string) uintptr {
	return bind[func(uintptr, int32, int32, string) uintptr](c.client, slot)(c.client, c.user, c.pipe, version)
}

func (c *connection) utils(version string) uintptr {
	return bind[func(uintptr, int32, string) uintptr](c.client, clientUtils)(c.client, c.pipe, version)
}

// runCallbacks stands in for SteamAPI_RunCallbacks, which needs SteamAPI_Init.
// Call results are polled for, so the callbacks themselves are only discarded.
func (c *connection) runCallbacks() {
	var msg [32]byte // CallbackMsg_t, which is 24 bytes at its largest.
	for c.getCallback(c.pipe, &msg[0]) {
		c.freeCallback(c.pipe)
	}
}

func (c *connection) close() {
	if c.user != 0 {
		bind[func(uintptr, int32, int32)](c.client, clientReleaseUser)(c.client, c.pipe, c.user)
	}
	bind[func(uintptr, int32) bool](c.client, clientReleaseSteamPipe)(c.client, c.pipe)
}

// bind makes a method in an object's table callable; F takes the object first.
func bind[F any](object uintptr, slot int) F {
	var fn F
	purego.RegisterFunc(&fn, word(word(object)+uintptr(slot)*unsafe.Sizeof(object)))

	return fn
}

// methodNamed finds the method of an internal Steam interface whose code refers
// to its own name. It reports false for anything that isn't such an object,
// which is what a moved IClientEngine slot would hand back.
func methodNamed(object uintptr, name string) (uintptr, bool) {
	methods := methodTable(object)
	text := append([]byte(name), 0)
	for _, method := range methods {
		if refersTo(peek(method, codeSize(method, methods)), method, text) {
			return method, true
		}
	}

	return 0, false
}

func methodTable(object uintptr) []uintptr {
	table, ok := peekWord(object)
	if !ok {
		return nil
	}

	methods := make([]uintptr, 0, scannedMethods)
	for slot := range uintptr(scannedMethods) {
		method, ok := peekWord(table + slot*unsafe.Sizeof(table))
		if !ok || (slot > 0 && max(method, methods[0])-min(method, methods[0]) > methodSpread) {
			break
		}
		methods = append(methods, method)
	}

	return methods
}

// codeSize stops a method's code at the next method's, so a short method isn't
// credited with the name its neighbour refers to.
func codeSize(method uintptr, methods []uintptr) int {
	size := uintptr(scannedCode)
	for _, other := range methods {
		if other > method {
			size = min(size, other-method)
		}
	}

	return int(size)
}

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

// peek copies memory out of Steam's library, or returns nil where there's none
// to read: the addresses come from scanning code, and some won't be addresses.
func peek(address uintptr, size int) (data []byte) {
	defer debug.SetPanicOnFault(debug.SetPanicOnFault(true))
	defer func() {
		if recover() != nil {
			data = nil
		}
	}()

	return bytes.Clone(unsafe.Slice((*byte)(pointer(address)), size))
}

func peekWord(address uintptr) (uintptr, bool) {
	data := peek(address, int(unsafe.Sizeof(address)))
	if data == nil {
		return 0, false
	}

	return uintptr(binary.LittleEndian.Uint64(data)), true
}

func word(address uintptr) uintptr {
	return *(*uintptr)(pointer(address))
}

// pointer turns an address inside Steam's library into a pointer. The garbage
// collector neither manages nor moves that memory, so the usual objection to
// such a conversion, which go vet raises, doesn't apply.
func pointer(address uintptr) unsafe.Pointer {
	return *(*unsafe.Pointer)(unsafe.Pointer(&address))
}
