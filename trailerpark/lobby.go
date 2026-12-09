// Package trailerpark decodes Dawson Oaks Trailer Park's Steam lobby data the
// same way the game's LobbyItem.UpdateStatus does.
package trailerpark

import (
	"slices"
	"strconv"

	"app/characters"
	"app/steam"
)

const AppID = 3640200

type HouseRules string

const (
	Respectful HouseRules = "respectful"
	Rowdy      HouseRules = "rowdy"
	Vulgar     HouseRules = "vulgar"
)

// HouseRulesOrder matches the game's HouseRules enum (Respectful, Rowdy, Uncensored)...
var HouseRulesOrder = []HouseRules{Respectful, Rowdy, Vulgar}

var houseRulesNames = map[HouseRules]string{
	Respectful: "Respectful",
	Rowdy:      "Rowdy",
	Vulgar:     "Vulgar",
}

// Languages is the LobbyLanguage list from StreamingAssets/default_rule_settings.json.
var Languages = []string{"English", "Spanish", "German", "French", "Dutch", "Swedish", "Polish", "Italian", "Turkish"}

var PlayStyles = []string{"Casual", "Try Hard", "Role Play"}

type Lobby struct {
	ID             string     `json:"id"`
	Name           string     `json:"name"`
	HostID         string     `json:"hostId"`
	Code           string     `json:"code"`
	Players        int        `json:"players"`
	MaxPlayers     int        `json:"maxPlayers"`
	Language       string     `json:"language"`
	HouseRules     HouseRules `json:"houseRules"`
	HouseRulesName string     `json:"houseRulesName"`
	PlayStyle      string     `json:"playStyle"`
	State          string     `json:"state"`
	Joinable       bool       `json:"joinable"`
	Joined         bool       `json:"joined"`
	JoinURL        string     `json:"joinUrl"`
	Members        []Member   `json:"members"`
}

type Member struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	ProfileURL string `json:"profileUrl"`
	Host       bool   `json:"host"`
	You        bool   `json:"you"`
	Friend     bool   `json:"friend"`
	// Character and Color are only known for the match you're playing in.
	Character string `json:"character,omitempty"`
	Color     string `json:"color,omitempty"`
}

func Decode(raw steam.RawLobby) Lobby {
	rules := houseRulesAt(raw.Value("HOUSERULES"))
	state := raw.Value("state")

	lobby := Lobby{
		ID:             strconv.FormatUint(raw.ID, 10),
		Name:           raw.OwnerName,
		HostID:         strconv.FormatUint(raw.Owner, 10),
		Code:           raw.Value("LobbyCode"),
		Players:        raw.Members,
		MaxPlayers:     raw.MaxMembers,
		Language:       nameAt(Languages, raw.Value("language"), "Language"),
		HouseRules:     rules,
		HouseRulesName: houseRulesNames[rules],
		PlayStyle:      nameAt(PlayStyles, raw.Value("playstyle"), "Style"),
		State:          stateLabel(state),
		Joinable:       raw.You == nil && state == "WaitingForPlayers" && raw.Members < raw.MaxMembers,
		Joined:         raw.You != nil,
		JoinURL:        "steam://joinlobby/" + strconv.Itoa(AppID) + "/" + strconv.FormatUint(raw.ID, 10) + "/" + strconv.FormatUint(raw.Owner, 10),
	}

	if lobby.Name == "" {
		lobby.Name = "Loading Name..."
	}

	lobby.Members = members(raw, lobby.Name)

	return lobby
}

func members(raw steam.RawLobby, hostName string) []Member {
	list := []Member{}
	if raw.Owner != 0 {
		host := member(raw.Owner, hostName)
		host.Host = true
		host.You = raw.You != nil && raw.You.ID == raw.Owner
		host.Friend = slices.ContainsFunc(raw.Friends, func(f steam.Member) bool { return f.ID == raw.Owner })
		list = append(list, host)
	}

	if raw.You != nil && raw.You.ID != raw.Owner {
		you := member(raw.You.ID, raw.You.Name)
		you.You = true
		list = append(list, you)
	}

	for _, friend := range raw.Friends {
		if friend.ID == raw.Owner {
			continue
		}
		friendMember := member(friend.ID, friend.Name)
		friendMember.Friend = true
		list = append(list, friendMember)
	}

	// Everyone is only filled in for the lobby you're in; the rest go after the host, you and friends...
	for _, other := range raw.Everyone {
		id := strconv.FormatUint(other.ID, 10)
		if slices.ContainsFunc(list, func(m Member) bool { return m.ID == id }) {
			continue
		}
		list = append(list, member(other.ID, other.Name))
	}

	return list
}

func member(id uint64, name string) Member {
	steamID := strconv.FormatUint(id, 10)

	return Member{
		ID:         steamID,
		Name:       name,
		ProfileURL: "https://steamcommunity.com/profiles/" + steamID,
	}
}

func ParseHouseRules(value string) (HouseRules, bool) {
	rules := HouseRules(value)
	_, ok := houseRulesNames[rules]

	return rules, ok
}

func HouseRulesName(rules HouseRules) string {
	return houseRulesNames[rules]
}

func houseRulesAt(value string) HouseRules {
	i, err := strconv.Atoi(value)
	if err != nil || i < 0 || i >= len(HouseRulesOrder) {
		return Respectful
	}

	return HouseRulesOrder[i]
}

func nameAt(names []string, value, fallback string) string {
	i, err := strconv.Atoi(value)
	if err != nil || i < 0 || i >= len(names) {
		return fallback + " " + value
	}

	return names[i]
}

func stateLabel(state string) string {
	switch state {
	case "WaitingForPlayers":
		return "Waiting"
	case "InGame":
		return "In Game"
	case "Ended":
		return "Ended"
	default:
		return state
	}
}

// AddCharacters fills in the in-game names and colors of the lobby you're in.
func (l *Lobby) AddCharacters(players []characters.Player) {
	if !l.Joined {
		return
	}

	for i := range l.Members {
		for _, p := range players {
			if strconv.FormatUint(p.SteamID, 10) == l.Members[i].ID {
				l.Members[i].Character = p.Character
				l.Members[i].Color = p.Color
			}
		}
	}
}
