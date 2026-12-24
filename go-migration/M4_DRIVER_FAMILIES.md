# M4 driver family coverage

## M4-01: file-backed and generic formats

The Generic CSV family is migrated through `internal/driver/generic_csv.go`.
The implementation accepts UTF-8 BOMs, comments, omitted optional columns, and
the CHIRP CSV memory schema. Golden fixture coverage uses
`tests/images/Generic_CSV.csv`; malformed headers, malformed values, canonical
round trips, and edited memories are tested in
`internal/driver/pilot_test.go`.

The Go implementation intentionally canonicalizes output and does not claim
preservation of comments or unknown columns.

## M4-02: well-understood serial protocols

The Baofeng UV-5R/UV-6 family is migrated through the shared clone block
protocol. UV-6 uses its own identification magic and normalizes both the
8-byte and 12-byte identification responses before decoding the common memory
map. Deterministic fake-transport traces cover download and upload framing;
the Baofeng UV-6 hardware capture and timings are recorded in
`go-migration/M0_BASELINE.md`.

Hardware validation remains limited to the successful M0 UV-6 capture; no
write operation is performed against physical hardware by automated tests.
