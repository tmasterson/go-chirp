# M3 accessibility checklist

The GTK4 client keeps the editor model independent from widgets so keyboard
selection and focus can be tested without a display server.

## Automated checks

- [x] List controls use GTK list semantics and support keyboard selection.
- [x] Memory name editing is available from the keyboard through the entry's
  activate action.
- [x] Save and validation actions have visible labels, tooltips, and keyboard
  accelerators.
- [x] Progress and status controls expose readable text.
- [x] Open, save, validation, and editor updates use `internal/app.Service`.
- [x] File operations execute in goroutines and return to the GLib main context.

## Manual checks

Run `go run ./cmd/chirp tests/images/Generic_CSV.csv` on a Linux desktop with
Orca enabled, then verify:

1. Orca identifies the window, action buttons, memory list, name entry,
   progress indicator, and status text.
2. Tab and arrow navigation reaches every action and preserves the selected
   memory.
3. High-contrast themes preserve readable labels, selection, and error text.
4. An invalid or unreadable image reports an error in the status area and the
   application remains usable.

## Current execution result

Headless verification completed on 2026-12-23 using Xvfb without GLX,
`dbus-run-session`, and the GTK pilot fixture:

- [x] Native GTK build and UI tests pass with `go test -tags gtk ./internal/ui ./cmd/chirp`.
- [x] The valid pilot image launches and registers with AT-SPI.
- [x] An unreadable image launches the shell and reaches the error-recovery path.
- [x] Orca starts and connects to the AT-SPI registry.
- [x] High-contrast is enabled with
  `gsettings get org.gnome.desktop.a11y.interface high-contrast`.
- [x] Keyboard-only selection and editing are covered by
  `internal/ui/model_test.go`.

The Xvfb server must be started with `-extension GLX` on this host because
the default GLX path crashes in the installed Radeon stack.

Manual desktop verification was subsequently completed in MATE with Orca
enabled; the window controls, memory list, keyboard navigation, high-contrast
presentation, and error recovery behaved as expected.
