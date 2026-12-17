#!/usr/bin/env bash
# Fails when an abstraction got more expensive since the committed baseline.
#
#   scripts/overhead-check.sh [baseline-section]
#
# Runs the overhead harness (scripts/overhead.sh, heavy: a TinyGo build per variant, a few minutes) into a temporary
# file, then compares it with internal/overhead/baseline.txt (the last section, or the one named, e.g. v0.1.0).
# It exits 1, naming the pair, when a pair's flash cost (via minus direct) grew by more than 32 B, when a pair
# allocates, or when a pair is gone; new pairs are listed and pass. Run it at every release point, before a tag
# (docs/overhead.md); it is not part of the LAND gate.
# RESULTS=file skips the harness run and compares an existing results table.
set -euo pipefail
root=$(git rev-parse --show-toplevel)
cd "$root"
export GOWORK=off GOFLAGS=-mod=readonly GOPROXY=off GOTOOLCHAIN=local
results=${RESULTS:-}
if [ -z "$results" ]; then
	results=$(mktemp "${TMPDIR:-/tmp}/overhead-check.XXXXXX")
	trap 'rm -f "$results"' EXIT
	scripts/overhead.sh "$results" >&2
fi
go run ./internal/overhead/ohcheck -baseline internal/overhead/baseline.txt -results "$results" ${1:+-ref "$1"}
