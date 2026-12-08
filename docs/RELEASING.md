# Releasing

Releases are built, signed and uploaded **from your machine**, not from CI.
Installed apps only accept updates signed with the release key, and that key
never leaves this machine unencrypted: it is stored encrypted with
[age](https://age-encryption.org) and decrypted in memory for the one build
that signs. A compromised CI pipeline therefore cannot ship an update that
installed apps would accept. CI still builds both platforms on every push
(`.github/workflows/ci.yml`), unsigned, to catch packaging breakage early.

Signing needs a person at the keyboard: age asks for the key's passphrase.
There is no unattended mode, on purpose.

## What a release contains

`scripts/release.sh` runs `mygo build -upload` for `linux/amd64`,
`linux/arm64` and `windows/amd64` and uploads to a draft GitHub release.
Every target cross-compiles from one x86-64 Linux machine:

| Platform | Files | Updates itself |
| --- | --- | --- |
| Windows | `dotp-lobbies-setup-<version>-amd64.exe` (installer), `install.ps1` | Yes (per-user install) |
| Linux | `dotp-lobbies-<version>-linux-{amd64,arm64}.tar.gz` + `install.sh` | Yes |
| Linux | `.deb`, `.rpm`, `PKGBUILD` | No: package-manager installs leave updates to the package manager |
| Both | `update-*.json` manifests, signed; `SHA256SUMS` | |

## One-time setup

1. Install the tools: `age`, `gh` (signed in to the account that owns the
   repository), Go, Node, `jq`, and Docker. Docker runs NSIS for the Windows
   installer (`scripts/makensis-docker`); with `makensis` installed, it is
   used instead.

2. Encrypt the update key with a passphrase of its own and remove the
   plaintext copy. `mygo keygen` wrote the pair to
   `~/.config/mygo/update-keys/dotp-lobbies/`; the public key is already in
   `mygo.json`.

   ```sh
   mkdir -m 700 -p ~/.config/dotp-lobbies-signing
   age -p -o ~/.config/dotp-lobbies-signing/mygo-update.key.age \
     ~/.config/mygo/update-keys/dotp-lobbies/mygo-update.key

   # Check it decrypts to the same key before deleting the plaintext:
   age -d ~/.config/dotp-lobbies-signing/mygo-update.key.age \
     | cmp - ~/.config/mygo/update-keys/dotp-lobbies/mygo-update.key \
     && shred -u ~/.config/mygo/update-keys/dotp-lobbies/mygo-update.key
   ```

3. Back up `mygo-update.key.age` somewhere offline, and the passphrase in
   your password manager. **Losing either strands every installed copy:**
   apps only accept updates signed with this key, so a new key means users
   reinstall by hand.

`DOTP_SIGNING_KEY` points the script at another location of the encrypted key.

## Cutting a release

1. Bump `version` in `mygo.json`, add a `## <version>` section to
   `CHANGELOG.md` (it becomes the notes the in-app update dialog shows), and
   commit.
2. Tag and push:

   ```sh
   git tag v0.2.0
   git push origin main v0.2.0
   ```

3. Optionally rehearse: `scripts/release.sh v0.2.0 --dry-run` runs every check
   and builds unsigned packages, without the key or an upload.
4. Release: `scripts/release.sh v0.2.0`. It checks the tag, the version and a
   clean tree, runs the checks, creates the draft release, asks for the key's
   passphrase, then builds, signs and uploads.
5. Review the draft on GitHub (`gh release view v0.2.0 --web`) and publish
   it. Installed apps offer the update once the release is published.

If a build fails partway, run the script again: it reuses the draft and
replaces its files.

## Windows code signing

The installer is not code-signed, so Windows SmartScreen warns the first time
someone runs a downloaded installer ("More info" → "Run anyway"). Launches
after installing don't warn. Signing needs a code-signing certificate, such as
Azure Trusted Signing or SignPath (free for open-source projects); MyGo takes
it through `windows.certificate` or `windows.signCommand` in `mygo.json`.
