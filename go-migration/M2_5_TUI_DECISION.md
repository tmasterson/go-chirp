# M2.5 terminal client decision

The terminal client uses `github.com/gdamore/tcell/v2` at `v2.13.10`.
Tcell is actively maintained, supports keyboard and resize events across
Unix, SSH terminals, and Windows consoles, and is Apache-2.0 licensed. The
project remains on tcell v2 rather than v3 because the current Go baseline is
1.24 and tcell v3 requires a newer Go toolchain.

The application-owned `internal/tui` layer keeps tcell types out of radio,
driver, storage, and application-service packages. `NoColor` uses the same
rendering path with default terminal styles, and `RenderPlain` provides a
deterministic text representation for accessible and test environments.
