# Copilot instructions for CHIRP

## Build, test, and lint

The project supports Python 3.10+ and uses setuptools. Install the package and
test dependencies with:

```bash
python -m pip install -e '.[test]'
```

For the wxPython desktop application, also install the `wx` extra:

```bash
python -m pip install -e '.[test,wx]'
```

The Nix development shell in `flake.nix` creates a virtual environment,
installs CHIRP editable, and supplies wxPython and development tools.

The canonical tox environments are:

```bash
tox -e style
tox -e unit
tox -e driver
tox
```

`style` runs `tools/cpep8.py` and mypy over `chirp/`. `unit` runs the focused
unit-test suite under `tests/unit`; `driver` runs the generated driver tests in
`tests/test_drivers.py`. The driver suite can be accelerated with:

```bash
tox -e fast-driver
```

Run a single test or a subset directly with pytest, for example:

```bash
python -m pytest -q tests/unit/test_csv.py
python -m pytest -q tests/unit/test_csv.py::TestCSV::test_read
python -m pytest -q tests/test_drivers.py -k 'UV5R'
```

The test configuration enables strict xfail handling. Known driver failures
are listed in `tests/xfails.txt`; a test that starts passing must be removed
from that file. Driver tests use radio images from `tests/images/` and are
assembled during pytest collection by importing all drivers.

For localization changes, rebuild the catalogs and compiled messages with:

```bash
make -C chirp/locale clean all
```

The repository's pre-submit checks are also captured by
`tools/check_commit.sh`; it validates style-related policy, localization
updates, driver test-image requirements, line endings, and commit formatting
against a base revision.

## Architecture

- `chirp/chirp_common.py` defines the stable, vendor-neutral data model:
  memories, radio features, modes, tones, tuning steps, settings, and common
  validation/conversion behavior. Changes to shared mode or field semantics
  affect interoperability between all drivers.
- `chirp/directory.py` is the driver registry and discovery layer. Importing
  modules under `chirp/drivers/` executes their registration decorators.
  Detection maps radio classes to vendor/model identifiers and handles image
  metadata, model compatibility, and generic CSV fallback.
- `chirp/drivers/` contains one protocol adapter per radio family/model.
  Clone-mode drivers translate between a serial protocol or saved image and
  the common `Memory`/settings model. `bitwise.py`, `memmap.py`, and driver
  `MEM_FORMAT` definitions support parsing binary memory maps; file-backed and
  network-backed radios use the corresponding common abstractions instead.
- `chirp/cli/` exposes command-line radio listing, image/memory inspection,
  serial download/upload, and editing operations. `chirp/wxui/` is the
  wxPython application, organized around editor panels and background radio
  threads; it consumes the same driver and common-model APIs rather than
  implementing radio protocols itself.
- `chirp/sources/` provides external repeater/network data sources that are
  converted into radio-compatible results. `chirp/share/` and
  `chirp/stock_configs/` contain packaged resources and stock channel
  configurations.
- `tests/` contains broad behavior tests and generated driver tests.
  `tests/base.py` supplies image-backed driver fixtures and state restoration;
  `tests/unit/` contains focused unit tests, often using `RadioTest` and a
  `VENDOR_MODEL` image. Test images are part of the driver compatibility
  contract, not disposable fixtures.

## Repository-specific conventions

- New or changed drivers should preserve the common radio model and implement
  the translation at the driver boundary (`get_memory`, `set_memory`,
  `process_mmap`, `sync_in`, and `sync_out` as applicable). Prefer
  `memmap.MemoryMapBytes`; legacy string memory maps are not supported by the
  strict byte-mode tests.
- Driver modules must not import or manipulate GUI components and must not
  spawn external commands. Keep protocol and radio-specific logic in
  `chirp/drivers/`; do not put UI behavior there.
- New drivers need a representative image under `tests/images/` and should be
  covered by the generated driver tests. Do not modify a driver and its test
  image together when that would hide a possible image-format compatibility
  break.
- Driver classes are registered with decorators in `chirp.directory`; use the
  existing `VENDOR`, `MODEL`, optional `VARIANT`, feature-reporting, and
  compatibility patterns. Avoid new `model_compat` entries unless preserving
  already-published identifiers is necessary.
- Shared enumerations and serialized values in `chirp_common.py` are
  compatibility surfaces. In particular, keep universal modes and common
  memory fields stable so memories can be moved between vendors.
- Translatable UI strings use `_()` and must be literal strings. Update
  translation catalogs when changing translatable text; do not silently leave
  generated locale changes out of a localization change.
- Follow the repository's policy enforced by `tools/check_commit.sh`: no new
  uses of `six`, `future`, or `past`, no `eval()`, no `print()` in application
  code, no new `MemoryMap` uses where `MemoryMapBytes` is appropriate, and
  retain GPLv3 licensing headers for source files that include license text.
- Preserve Unix line endings and the existing formatting/style checks. Avoid
  adding files to `tools/cpep8.manifest` or `tools/cpep8.blacklist` as a way to
  bypass the checker.
