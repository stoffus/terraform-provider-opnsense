#!/usr/bin/env bash
set -euo pipefail
# Builds and verifies Registry-compatible assets; uploads only a draft release.
# GPG_FINGERPRINT is required. Optional GPG_PASSPHRASE_FILE supports local signing.
version="${1:?Usage: scripts/prepare-registry-release.sh VERSION}"
[[ "$version" =~ ^[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z.-]+)?$ ]] || exit 2
: "${GPG_FINGERPRINT:?Set GPG_FINGERPRINT to the release signing key}"
[[ -z "$(git status --porcelain)" ]] || { echo 'Commit changes before preparing a release.' >&2; exit 1; }
release_repo=stoffus/terraform-provider-opnsense
release_commit="$(git rev-parse HEAD)"
release_dir="$(mktemp -d)"
trap 'rm -rf "$release_dir"' EXIT
for platform in linux_amd64 linux_arm64 darwin_amd64 darwin_arm64 windows_amd64; do
  mkdir -p "$release_dir/$platform"
  extension=""; [[ "$platform" == windows_* ]] && extension=.exe
  CGO_ENABLED=0 GOOS="${platform%_*}" GOARCH="${platform#*_}" go build -trimpath \
    -ldflags "-s -w -X main.version=$version" \
    -o "$release_dir/$platform/terraform-provider-opnsense_v$version$extension" .
done
python3 - "$release_dir" "$version" <<'PY'
import sys,pathlib,zipfile,hashlib,shutil
root=pathlib.Path(sys.argv[1]);version=sys.argv[2];prefix=f'terraform-provider-opnsense_{version}'
for platform in ['linux_amd64','linux_arm64','darwin_amd64','darwin_arm64','windows_amd64']:
    binary=next((root/platform).iterdir());name=f'{prefix}_{platform}.zip'
    with zipfile.ZipFile(root/name,'w',compression=zipfile.ZIP_DEFLATED) as z:z.write(binary,binary.name)
shutil.copyfile('terraform-registry-manifest.json',root/f'{prefix}_manifest.json')
files=sorted([*root.glob('*.zip'),*root.glob('*_manifest.json')])
(root/f'{prefix}_SHA256SUMS').write_text(''.join(f'{hashlib.sha256(f.read_bytes()).hexdigest()}  {f.name}\n' for f in files))
PY
sums="$release_dir/terraform-provider-opnsense_${version}_SHA256SUMS"
sign_args=(--batch --local-user "$GPG_FINGERPRINT")
if [[ -n "${GPG_PASSPHRASE_FILE:-}" ]]; then
  sign_args+=(--pinentry-mode loopback --passphrase-file "$GPG_PASSPHRASE_FILE")
fi
gpg "${sign_args[@]}" --output "$sums.sig" --detach-sign "$sums"
gpg --verify "$sums.sig" "$sums"
(cd "$release_dir" && shasum -a 256 -c "$(basename "$sums")")
gh release create "v$version" "$release_dir"/*.zip "$release_dir"/*_manifest.json "$sums" "$sums.sig" \
  --repo "$release_repo" --target "$release_commit" --draft --title "v$version" \
  --notes-file RELEASE-NOTES.md
