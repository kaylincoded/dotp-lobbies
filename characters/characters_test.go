package characters

import (
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"testing"
	"unicode/utf16"
)

// fakeGame lays out game memory the way build 1.2.2 does.
type fakeGame struct {
	blocks map[uint64][]byte
	next   uint64
}

func newFakeGame() *fakeGame {
	return &fakeGame{blocks: map[uint64][]byte{}, next: 0x200000}
}

func (g *fakeGame) Read(addr uint64, size int) ([]byte, error) {
	for start, block := range g.blocks {
		if addr >= start && addr+uint64(size) <= start+uint64(len(block)) {
			return block[addr-start : addr-start+uint64(size)], nil
		}
	}

	return nil, fmt.Errorf("unmapped %#x", addr)
}

func (g *fakeGame) alloc(size int) uint64 {
	addr := g.next
	g.blocks[addr] = make([]byte, size)
	g.next += uint64(size+0xff) &^ 0xff

	return addr
}

func (g *fakeGame) put64(addr, v uint64) { binary.LittleEndian.PutUint64(g.mustBlock(addr, 8), v) }
func (g *fakeGame) put32(addr uint64, v uint32) {
	binary.LittleEndian.PutUint32(g.mustBlock(addr, 4), v)
}

func (g *fakeGame) mustBlock(addr uint64, size int) []byte {
	b, err := g.Read(addr, size)
	if err != nil {
		panic(err)
	}

	return b
}

func (g *fakeGame) str(s string) uint64 {
	units := utf16.Encode([]rune(s))
	addr := g.alloc(stringChars + 2*len(units))
	g.put32(addr+stringLen, uint32(len(units)))
	for i, u := range units {
		binary.LittleEndian.PutUint16(g.mustBlock(addr+stringChars+uint64(2*i), 2), u)
	}

	return addr
}

func (g *fakeGame) module(l layout) uint64 {
	base := g.alloc(int(l.managerClass) + 8)
	g.put32(base+0x3c, 0x80)
	g.put32(base+0x80+8, l.stamp)
	g.put32(base+0x80+24+56, l.imageSize)

	return base
}

func (g *fakeGame) lobby(base uint64, l layout, players []Player) {
	class := g.alloc(0x100)
	statics := g.alloc(0x10)
	manager := g.alloc(0x100)
	list := g.alloc(0x20)
	items := g.alloc(arrayData + 8*(len(players)+2))

	g.put64(base+l.managerClass, class)
	g.put64(class+l.staticFields, statics)
	g.put64(statics+l.instance, manager)
	g.put64(manager+l.players, list)
	g.put64(list+listItems, items)
	g.put32(list+listSize, uint32(len(players)))
	g.put64(items+arrayLength, uint64(len(players)+2))

	for i, p := range players {
		record := g.alloc(0x100)
		g.put64(items+arrayData+8*uint64(i), record)
		g.put64(record+l.steamName, g.str(p.Name))
		g.put64(record+l.character, g.str(p.Character))
		g.put64(record+l.steamID, p.SteamID)
		var r, gr, b uint8
		fmt.Sscanf(p.Color, "#%02X%02X%02X", &r, &gr, &b)
		for j, c := range []uint8{r, gr, b, 255} {
			g.put32(record+l.color+uint64(4*j), math.Float32bits(float32(c)/255))
		}
	}
}

func TestReadPlayersFollowsTheLobbyManager(t *testing.T) {
	l := layouts[0]
	game := newFakeGame()
	base := game.module(l)
	want := []Player{
		{SteamID: 10, Name: "PorchLightPete", Character: "Pete Varnell", Color: "#EC8175"},
		{SteamID: 20, Name: "GravelRoadGal", Character: "Gravel Gertie", Color: "#49E7C5"},
	}
	game.lobby(base, l, want)

	got, err := readPlayers(game, base)
	if err != nil {
		t.Fatal(err)
	}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestReadPlayersUsesTheColorSlotBeforeTheColorIsSet(t *testing.T) {
	l := layouts[0]
	game := newFakeGame()
	base := game.module(l)
	game.lobby(base, l, []Player{{SteamID: 10, Name: "PorchLightPete", Character: "Pete Varnell", Color: "#EC8175"}})

	record := game.firstRecord(base, l)
	for j := range 4 {
		game.put32(record+l.color+uint64(4*j), 0)
	}
	game.put32(record+l.colorSlot, 6)

	got, err := readPlayers(game, base)
	if err != nil {
		t.Fatal(err)
	}
	if got[0].Color != "#49E7C5" {
		t.Fatalf("got color %q, want slot 6's #49E7C5", got[0].Color)
	}
}

func (g *fakeGame) firstRecord(base uint64, l layout) uint64 {
	r := reader{mem: g}
	list := r.ptr(r.ptr(r.ptr(r.ptr(base+l.managerClass)+l.staticFields)+l.instance) + l.players)

	return r.ptr(r.ptr(list+listItems) + arrayData)
}

func TestReadPlayersWithAnEmptyCharacterName(t *testing.T) {
	l := layouts[0]
	game := newFakeGame()
	base := game.module(l)
	want := []Player{{SteamID: 10, Name: "PorchLightPete", Character: "", Color: "#EC8175"}}
	game.lobby(base, l, want)

	got, err := readPlayers(zeroSizeChecked{game}, base)
	if err != nil {
		t.Fatal(err)
	}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

// zeroSizeChecked fails zero-byte reads, which ReadProcessMemory can't do.
type zeroSizeChecked struct{ *fakeGame }

func (z zeroSizeChecked) Read(addr uint64, size int) ([]byte, error) {
	if size == 0 {
		return nil, fmt.Errorf("zero-byte read at %#x", addr)
	}

	return z.fakeGame.Read(addr, size)
}

func TestReadPlayersRefusesAnUnknownGameBuild(t *testing.T) {
	l := layouts[0]
	l.stamp++
	game := newFakeGame()
	base := game.module(l)
	game.lobby(base, l, []Player{{SteamID: 10, Name: "PorchLightPete", Color: "#EC8175"}})

	if _, err := readPlayers(game, base); !errors.Is(err, ErrUnsupportedBuild) {
		t.Fatalf("got %v, want ErrUnsupportedBuild", err)
	}
}

func TestReadPlayersBeforeTheGameHasALobby(t *testing.T) {
	l := layouts[0]
	game := newFakeGame()
	base := game.module(l)
	class := game.alloc(0x100)
	statics := game.alloc(0x10)
	game.put64(base+l.managerClass, class)
	game.put64(class+l.staticFields, statics)

	if _, err := readPlayers(game, base); !errors.Is(err, ErrNotRunning) {
		t.Fatalf("got %v, want ErrNotRunning", err)
	}
}

func TestResultsRoundTripTheirErrors(t *testing.T) {
	for _, want := range []error{ErrNotRunning, ErrUnsupportedBuild} {
		var out []byte
		w := writerFunc(func(p []byte) (int, error) { out = append(out, p...); return len(p), nil })
		if err := WriteResult(w, nil, want); err != nil {
			t.Fatal(err)
		}
		if _, err := parseResult(out); !errors.Is(err, want) {
			t.Fatalf("got %v, want %v", err, want)
		}
	}
}

type writerFunc func([]byte) (int, error)

func (f writerFunc) Write(p []byte) (int, error) { return f(p) }
