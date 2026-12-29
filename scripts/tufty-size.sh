#!/usr/bin/env bash
# Builds tufty's image against this tinygui tree and compares its flash and RAM with the line recorded for it.
#
#   scripts/tufty-size.sh <tufty-worktree>
#
# <tufty-worktree> is a linked git worktree of tinytufty2040 (never its main checkout: the script refuses a directory whose .git is
# not a file). A scratch go.work puts this checkout in place of the tinygui module the worktree pins, and the script stops unless
# `go list -m` resolves tinygui to this checkout. The image is `tinygo build -target=tufty2040 -stack-size=6KB -size short` with no
# buildID flag, so the numbers repeat exactly.
#
# The recorded line is `tufty <flash> <ram>` in internal/overhead/tufty-image.txt (TUFTY_LINE overrides the path), in bytes as
# TinyGo prints them. It fails (exit 1) when flash or RAM is more than 32 B over the line, and says so when either is more than
# 32 B under it (re-record). With no line it prints the numbers and exits 0. Offline (GOPROXY=off): needs the modules in the cache.
set -euo pipefail

root=$(git rev-parse --show-toplevel)
tufty=$(cd "${1:?usage: scripts/tufty-size.sh <tufty-worktree>}" && pwd)
line=${TUFTY_LINE:-$root/internal/overhead/tufty-image.txt}
tol=32
[ -f "$tufty/.git" ] || { echo "tufty-size: $tufty is not a linked worktree (.git is not a file)" >&2; exit 2; }

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
printf 'go %s\n\nuse (\n\t%s\n\t%s\n)\n' "$(go env GOVERSION | sed 's/^go//')" "$tufty" "$root" >"$tmp/go.work"
export GOWORK=$tmp/go.work GOFLAGS=-mod=readonly GOPROXY=off GOTOOLCHAIN=local

cd "$tufty"
got=$(go list -m -f '{{.Dir}}' github.com/itohio/tinygui)
[ "$got" = "$root" ] || { echo "tufty-size: tinygui resolves to $got, not $root" >&2; exit 2; }
read -r flash ram < <(tinygo build -target=tufty2040 -stack-size=6KB -size short -o "$tmp/tufty.uf2" . 2>&1 | awk 'NR==2 {print $(NF-1), $NF}')
[ -n "${flash:-}" ] || { echo "tufty-size: the image did not build" >&2; exit 2; }
echo "tufty image against $root: flash $flash B, RAM $ram B"

[ -f "$line" ] || { echo "tufty-size: no line recorded ($line)"; exit 0; }
read -r name want_flash want_ram < <(grep -v '^#' "$line" | awk '$1 == "tufty" {print; exit}')
[ "${name:-}" = tufty ] || { echo "tufty-size: no tufty line in $line"; exit 0; }
check() { # name got want: fails when got is more than the tolerance over want
	local d=$(($2 - $3))
	if [ "$d" -gt "$tol" ]; then
		echo "tufty-size: FAIL $1 $2 B, the line says $3 B (+$d B, over the $tol B tolerance)" >&2
		return 1
	fi
	if [ "$d" -lt "-$tol" ]; then
		echo "tufty-size: note: $1 $2 B is $((-d)) B under the line $3 B: re-record" >&2
	fi
}
rc=0
check flash "$flash" "$want_flash" || rc=1
check ram "$ram" "$want_ram" || rc=1
exit $rc
