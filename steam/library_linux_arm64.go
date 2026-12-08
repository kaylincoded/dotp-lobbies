package steam

import _ "embed"

// Valve's linuxarm64 redistributable, for the native arm64 Steam client.
//
//go:embed libsteam_api_arm64.so
var bundledLibrary []byte

// clientSDKDir is where the native arm64 Steam client links steamclient.so.
const clientSDKDir = "sdkarm64"
