// Package characters reads the character names and player colors of the match
// you're playing in, from the running game's memory. It only ever reads.
//
// The game keeps one LobbyPlayer record per player, holding the Steam name,
// character name, SteamID and color together. The records are found by
// following pointers from LobbyManager.instance, the same path the game's own
// LobbyManager.GetNextColorIndex walks, so a read touches a few hundred bytes
// rather than scanning the process.
package characters

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"unicode/utf16"
)

// Player is one player in the match you're in.
type Player struct {
	SteamID   uint64 `json:"steamId,string"`
	Name      string `json:"name"`
	Character string `json:"character"`
	// Color is the game's player color as #RRGGBB.
	Color string `json:"color"`
}

// Source lists the players of the match you're in.
type Source interface {
	Players(ctx context.Context) ([]Player, error)
}

var (
	// ErrNotRunning means the game isn't running, or isn't in a lobby yet.
	ErrNotRunning = errors.New("characters: the game isn't running")
	// ErrUnsupportedBuild means the game was updated since this app learned
	// where it keeps its players; reading on could show the wrong names.
	ErrUnsupportedBuild = errors.New("characters: this game version isn't supported yet")
)

// GameExe and GameModule name the game's process and the IL2CPP module the
// offsets below are relative to.
const (
	GameExe    = "Dawson Oaks Trailer Park.exe"
	GameModule = "GameAssembly.dll"
)

// layout is where one game build keeps its players. Each build is matched by
// GameAssembly.dll's PE timestamp and image size, and every offset comes from
// that build's code: LobbyManager.Awake for the class slot and its static
// fields, LobbyManager.GetNextColorIndex for the players list, and the
// LobbyPlayer SyncVar getters for the record fields.
type layout struct {
	stamp     uint32
	imageSize uint32

	managerClass uint64 // RVA of LobbyManager's class pointer in GameAssembly.dll
	staticFields uint64 // Il2CppClass.static_fields
	instance     uint64 // LobbyManager.instance within the static fields
	players      uint64 // LobbyManager.players, a List<LobbyPlayer>

	steamName uint64 // LobbyPlayer.steamUsername
	character uint64 // LobbyPlayer.characterName
	steamID   uint64 // LobbyPlayer.steamID
	colorSlot uint64 // LobbyPlayer.colorIndex
	color     uint64 // LobbyPlayer.playerColor, a UnityEngine.Color

	// palette is LobbyManager.playerColors from the build's sharedassets0.assets.
	// The server assigns colorIndex as a player joins and the client turns it
	// into playerColor a moment later, so a read in between uses the palette.
	palette []string
}

var layouts = []layout{
	// 1.2.2
	{
		stamp: 0x6b09c2e9, imageSize: 0x50e6000,
		managerClass: 0x46d4718, staticFields: 0xb8, instance: 0x0, players: 0x98,
		steamName: 0x80, character: 0x88, steamID: 0x90, colorSlot: 0xb0, color: 0xb4,
		palette: []string{
			"#EC8175", "#818EFF", "#A9AD26", "#5FCF5F", "#E279D8", "#A678F3",
			"#49E7C5", "#49D4E7", "#A86548", "#578741", "#983146",
		},
	},
}

// IL2CPP object layouts: every object starts with a 16-byte header.
const (
	listItems   = 0x10 // List<T>._items
	listSize    = 0x18 // List<T>._size
	arrayLength = 0x18 // Il2CppArray.max_length
	arrayData   = 0x20
	stringLen   = 0x10 // Il2CppString.length
	stringChars = 0x14

	maxPlayers = 32
	maxName    = 128
)

// memory reads another process's memory.
type memory interface {
	Read(addr uint64, size int) ([]byte, error)
}

// readPlayers walks from the game module's base address to its players.
func readPlayers(mem memory, base uint64) ([]Player, error) {
	r := reader{mem: mem}

	header := r.u32(base + 0x3c)
	stamp := r.u32(base + uint64(header) + 8)
	imageSize := r.u32(base + uint64(header) + 24 + 56)
	if r.err != nil {
		return nil, fmt.Errorf("characters: reading the game module header: %w", r.err)
	}

	var l *layout
	for i := range layouts {
		if layouts[i].stamp == stamp && layouts[i].imageSize == imageSize {
			l = &layouts[i]
		}
	}
	if l == nil {
		return nil, fmt.Errorf("%w (build %#x)", ErrUnsupportedBuild, stamp)
	}

	class := r.ptr(base + l.managerClass)
	statics := r.ptr(class + l.staticFields)
	manager := r.ptr(statics + l.instance)
	if r.err != nil {
		return nil, fmt.Errorf("characters: finding the lobby manager: %w", r.err)
	}
	// The lobby manager exists only once the game has a lobby.
	if manager == 0 {
		return nil, ErrNotRunning
	}

	list := r.ptr(manager + l.players)
	items := r.ptr(list + listItems)
	size := int32(r.u32(list + listSize))
	capacity := r.u64(items + arrayLength)
	if r.err != nil {
		return nil, fmt.Errorf("characters: reading the players list: %w", r.err)
	}
	if size < 0 || size > maxPlayers || uint64(size) > capacity {
		return nil, fmt.Errorf("characters: the players list doesn't look right (%d of %d)", size, capacity)
	}

	players := make([]Player, 0, size)
	for i := range uint64(size) {
		record := r.ptr(items + arrayData + 8*i)
		if record == 0 {
			continue
		}

		player := Player{
			SteamID:   r.u64(record + l.steamID),
			Name:      r.str(r.ptr(record + l.steamName)),
			Character: r.str(r.ptr(record + l.character)),
			Color:     r.color(record + l.color),
		}
		if player.Color == "" {
			player.Color = l.slotColor(int32(r.u32(record + l.colorSlot)))
		}
		if r.err != nil {
			return nil, fmt.Errorf("characters: reading player %d: %w", i, r.err)
		}
		if player.SteamID != 0 {
			players = append(players, player)
		}
	}

	return players, nil
}

// reader keeps the first error, so a walk reads like straight-line code and
// is checked once at each step.
type reader struct {
	mem memory
	err error
}

func (r *reader) bytes(addr uint64, size int) []byte {
	if r.err != nil || size == 0 {
		return make([]byte, size)
	}
	if addr < 0x10000 {
		r.err = fmt.Errorf("null pointer near %#x", addr)
		return make([]byte, size)
	}

	b, err := r.mem.Read(addr, size)
	if err == nil && len(b) != size {
		err = fmt.Errorf("short read at %#x", addr)
	}
	if err != nil {
		r.err = err
		return make([]byte, size)
	}

	return b
}

func (r *reader) u32(addr uint64) uint32 { return binary.LittleEndian.Uint32(r.bytes(addr, 4)) }

func (r *reader) u64(addr uint64) uint64 { return binary.LittleEndian.Uint64(r.bytes(addr, 8)) }

// ptr reads a pointer; zero is allowed here and rejected when dereferenced.
func (r *reader) ptr(addr uint64) uint64 { return r.u64(addr) }

func (r *reader) str(addr uint64) string {
	if addr == 0 && r.err == nil {
		return ""
	}

	n := int32(r.u32(addr + stringLen))
	if r.err != nil {
		return ""
	}
	if n < 0 || n > maxName {
		r.err = fmt.Errorf("string at %#x has a length of %d", addr, n)
		return ""
	}

	b := r.bytes(addr+stringChars, int(n)*2)
	units := make([]uint16, n)
	for i := range units {
		units[i] = binary.LittleEndian.Uint16(b[i*2:])
	}

	return string(utf16.Decode(units))
}

func (l *layout) slotColor(slot int32) string {
	if slot < 0 || int(slot) >= len(l.palette) {
		return ""
	}

	return l.palette[slot]
}

// color formats a UnityEngine.Color the way the game's <color=#RRGGBB> tags
// do; an unset color (alpha 0) is empty.
func (r *reader) color(addr uint64) string {
	b := r.bytes(addr, 16)
	if math.Float32frombits(binary.LittleEndian.Uint32(b[12:])) <= 0 {
		return ""
	}
	channel := func(i int) uint8 {
		f := math.Float32frombits(binary.LittleEndian.Uint32(b[i*4:]))
		if math.IsNaN(float64(f)) {
			return 0
		}
		return uint8(math.Round(float64(min(max(f, 0), 1)) * 255))
	}

	return fmt.Sprintf("#%02X%02X%02X", channel(0), channel(1), channel(2))
}
