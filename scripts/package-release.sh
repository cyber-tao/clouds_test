#!/usr/bin/env bash
# Build release assets for clouds-test (CGO disabled, 6 targets) and SHA256SUMS.
# Usage: scripts/package-release.sh [--version VERSION] [--output DIR] [-h|--help]
#   --version  value injected into main.version (default: dev)
#   --output   output directory (default: dist); created if missing, existing
#              files are not deleted
set -euo pipefail

version=dev
output=dist

usage() { sed -n '2,6p' "$0" | sed 's/^# \{0,1\}//'; }

while [ $# -gt 0 ]; do
  case "$1" in
    --version) [ $# -ge 2 ] || { echo "missing value for --version" >&2; exit 2; }; version=$2; shift 2 ;;
    --output)  [ $# -ge 2 ] || { echo "missing value for --output" >&2; exit 2; }; output=$2; shift 2 ;;
    -h|--help) usage; exit 0 ;;
    *) echo "unknown argument: $1" >&2; usage >&2; exit 2 ;;
  esac
done

case "$version" in
  ''|*[!A-Za-z0-9._+-]*) echo "invalid version: only [A-Za-z0-9._+-] allowed" >&2; exit 2 ;;
esac

root=$(cd "$(dirname "$0")/.." && pwd)
mkdir -p "$output"
output=$(cd "$output" && pwd)
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

ldflags="-s -w -X main.version=$version"
cd "$root"

build() { # goos goarch outfile
  CGO_ENABLED=0 GOOS=$1 GOARCH=$2 go build -trimpath -ldflags "$ldflags" -o "$3" .
}

assets=()
for arch in amd64 arm64; do
  name="clouds-test-windows-$arch.exe"
  build windows "$arch" "$output/$name"
  assets+=("$name")
done

for os in darwin linux; do
  for arch in amd64 arm64; do
    dir="$work/$os-$arch"
    mkdir -p "$dir"
    build "$os" "$arch" "$dir/clouds-test"
    name="clouds-test-$os-$arch.tar.gz"
    tar --mode=0755 --owner=0 --group=0 --numeric-owner -C "$dir" -cf - clouds-test | gzip -n > "$output/$name"
    assets+=("$name")
  done
done

(cd "$output" && sha256sum "${assets[@]}" > SHA256SUMS)
echo "Wrote ${#assets[@]} assets and SHA256SUMS to $output"
