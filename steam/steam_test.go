package steam

import "testing"

func TestHostIsTheOneTheGamePublishes(t *testing.T) {
	const cube, harry = 76561198000000001, 76561198000000002

	tests := []struct {
		name       string
		data       map[string]string
		steamOwner uint64
		want       uint64
	}{
		{"a lobby you aren't in, where Steam names no owner", map[string]string{"HostAddress": "76561198000000001"}, 0, cube},
		{"a lobby you're in after Steam moved ownership to another member", map[string]string{"HostAddress": "76561198000000001"}, harry, cube},
		{"a lobby whose host is published under another case of the key", map[string]string{"hostAddress": "76561198000000001"}, 0, cube},
		{"a lobby whose game published no host", map[string]string{}, harry, harry},
		{"a lobby whose published host isn't a SteamID", map[string]string{"HostAddress": "localhost"}, harry, harry},
	}

	for _, test := range tests {
		if got := host(test.data, test.steamOwner); got != test.want {
			t.Errorf("%s: host = %d, want %d", test.name, got, test.want)
		}
	}
}

func TestPrivateLobbiesAreRecognisedHoweverTheTypeIsCased(t *testing.T) {
	for kind, want := range map[string]bool{"Private": true, "private": true, "Public": false, "FriendsOnly": false, "": false} {
		if got := private(RawLobby{Data: map[string]string{"type": kind}}); got != want {
			t.Errorf("private(type=%q) = %v, want %v", kind, got, want)
		}
	}
}
