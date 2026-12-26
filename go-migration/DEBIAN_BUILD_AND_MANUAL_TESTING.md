# Debian package build and manual testing

This guide covers the native Debian package, the Go GTK4/TUI clients, and the
Python fallback used for drivers that are not yet migrated.

## 1. Install build prerequisites

On Debian or Ubuntu:

```sh
sudo apt update
sudo apt install \
  golang \
  build-essential \
  pkg-config \
  libgtk-4-dev \
  libgirepository1.0-dev \
  dpkg-dev \
  python3 \
  python3-pip \
  orca \
  at-spi2-core \
  dbus-x11
```

Install the Python CHIRP fallback separately when testing unported drivers:

```sh
python3 -m pip install -e '.[test,wx]'
```

For serial-radio testing, add the test user to the serial-device group and
start a new login session:

```sh
sudo usermod -aG dialout "$USER"
```

## 2. Run repository checks

From the repository root:

```sh
make check
make race
make profile
./packaging/check-debian.sh
./packaging/test-launchers.sh
```

The full fuzz suite is:

```sh
make fuzz
```

## 3. Build the Debian package

Build a local package with:

```sh
./packaging/build-deb.sh 0.1.0
```

This creates a package named similar to:

```text
chirp-go_0.1.0_amd64.deb
```

Inspect its metadata and contents:

```sh
dpkg-deb --info chirp-go_0.1.0_amd64.deb
dpkg-deb --contents chirp-go_0.1.0_amd64.deb
```

Install it with dependency resolution:

```sh
sudo apt install ./chirp-go_0.1.0_amd64.deb
```

The package installs:

| Command | Purpose |
| --- | --- |
| `chirp` | Format-aware dispatcher |
| `chirp-go` | Go GTK4 client |
| `chirpc` | Go terminal launcher |
| `chirpc-go` | Go terminal client |

The Python fallback is supplied by the Python CHIRP distribution. Set
`CHIRP_PYTHON_CLIENT` or `CHIRP_PYTHON_CLI` if its executable is not named
`chirp-python` or `chirpc-python`.

## 4. Upgrade test

The repository smoke test builds two package versions and checks Debian
version ordering and installed paths:

```sh
./packaging/test-debian.sh
```

For an installed-package upgrade test:

```sh
sudo apt install ./chirp-go_0.1.0_amd64.deb
./packaging/build-deb.sh 0.2.0
sudo apt install ./chirp-go_0.2.0_amd64.deb
dpkg-query -W -f='${Version}\n' chirp-go
```

Verify that user data remains unchanged. The package must not rewrite
`*.img` or `*.csv` files during installation or upgrade.

## 5. GTK manual test in MATE

Start from a terminal inside the repository or use the installed command.
Use the exact fixture name, including capitalization:

```sh
go run ./cmd/chirp tests/images/Generic_CSV.csv
```

After package installation, use:

```sh
chirp tests/images/Generic_CSV.csv
```

Verify:

1. The GTK window opens and the title, radio label, memory list, name entry,
   Save, Validate, Cancel, progress, and status controls are visible.
2. The first memory is selected. Use arrow keys to move selection.
3. Edit a memory name, press Enter, and confirm the row updates.
4. Press `F6` and confirm validation status appears.
5. Use Save and confirm the file is written and the status changes to saved.
6. Start an operation, press `Escape`, and confirm it reports cancellation.
7. Open an invalid path and confirm an error appears while the application
   remains usable.

## 6. Orca and high-contrast checks

Start Orca in the same desktop session:

```sh
orca --replace
```

With Orca enabled, verify that it identifies:

- the application window;
- action buttons and their labels;
- the memory list and selected row;
- the memory-name entry;
- progress and status text;
- validation and error messages.

Verify keyboard-only navigation with `Tab`, `Shift+Tab`, arrow keys, `Enter`,
`F6`, and `Escape`.

Enable high contrast where supported:

```sh
gsettings set org.gnome.desktop.a11y.interface high-contrast true
```

Repeat the checks and confirm that selection, labels, errors, and status text
remain readable. Restore the setting afterward if desired:

```sh
gsettings set org.gnome.desktop.a11y.interface high-contrast false
```

Record results in `go-migration/M3_ACCESSIBILITY_CHECKLIST.md`.

## 7. TUI and Python fallback checks

Run the Go terminal client:

```sh
chirpc tui tests/images/Generic_CSV.csv
```

Verify arrow keys and `j`/`k` navigation, `q`/Escape quit, resize handling,
and `--no-color`.

Force the Python fallback for compatibility testing:

```sh
CHIRP_FORCE_PYTHON=1 chirp tests/images/unsupported-driver.img
CHIRP_FORCE_PYTHON=1 chirpc --help
```

For a migrated fixture, confirm the dispatcher chooses Go:

```sh
chirp tests/images/Generic_CSV.csv
```

For an unported fixture, confirm it uses the configured Python executable:

```sh
CHIRP_PYTHON_CLIENT=chirp-python \
  chirp tests/images/Yaesu_FTM-300DR.img
```

## 8. Physical-radio validation

Only perform upload tests on a disposable radio image and a radio that can be
recovered from a known-good backup.

1. Connect the radio and identify the serial device.
2. Confirm the user has permission to access it.
3. Download an image using the Python client or existing CHIRP workflow.
4. Compare the image against the expected fixture and record timing.
5. For UV-6 validation, use the documented `Baofeng_UV-6` identity and record
   the result in `go-migration/M0_BASELINE.md`.
6. Do not upload unless a verified backup exists.

The Go UV-5R/UV-6 protocol tests use fake transports; they do not replace
physical-radio validation.

## 9. Report failures

Capture:

- distribution and architecture;
- `go version`, `pkg-config --modversion gtk4`, and package version;
- exact command and fixture;
- terminal output and crash-report path;
- whether Go or Python was selected;
- accessibility and serial-device conditions.

Crash reports are written with restrictive permissions under
`$XDG_STATE_HOME/chirp/crashes/`, or
`~/.local/state/chirp/crashes/` when `XDG_STATE_HOME` is unset.
