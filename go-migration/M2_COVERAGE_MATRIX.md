# M2 Go driver coverage matrix

| Driver | Source fixture | Detection | Decode/edit | Encode | Live protocol | Settings/sub-devices | Limitation |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `Generic_CSV` | `tests/images/Generic_CSV.csv` | Yes | Yes | Yes | N/A | File fields | Canonical CSV output does not preserve comments or unknown columns. |
| `Baofeng_UV-5R` | `tests/images/Baofeng_UV-5R.img` | Yes | Main memories | Legacy bytes | Fake-tested main blocks | Basic channel fields | Auxiliary firmware/settings areas are preserved but not edited. |
| `Baofeng_UV-6` | `tests/images/Baofeng_UV-5R.img` | Yes | Main memories | Legacy bytes | Fake-tested UV-6 family blocks | Basic channel fields | Hardware validation is limited to the M0 capture; auxiliary settings are preserved but not edited. |
| `Yaesu_FTM-300DR` | `tests/images/Yaesu_FTM-300DR.img` | Yes | Raw preservation | Raw preservation | Not yet ported | Raw-size setting | Memory/settings decoding remains a later parity task. |
| `Yaesu_FTM-350` | `tests/images/Yaesu_FTM-350.img` | Yes | Raw preservation | Raw preservation | Not yet ported | Left/right boundary exposed | Memory/settings decoding remains a later parity task. |

The matrix is intentionally explicit: a driver marked “raw preservation” can
be opened and safely copied without claiming decoded-field parity.

The Yaesu FTM-300DR and FTM-350 entries are the M4-03 settings-heavy and
multi-device boundary. Their raw-preserving behavior is an explicit supported
limitation, not an unverified parity claim.
