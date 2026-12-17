//go:build !tinygo

package ui

import (
	"os/exec"
	"strings"
	"testing"
)

// An app that draws no PNGs must not link a PNG decoder or flate (flash and
// bss on a small chip): the root package depends on neither. PNG decoding is
// in package png, which only apps that decode PNGs import.
func TestRootPackageDoesNotDependOnPNGOrFlate(t *testing.T) {
	out, err := exec.Command("go", "list", "-deps", "-f", "{{.ImportPath}}", ".").Output()
	if err != nil {
		t.Skipf("go list: %v", err)
	}
	for _, p := range strings.Fields(string(out)) {
		if strings.HasSuffix(p, "image/png") || strings.Contains(p, "compress/flate") {
			t.Errorf("the root package depends on %s", p)
		}
	}
}
