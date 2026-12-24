# M6 hardening evidence

## Parser hardening

- CSV and `CHIRPIMG` parsers now have fuzz targets.
- Image sections are bounded to 64 MiB and envelope totals are checked before
  slicing.
- Legacy image input is read-only and is never rewritten implicitly.
- Driver protocol reads and writes are context-aware and bounded.

Run the hardening checks with:

```sh
make fuzz
make race
make profile
go vet ./...
```

The 2026-12-24 run passed all three fuzz targets for 10 seconds each:
radio model validation, CSV parsing, and image-envelope decoding. The same
run passed targeted race tests. Baseline benchmarks on the development host
were approximately 274 microseconds and 115 KiB per Generic CSV decode, and
3.1 microseconds and 13 KiB per image-envelope decode.

## Security review scope

The Go path does not execute image contents, invoke shell commands from
drivers, or evaluate imported data. Network and serial operations remain
explicit application-service operations, with cancellation and bounded
protocol reads. Crash reports are local mode-0600 files and contain no upload
endpoint.

Known exception: the Python fallback retains the broader legacy dependency and
driver surface. It remains isolated behind the M5 dispatcher and is not
silently replaced by a partial Go implementation.
