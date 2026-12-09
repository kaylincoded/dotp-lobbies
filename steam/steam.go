// Package steam is a minimal binding to the Steamworks flat API, enough to
// browse Dawson Oaks Trailer Park's Steam matchmaking lobbies. It loads the
// library at runtime with purego, so builds need no C toolchain.
package steam

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"
	"unsafe"
)

const (
	cmpNotEqual       = 3
	distanceWorldwide = 3
	cbLobbyMatchList  = 510
	friendFlagRegular = 0x04
)

// RawLobby is one lobby exactly as Steam reports it.
type RawLobby struct {
	ID uint64
	// Owner is the game's host, which isn't always Steam's lobby owner.
	Owner      uint64
	OwnerName  string
	Members    int
	MaxMembers int
	Data       map[string]string
	Friends    []Member
	// You is set when your own account is in this lobby, e.g. while you play in it.
	You *Member
	// Everyone lists every member, which Steam only shares with members, so
	// it is filled in only for the lobby you're in...
	Everyone []Member
}

// Value is a lobby data value, with the key matched as Steam matches it:
// ignoring case. The game's keys keep to no one case (HOUSERULES, LobbyCode,
// hostAddress), so an exact match can miss a key that is there.
func (l RawLobby) Value(key string) string {
	return value(l.Data, key)
}

func value(data map[string]string, key string) string {
	if v, ok := data[key]; ok {
		return v
	}

	for k, v := range data {
		if strings.EqualFold(k, key) {
			return v
		}
	}

	return ""
}

// Member is a lobby member visible without joining: one of your Steam
// friends whose rich presence points at the lobby.
type Member struct {
	ID   uint64
	Name string
}

// Browser lists lobbies; *Client is the Steam implementation...
type Browser interface {
	Lobbies(ctx context.Context) ([]RawLobby, error)
}

// Client is safe for concurrent use. Steam is initialised on first use so
// console commands that never browse lobbies don't attach to Steam...
type Client struct {
	appID int

	mu      sync.Mutex
	api     *api
	conn    *connection
	mm      uintptr
	utils   uintptr
	friends uintptr
	self    uint64
}

func NewClient(appID int) *Client {
	return &Client{appID: appID}
}

// Lobbies mirrors SteamLobby.RequestLobbyList from GameAssembly.dll: a
// "TYPE != Private" string filter, a worldwide distance filter, and Steam's
// default result cap.
func (c *Client) Lobbies(ctx context.Context) ([]RawLobby, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if err := c.init(); err != nil {
		return nil, err
	}

	ids, err := c.requestLobbyList(ctx)
	if err != nil {
		return nil, err
	}

	lobbies := make([]RawLobby, 0, len(ids))
	for _, id := range ids {
		lobbies = append(lobbies, c.lobby(id))
	}

	byLobby := c.friendsByLobby()
	mine := c.lobbyOf(c.self)
	wanted := make([]uint64, 0, len(byLobby)+1)
	for id := range byLobby {
		wanted = append(wanted, id)
	}
	if mine != 0 {
		wanted = append(wanted, mine)
	}

	lobbies = append(lobbies, c.missingLobbies(ctx, lobbies, wanted, mine)...)
	for i := range lobbies {
		lobbies[i].Friends = byLobby[lobbies[i].ID]
		if mine != 0 && lobbies[i].ID == mine {
			lobbies[i].You = &Member{ID: c.self, Name: c.api.personaName(c.friends, c.self)}
			lobbies[i].Everyone = c.everyone(lobbies[i].ID)
		}
	}

	c.resolveOwnerNames(ctx, lobbies)

	return lobbies, nil
}

func (c *Client) Close() {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.api != nil {
		c.conn.close()
		c.api, c.conn = nil, nil
	}
}

func (c *Client) init() error {
	if c.api != nil {
		return nil
	}

	api, err := loadAPI()
	if err != nil {
		var known *Error
		if errors.As(err, &known) {
			return err
		}
		return &Error{Problem: LibraryUnavailable, Err: err}
	}

	conn, err := connect(c.appID)
	if err != nil {
		return err
	}

	c.mm = conn.userInterface(clientMatchmaking, api.matchmaking)
	c.friends = conn.userInterface(clientFriends, api.friends)
	c.utils = conn.utils(api.utils)
	if user := conn.userInterface(clientUser, api.user); user != 0 {
		c.self = api.steamID(user)
	}
	if c.mm == 0 || c.utils == 0 || c.friends == 0 || c.self == 0 {
		conn.close()
		return errors.New("steam: required interface versions are not available in the Steamworks API library")
	}

	c.api, c.conn = api, conn

	return nil
}

func (c *Client) requestLobbyList(ctx context.Context) ([]uint64, error) {
	c.api.addStringFilter(c.mm, "TYPE", "Private", cmpNotEqual)
	c.api.addDistanceFilter(c.mm, distanceWorldwide)

	call := c.api.requestLobbyList(c.mm)
	if call == 0 {
		return nil, errors.New("steam: RequestLobbyList returned no call handle")
	}

	if err := c.await(ctx, call); err != nil {
		return nil, err
	}

	var matching uint32
	var failed bool
	ok := c.api.getCallResult(c.utils, call, unsafe.Pointer(&matching), int32(unsafe.Sizeof(matching)), cbLobbyMatchList, &failed)
	if !ok || failed {
		return nil, errors.New("steam: lobby list request failed")
	}

	ids := make([]uint64, 0, int(matching))
	for i := range int32(matching) {
		ids = append(ids, c.api.getLobbyByIndex(c.mm, i))
	}

	return ids, nil
}

func (c *Client) await(ctx context.Context, call uint64) error {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	for {
		c.conn.runCallbacks()

		var failed bool
		if c.api.isCallCompleted(c.utils, call, &failed) {
			return nil
		}

		select {
		case <-ctx.Done():
			return fmt.Errorf("steam: waiting for lobby list: %w", ctx.Err())
		case <-time.After(50 * time.Millisecond):
		}
	}
}

func (c *Client) lobby(id uint64) RawLobby {
	lobby := RawLobby{
		ID:         id,
		Members:    int(c.api.getNumMembers(c.mm, id)),
		MaxMembers: int(c.api.getMemberLimit(c.mm, id)),
		Data:       map[string]string{},
	}

	var key [256]byte
	var value [8192]byte
	count := c.api.getDataCount(c.mm, id)
	for i := range count {
		if c.api.getDataByIndex(c.mm, id, i, &key[0], int32(len(key)), &value[0], int32(len(value))) {
			lobby.Data[cString(key[:])] = cString(value[:])
		}
	}

	lobby.Owner = host(lobby.Data, c.api.getLobbyOwner(c.mm, id))

	return lobby
}

// host is who the game says hosts a lobby, as its browser shows. Steam's lobby
// owner isn't that: Steam names the owner only to the lobby's members, and
// hands ownership to another member whenever the owner drops out of the Steam
// lobby, which leaves the game's host where it was.
func host(data map[string]string, steamOwner uint64) uint64 {
	if published, err := strconv.ParseUint(value(data, "HostAddress"), 10, 64); err == nil && published != 0 {
		return published
	}

	return steamOwner
}

// resolveOwnerNames follows LobbyItem.ResolveLobbyName: the lobby name is the
// host's persona name, fetched with RequestUserInformation when not cached...
func (c *Client) resolveOwnerNames(ctx context.Context, lobbies []RawLobby) {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()

	for {
		pending := 0
		for i := range lobbies {
			if lobbies[i].OwnerName == "" {
				lobbies[i].OwnerName = c.personaName(lobbies[i].Owner)
			}
			if lobbies[i].OwnerName == "" && lobbies[i].Owner != 0 {
				pending++
			}
			for j := range lobbies[i].Everyone {
				member := &lobbies[i].Everyone[j]
				if member.Name == "" {
					member.Name = c.personaName(member.ID)
				}
				if member.Name == "" {
					pending++
				}
			}
		}

		if pending == 0 {
			return
		}

		select {
		case <-ctx.Done():
			return
		case <-time.After(100 * time.Millisecond):
			c.conn.runCallbacks()
		}
	}
}

// everyone lists a lobby's members; empty unless your account is in it...
func (c *Client) everyone(lobby uint64) []Member {
	count := c.api.getNumMembers(c.mm, lobby)
	members := make([]Member, 0, count)
	for i := range count {
		if id := c.api.getLobbyMember(c.mm, lobby, i); id != 0 {
			members = append(members, Member{ID: id})
		}
	}

	return members
}

func (c *Client) personaName(steamID uint64) string {
	if steamID == 0 {
		return ""
	}

	if c.api.requestUserInfo(c.friends, steamID, true) {
		return ""
	}

	name := c.api.personaName(c.friends, steamID)
	if name == "[unknown]" {
		return ""
	}

	return name
}

// friendsByLobby is the only member data Steam shares with non-members:
// friends playing this app report their lobby in FriendGameInfo...
func (c *Client) friendsByLobby() map[uint64][]Member {
	byLobby := map[uint64][]Member{}

	count := c.api.friendCount(c.friends, friendFlagRegular)
	for i := range count {
		friend := c.api.friendByIndex(c.friends, i, friendFlagRegular)

		lobby := c.lobbyOf(friend)
		if lobby == 0 {
			continue
		}

		name := c.api.personaName(c.friends, friend)
		byLobby[lobby] = append(byLobby[lobby], Member{ID: friend, Name: name})
	}

	return byLobby
}

// lobbyOf is the lobby an account is in while playing this game, as its
// presence reports it; this works for friends and for your own account...
func (c *Client) lobbyOf(account uint64) uint64 {
	var game friendGameInfo
	if !c.api.friendGamePlayed(c.friends, account, &game) {
		return 0
	}
	if game.GameID&0xffffff != uint64(c.appID) {
		return 0
	}

	return game.LobbyID
}

// missingLobbies loads lobbies you or your friends are in that the search left
// out, such as full ones; RequestLobbyData works for non-members of public lobbies...
func (c *Client) missingLobbies(ctx context.Context, listed []RawLobby, wanted []uint64, mine uint64) []RawLobby {
	seen := make(map[uint64]bool, len(listed))
	for _, lobby := range listed {
		seen[lobby.ID] = true
	}

	pending := []uint64{}
	for _, id := range wanted {
		if !seen[id] && c.api.requestLobbyData(c.mm, id) {
			seen[id] = true
			pending = append(pending, id)
		}
	}

	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()

	found := []RawLobby{}
	for len(pending) > 0 {
		c.conn.runCallbacks()

		waiting := pending[:0]
		for _, id := range pending {
			if c.api.getDataCount(c.mm, id) == 0 {
				waiting = append(waiting, id)
				continue
			}
			if lobby := c.lobby(id); id == mine || !private(lobby) {
				found = append(found, lobby)
			}
		}
		pending = waiting

		select {
		case <-ctx.Done():
			return found
		case <-time.After(50 * time.Millisecond):
		}
	}

	return found
}

// private lobbies are left out, as the game's browser leaves them out. The one
// you're in is no secret to you, so that one is listed all the same.
func private(lobby RawLobby) bool {
	return strings.EqualFold(lobby.Value("type"), "Private")
}

func cString(b []byte) string {
	for i, c := range b {
		if c == 0 {
			return string(b[:i])
		}
	}

	return string(b)
}
