package ui

import (
	"bytes"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// docCiteFolders are the notes whose code citations must keep pointing at
// code that exists: the architecture notes and the example notes.
var docCiteFolders = []string{"docs/architecture", "docs/examples"}

// A cite is `file:line` or `file:from-to` in a note. After a file cite, a bare
// `:line` or `:from-to` on the same line is the same file again (the notes write
// "navigator.go:187, :219"). A trailing `:column` (a compiler message,
// "main.go:84:9") is read and ignored. The match is checked for what it is:
// the extension list keeps "localhost:3011" and times out, and a bare `:N`
// counts only when it is not glued to a word and a file cite came before it.
var citeRE = regexp.MustCompile(`([A-Za-z0-9_][A-Za-z0-9_./-]*\.(?:go|md|sh|mod|sum|json|ya?ml|txt|toml))?:([0-9]+)(?:-([0-9]+))?(?::[0-9]+)?`)

type cite struct {
	text     string // as written, for the message
	path     string // the file as written (the last one named on the line for a bare :N)
	from, to int
}

func scanCites(line string) []cite {
	var out []cite
	last := ""
	for _, m := range citeRE.FindAllStringSubmatchIndex(line, -1) {
		path := ""
		if m[2] >= 0 {
			path = line[m[2]:m[3]]
			last = path
		} else {
			if m[0] > 0 && isWordByte(line[m[0]-1]) {
				continue // "localhost:3011", "12:30"
			}
			if last == "" {
				continue // a bare :N with no file before it is not a cite
			}
			path = last
		}
		from := number(line[m[4]:m[5]])
		to := from
		if m[6] >= 0 {
			to = number(line[m[6]:m[7]])
		}
		out = append(out, cite{text: line[m[0]:m[1]], path: path, from: from, to: to})
	}
	return out
}

// number reads digits; one too long for an int is as good as infinite, so it is
// reported as past the end rather than as a parse error.
func number(s string) int {
	n, err := strconv.Atoi(s)
	if err != nil {
		return 1 << 30
	}
	return n
}

func isWordByte(b byte) bool {
	return b == '_' || b == ')' || b >= '0' && b <= '9' || b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z'
}

// resolveCite finds the repository file a cite names. The rule, in full:
//  1. the path as written is a file of this repository: that file;
//  2. otherwise exactly one file of the repository ends with "/"+path
//     ("navigator.go", "widget/label.go"): that file;
//  3. otherwise it is an error: no such file (a cite into another module, such
//     as the TinyGo drivers, has no line numbers in these notes; say what is
//     meant in words), or several files match (write more of the path).
//
// A cite that names a file of another module is therefore a failure, not a
// skip: nothing is allowed to pass because it cannot be found.
func resolveCite(files []string, path string) (string, string) {
	var matches []string
	for _, f := range files {
		if f == path {
			return f, ""
		}
		if strings.HasSuffix(f, "/"+path) {
			matches = append(matches, f)
		}
	}
	switch len(matches) {
	case 0:
		return "", "there is no file " + path + " in the repository (a cite into another module is written without line numbers)"
	case 1:
		return matches[0], ""
	}
	if len(matches) > 3 {
		matches = append(matches[:3], "...")
	}
	return "", path + " names several files (" + strings.Join(matches, ", ") + "): write more of the path"
}

// lineCount is the number of lines of data: a last line without a newline counts.
func lineCount(data []byte) int {
	n := bytes.Count(data, []byte{'\n'})
	if len(data) > 0 && data[len(data)-1] != '\n' {
		n++
	}
	return n
}

// Every `file:line` and `file:from-to` in the architecture and example notes
// must name a file that exists with its lines inside it, so a note does not
// quietly rot when code moves. It does not check that the line says what the
// note claims: that is read by a person (the docs tickets) and is not here.
func TestDocCitesPointAtLinesThatExist(t *testing.T) {
	var files []string
	err := filepath.WalkDir(".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if d.Name() == ".git" {
				return filepath.SkipDir
			}
			return nil
		}
		files = append(files, filepath.ToSlash(p))
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	lines := map[string]int{}
	checked := 0
	for _, folder := range docCiteFolders {
		notes, err := filepath.Glob(filepath.Join(folder, "*.md"))
		if err != nil || len(notes) == 0 {
			t.Fatalf("no notes in %s: the folder moved, or the test must be updated", folder)
		}
		for _, note := range notes {
			data, err := os.ReadFile(note)
			if err != nil {
				t.Fatal(err)
			}
			note = filepath.ToSlash(note)
			for i, line := range strings.Split(string(data), "\n") {
				for _, c := range scanCites(line) {
					checked++
					at := note + ":" + strconv.Itoa(i+1) + ": cite `" + c.text + "`: "
					file, problem := resolveCite(files, c.path)
					if problem != "" {
						t.Error(at + problem)
						continue
					}
					n, ok := lines[file]
					if !ok {
						body, err := os.ReadFile(file)
						if err != nil {
							t.Fatal(err)
						}
						n = lineCount(body)
						lines[file] = n
					}
					switch {
					case c.from < 1:
						t.Error(at + "lines start at 1")
					case c.to < c.from:
						t.Error(at + "the range runs backwards")
					case c.to > n:
						t.Error(at + "line " + strconv.Itoa(c.to) + " is past the end of " + file + " (" + strconv.Itoa(n) + " lines)")
					}
				}
			}
		}
	}
	t.Logf("%d cites checked", checked)
	if checked == 0 {
		t.Fatal("no cites found in " + strings.Join(docCiteFolders, ", ") + ": the scanner no longer matches the notes")
	}
}

// The scanner reads the ways the notes write a cite, and nothing else.
func TestScanCitesReadsTheNotesForms(t *testing.T) {
	type want struct {
		path     string
		from, to int
	}
	for _, c := range []struct {
		line string
		want []want
	}{
		{"a range `widget.go:50-52` and one line `layout/layout.go:34`", []want{{"widget.go", 50, 52}, {"layout/layout.go", 34, 34}}},
		{"`navigator.go:187`, `:219`, `:236`", []want{{"navigator.go", 187, 187}, {"navigator.go", 219, 219}, {"navigator.go", 236, 236}}},
		{"the compiler said main.go:84:9 here", []want{{"main.go", 84, 84}}},
		{"https://localhost:3011 at 12:30, version 0.3.0:4", nil},
		{"a bare :42 with no file before it", nil},
	} {
		got := scanCites(c.line)
		if len(got) != len(c.want) {
			t.Errorf("%q: %d cites, want %d: %+v", c.line, len(got), len(c.want), got)
			continue
		}
		for i, w := range c.want {
			if got[i].path != w.path || got[i].from != w.from || got[i].to != w.to {
				t.Errorf("%q: cite %d is %s:%d-%d, want %s:%d-%d", c.line, i, got[i].path, got[i].from, got[i].to, w.path, w.from, w.to)
			}
		}
	}
}

// The rule for finding the file is the one in resolveCite's doc.
func TestResolveCiteRule(t *testing.T) {
	files := []string{"widget.go", "widget/label.go", "examples/choice/main.go", "examples/gauge/main.go", "internal/x/label.go"}
	for _, c := range []struct {
		path, file string
		fails      bool
	}{
		{"widget.go", "widget.go", false},
		{"widget/label.go", "widget/label.go", false},
		{"choice/main.go", "examples/choice/main.go", false},
		{"main.go", "", true},    // two files
		{"label.go", "", true},   // two files
		{"machine.go", "", true}, // none
		{"src/usb.go", "", true}, // none: another module
		{"idget.go", "", true},   // a suffix of a name is not a path
	} {
		file, problem := resolveCite(files, c.path)
		if (problem != "") != c.fails || file != c.file {
			t.Errorf("%s: got %q, %q; want %q, fails=%v", c.path, file, problem, c.file, c.fails)
		}
	}
}
