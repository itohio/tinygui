// Package size holds the harness's size programs (one directory per variant)
// and the budgets that keep an abstraction's flash cost from growing back.
package size

import (
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"testing"
)

var total = regexp.MustCompile(`(?m)^\s*\d+\s+\d+\s+\d+\s*\|\s*(\d+)\s+\d+\s*$`)

// flash is the flash size, in bytes, of the size program dir built for the
// RP2040 (tinygo build -size short, the harness's own command).
func flash(t *testing.T, dir string) int {
	t.Helper()
	cmd := exec.Command("tinygo", "build", "-target=waveshare-rp2040-zero", "-size", "short", "-o", t.TempDir()+"/p.uf2", "./"+dir)
	cmd.Env = append(os.Environ(), "GOWORK=off", "GOFLAGS=-mod=readonly", "GOPROXY=off", "GOTOOLCHAIN=local")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("tinygo build %s: %v\n%s", dir, err, out)
	}
	m := total.FindSubmatch(out)
	if m == nil {
		t.Fatalf("no size line in %q", out)
	}
	n, _ := strconv.Atoi(string(m[1]))
	return n
}

// ThresholdBar costs flash over a hand-written bar (soft-float adds and the
// widget's own code). The budget is what the integer position path left: it was
// 1136 B before, so a change that brings the float adder back fails here.
func TestThresholdBarFlashOverTheDirectBar(t *testing.T) {
	if testing.Short() {
		t.Skip("builds two TinyGo programs")
	}
	if _, err := exec.LookPath("tinygo"); err != nil {
		t.Skip("tinygo not installed")
	}
	via, direct := flash(t, "bar_via"), flash(t, "bar_direct")
	t.Logf("bar via %d B, direct %d B, +%d B", via, direct, via-direct)
	const budget = 600
	if via-direct > budget {
		t.Fatalf("the bar costs %d B over the direct one, budget %d B", via-direct, budget)
	}
}
