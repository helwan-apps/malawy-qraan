#!/usr/bin/env bash
set -uo pipefail
cd "$(dirname "$0")" || exit 1

OUT="build-report.txt"
FAILED=0

run_check() {
    local label="$1"
    shift
    local log status
    log="$(mktemp)"
    printf '\n== %s ==\n' "$label"
    "$@" >"$log" 2>&1
    status=$?
    cat "$log"
    rm -f "$log"
    if (( status == 0 )); then
        echo "[OK] $label"
    else
        echo "[FAILED: exit $status] $label"
        FAILED=1
    fi
}

{
    echo "== $(date '+%F %T %Z') =="
    go version
    run_check "go mod tidy" go mod tidy
    run_check "build (desktop, production, WebKit 2.41)" go build -gcflags=all=-e -tags "desktop,production,webkit2_41" -o /tmp/malawy-qraan-check .
    run_check "go vet" go vet -tags "desktop,production,webkit2_41" ./...
    run_check "all tests" go test -tags "desktop,production,webkit2_41" ./...
    echo
    if (( FAILED == 0 )); then
        echo "RESULT: ALL CHECKS PASSED"
    else
        echo "RESULT: ONE OR MORE CHECKS FAILED"
    fi
} 2>&1 | tee "$OUT"
exit "$FAILED"
