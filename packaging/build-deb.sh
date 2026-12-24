#!/bin/sh
set -eu

version=${1:-0.1.0}
output=${2:-"chirp-go_${version}_$(dpkg --print-architecture).deb"}
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

root="$work/root"
mkdir -p "$root/DEBIAN" "$root/usr/bin" "$root/usr/share/applications" \
	"$root/usr/share/metainfo"

go build -trimpath -ldflags="-s -w" -o "$root/usr/bin/chirp-go" ./cmd/chirp
go build -trimpath -ldflags="-s -w" -o "$root/usr/bin/chirpc-go" ./cmd/chirpc
cp packaging/chirp "$root/usr/bin/chirp"
cp packaging/chirpc "$root/usr/bin/chirpc"
cp packaging/debian/com.chirpmyradio.chirp.desktop "$root/usr/share/applications/"
cp packaging/debian/com.chirpmyradio.chirp.metainfo.xml "$root/usr/share/metainfo/"

awk 'found || /^Package:/ { found = 1; print }' packaging/debian/control |
	sed -e "s/^Version:.*/Version: $version/" \
		-e "s/^Architecture:.*/Architecture: $(dpkg --print-architecture)/" \
		-e 's/^Depends:.*/Depends: libc6, libgtk-4-1/' \
		-e 's/^Description:/Description:/' \
		>"$root/DEBIAN/control"
dpkg-deb --build --root-owner-group "$root" "$output" >/dev/null
printf '%s\n' "$output"
