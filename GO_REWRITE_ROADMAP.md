# CHIRP Go Rewrite Plan and Roadmap

## Decision

Target **Go with GTK4**, not Qt3.

GTK4 is the better fit for this project because its standard widgets expose
accessibility information to assistive technologies and its Linux accessibility
path is AT-SPI. Qt3 is obsolete, has no viable modern Go ecosystem, and would
create avoidable portability, security, packaging, and accessibility debt.

Use maintained Go GTK4 bindings behind a small application-owned UI adapter
layer. Do not let binding-specific types leak into the domain, radio, or
storage packages. Pin the GTK major/minor version in CI and document the
minimum system GTK/GLib versions for supported distributions.

## Goals and non-goals

### Goals

- Preserve the existing radio/image behavior and file compatibility.
- Improve accessibility for keyboard, screen-reader, high-contrast, and
  low-vision users.
- Separate radio protocols, domain rules, persistence, and presentation so
  each can be tested independently.
- Make serial operations cancellable, observable, and safe from the UI thread.
- Reduce startup and idle memory costs without sacrificing driver coverage.
- Support a maintainable Go toolchain, reproducible builds, and native Linux
  packaging first, with later Windows/macOS options.

### Non-goals

- A flag-day rewrite of every driver.
- Changing the shared memory semantics, radio identifiers, or image formats
  merely to make the Go port simpler.
- Reproducing every wxPython layout pixel-for-pixel.
- Replacing working protocol implementations without image- and hardware-
  backed evidence.

## Current system to preserve

The Python application has four important contracts:

1. `chirp/chirp_common.py` defines the vendor-neutral memory, settings,
   feature, mode, tone, and validation model.
2. `chirp/directory.py` discovers and registers driver modules, detects images,
   and handles compatibility identifiers.
3. `chirp/drivers/` translates serial protocols and binary images to and from
   the common model. `bitwise.py`, `memmap.py`, and driver `MEM_FORMAT`
   definitions are central to this work.
4. `chirp/cli/`, `chirp/wxui/`, and `chirp/sources/` provide interfaces and
   data sources over the same driver model.

`tests/images/` and the generated tests in `tests/test_drivers.py` are
compatibility fixtures. They must become golden fixtures for the Go
implementation, not be discarded during the port.

## Recommended driver and image strategy

The current Python design is reliable but couples several responsibilities in
one driver class: registration, model detection, serial protocol, mutable
memory-map parsing, common-model conversion, and image persistence. The Go
rewrite should separate these concerns.

### Driver package shape

Use a small descriptor plus explicit interfaces instead of filesystem globbing
and import-time registration side effects:

```text
internal/drivers/yaesu/ft60/
  descriptor.go       identity, capabilities, formats, supported operations
  detect.go           image and optional serial probes
  image.go            image codec and legacy-format handling
  protocol.go         serial download/upload protocol
  model.go            common Memory/Settings conversion
  driver_test.go      golden and protocol tests
```

Each driver should expose:

- `Descriptor`: stable vendor/model/variant ID, aliases, extensions,
  capabilities, and protocol family.
- `Probe`: cheap, bounded detection using filename, extension, magic, size, or
  metadata before attempting deeper parsing.
- `ImageCodec`: decode/encode a stored image while preserving unknown bytes.
- `LiveProtocol`: optional serial operations over the shared `Transport`.
- `ModelAdapter`: conversion between vendor representation and the canonical
  radio model.

Generate or maintain a compile-time registry of descriptors. Registration must
be deterministic and inspectable without constructing every radio or importing
every driver at startup. Optional third-party drivers can be added later
through a documented process, but avoid Go's platform-sensitive `plugin`
mechanism for the built-in application.

### Driver-family reuse

Extract shared wire formats and codecs only after multiple drivers prove they
share the same protocol. Keep model-specific behavior in thin adapters over a
family package. This avoids both duplicated protocol code and a misleading
“universal driver” abstraction that becomes a collection of exceptions.

Keep these boundaries explicit:

```text
Transport -> protocol family -> model adapter -> canonical radio model
file bytes -> image codec   -> model adapter -> canonical radio model
```

A live radio session and a saved image should be separate implementations that
can share a model adapter. This permits testing image behavior without serial
hardware and prevents file loading from accidentally opening a port.

### Image representation

Keep the original vendor payload as the source of truth. The canonical
`Memory` model is an editing view, not a replacement for unknown vendor bytes.
An image codec should therefore:

- retain unknown and reserved bytes;
- expose a typed model for supported fields;
- preserve vendor-specific settings and fields in an explicitly namespaced
  extension map;
- report normalization or lossy conversions as warnings;
- distinguish “unchanged raw image” from “edited and re-encoded image.”

For new Go-created images, define a versioned container envelope with an
explicit header, payload length, metadata length, schema version, and checksum.
Keep the vendor payload separate from application metadata. Continue reading
the current magic-plus-base64 metadata format for compatibility, but write a
new format only behind a compatibility decision and migration tests. Never
silently rewrite a legacy image just because it was opened and saved.

Use metadata for provenance and editor state—driver ID, variant, source
format, application version, comments, and warnings—not for data required to
decode the vendor payload. The payload must remain independently recoverable.

### Detection and compatibility

Detection should proceed from least invasive to most invasive:

1. explicit user-selected driver;
2. trusted image metadata and registered aliases;
3. extension, size, magic, and bounded header probes;
4. codec validation and model consistency checks;
5. serial identification only when the user explicitly requests hardware
   detection.

Return a ranked set of candidates with reasons when detection is ambiguous.
Do not instantiate every driver and swallow exceptions as the normal
discovery path. Preserve old vendor/model identifiers through aliases and
versioned compatibility mappings.

### Fixture and test organization

Add a machine-readable fixture manifest rather than deriving driver identity
only from image filenames. Each fixture should record the driver ID, source
format, expected metadata, expected feature summary, and whether byte-for-byte
round-tripping is required. Keep real captures, synthetic edge cases, and
protocol traces in separate fixture classes.

Every migrated driver should test:

- detection without hardware;
- decode and canonical-model expectations;
- edit and encode behavior;
- preservation of unknown bytes;
- malformed/truncated input;
- live protocol behavior through a fake transport;
- legacy image compatibility.

## Target architecture

Use a layered Go module with strict dependency direction:

```text
cmd/chirp/                 GTK4 application entry point
cmd/chirpc/                CLI entry point
internal/ui/               GTK4 views, actions, models, accessibility helpers
internal/tui/              curses-style terminal client and key bindings
internal/app/              use cases, commands, jobs, cancellation, events
internal/radio/            vendor-neutral Memory, Settings, Features, formats
internal/driver/           driver interfaces, registry, detection
internal/drivers/<vendor>/ protocol and image implementations
internal/storage/          image files, CSV, metadata, atomic writes
internal/sources/          repeater/network source clients
internal/serial/           serial transport, tracing, mock transport
internal/i18n/              gettext/catalog integration
internal/compat/            Python/legacy comparison tools during migration
testdata/                   copied or normalized golden images and fixtures
```

The dependency rule is one-way: GTK and terminal clients depend on application
services; services depend on radio/driver/storage interfaces; drivers do not
depend on GTK, terminal rendering, or application widgets. The CLI, GTK
application, and terminal client should call the same application services.

### Core interfaces

Define these before porting substantial drivers:

- `Radio`: metadata, features, memory access, settings, sync-in, sync-out.
- `MemoryStore`: indexed memory and special-channel operations.
- `Driver`: stable vendor/model/variant identity, formats, detection, and
  construction.
- `Transport`: serial I/O, deadlines, cancellation, tracing, and test doubles.
- `ImageCodec`: decode/encode and metadata detection for file-backed radios.
- `Job`: progress, warnings, cancellation, and typed errors.

Prefer immutable snapshots at UI boundaries. A driver may use mutable parsing
state internally, but the application should receive explicit results and
never expose a driver-owned buffer to a GTK model.

## Accessibility requirements

Accessibility is a release criterion, not a later polish phase.

- Use standard GTK4 controls wherever possible; do not draw interactive
  widgets manually.
- Every control must have a visible label or an explicit accessible label,
  role, description, and state where the default is insufficient.
- All workflows must be keyboard-complete: open/import, radio selection,
  memory navigation, editing, validation, download, upload, save, cancel, and
  error recovery.
- Use logical focus order and preserve focus after model refreshes.
- Expose table/list headers, row/column coordinates, selection state, and
  validation errors to assistive technology.
- Never communicate a result only through color, animation, or log output.
- Keep progress, warnings, and serial errors available as readable status
  messages and actionable dialogs.
- Test with AT-SPI inspection tools and Orca on Linux, plus high-contrast and
  keyboard-only scenarios.

Add accessibility checks to each UI vertical slice. Do not defer them until
the final migration when widget choices and data models are expensive to
change.

## Roadmap

### Phase 0: baseline and migration charter

**Exit criteria**

- Record the supported Python behavior and current test commands.
- Inventory drivers by protocol family, image format, hardware risk, and test
  image availability.
- Select a representative pilot set: one simple file-backed driver, one
  byte-oriented clone driver, one settings-heavy driver, and one multi-device
  driver.
- Capture startup time, memory use, image load/save time, and serial operation
  behavior for the pilot set.
- Agree on supported operating systems, GTK4/GLib versions, Go version, and
  licensing for chosen bindings.

Do not delete or substantially refactor the Python implementation in this
phase.

### Phase 1: Go foundation and compatibility harness

**Deliverables**

- Add a Go module and reproducible developer commands.
- Implement typed domain models for memories, settings, features, tones,
  modes, errors, and radio identity.
- Implement byte-oriented memory-map primitives and checksums needed by the
  pilot drivers.
- Build a Python-vs-Go fixture harness that compares decoded memories,
  settings, metadata, and re-encoded image bytes.
- Add serial transport interfaces with a deterministic fake transport and
  trace replay.
- Add CI for formatting, vet/static analysis, unit tests, race tests, and
  golden fixture comparisons.

**Exit criteria**

- The Go model can round-trip representative existing images without changing
  bytes except for explicitly documented normalization.
- No GTK dependency is required to run core or driver tests.

### Phase 1.5: driver SDK and image contract

**Deliverables**

- Define `Descriptor`, `Probe`, `ImageCodec`, `LiveProtocol`, `ModelAdapter`,
  and `Transport` interfaces.
- Implement the deterministic built-in registry and ranked detection API.
- Add the versioned image-envelope design and a legacy `.img` reader without
  changing existing files.
- Add fixture manifests and the Python-vs-Go comparison harness for raw bytes,
  decoded fields, metadata, and unknown-byte preservation.
- Port one simple file-backed driver and one clone driver using the separated
  interfaces before scaling out driver work.

**Exit criteria**

- A driver can be tested and used without GTK, without a serial device, and
  without importing unrelated drivers.
- Opening and saving an unchanged legacy image preserves its original payload.
- Ambiguous and malformed images return typed, actionable detection errors.

### Phase 2: driver registry, storage, and CLI vertical slice

**Deliverables**

- Port directory registration, model lookup, image detection, compatibility
  aliases, generic CSV handling, and atomic image writes.
- Port the CLI first because it exercises the domain and drivers without UI
  complexity.
- Port the pilot drivers end-to-end, including download/upload where safe.
- Add structured errors and progress events that both CLI and GTK can consume.

**Exit criteria**

- `chirpc` can list drivers, detect/open pilot images, inspect/edit memories,
  and save them.
- Existing Python tests and Go golden tests agree for the pilot drivers.
- Serial actions have timeouts, cancellation, and no UI-thread dependency.

### Phase 2.5: optional curses terminal client

Provide a terminal client for users who prefer a keyboard-driven interface,
headless environments, SSH sessions, or systems where GTK is unavailable.
Treat “curses” as a client presentation choice, not a second application
architecture.

**Deliverables**

- Add a terminal UI package using a maintained Go terminal/input library with
  a narrow adapter for screen size, colors, input events, and redraws.
- Add an explicit launcher option such as `chirp --client=tui` (and document
  the equivalent subcommand if a separate binary is preferred).
- Share application services, validation, jobs, cancellation, and typed errors
  with the GTK client and `chirpc`; do not call drivers directly from widgets.
- Implement accessible terminal workflows: radio/image selection, memory
  browsing and editing, settings, import/export, download/upload, progress,
  cancellation, and error recovery.
- Provide configurable key bindings, a no-color mode, a compact layout for
  small terminals, and a readable mode that does not rely on color or
  inverse-video alone.
- Add deterministic input/render tests using a fake terminal and snapshot
  views at several terminal sizes.

**Exit criteria**

- The pilot workflows can be completed over a local terminal and SSH without
  GTK or a display server.
- Resizing, narrow terminals, unavailable colors, interrupted input, and
  cancellation do not corrupt the current image or leave a job running.
- Terminal and GTK clients produce identical application-service results for
  the same operation.
- The default client remains explicit and predictable; selecting the terminal
  client never silently changes radio or storage behavior.

### Phase 3: GTK4 shell and accessible editor

**Deliverables**

- Create the GTK application shell: window, actions, menus, recent files,
  status area, and settings/preferences.
- Build an accessible memory editor using GTK list/table-compatible controls,
  explicit labels, keyboard actions, and stable selection/focus handling.
- Add radio selection, import/open/save, validation display, and job progress.
- Run all radio work through the application job service, never in the GTK
  main loop.
- Add screen-reader smoke tests and a manual accessibility test script.

**Exit criteria**

- A keyboard-only user can complete the pilot workflows.
- Orca can identify controls, table structure, selection, progress, and errors.
- UI tests use mocked application services and do not require a physical radio.

### Phase 4: incremental driver migration

Port drivers in risk-ranked batches:

1. File-backed and generic formats.
2. Well-understood serial protocols with strong image coverage.
3. Shared vendor protocol families, extracting common Go packages only after
   two or more drivers demonstrate the same wire format.
4. Settings-heavy and multi-device radios.
5. Rare or hardware-sensitive drivers, ported only with maintainers and
   representative hardware or trace fixtures.

For every driver:

- Preserve its vendor/model/variant identifier.
- Port detection before upload support.
- Compare decoded fields and round-trip image behavior against Python.
- Add or retain a representative image and protocol trace.
- Document unsupported features explicitly rather than silently dropping them.

### Phase 5: dual-runtime release and migration

- Ship the Go CLI and GTK application alongside the Python application.
- Keep the Python application as the fallback for unported drivers.
- Publish a driver coverage matrix and clear per-driver limitations.
- Provide conversion/import tooling only where byte-level compatibility is
  proven.
- Gather accessibility and crash reports before changing the default launcher.

### Phase 6: deprecation and hardening

- Make the Go application the default only after feature coverage and
  accessibility exit criteria are met.
- Freeze new Python-only driver work except urgent compatibility fixes.
- Remove Python components only when their drivers, sources, tests, and
  packaging equivalents are covered in Go.
- Keep a read-only archive of migration fixtures and protocol traces.
- Perform release profiling, race testing, fuzzing of image parsers, and
  security review of all imported/network data.

## Efficiency and maintainability rules

- Discover drivers through an explicit registry; avoid importing every driver
  on the GTK startup path unless detection requires it.
- Keep image parsing allocation-conscious, use bounded readers, and avoid
  repeated encode/decode cycles while editing.
- Serialize operations per radio/transport, but allow independent image
  editing and source queries to run concurrently.
- Use context cancellation and deadlines for every serial and network job.
- Batch UI model updates and preserve stable row identities to avoid expensive
  redraws and focus loss.
- Prefer generated protocol codecs only when the format is stable and the
  generated code remains reviewable; keep unusual bit layouts in clear,
  table-driven code.
- Use typed errors with vendor/model and operation context. Never turn a
  failed upload or parse into a success-shaped empty result.
- Keep GTK, Go binding, and OS integration code out of driver packages.
- Keep terminal input/rendering and key-binding code out of driver packages.

## Testing and quality gates

Every migrated component should have:

- Pure unit tests for domain validation and conversions.
- Golden image tests for decode, edit, encode, and metadata compatibility.
- Protocol tests using fake serial transports and replayable traces.
- Cancellation, timeout, malformed-input, and partial-I/O tests.
- Race tests for job/event delivery.
- Fuzz tests for image and CSV parsers.
- UI tests for keyboard navigation, focus preservation, validation, and
  accessible names/roles/states.

The migration is ready for a release only when the Go and Python results agree
for the supported driver matrix, no critical accessibility workflow is
regressed, and unsupported drivers are clearly identified.

## Trackable implementation steps

Use the following status markers in this file or in linked issues:

- `[ ]` not started
- `[>]` in progress
- `[x]` complete
- `[!]` blocked or needs a decision

An item is complete only when its stated artifact and verification evidence
exist. Keep one issue or pull request per independently reviewable item where
practical, and preserve these IDs in issue titles and commit messages.

### M0 — baseline and decisions

| Status | ID | Step | Depends on | Completion evidence |
| --- | --- | --- | --- | --- |
| [x] | M0-01 | Record the current Python build, style, unit, driver, and localization commands. | — | Reproducible command log checked into migration notes or an issue. |
| [x] | M0-02 | Inventory registered drivers, aliases, formats, protocol families, sub-devices, and test images. | M0-01 | Machine-readable inventory with missing-image and duplicate-ID reports. |
| [x] | M0-03 | Classify drivers by migration risk and select four pilot drivers. | M0-02 | Approved pilot list covering file-backed, clone, settings-heavy, and multi-device cases. |
| [x] | M0-04 | Capture baseline startup, image load/save, memory use, and representative serial timings. | M0-03 | Versioned baseline report with hardware/fixture details. |
| [x] | M0-05 | Decide supported OSes, Go version, GTK4/GLib floor, binding, packaging targets, and license constraints. | M0-03 | Written decision record accepted by maintainers. |

### M1 — Go foundation

| Status | ID | Step | Depends on | Completion evidence |
| --- | --- | --- | --- | --- |
| [x] | M1-01 | Add the Go module, formatting, vet/static-analysis, test, race, and fuzz commands. | M0-05 | CI runs the commands on a minimal core package. |
| [x] | M1-02 | Implement typed radio identity, memory, feature, tone, mode, setting, warning, and error models. | M0-02 | Model tests cover representative existing values and validation failures. |
| [x] | M1-03 | Implement bounded byte readers/writers, checksums, and memory-map primitives. | M1-02 | Unit tests cover bounds, endianness, truncation, and checksum errors. |
| [x] | M1-04 | Define `Transport` with deadlines, cancellation, tracing, and a deterministic fake. | M1-01 | Protocol tests can run without a serial device. |
| [x] | M1-05 | Build the Python-vs-Go comparison harness for decoded fields and raw bytes. | M1-02, M1-03 | Harness reports field-level and byte-range differences. |

### M1.5 — driver SDK and image contract

| Status | ID | Step | Depends on | Completion evidence |
| --- | --- | --- | --- | --- |
| [x] | M1.5-01 | Define `Descriptor`, `Probe`, `ImageCodec`, `LiveProtocol`, and `ModelAdapter` interfaces. | M1-02, M1-04 | Interface review confirms no GTK or CLI dependencies. |
| [x] | M1.5-02 | Implement a deterministic built-in driver registry and ranked detection API. | M1.5-01 | Registry output is stable and ambiguous detection returns candidates/reasons. |
| [x] | M1.5-03 | Specify the versioned image envelope, checksum, metadata boundary, and legacy read path. | M1-03, M1.5-01 | Format specification and compatibility tests exist. |
| [x] | M1.5-04 | Create fixture manifests for driver ID, source format, expected fields, and round-trip policy. | M0-02, M1-05 | All pilot fixtures are discoverable from the manifest. |
| [x] | M1.5-05 | Port one simple file-backed driver through the separated interfaces. | M1.5-01–04 | Detection, decode, edit, encode, and malformed-input tests pass. |
| [x] | M1.5-06 | Port one clone driver with fake-transport protocol tests. | M1.5-01–05 | Download/upload traces and image round-trip tests pass without hardware. |

### M2 — CLI and pilot drivers

| Status | ID | Step | Depends on | Completion evidence |
| --- | --- | --- | --- | --- |
| [x] | M2-01 | Implement application services for open, detect, edit, validate, save, download, and upload. | M1.5-05, M1.5-06 | CLI and future clients use the same service API. |
| [x] | M2-02 | Implement Go `chirpc` commands for listing drivers and inspecting/editing images. | M2-01 | Scripted CLI smoke tests pass on pilot fixtures. |
| [x] | M2-03 | Port the remaining pilot drivers, including settings and sub-device behavior. | M2-01, M1.5-04 | Python and Go comparison harness reports approved parity. |
| [x] | M2-04 | Add atomic writes, backup behavior, typed errors, progress, and cancellation. | M2-01 | Failure-injection tests show no corrupted output or orphaned jobs. |
| [x] | M2-05 | Publish the first Go driver coverage matrix and known limitations. | M2-02, M2-03 | Matrix is generated or checked by CI and included in release artifacts. |

### M2.5 — optional curses terminal client

| Status | ID | Step | Depends on | Completion evidence |
| --- | --- | --- | --- | --- |
| [x] | M2.5-01 | Select and verify a maintained terminal input/rendering library and license. | M0-05 | Decision record includes terminal, SSH, color, and Windows behavior. |
| [x] | M2.5-02 | Implement terminal screen, input, key-binding, resize, and no-color adapters. | M2-01, M2.5-01 | Fake-terminal tests cover several sizes and input sequences. |
| [x] | M2.5-03 | Add `chirp --client=tui` or an equivalent explicit launcher. | M2.5-02 | CLI selection is documented and does not change storage/driver behavior. |
| [x] | M2.5-04 | Implement accessible terminal workflows for pilot operations. | M2.5-02, M2-03 | Keyboard-only workflow completes over SSH with readable status/errors. |
| [x] | M2.5-05 | Verify cancellation, resize, interrupted input, and terminal teardown. | M2.5-04 | Integration tests leave no active jobs or corrupted images. |

### M3 — GTK4 application

| Status | ID | Step | Depends on | Completion evidence |
| --- | --- | --- | --- | --- |
| [x] | M3-01 | Add GTK4 application shell, actions, menus, recent files, and status area. | M0-05, M2-01 | Application starts with mocked services on supported Linux targets. |
| [x] | M3-02 | Implement the accessible memory editor and stable selection/focus model. | M3-01, M2-03 | Keyboard navigation and model tests pass at supported sizes. |
| [x] | M3-03 | Integrate radio selection, import/open/save, validation, progress, and cancel. | M3-02, M2-04 | End-to-end pilot workflows pass without blocking the GTK loop. |
| [x] | M3-04 | Run AT-SPI/Orca, high-contrast, keyboard-only, and error-recovery checks. | M3-03 | Accessibility checklist and defect results are recorded. |

### M4–M6 — scale, release, and retirement

| Status | ID | Step | Depends on | Completion evidence |
| --- | --- | --- | --- | --- |
| [x] | M4-01 | Migrate file-backed and generic format families. | M2-05, M3-03 | Family coverage and golden tests meet the release threshold. |
| [x] | M4-02 | Migrate well-understood serial protocol families. | M4-01 | Protocol traces and hardware validation are recorded. |
| [x] | M4-03 | Migrate settings-heavy, multi-device, and hardware-sensitive drivers. | M4-02 | Coverage matrix documents parity or explicit limitations. |
| [x] | M4-04 | Add native Linux packaging, upgrade paths, crash reporting, and user-facing migration docs. | M3-04, M4-01 | Install/upgrade tests pass on supported Debian-family targets. |
| [x] | M4-05 | Evaluate Snap and Flatpak packaging and accessibility integration without making either a release dependency. | M4-04 | Screen-reader, device-access, sandbox, and upgrade results are documented with a go/no-go decision. |
| [x] | M5-01 | Ship Go GTK and TUI clients alongside Python fallback. | M4-04 | Release artifact contains both paths and fallback guidance. |
| [x] | M5-02 | Make Go the default only after coverage and accessibility gates pass. | M4-03, M5-01 | Maintainer approval references coverage and accessibility reports. |
| [x] | M6-01 | Fuzz image parsers and run race, performance, and security hardening. | M4-03 | CI reports are clean or documented exceptions are approved. |
| [x] | M6-02 | Decide Python retirement per component, preserving fixtures and compatibility readers. | M5-02, M6-01 | Retirement checklist and support policy are published. |

### M7 — complete memory and settings editing

The current GTK and TUI clients are pilot shells. M7 makes them usable as
editors by exposing the common memory fields first, then driver-specific fields
only when the selected radio advertises support.

GTK and TUI are required to remain feature-equivalent. A capability may not be
implemented only in one client; both clients must expose every supported
operation through the shared application services, with client-appropriate
controls and key bindings.

| Status | ID | Step | Depends on | Completion evidence |
| --- | --- | --- | --- | --- |
| [ ] | M7-01 | Extend the shared editor model and application service for all common memory fields: frequency, name, mode, duplex, offset, tones, DTCS, power, skip, comment, and empty-channel state. | M2-01, M6-02 | Field-level edit, validation, undo/revert, dirty-state, and round-trip tests pass for every pilot format. |
| [ ] | M7-02 | Add GTK controls for all supported common memory fields with feature-driven visibility, typed validation, and accessible labels. | M7-01, M3-04 | Keyboard and screen-reader workflows edit, validate, revert, and save a complete pilot memory. |
| [ ] | M7-03 | Add TUI forms, key bindings, field navigation, and no-color rendering for the same common memory fields. | M7-01, M2.5-05 | Fake-terminal tests and an SSH workflow demonstrate parity with GTK service results. |
| [ ] | M7-04 | Add shared settings editing and per-driver settings presentation for settings that are decoded and safely encodable. | M7-01, M4-03 | Settings edit/validate/round-trip tests pass, with unsupported settings shown explicitly as read-only. |
| [ ] | M7-05 | Add batch memory operations, import/export, and explicit save/revert behavior without losing unknown vendor bytes. | M7-01–04 | Failure-injection and golden-image tests show edits are atomic and preserve unsupported data in both clients. |
| [ ] | M7-06 | Add a GTK/TUI feature-parity matrix covering open, detect, radio and port selection, memory/settings editing, validation, import/export, save, download, upload, progress, cancel, and error recovery. | M7-01–05 | CI and client tests reject an operation that is available in only one interface. |

### M8 — radio and serial-port workflows

| Status | ID | Step | Depends on | Completion evidence |
| --- | --- | --- | --- | --- |
| [ ] | M8-01 | Implement serial-port discovery and a shared port configuration model with platform-specific names, permissions, and connection errors. | M1-04, M7-01 | Fake and host-level tests cover discovery, unavailable ports, permissions, and cancellation. |
| [ ] | M8-02 | Add explicit vendor/model/variant selection plus automatic detection as a selectable alternative. | M1.5-02, M8-01 | GTK and TUI can list supported radios, explain probe failures, and retain the user selection through the shared service. |
| [ ] | M8-03 | Add guided download and upload workflows for the selected radio and port, including confirmation, backup, progress, cancellation, and recovery. | M2-04, M8-01–02 | GTK and TUI complete the same fake-transport workflows without blocking and never upload without explicit confirmation. |
| [ ] | M8-04 | Add radio/session status, reconnect, and multi-device/sub-device selection where the driver supports it. | M4-03, M8-02 | UV-6 and Yaesu multi-device tests cover selection, status, and safe cancellation. |
| [ ] | M8-05 | Document and test serial permissions, device access, and physical-radio safety procedures on supported platforms. | M8-03 | Manual test report and package/device-access checks are recorded. |

### M9 — driver parity and broader coverage

| Status | ID | Step | Depends on | Completion evidence |
| --- | --- | --- | --- | --- |
| [ ] | M9-01 | Complete decoded and encoded memory/settings parity for the Generic CSV and Baofeng UV-5R/UV-6 families. | M7-04, M8-03 | Python-vs-Go comparison, golden round trips, and live protocol traces meet the approved parity threshold. |
| [ ] | M9-02 | Replace Yaesu raw-preserving pilot adapters with editable memory/settings adapters, including FTM-300DR and FTM-350 sub-devices. | M7-04, M8-04 | Field-level parity, checksums, multi-device tests, and documented hardware validation pass. |
| [ ] | M9-03 | Prioritize and migrate the next driver families using coverage, user demand, and protocol risk, retaining Python fallback for incomplete families. | M9-01–02 | Published priority list, representative fixtures, and per-family limitations are checked in. |
| [ ] | M9-04 | Add generated capability matrices so GTK, TUI, CLI, and validation expose the same supported fields for each driver. | M7-02–04, M9-01–03 | CI rejects capability drift between adapters and clients. |

### M10 — production editor release

| Status | ID | Step | Depends on | Completion evidence |
| --- | --- | --- | --- | --- |
| [ ] | M10-01 | Run complete GTK accessibility, keyboard-only, high-contrast, and error-recovery validation across the full editor workflow. | M7-02, M7-06, M8-03, M9-04 | Updated AT-SPI/Orca checklist covers every feature-parity operation, including editing, radio selection, serial errors, upload confirmation, and recovery. |
| [ ] | M10-02 | Run complete TUI accessibility and terminal compatibility validation over local terminals and SSH. | M7-03, M7-06, M8-03, M9-04 | Fake-terminal, narrow-screen, no-color, interrupted-input, and real SSH reports cover the same feature set as GTK. |
| [ ] | M10-03 | Validate package upgrades, backups, crash reporting, and migration behavior for full editing and live-radio workflows. | M8-03, M9-04 | Debian/package and regression suites pass without modifying user files unexpectedly. |
| [ ] | M10-04 | Publish the full editor support matrix and revise Python retirement decisions by driver family. | M9-03, M10-01–03 | Release documentation identifies complete, limited, and Python-fallback driver families. |

## Suggested milestones

| Milestone | Outcome |
| --- | --- |
| M0 | Baseline inventory, support policy, pilot drivers, and compatibility fixtures |
| M1 | Go domain, memory maps, transport interfaces, and comparison harness |
| M1.5 | Separated driver SDK, deterministic registry, and versioned image contract |
| M2 | Pilot drivers plus functional Go CLI |
| M2.5 | Optional curses terminal client using the shared application services |
| M3 | Accessible GTK4 shell and memory editor |
| M4 | First production-ready Go release with documented driver coverage |
| M5 | Majority driver-family migration and Go default application |
| M6 | Python retirement decision based on coverage, accessibility, and support data |
| M7 | Complete feature-equivalent memory/settings editing and application workflows in GTK and TUI |
| M8 | Select serial ports and radios; support safe download/upload workflows in both clients |
| M9 | Expand driver parity and expose capability-driven fields consistently |
| M10 | Release-ready full editor with accessibility, packaging, and fallback gates |

Each milestone should be delivered as independently reviewable vertical slices,
not as a large branch that leaves the application unusable for months.

## Immediate next actions

1. Start M7-01 by enumerating the common memory fields already decoded by each
   pilot adapter and the fields that require driver work.
2. Implement one complete editable memory form in GTK and TUI against the same
   service API, using Generic CSV as the first end-to-end reference.
3. Define the serial-port and explicit-radio selection interfaces before adding
   platform-specific discovery code.
4. Build the GTK/TUI feature-parity matrix before marking any M7 or M8 feature
   complete; keep Python fallback enabled for unsupported driver capabilities.

## Tracking rules

- Update each status marker when work starts, is blocked, or is merged.
- Link completed items to their pull request, test report, or decision record;
  do not mark an item complete from a design discussion alone.
- Do not advance a dependent item while its prerequisite is `[!]` without
  recording the accepted exception.
- Review the tracker at each milestone release and split any item that cannot
  be completed and reviewed independently.
- Do not mark a client feature complete until the equivalent operation works in
  both GTK and TUI through the shared application-service API.
