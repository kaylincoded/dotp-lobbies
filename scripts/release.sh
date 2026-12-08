#!/usr/bin/env bash
# Builds, signs and uploads a release from this machine. The update signing
# key is kept encrypted with age and only decrypted here, into memory, for the
# one build that signs; CI never holds it, so a compromised pipeline cannot
# sign an update that installed apps accept.
#
# Usage:
#   scripts/release.sh vX.Y.Z             # build, sign, upload a draft release
#   scripts/release.sh vX.Y.Z --dry-run   # run the checks; no key, no upload
#
# See docs/RELEASING.md for the full process and the one-time key setup.

set -euo pipefail
cd "$(dirname "$0")/.."

TAG=${1:?usage: scripts/release.sh vX.Y.Z [--dry-run]}
DRY=0
[[ ${2:-} == --dry-run ]] && DRY=1
KEY=${DOTP_SIGNING_KEY:-$HOME/.config/dotp-lobbies-signing/mygo-update.key.age}
PLATFORMS=linux/amd64,linux/arm64,windows/amd64

die() { printf 'release: %s\n' "$*" >&2; exit 1; }
step() { printf '\n==> %s\n' "$*"; }

for tool in age gh go npm jq git docker; do
  command -v "$tool" >/dev/null || die "missing required tool: $tool"
done

step "checking ${TAG}"
version=$(jq -r .version mygo.json)
[[ $TAG == "v$version" ]] || die "tag $TAG doesn't match mygo.json version $version; bump the version first"
[[ -z $(git status --porcelain) ]] || die "the working tree has uncommitted changes"
git rev-parse -q --verify "refs/tags/$TAG" >/dev/null || die "tag $TAG doesn't exist: git tag $TAG && git push origin $TAG"
[[ $(git rev-parse "$TAG^{commit}") == $(git rev-parse HEAD) ]] || die "HEAD isn't $TAG; check out the tag's commit"
git ls-remote --exit-code --tags origin "$TAG" >/dev/null || die "tag $TAG isn't pushed: git push origin $TAG"
grep -q "^## $version\$" CHANGELOG.md || die "CHANGELOG.md has no '## $version' section for the release notes"
[[ $DRY -eq 1 || -f $KEY ]] || die "signing key not found at $KEY (see docs/RELEASING.md)"

# The Windows installer needs makensis; fall back to the Docker wrapper...
if ! command -v makensis >/dev/null; then
  shim=$(mktemp -d)
  trap 'rm -rf "$shim"' EXIT
  ln -s "$PWD/scripts/makensis-docker" "$shim/makensis"
  PATH="$shim:$PATH"
fi

step "building the frontend and running the checks"
npm ci
npm run types:check
npm run check
npm run build
go generate ./characters
go vet ./...
GOOS=windows go vet ./...
go test ./...

if [[ $DRY -eq 1 ]]; then
  step "dry run: building unsigned packages without uploading"
  env -u MYGO_UPDATER_PRIVATE_KEY go tool mygo build -platform "$PLATFORMS"
  printf '\nDry run passed. Nothing was signed or uploaded.\n'
  exit 0
fi

step "creating the draft release"
if ! gh release view "$TAG" >/dev/null 2>&1; then
  gh release create "$TAG" --draft --verify-tag --title "$TAG" --generate-notes
fi

step "decrypting the signing key (age asks for its passphrase)"
secret=$(age -d "$KEY") || die "couldn't decrypt $KEY"

step "building, signing and uploading ${PLATFORMS}"
MYGO_UPDATER_PRIVATE_KEY=$secret go tool mygo build -platform "$PLATFORMS" -upload
unset secret

printf '\nUploaded to the draft release %s. Review it, then publish:\n  gh release view %s --web\n' "$TAG" "$TAG"
printf 'Installed apps update once the release is published.\n'
