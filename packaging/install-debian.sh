#!/bin/sh
set -eu

project_root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
install_prefix=${PREFIX:-/usr/local}
build_dir=$(mktemp -d)
trap 'rm -rf "$build_dir"' EXIT

as_root()
{
	if [ "$(id -u)" -eq 0 ]; then
		"$@"
	elif command -v sudo >/dev/null 2>&1; then
		sudo "$@"
	else
		printf '%s\n' "This installer must run as root or have sudo available." >&2
		exit 1
	fi
}

if [ ! -r /etc/os-release ]; then
	printf '%s\n' "Unable to identify the operating system." >&2
	exit 1
fi

# shellcheck disable=SC1091
. /etc/os-release
case "${ID:-}" in
	debian|ubuntu|linuxmint)
		;;
	*)
		printf 'Unsupported operating system: %s\n' "${PRETTY_NAME:-unknown}" >&2
		printf '%s\n' "This installer supports Debian and Debian-based systems." >&2
		exit 1
		;;
esac

as_root apt-get update
as_root env DEBIAN_FRONTEND=noninteractive apt-get install --yes \
	build-essential \
	ca-certificates \
	git \
	golang-go \
	libgirepository1.0-dev \
	libgtk-4-dev \
	pkg-config

if ! command -v go >/dev/null 2>&1; then
	printf '%s\n' "Go was not installed successfully." >&2
	exit 1
fi

go_version=$(go version | awk '{print $3}' | sed 's/^go//')
case "$go_version" in
	1.2[4-9]*|1.[3-9][0-9]*|[2-9].*)
		;;
	*)
		printf 'Go 1.24 or newer is required; found Go %s.\n' "$go_version" >&2
		exit 1
		;;
esac

cd "$project_root"
go mod download
go build -trimpath -ldflags="-s -w" -o "$build_dir/chirp-go" ./cmd/chirp
go build -trimpath -ldflags="-s -w" -o "$build_dir/chirpc-go" ./cmd/chirpc

as_root install -D -m 0755 "$build_dir/chirp-go" \
	"$install_prefix/bin/chirp-go"
as_root install -D -m 0755 "$build_dir/chirpc-go" \
	"$install_prefix/bin/chirpc-go"
as_root install -D -m 0644 packaging/debian/com.chirpmyradio.chirp.metainfo.xml \
	"$install_prefix/share/metainfo/com.chirpmyradio.chirp.metainfo.xml"
as_root install -D -m 0644 chirp/share/chirp.svg \
	"$install_prefix/share/icons/hicolor/scalable/apps/com.chirpmyradio.chirp.svg"

# The Go client is the primary application on this installation.
desktop_file="$build_dir/com.chirpmyradio.chirp.desktop"
sed 's/^Exec=chirp %F$/Exec=chirp-go %F/' \
	packaging/debian/com.chirpmyradio.chirp.desktop >"$desktop_file"
as_root install -D -m 0644 "$desktop_file" \
	"$install_prefix/share/applications/com.chirpmyradio.chirp.desktop"

printf 'Installed CHIRP Go to %s/bin.\n' "$install_prefix"
printf 'Run %s/bin/chirp-go or %s/bin/chirpc-go.\n' \
	"$install_prefix" "$install_prefix"
