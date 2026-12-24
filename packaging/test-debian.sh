#!/bin/sh
set -eu

work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
old=$(./packaging/build-deb.sh 0.1.0 "$work/chirp-old.deb")
new=$(./packaging/build-deb.sh 0.2.0 "$work/chirp-new.deb")
dpkg-deb --info "$old" | grep -q 'Version: 0.1.0'
dpkg-deb --info "$new" | grep -q 'Version: 0.2.0'
dpkg-deb --contents "$new" >"$work/contents"
grep -q './usr/bin/chirp-go$' "$work/contents"
grep -q './usr/bin/chirp$' "$work/contents"
dpkg --compare-versions 0.2.0 gt 0.1.0
printf '%s\n' "Debian package build and upgrade metadata checks passed."
