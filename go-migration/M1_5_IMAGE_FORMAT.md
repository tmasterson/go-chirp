# Versioned image envelope

The Go image envelope is binary and uses big-endian integers:

| Offset | Size | Meaning |
| ---: | ---: | --- |
| 0 | 8 | ASCII magic `CHIRPIMG` |
| 8 | 2 | Envelope version (`1`) |
| 10 | 2 | Header length (`26`) |
| 12 | 2 | Driver ID length |
| 14 | 4 | Metadata length |
| 18 | 4 | Vendor payload length |
| 22 | 4 | CRC-32/IEEE |

The checksum covers the first 22 header bytes followed by the driver ID,
metadata, and payload. Metadata and payload are length-delimited, so unknown
vendor bytes remain outside the canonical model boundary. The decoder accepts
raw non-envelope bytes as version-zero legacy images and never rewrites them
implicitly.
