#!/usr/bin/env bash
set -euo pipefail

COUNT="${1:-10000}"
OUT="${2:-/tmp/synthetic_metrics.jsonl}"

echo "== generating $COUNT events -> $OUT"
go run ./cmd/synthgen -count "$COUNT" -out "$OUT"

echo
echo "== evaluating (window=50, threshold=2.0)"
go run ./cmd/synthgen -eval -in "$OUT" -window 50 -threshold 2.0

echo
echo "== evaluating with stricter threshold (3.0)"
go run ./cmd/synthgen -eval -in "$OUT" -window 50 -threshold 3.0
