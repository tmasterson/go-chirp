#!/bin/sh
set -eu

work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
log="$work/args"

cat >"$work/go" <<'EOF'
#!/bin/sh
printf 'go:%s\n' "$*" >"$CHIRP_TEST_LOG"
EOF
cat >"$work/python" <<'EOF'
#!/bin/sh
printf 'python:%s\n' "$*" >"$CHIRP_TEST_LOG"
EOF
chmod +x "$work/go" "$work/python"

CHIRP_TEST_LOG="$log" CHIRP_GO_CLIENT="$work/go" \
	CHIRP_PYTHON_CLIENT="$work/python" ./packaging/chirp tests/images/Generic_CSV.csv
grep -q '^go:' "$log"

CHIRP_TEST_LOG="$log" CHIRP_GO_CLIENT="$work/go" \
	CHIRP_PYTHON_CLIENT="$work/python" ./packaging/chirp unsupported.img
grep -q '^python:' "$log"

CHIRP_TEST_LOG="$log" CHIRP_GO_CLIENT="$work/go" \
	CHIRP_PYTHON_CLIENT="$work/python" CHIRP_FORCE_PYTHON=1 \
	./packaging/chirp tests/images/Generic_CSV.csv
grep -q '^python:' "$log"

printf '%s\n' "Dual-runtime launcher checks passed."
