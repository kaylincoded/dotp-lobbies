package steam

import (
	"errors"
	"fmt"
	"os"
	"unsafe"

	"github.com/ebitengine/purego"
)

// LibraryEnv overrides where the Steamworks API library is loaded from.
const LibraryEnv = "DOTP_STEAM_API"

// api holds the Steamworks flat API functions the client calls...
type api struct {
	initFlat     func(errMsg *byte) int32
	shutdown     func()
	runCallbacks func()

	matchmaking func() uintptr
	user        func() uintptr
	steamID     func(user uintptr) uint64
	utils       func() uintptr
	friends     func() uintptr

	addStringFilter   func(mm uintptr, key, value string, comparison int32)
	addDistanceFilter func(mm uintptr, filter int32)
	requestLobbyList  func(mm uintptr) uint64
	getLobbyByIndex   func(mm uintptr, index int32) uint64
	getNumMembers     func(mm uintptr, lobby uint64) int32
	getMemberLimit    func(mm uintptr, lobby uint64) int32
	getLobbyOwner     func(mm uintptr, lobby uint64) uint64
	getLobbyMember    func(mm uintptr, lobby uint64, index int32) uint64
	getDataCount      func(mm uintptr, lobby uint64) int32
	getDataByIndex    func(mm uintptr, lobby uint64, index int32, key *byte, keySize int32, value *byte, valueSize int32) bool
	requestLobbyData  func(mm uintptr, lobby uint64) bool

	isCallCompleted func(utils uintptr, call uint64, failed *bool) bool
	getCallResult   func(utils uintptr, call uint64, result unsafe.Pointer, size int32, callback int32, failed *bool) bool

	personaName      func(friends uintptr, id uint64) string
	requestUserInfo  func(friends uintptr, id uint64, nameOnly bool) bool
	friendCount      func(friends uintptr, flags int32) int32
	friendByIndex    func(friends uintptr, index int32, flags int32) uint64
	friendGamePlayed func(friends uintptr, id uint64, info *friendGameInfo) bool
}

// friendGameInfo mirrors FriendGameInfo_t: the lobby sits at offset 16 on
// every platform this app builds for...
type friendGameInfo struct {
	GameID    uint64
	GameIP    uint32
	GamePort  uint16
	QueryPort uint16
	LobbyID   uint64
}

func loadAPI() (*api, error) {
	handle, err := openLibrary()
	if err != nil {
		return nil, err
	}

	a := &api{}
	register := func(fn any, names ...string) error {
		for _, name := range names {
			if symbol, err := lookup(handle, name); err == nil && symbol != 0 {
				purego.RegisterFunc(fn, symbol)
				return nil
			}
		}

		return fmt.Errorf("steam: %s is missing from the Steamworks API library", names[0])
	}

	// Interface accessors are versioned; the game's DLL is older than the bundled Linux library...
	err = errors.Join(
		register(&a.initFlat, "SteamAPI_InitFlat"),
		register(&a.shutdown, "SteamAPI_Shutdown"),
		register(&a.runCallbacks, "SteamAPI_RunCallbacks"),
		register(&a.matchmaking, "SteamAPI_SteamMatchmaking_v009"),
		register(&a.user, "SteamAPI_SteamUser_v023"),
		register(&a.steamID, "SteamAPI_ISteamUser_GetSteamID"),
		register(&a.utils, "SteamAPI_SteamUtils_v011", "SteamAPI_SteamUtils_v010"),
		register(&a.friends, "SteamAPI_SteamFriends_v018", "SteamAPI_SteamFriends_v017"),
		register(&a.addStringFilter, "SteamAPI_ISteamMatchmaking_AddRequestLobbyListStringFilter"),
		register(&a.addDistanceFilter, "SteamAPI_ISteamMatchmaking_AddRequestLobbyListDistanceFilter"),
		register(&a.requestLobbyList, "SteamAPI_ISteamMatchmaking_RequestLobbyList"),
		register(&a.getLobbyByIndex, "SteamAPI_ISteamMatchmaking_GetLobbyByIndex"),
		register(&a.getNumMembers, "SteamAPI_ISteamMatchmaking_GetNumLobbyMembers"),
		register(&a.getMemberLimit, "SteamAPI_ISteamMatchmaking_GetLobbyMemberLimit"),
		register(&a.getLobbyOwner, "SteamAPI_ISteamMatchmaking_GetLobbyOwner"),
		register(&a.getLobbyMember, "SteamAPI_ISteamMatchmaking_GetLobbyMemberByIndex"),
		register(&a.getDataCount, "SteamAPI_ISteamMatchmaking_GetLobbyDataCount"),
		register(&a.getDataByIndex, "SteamAPI_ISteamMatchmaking_GetLobbyDataByIndex"),
		register(&a.requestLobbyData, "SteamAPI_ISteamMatchmaking_RequestLobbyData"),
		register(&a.isCallCompleted, "SteamAPI_ISteamUtils_IsAPICallCompleted"),
		register(&a.getCallResult, "SteamAPI_ISteamUtils_GetAPICallResult"),
		register(&a.personaName, "SteamAPI_ISteamFriends_GetFriendPersonaName"),
		register(&a.requestUserInfo, "SteamAPI_ISteamFriends_RequestUserInformation"),
		register(&a.friendCount, "SteamAPI_ISteamFriends_GetFriendCount"),
		register(&a.friendByIndex, "SteamAPI_ISteamFriends_GetFriendByIndex"),
		register(&a.friendGamePlayed, "SteamAPI_ISteamFriends_GetFriendGamePlayed"),
	)
	if err != nil {
		return nil, err
	}

	return a, nil
}

func libraryOverride() string {
	return os.Getenv(LibraryEnv)
}
