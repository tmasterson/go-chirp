#!/bin/sh
set -eu

test -f packaging/debian/control
test -f packaging/debian/rules
test -x packaging/debian/rules
test -f packaging/debian/com.chirpmyradio.chirp.desktop
test -f packaging/debian/com.chirpmyradio.chirp.metainfo.xml
grep -q '^Package: chirp-go$' packaging/debian/control
grep -q '^Exec=chirp %F$' packaging/debian/com.chirpmyradio.chirp.desktop
test -x packaging/chirp
test -x packaging/chirpc
printf '%s\n' "Debian packaging metadata is complete."
