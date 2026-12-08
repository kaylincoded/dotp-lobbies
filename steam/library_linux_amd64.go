package steam

import _ "embed"

// The game is Windows-only and runs under Proton here, so it has no Linux
// Steamworks library of its own; the release carries Valve's redistributable...
//
//go:embed libsteam_api.so
var bundledLibrary []byte

// clientSDKDir is where the Steam client links its own steamclient.so.
const clientSDKDir = "sdk64"
