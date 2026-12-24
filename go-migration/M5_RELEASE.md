# M5 dual-runtime release

The release contains both runtimes:

| Command | Role |
| --- | --- |
| `chirp-go` | Go GTK4 client for migrated pilot formats |
| `chirpc-go` | Go terminal client |
| `chirp-python` | Python GTK fallback for unported drivers |
| `chirpc-python` | Python CLI fallback for unported drivers |
| `chirp` | Dispatcher: Go for migrated formats, Python otherwise |
| `chirpc` | Go CLI by default; `CHIRP_FORCE_PYTHON=1` selects Python |

The dispatcher currently selects Go for Generic CSV, Baofeng UV-5R, and
Baofeng UV-6 images. All other inputs use the Python fallback so unsupported
settings, sub-devices, and hardware protocols are not silently lost.

Set `CHIRP_FORCE_PYTHON=1` to bypass Go for troubleshooting or compatibility
testing. Set `CHIRP_GO_CLIENT` and `CHIRP_PYTHON_CLIENT` when the binaries are
installed outside the package defaults.

The Go-default gate is based on the M3 accessibility checklist, M4 family
coverage matrix, and M4 Debian package/upgrade checks. The Python fallback
remains part of the supported release and is not removed.

The Debian package supplies the Go clients and dispatchers. The Python
fallback is supplied by the existing Python CHIRP distribution and is selected
through the documented environment variables; this avoids silently replacing
the Python driver library with an incomplete Go implementation.
