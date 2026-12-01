#!/usr/bin/env bash
set -euo pipefail

src=$(git rev-parse --show-toplevel)
revision=$(git rev-parse HEAD)
short=$(git rev-parse --short=7 HEAD)
# Numeric SemVer prerelease identifiers cannot have leading zeroes.
while [[ "$short" =~ ^0[0-9]+$ && "${#short}" -lt 40 ]]; do
  short=${revision:0:${#short}+1}
done
version="1.0.0-$short"
target="ghcr.io/${GITHUB_REPOSITORY,,}:$version"
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
cd "$work"
cp "$src/LICENSE" "$src/README.md" .
platforms=(linux_amd64 linux_arm64 linux_arm darwin_amd64 darwin_arm64 windows_amd64)
for platform in "${platforms[@]}"; do
  os=${platform%_*}
  arch=${platform#*_}
  binary="terraform-provider-vdsina_v$version"
  if [[ "$os" == windows ]]; then binary+=.exe; fi
  CGO_ENABLED=0 GOOS="$os" GOARCH="$arch" GOARM=7 go -C "$src" build \
    -trimpath -ldflags='-s -w' -o "$work/$binary" .
  # Keep archive checksums stable when the same commit is rebuilt.
  touch -d "@$(git -C "$src" show -s --format=%ct HEAD)" "$binary" LICENSE README.md
  archive="terraform-provider-vdsina_${version}_${platform}.zip"
  TZ=UTC zip -qX "$archive" "$binary" LICENSE README.md
  oras push --oci-layout "layout:$platform" --artifact-platform "$os/$arch" \
    --artifact-type application/vnd.opentofu.provider-target "$archive:archive/zip"
done
oras manifest index create --oci-layout "layout:$version" "${platforms[@]}" \
  --artifact-type application/vnd.opentofu.provider \
  --annotation "org.opencontainers.image.source=https://github.com/$GITHUB_REPOSITORY" \
  --annotation "org.opencontainers.image.revision=$revision"
oras cp --from-oci-layout "layout:$version" "$target"
echo "version=$version" >> "$GITHUB_OUTPUT"
