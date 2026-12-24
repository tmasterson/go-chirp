# M6 Python retirement decision

## Decision

Do not remove the Python runtime in M6. Keep it as the supported fallback for
drivers not yet represented in the Go coverage matrix.

## Retirement gates

A Python driver family may be retired only when all of the following are
available in Go:

1. Detection and representative image fixtures.
2. Decoded memory/settings parity or an explicitly approved limitation.
3. Encode/round-trip tests and, for live radios, protocol traces plus hardware
   validation.
4. GTK/TUI workflow coverage and accessibility evidence.
5. Debian/package and upgrade coverage.

The current Go matrix meets these gates for Generic CSV and the Baofeng
UV-5R/UV-6 pilot family only. Yaesu FTM-300DR and FTM-350 remain
raw-preserving pilots; the remaining Python drivers remain supported.

Fixtures, protocol traces, and the Python source are retained as compatibility
archives even after an individual family qualifies for retirement.
