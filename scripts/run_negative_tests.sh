#!/usr/bin/env bash
set -euo pipefail

VEYRA_BIN="${1:-./bin/veyra}"
FAILED=0

for f in tests/negative/*.vy; do
    if "$VEYRA_BIN" check "$f" >/dev/null 2>&1; then
        echo "FAIL: negative test $f unexpectedly passed"
        FAILED=$((FAILED + 1))
    else
        echo "PASS (rejected as expected): $f"
    fi
done

if [ "$FAILED" -gt 0 ]; then
    exit 1
fi
echo "All negative tests rejected as expected."
