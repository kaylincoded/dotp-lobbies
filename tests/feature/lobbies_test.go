package feature_test

import (
	"context"
	"errors"
	"testing"

	"app/services"
	"app/steam"
	"app/tests"
)

type fakeBrowser struct {
	lobbies []steam.RawLobby
	err     error
}

func (f fakeBrowser) Lobbies(context.Context) ([]steam.RawLobby, error) {
	return f.lobbies, f.err
}

func TestTheLobbyBrowserDecodesLobbyData(t *testing.T) {
	client := tests.New(t)
	services.From(client.Context()).Steam = fakeBrowser{lobbies: []steam.RawLobby{
		{
			ID: 109775240000000003, Owner: 76561198000000020, OwnerName: "PorchLightPete", Members: 12, MaxMembers: 12,
			Data:    map[string]string{"HOUSERULES": "2", "language": "0", "playstyle": "0", "state": "InGame", "LobbyCode": "LHEA"},
			Friends: []steam.Member{{ID: 76561198000000001, Name: "Buddy"}},
		},
		{
			ID: 2, OwnerName: "Polite", Members: 3, MaxMembers: 12,
			Data: map[string]string{"HOUSERULES": "0", "language": "2", "playstyle": "1", "state": "WaitingForPlayers"},
		},
	}}

	client.Get("/").
		AssertOK().
		AssertInertia("Lobbies/Index").
		AssertProp("lobbies.0.id", "109775240000000003").
		AssertProp("lobbies.0.name", "PorchLightPete").
		AssertProp("lobbies.0.hostId", "76561198000000020").
		AssertProp("lobbies.0.houseRulesName", "Vulgar").
		AssertProp("lobbies.0.language", "English").
		AssertProp("lobbies.0.playStyle", "Casual").
		AssertProp("lobbies.0.state", "In Game").
		AssertProp("lobbies.0.joinable", false).
		AssertProp("lobbies.0.members.0.host", true).
		AssertProp("lobbies.0.members.1.name", "Buddy").
		AssertProp("lobbies.1.language", "German").
		AssertProp("lobbies.1.playStyle", "Try Hard").
		AssertProp("lobbies.1.joinable", true)

	client.Get("/?rules=respectful").
		AssertOK().
		AssertProp("lobbies.0.name", "Polite").
		AssertPropMissing("lobbies.1")
}

func TestALobbyYouAreInIsMarkedAndNotJoinable(t *testing.T) {
	client := tests.New(t)
	services.From(client.Context()).Steam = fakeBrowser{lobbies: []steam.RawLobby{{
		ID: 3, Owner: 10, OwnerName: "PorchLightPete", Members: 5, MaxMembers: 12,
		Data:    map[string]string{"HOUSERULES": "2", "language": "0", "playstyle": "0", "state": "WaitingForPlayers"},
		Friends: []steam.Member{{ID: 20, Name: "GravelRoadGal"}},
		You:     &steam.Member{ID: 30, Name: "PlayerOne"},
	}}}

	client.Get("/").
		AssertOK().
		AssertProp("lobbies.0.joined", true).
		AssertProp("lobbies.0.joinable", false).
		AssertProp("lobbies.0.members.0.host", true).
		AssertProp("lobbies.0.members.1.you", true).
		AssertProp("lobbies.0.members.1.name", "PlayerOne").
		AssertProp("lobbies.0.members.2.name", "GravelRoadGal").
		AssertProp("lobbies.0.members.2.friend", true).
		AssertProp("lobbies.0.members.0.friend", false)
}

func TestSteamProblemsAreExplained(t *testing.T) {
	client := tests.New(t)
	services.From(client.Context()).Steam = fakeBrowser{err: &steam.Error{Problem: steam.SteamNotRunning, Err: errors.New("SteamAPI_InitFlat returned 2")}}

	client.Get("/").
		AssertOK().
		AssertProp("error.title", "Steam isn't running").
		AssertProp("error.hint", "Start Steam and sign in, then refresh.").
		AssertProp("lobbies", []any{})
}
