# M0 Baseline and Migration Charter

Date: 2026-12-23
Repository: `tmasterson/go-chirp`
Branch: `development`
Baseline commit: `683ea3b`

## M0 status

M0 is complete. The software baseline, pilot selection, and representative
serial timing are recorded below.

| Item | Status | Evidence |
| --- | --- | --- |
| M0-01 commands and toolchain | Complete | This document, “Commands” and “Environment” |
| M0-02 driver/image inventory | Complete | `go-migration/driver-inventory.json` |
| M0-03 pilot selection | Complete | “Pilot drivers” below |
| M0-04 performance baseline | Complete | “Performance baseline” below |
| M0-05 platform/toolchain decision | Complete, provisional GTK floor | “Migration decisions” below |

## Environment

| Tool or capability | Observed baseline |
| --- | --- |
| Python | 3.13.5 |
| Go | go1.24.4 linux/amd64 |
| Git | 2.47.3 |
| GCC | 14.2.0 |
| Orca | `/usr/bin/orca` available |
| curses headers | Available |
| GTK4 development package | Not available (`pkg-config --modversion gtk4` fails) |
| gettext tools | Not available (`xgettext`, `msgfmt`, `msgmerge`, `msginit`) |
| Nix | Not available |
| Serial hardware | Baofeng UV-6 attached on `/dev/ttyUSB0` |

The system Python environment is externally managed by PEP 668. The test
baseline was run in the temporary isolated environment `.venv-m0`, created
with:

```bash
python3 -m venv .venv-m0
.venv-m0/bin/python -m pip install -e '.[test]'
```

The temporary environment should be removed after M0 review:

```bash
rm -rf .venv-m0
```

## Commands

The repository-defined canonical commands are:

```bash
tox -e style
tox -e unit
tox -e driver
tox
tox -e fast-driver
make -C chirp/locale clean all
```

They are defined by `tox.ini` and `chirp/locale/Makefile`. `tox` is not
installed in the baseline system, so direct pytest commands were used after
installing the declared `test` extra:

```bash
.venv-m0/bin/python -m pytest -q tests/unit
.venv-m0/bin/python -m pytest -q tests/unit/test_csv.py
CHIRP_TESTIMG='Baofeng_UV-5R.img Yaesu_FTM-300DR.img Yaesu_FTM-350.img' \
  .venv-m0/bin/python -m pytest -q tests/test_drivers.py \
  --disable-warnings -n 2 --dist=loadscope
```

The standalone CSV command is not a clean baseline because five tests rely on
the translation function `_` being initialized by another test path. This is
an existing test-isolation issue, not a migration result. The full unit suite
has a separate external-data issue described below.

## Inventory

The machine-readable inventory in `driver-inventory.json` records registered
IDs, classes, modules, driver kinds, formats, fixtures, and detection gaps.
The baseline counts are:

| Category | Count |
| --- | ---: |
| Driver modules | 218 |
| Registered driver IDs | 627 |
| Registered modules | 204 |
| Clone registrations | 584 |
| Live registrations | 35 |
| File-backed registrations | 8 |
| `.img` image fixtures | 391 |
| Unit-test files | 56 |
| Locale catalogs | 18 |
| Stock CSV configurations | 21 |
| Registered auxiliary formats | 27 |

All 391 `.img` fixture names resolve to registered IDs. There are 187
non-live registered IDs without an exact same-name image fixture; these are
candidate aliases, variants, or models sharing images and require review
during the later driver inventory phase rather than being treated as missing
coverage automatically.

## Pilot drivers

The pilot set covers the required architectural cases while keeping the first
port small:

| Driver | Category | Fixture | Why it is a pilot |
| --- | --- | --- | --- |
| `Generic_CSV` | File-backed | `tests/images/Generic_CSV.csv` | Text format, broad canonical model, no serial dependency |
| `Baofeng_UV-5R` | Byte-oriented clone | `tests/images/Baofeng_UV-5R.img` | Small binary map with serial clone behavior and settings |
| `Yaesu_FTM-300DR` | Settings-heavy clone | `tests/images/Yaesu_FTM-300DR.img` | Large map, settings schema, checksums, and many memories |
| `Yaesu_FTM-350` | Multi-device clone | `tests/images/Yaesu_FTM-350.img` | One image exposes two sub-devices and shared metadata behavior |

## Test baseline

The pilot driver command completed with:

```text
139 passed, 37 skipped, 5 xfailed, 3 xpassed
```

The full unit command completed with:

```text
1314 passed, 13 skipped, 4 failed
```

All four failures are RepeaterBook network tests. The configured data endpoint
returned HTTP 403, leaving no memories to inspect. They are external-service
failures, not Go migration failures.

The standalone `tests/unit/test_csv.py` command completed with:

```text
16 passed, 5 failed
```

The five failures are caused by `NameError: name '_' is not defined` on
error/logging paths. The same issue does not affect the pilot driver command
because the test collection path initializes `_`.

## Performance baseline

Measurements were made in one Python process after importing all drivers.
They are comparative baselines, not release targets.

| Operation | Result |
| --- | ---: |
| Import/register 627 IDs | 167.9 ms |
| Generic CSV load | 12.4 ms |
| Generic CSV save | 0.7 ms |
| Baofeng UV-5R load | 38.5 ms |
| Baofeng UV-5R save | 0.1 ms |
| Yaesu FTM-300DR load | 404.0 ms |
| Yaesu FTM-300DR save | 0.4 ms |
| Yaesu FTM-350 load | 257.1 ms |
| Yaesu FTM-350 save | 0.3 ms |
| Yaesu FTM-350 sub-device discovery | 598.5 ms |
| Benchmark process maximum RSS | 175,856 KiB |

The FTM-300DR memory read loop covered 999 memories; the UV-5R covered 128.
The FTM-350 exposes two sub-devices. Save outputs were written to temporary
files and removed after measurement.

Serial timing used a Baofeng UV-6 on `/dev/ttyUSB0` with the registered
`Baofeng_UV-6` driver. The three bounded read-only download attempts produced:

| Trial | Result | Elapsed | Image |
| ---: | --- | ---: | ---: |
| 1 | Success | 15.926 s | 6,321 bytes |
| 2 | No response | 8.575 s | None |
| 3 | Success | 15.934 s | 6,321 bytes |

The two successful images had the same SHA-256:
`4406b13b65ba30e969924181207cfb9dabefbcdaa9302422d69b3cf4a794cc36`, and
were detected as `BaofengUV6Radio`. The command was bounded at 30 seconds and
performed no upload or write operation. The CLI returns status 1 after its
download path even when the image is saved; image existence and driver
detection were used as the success checks.

## Migration decisions

- **Core language:** Go 1.24.x initially, with the exact patch version pinned
  by CI and updated deliberately.
- **Desktop UI:** GTK4 using maintained Go bindings, isolated behind an
  application-owned adapter. GTK4/GLib minimum versions remain provisional
  until the binding prototype and target distribution matrix are tested in M1.
- **Terminal UI:** optional curses-style client, with library selection tracked
  by M2.5-01. It must share application services with GTK and the CLI.
- **Initial platform target:** Linux first, with native distribution packages
  and AT-SPI/Orca validation on Debian-family systems. Keep the core and
  drivers platform-neutral for later Windows/macOS clients.
- **Packaging:** retain the existing Python application during migration and
  produce native Linux packaging first. Do not make Snap or Flatpak release
  dependencies yet: neither is available in the baseline Debian environment,
  and their sandbox/integration behavior may affect screen readers. Hold both
  for a later packaging and accessibility evaluation. Evaluate native
  Windows/macOS packaging after pilot parity.
- **Compatibility:** preserve vendor/model/variant IDs, legacy `.img` reading,
  raw vendor payloads, and image fixtures. Do not make the Go application
  replace Python until the coverage matrix and accessibility gates pass.
- **Licensing:** retain GPLv3 for the project and review every Go/GTK/TUI
  dependency for GPLv3-compatible terms before adoption.

## M0 follow-up

1. Review the 187 non-live IDs without exact image names and classify aliases,
   shared-image models, and genuine fixture gaps.
2. Remove `.venv-m0` after preserving the test output in this document.
3. Begin M1-01 and M1-02; do not start driver ports before the canonical Go
   model and compatibility harness interfaces are reviewed.
