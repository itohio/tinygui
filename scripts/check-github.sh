#!/usr/bin/env bash
# Proves that a PUSHED tinygui commit builds the way a user finds it, and that its tests and every example board still pass. One line per
# check; the exit code is non-zero if any check failed.
#
#   scripts/check-github.sh [commit]
#
# commit is a full or abbreviated hash, or a branch name, on github.com/itohio/tinygui; the default is the hash of origin's main, from
# `git ls-remote`. Run it from a tinygui checkout that holds the commit (a push puts it there).
#
# Checks:
#   goget            in a fresh temporary module with a fresh module cache and no go.work: `go get github.com/itohio/tinygui@<commit>`,
#                    then a small importer (root package, fb, input, list, valuepage) builds and runs on the host
#   importer-tinygo  the same importer builds with TinyGo for the RP2040 (waveshare-rp2040-zero)
#   test             in a detached worktree of the commit, GOWORK=off: `go test ./...`
#   vet              the same worktree: `go vet ./...`
#   tinygo-*         `tinygo build` of every example that has a board, from the table BOARDS below; add a row when an example is added
#   host-*           `go build` of every example and command that runs on the host (table HOSTS)
# The detached worktree is removed when the script ends (KEEP=1 keeps it and the temporary module).
# Fetches: the Go module proxy (proxy.golang.org) and, for modules it does not serve, their GitHub repositories, read-only; the tinygui commit
# itself is fetched by `go get` (that download is the check). Nothing else is fetched, pushed or installed.
# TEST_WRAP: an optional command prefix for the `go test` run, such as a job scheduler (empty by default; split into words).
set -uo pipefail

repo=github.com/itohio/tinygui
# the check is the download: the proxy is set here, whatever the caller's GOPROXY is
proxy=https://proxy.golang.org,direct
here=$(git rev-parse --show-toplevel) || { echo "FAIL setup: not inside a git checkout" >&2; exit 2; }
rev=${1:-$(git -C "$here" ls-remote "https://$repo" refs/heads/main | cut -f1)}
[ -n "$rev" ] || { echo "FAIL setup: cannot resolve the revision" >&2; exit 2; }

# name | package | tinygo target | extra tinygo flags
BOARDS=(
	"choice|./examples/choice|m5stick-c|-tags=m5stickc"
	"gauge|./examples/gauge|m5stick-c|-tags=m5stickc"
	"hellobutton|./examples/hellobutton|m5stick-c|-tags=m5stickc"
	"i2cscan-rp2040|./examples/i2cscan|waveshare-rp2040-zero|"
	"i2cscan-m5stick|./examples/i2cscan|m5stick-c|"
)
# packages that run on the host
HOSTS=(./examples/fire ./examples/hellobutton ./cmd/png2bin ./internal/refapp/cmd/refsoak)

work=$(mktemp -d "${TMPDIR:-/tmp}/tinygui-check.XXXXXX")
wt="$work/tree"
cleanup() {
	git -C "$here" worktree remove --force "$wt" >/dev/null 2>&1 || true
	if [ "${KEEP:-0}" = 1 ]; then echo "kept $work"; else chmod -R u+w "$work" 2>/dev/null || true; rm -rf "$work"; fi
}
trap cleanup EXIT

failed=0
# run NAME CMD...: runs CMD quietly, prints "ok NAME" or "FAIL NAME" and the last lines of its output
run() {
	local name=$1 log="$work/log.${1//\//_}"
	shift
	if "$@" >"$log" 2>&1; then
		echo "ok   $name"
	else
		echo "FAIL $name"
		grep -E '^(--- FAIL|FAIL|panic:)|_test\.go:[0-9]+' "$log" | head -n 8 | sed 's/^/     /'
		tail -n 8 "$log" | sed 's/^/     /'
		failed=1
	fi
}

echo "check-github: $repo @ $rev"

# 1. a clean go get and an importer
mod="$work/mod"
mkdir -p "$mod"
cat >"$mod/main.go" <<'GO'
package main

import (
	"fmt"

	ui "github.com/itohio/tinygui"
	"github.com/itohio/tinygui/fb"
	"github.com/itohio/tinygui/input"
	"github.com/itohio/tinygui/list"
	"github.com/itohio/tinygui/valuepage"
)

func main() {
	m := fb.NewMono(128, 64, fb.Pages)
	ctx := ui.NewContext(m, 128, 64, 0, 0)
	page := valuepage.New(valuepage.Spec{
		Value:  func() (int, int) { return 5, 10 },
		Step:   func(int) bool { return false },
		Layout: valuepage.Compact, Label: "LEVEL",
	})
	page.Draw(&ctx)
	var k input.Encoder
	_ = k.Update(false, false)
	// a list through its constructors only (New, DefaultMetrics, Row, Title): a rename or a removed field fails the build here, loudly
	l := list.New(nil, list.DefaultMetrics(128, 64), list.Title{}, &list.Row{Label: "Item", Static: true})
	m2 := fb.NewMono(128, 64, fb.Pages)
	ctx2 := ui.NewContext(m2, 128, 64, 0, 0)
	l.Draw(&ctx2)
	lit := func(f *fb.Mono) (n int) {
		for _, b := range f.Bytes() {
			for ; b != 0; b &= b - 1 {
				n++
			}
		}
		return n
	}
	fmt.Println("importer: lit pixels", lit(m), lit(m2))
	if lit(m) == 0 {
		panic("the page drew nothing")
	}
	if lit(m2) == 0 {
		panic("the list drew nothing")
	}
}
GO
# gomod CMD...: runs CMD in the importer module with a fresh module cache and no go.work
gomod() ( cd "$mod" && export GOWORK=off GOFLAGS= GOPROXY="$proxy" GOMODCACHE="$work/modcache" GOPATH="$work/gopath" && "$@" )
goget() {
	gomod go mod init example.com/importer &&
		gomod go get "$repo@$rev" &&
		gomod go mod tidy &&
		gomod go build -o "$work/importer" . &&
		"$work/importer"
}
run goget goget
gomod go list -m "$repo" 2>/dev/null | sed 's/^/     resolved /'
run importer-tinygo gomod tinygo build -target=waveshare-rp2040-zero -o "$work/importer.uf2" .

# 2. tests, vet and the example boards at the commit, in a detached worktree
if git -C "$here" worktree add --detach "$wt" "$rev" >"$work/log.worktree" 2>&1; then
	echo "     tree at $(git -C "$wt" rev-parse HEAD)"
	export GOWORK=off GOFLAGS=-mod=readonly GOPROXY="$proxy" GOMODCACHE="$work/modcache" GOPATH="$work/gopath"
	tree() ( cd "$wt" && "$@" )
	# shellcheck disable=SC2086
	run test tree ${TEST_WRAP:-} go test ./...
	run vet tree go vet ./...
	for row in "${BOARDS[@]}"; do
		IFS='|' read -r name pkg target flags <<<"$row"
		# shellcheck disable=SC2086
		run "tinygo-$name" tree tinygo build -target="$target" $flags -o "$work/$name.bin" "$pkg"
	done
	for pkg in "${HOSTS[@]}"; do
		run "host-${pkg#./}" tree go build -o /dev/null "$pkg"
	done
else
	echo "FAIL worktree: no commit $rev in $here"
	tail -n 4 "$work/log.worktree" | sed 's/^/     /'
	failed=1
fi

if [ "$failed" = 0 ]; then echo "check-github: ok ($rev)"; else echo "check-github: FAILED ($rev)"; fi
exit "$failed"
