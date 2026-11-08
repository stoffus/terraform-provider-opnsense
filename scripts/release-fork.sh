#!/usr/bin/env bash
set -euo pipefail
# Build and publish a pinned fork release plus Terraform network-mirror metadata.
# Requires go, python3, git, and authenticated gh. Run only from a clean checkout.
version="${1:?Usage: scripts/release-fork.sh VERSION}"
[[ "$version" =~ ^[0-9]+\.[0-9]+\.[0-9]+-ha\.[0-9]+$ ]] || exit 2
[[ -z "$(git status --porcelain)" ]] || { echo 'Commit changes before releasing.' >&2; exit 1; }
release_repo=stoffus/terraform-provider-opnsense
release_commit="$(git rev-parse HEAD)"
release_dir="$(mktemp -d)"
trap 'rm -rf "$release_dir"' EXIT
for platform in linux_amd64 darwin_arm64; do
  mkdir -p "$release_dir/$platform"
  CGO_ENABLED=0 GOOS="${platform%_*}" GOARCH="${platform#*_}" go build -trimpath \
    -ldflags "-s -w -X main.version=$version -X main.opnsenseProviderName=registry.terraform.io/stoffus/opnsense" \
    -o "$release_dir/$platform/terraform-provider-opnsense_v$version" .
done
python3 - "$release_dir" "$version" <<'PY'
import sys,pathlib,zipfile,hashlib,base64,json
root=pathlib.Path(sys.argv[1]);version=sys.argv[2];archives={};sums=[]
for platform in ['linux_amd64','darwin_arm64']:
    binary=next((root/platform).iterdir());name=f'terraform-provider-opnsense_{version}_{platform}.zip'
    with zipfile.ZipFile(root/name,'w',compression=zipfile.ZIP_DEFLATED) as z:z.write(binary,binary.name)
    digest=hashlib.sha256((root/name).read_bytes()).hexdigest();sums.append(f'{digest}  {name}\n')
    line=f'{hashlib.sha256(binary.read_bytes()).hexdigest()}  {binary.name}\n'
    h1='h1:'+base64.b64encode(hashlib.sha256(line.encode()).digest()).decode()
    archives[platform]={'url':f'https://github.com/stoffus/terraform-provider-opnsense/releases/download/v{version}/{name}','hashes':[h1]}
(root/f'{version}.json').write_text(json.dumps({'archives':archives},indent=2)+'\n')
(root/'SHA256SUMS').write_text(''.join(sums))
PY
gh release create "v$version" "$release_dir"/*.zip "$release_dir/SHA256SUMS" \
  --repo "$release_repo" --target "$release_commit" --title "v$version" \
  --notes 'Fork release: API service accounts, sensitive API keys, and source-scoped Unbound policies. Linux amd64 and macOS arm64 binaries are available through the provider-mirror branch.'
# Preserve earlier mirror versions so pinned deployments remain reproducible.
git clone --quiet --single-branch --branch provider-mirror "https://github.com/$release_repo.git" "$release_dir/mirror" 2>/dev/null || {
  mkdir "$release_dir/mirror"
  git -C "$release_dir/mirror" init -q -b provider-mirror
  git -C "$release_dir/mirror" remote add origin "https://github.com/$release_repo.git"
}
mirror_path="$release_dir/mirror/registry.terraform.io/stoffus/opnsense"
mkdir -p "$mirror_path"
cp "$release_dir/$version.json" "$mirror_path/$version.json"
python3 - "$mirror_path" <<'PY'
import pathlib,sys,json
p=pathlib.Path(sys.argv[1]);versions={f.stem:{} for f in p.glob('*.json') if f.name!='index.json'}
(p/'index.json').write_text(json.dumps({'versions':versions},indent=2)+'\n')
PY
git -C "$release_dir/mirror" add registry.terraform.io
git -C "$release_dir/mirror" commit -m "Publish provider mirror metadata for $version"
git -C "$release_dir/mirror" push origin provider-mirror
