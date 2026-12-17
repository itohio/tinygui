//go:build !tinygo

package gesture

import (
	"os/exec"
	"strings"
	"testing"
)

// The package says it imports only what a tiny MCU can afford: building a panic
// message with fmt would link fmt into every program that debounces a button.
func TestGestureDoesNotDependOnFmt(t *testing.T) {
	out, err := exec.Command("go", "list", "-deps", "-f", "{{.ImportPath}}", ".").Output()
	if err != nil {
		t.Skipf("go list: %v", err)
	}
	for _, p := range strings.Fields(string(out)) {
		if p == "fmt" {
			t.Errorf("package gesture depends on fmt")
		}
	}
}
