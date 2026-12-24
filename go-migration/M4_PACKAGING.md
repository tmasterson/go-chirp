# M4 packaging and migration

## Debian-family package

The native package metadata is under `packaging/debian/`. It installs the GTK
client as `chirp-go` behind the `chirp` dispatcher, the terminal client as
`chirpc-go` behind the `chirpc` launcher, a desktop entry, and
AppStream metadata. The upgrade path is file-compatible: existing CHIRP image
and CSV files remain user-owned data and are never rewritten during install.
Crash reports are written with mode 0600 under
`$XDG_STATE_HOME/chirp/crashes/` (or `~/.local/state/chirp/crashes/`).

Validate packaging metadata with:

```sh
./packaging/check-debian.sh
```

Build and exercise an upgrade pair on a Debian-family host with:

```sh
./packaging/test-debian.sh
```

For a source-package build, use `dpkg-buildpackage -us -uc` from a Debian
packaging worktree containing the `packaging/debian/` files.

## Snap and Flatpak evaluation

Snap and Flatpak are evaluation artifacts only and are not release
dependencies. `snap/snapcraft-go.yaml` documents the required serial-device
plugs; `packaging/flatpak/com.chirpmyradio.chirp.yml` documents the required
serial-device and home/network permissions. Both paths need device-access
validation and an accessibility smoke test on their target desktop.

**Decision: no-go as release dependencies for M4.** Native Debian packaging is
the supported path because it provides the clearest serial-device permissions,
Orca/AT-SPI integration, and upgrade behavior. Snap/Flatpak can be revisited
after a reproducible sandbox build and hardware-access test are available.
