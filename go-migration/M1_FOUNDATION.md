# M1 Go foundation

The Go foundation is intentionally dependency-free. The core model and driver
support packages do not require GTK, serial hardware, or Python.

## Developer commands

Run these from the repository root:

```bash
make check       # gofmt check, go vet, and unit tests
make race        # race-enabled unit tests
make fuzz        # ten-second radio-model fuzz run
```

CI runs all four commands on the minimal core packages.

## Compatibility snapshots

`cmd/chirp-compare` compares one Go snapshot with one Python snapshot:

```bash
go run ./cmd/chirp-compare go.json python.json
```

Each input is JSON with raw bytes encoded as hexadecimal and decoded fields
represented as strings:

```json
{
  "raw_hex": "01020304",
  "fields": {
    "memory.0.frequency_hz": "146520000",
    "memory.0.mode": "FM",
    "settings.power_save": "true"
  }
}
```

The report lists sorted field differences and contiguous differing byte
ranges. A mismatch is written as JSON and returns exit status 1; malformed
input returns exit status 2.
