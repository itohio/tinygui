//go:build !tinygo

package ui

import (
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// The library carries no chip code: displays and inputs are handed in. Outside
// examples/, no Go file that is not a test imports the chip's own packages
// (machine, device/..., runtime/volatile, runtime/interrupt); the chip-facing
// code lives in examples/ (examples/board is where an application finds it).
// This is the module's guard for the objective's "chip code outside examples: 0".
func TestNoChipCodeOutsideExamples(t *testing.T) {
	chip := func(path string) bool {
		return path == "machine" || strings.HasPrefix(path, "device/") ||
			path == "runtime/volatile" || path == "runtime/interrupt"
	}
	err := filepath.WalkDir(".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if p == "examples" || (p != "." && strings.HasPrefix(d.Name(), ".")) {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(p, ".go") || strings.HasSuffix(p, "_test.go") {
			return nil
		}
		f, err := parser.ParseFile(token.NewFileSet(), p, nil, parser.ImportsOnly)
		if err != nil {
			return err
		}
		for _, imp := range f.Imports {
			if path, _ := strconv.Unquote(imp.Path.Value); chip(path) {
				t.Errorf("%s imports %q: chip code belongs under examples/", p, path)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
