# Dawson Oaks Lobbies

A desktop lobby browser for [Dawson Oaks Trailer Park](https://store.steampowered.com/app/3640200/). It lists the game's open Steam lobbies the same way the in-game browser does, so you can check who's playing, see which lobbies your friends are in, and get a notification when a lobby opens up, all without launching the game.

![Dawson Oaks Lobbies showing four lobbies, one expanded with every player's Steam name in their game color and their character name](docs/screenshot.webp)

## Features

- The same lobby list as the game's browser: lobby name, players, language, house rules, play style and status, with the house rules filter.
- Friends at a glance: a lobby with your Steam friends in it shows how many, and opening it lists them.
- Marks the lobby you're currently in and lists everyone in it, with each player's character name and game color while you're playing.
- Join a lobby that's waiting for players straight from the list, through Steam.
- Auto refresh every 15 seconds.
- Notify Me: get a desktop notification when a host's game ends and their lobby is joinable again.
- Updates itself when a new release is out.

## Character names

While you're in a match, the lobby you're in shows each player's character name next to their Steam name, and their Steam name in their player color, the way the game's lobby does. Steam doesn't share character names, so the app reads them from the running game's memory. It only reads, never writes, and only the game's own list of players.

On Linux the game runs under Proton, so the app runs a small Windows helper inside the game's Proton prefix, where Wine allows the read. It needs no root, setup or launch options. After a game update the names are hidden until the app learns where the new version keeps them.

## Install

### Windows

Download `dotp-lobbies-setup-<version>-amd64.exe` from the [latest release](https://github.com/kaylincoded/dotp-lobbies/releases/latest) and run it, or install from PowerShell:

```powershell
irm https://github.com/kaylincoded/dotp-lobbies/releases/latest/download/install.ps1 | iex
```

The installer isn't code-signed yet, so Windows SmartScreen shows "Windows protected your PC" the first time. Choose **More info**, then **Run anyway**. Launching the installed app doesn't show it again.

### Linux

The install script puts the app in your home directory, adds it to your applications menu, and keeps it updated:

```sh
curl -fsSL https://github.com/kaylincoded/dotp-lobbies/releases/latest/download/install.sh | sh
```

To uninstall: `sh install.sh --uninstall`.

The script picks the x86-64 or ARM64 (aarch64) build to match your machine. The ARM64 build is tested on a Snapdragon X laptop with Steam's native ARM64 client.

Each release also has `.deb` and `.rpm` packages. Those don't update themselves, so you'd download each new release by hand.

## Requirements

- Steam running and signed in, on the same computer.
- Dawson Oaks Trailer Park installed. On Windows the app uses the Steam library that ships with the game. On Linux, where the game runs through Proton, the app carries its own.
- Linux needs WebKitGTK, which most desktops already have.

## How it works

The app talks to your local Steam client through the Steamworks API, as the game would, but without registering as the running game: Steam doesn't show you as playing or tell your friends you are. It asks Steam for the game's public lobbies with the same filters the game uses, and reads the lobby details the game publishes (house rules, language, play style and state). It also adds lobbies your friends are in that the public search leaves out, such as full ones.

Steam only shares a lobby's full member list with players inside it. From outside, the app can show the host, your friends, and you, and counts the rest.

Everything runs on your computer. The app talks to Steam, and to GitHub to check for updates. Nothing else.

## Troubleshooting

- **Not getting notifications:** start the app with `--test-notification` to show a sample one right away. On Windows they appear as notification-area balloons, so check that Focus Assist (Do Not Disturb) isn't hiding them.
- **"Steam isn't running" or "isn't ready":** open Steam and sign in, then press Refresh.
- **"This version of Steam isn't supported yet":** a Steam update moved the part of Steam the app uses to connect without showing you as playing. Update the app.

## Development

The app is a [Laravel for Go](https://github.com/laravel/go) application with an Inertia, React and Tailwind frontend, wrapped as a desktop app with [MyGo](https://github.com/egoist/mygo). It builds without cgo.

```sh
npm ci
npm run build
cp .env.example .env
go run . key:generate
go run . migrate
go run . serve
```

That serves the app in your browser at http://localhost:8000. Steam needs to be running. Other commands:

```sh
go test ./...                              # tests
go run . lobbies:dump                      # raw lobby data from Steam
go run ./cmd/dotp-lobbies                  # the desktop app
go tool mygo build -platform linux/amd64   # packages, in dist/desktop
```

`APP_ENV=local DOTP_SIMULATE_PROBLEM=game-not-installed go run . serve` previews an error state (also `steam-not-running`, `steam-unavailable`, `library-unavailable` and `steam-unsupported`).

Releases are built and signed locally. See [docs/RELEASING.md](docs/RELEASING.md).

## Disclaimer

Unofficial, fan-made tool. Not affiliated with or endorsed by Striped Panda or Dawson Oaks Trailer Park.

## License

[MIT](LICENSE.md). Third-party notices are in [THIRD-PARTY-NOTICES.md](THIRD-PARTY-NOTICES.md).
