# Changelog

## 0.1.10

- Lobbies you aren't in show their host's name. Before, they were stuck on "Loading Name...", and their Join button pointed at no host.

## 0.1.9

- Runs on ARM64 (aarch64) Linux, such as Snapdragon X laptops, with Steam's native ARM64 client. The install script picks the right build, and it updates itself like the x86-64 one.
- On Linux, headings use the game's font instead of a plain stand-in.

## 0.1.8

- The lobby you're playing in keeps its host's name. It could switch to another player's name during a match, or to yours near the end as people left.
- The lobby you're playing in is listed even when its host made it private. Private lobbies you aren't in stay hidden.

## 0.1.7

- Checking lobbies no longer makes Steam show you as playing. Since 0.1.4, friends got a "now playing" notification every time the list refreshed, which with Auto Refresh was every 15 seconds.
- If a Steam update ever stops that from working, the app says "This version of Steam isn't supported yet" instead of going back to showing you as playing.

## 0.1.6

- The column headers line up with the values under them, as they do in the game.
- The scrollbar is the game's width, with its small rounded corners, and keeps the ordinary pointer instead of a grab cursor.
- The checkbox, house rules arrows, house rules label and Refresh button let the parchment show through, like the game's.

## 0.1.5

- The scrollbar beside the lobby list works: it follows the list as it scrolls, and you can drag it or click above or below it to page. It used to be a fixed bar that never moved.

## 0.1.4

- The lobby you're in lists everyone in it, not only the host, you and your friends.
- While you're playing, each player's character name shows next to their Steam name, and their Steam name is in their player color, as in the game's lobby.
- Steam no longer shows the game as running, or tells friends you're playing, while the app is open.
- Players who aren't your friends are no longer labeled "Friend".

## 0.1.3

- "Updated" now resets after every refresh. When the lobby list didn't change between refreshes (for example, no open lobbies), it kept counting up even though Auto Refresh was checking every 15 seconds.

## 0.1.2

- Auto Refresh and the lobbies you're watching are remembered after you close the app. Turn Auto Refresh on once more after updating and it stays on.
- A copy button next to a lobby's code.
- The app behaves like an app rather than a web page: no text highlighting and no right-click menu.

## 0.1.1

- The window and the page now fit smaller and scaled screens. The window could open taller than the screen, hiding its title bar and close button.

## 0.1.0

First release.

- Lists open Dawson Oaks Trailer Park lobbies the way the game's browser does, with the same house rules filter.
- Shows the host and any of your Steam friends in a lobby.
- Join button for lobbies that are waiting for players.
- Auto refresh, and a notification when a watched host's lobby becomes joinable.
- Updates itself from GitHub releases.
