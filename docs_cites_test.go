package ui

import (
	"bytes"
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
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

// A note can name the identifier a cite is for. Two forms say so, and nothing
// else does (the rest is words that a person reads):
//
//   - a table row whose first cell is one code span holding an identifier, with
//     an optional note in parentheses after it, and whose second cell is one
//     cite alone: "| `Widget` | `widget.go:74-89` | ... |";
//   - prose where a code span holding an identifier is followed at once by a
//     cite in its own code span, in parentheses or after a comma, and by no
//     further cite: "`Animator` (`animation/animator.go:4-16`)",
//     "`Build`, `demo.go:11`".
//
// An identifier is a Go name, or Type.Method, or pkg.Name, with an optional type
// parameter list after the first part ("Gauge[T]"). Skipped on purpose: a code
// span that is not an identifier ("NewEaseIn/EaseOut", "Gauge.Value *T",
// "gesture.New(opts…)"); an identifier before several cites (a table cell with
// two ranges, a prose list of spans: the name may belong to any one of them); a
// cite with the name further away in the sentence; a name the cited file does not
// declare at its top level (a field, a parameter, a word); and a qualifier that
// is neither the file's package nor a type declared in it. A cite that lies
// inside the declaration it names, after its first line (a line of the
// function's body: "`updateWatchdog` is called only inside `PeekButton`
// (`button.go:17`)"), is a partial cite of the body and is not judged; nor is a
// cite of the first line of the declaration alone ("`Chart` | `chart.go:23`"
// for a type of ten lines): a pointer to where it starts, which is stale as soon
// as the declaration moves.
var (
	identPart  = `[A-Za-z_][A-Za-z0-9_]*`
	identRE    = `(` + identPart + `(?:\[[A-Za-z0-9_, ]*\])?(?:\.` + identPart + `)?)`
	citeText   = `([A-Za-z0-9_][A-Za-z0-9_./-]*\.go:[0-9]+(?:-[0-9]+)?)`
	proseRE    = regexp.MustCompile("`" + identRE + "`(?: \\(|, )`" + citeText + "`")
	firstCell  = regexp.MustCompile("^`" + identRE + "`(?: \\(`[^`]*`\\))?$")
	secondCell = regexp.MustCompile("^`" + citeText + "`$")
	moreCites  = regexp.MustCompile("^[,;]? ?(?:and |or )?`[^`]*:[0-9]")
)

// namedCites maps the text of each cite on the line that has a named
// identifier to that identifier. A cite written twice on a line with different
// identifiers is not judged.
func namedCites(line string) map[string]string {
	named := map[string]string{}
	drop := map[string]bool{}
	add := func(cite, ident string) {
		if old, ok := named[cite]; ok && old != ident {
			drop[cite] = true
		}
		named[cite] = ident
	}
	for _, m := range proseRE.FindAllStringSubmatchIndex(line, -1) {
		if moreCites.MatchString(line[m[1]:]) {
			continue
		}
		add(line[m[4]:m[5]], line[m[2]:m[3]])
	}
	if trimmed := strings.TrimSpace(line); strings.HasPrefix(trimmed, "|") {
		if cells := strings.Split(trimmed, "|"); len(cells) >= 4 {
			f, s := firstCell.FindStringSubmatch(strings.TrimSpace(cells[1])), secondCell.FindStringSubmatch(strings.TrimSpace(cells[2]))
			if f != nil && s != nil {
				add(s[1], f[1])
			}
		}
	}
	for c := range drop {
		delete(named, c)
	}
	return named
}

// goSymbols are the top-level declarations of one Go file: every declaration
// of a name (functions, types, variables and constants; methods under both
// their bare name and Type.Name), and the names of its types.
type goSymbols struct {
	pkg   string
	decls map[string][]span
	types map[string]bool
}

// span is a declaration: its first line (the func keyword, or the name of a
// type or a value) and its last line. A note that cites a type cites it with
// what is written for it: the constructor ("NewT", "newT") and the methods that
// follow it in the file, one after another. So the end of a type is the end of
// that run, and own is where the type declaration alone ends; docFrom is where
// its doc comment starts. Both are 0 for what is not a type.
type span struct{ line, end, docFrom, own int }

func loadSymbols(path string) *goSymbols {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, path, nil, parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		return nil // not judged: a file that does not parse says nothing
	}
	g := &goSymbols{pkg: f.Name.Name, decls: map[string][]span{}, types: map[string]bool{}}
	line := func(p token.Pos) int { return fset.Position(p).Line }
	add := func(name string, sp span) { g.decls[name] = append(g.decls[name], sp) }
	// run is the type whose constructor and methods are being read, and the
	// place of its span, so that the span can grow; "" when the last declaration
	// was not part of one.
	run, runAt := "", 0
	for _, d := range f.Decls {
		switch d := d.(type) {
		case *ast.FuncDecl:
			sp := span{line: line(d.Pos()), end: line(d.End())}
			owner := ""
			if d.Recv != nil && len(d.Recv.List) > 0 {
				t := d.Recv.List[0].Type
				for {
					switch x := t.(type) {
					case *ast.StarExpr:
						t = x.X
						continue
					case *ast.IndexExpr:
						t = x.X
						continue
					case *ast.IndexListExpr:
						t = x.X
						continue
					}
					break
				}
				id, ok := t.(*ast.Ident)
				if !ok {
					run = ""
					continue
				}
				owner = id.Name
				add(owner+"."+d.Name.Name, sp)
			} else if run != "" && strings.EqualFold(d.Name.Name, "new"+run) {
				owner = run
			}
			add(d.Name.Name, sp)
			if owner != "" && owner == run {
				g.decls[run][runAt].end = sp.end
			} else {
				run = ""
			}
		case *ast.GenDecl:
			run = ""
			for _, spec := range d.Specs {
				switch s := spec.(type) {
				case *ast.TypeSpec:
					doc := s.Doc
					if doc == nil && len(d.Specs) == 1 {
						doc = d.Doc
					}
					sp := span{line: line(s.Pos()), end: line(s.End())}
					sp.own, sp.docFrom = sp.end, sp.line
					if doc != nil {
						sp.docFrom = line(doc.Pos())
					}
					add(s.Name.Name, sp)
					g.types[s.Name.Name] = true
					run, runAt = s.Name.Name, len(g.decls[s.Name.Name])-1
				case *ast.ValueSpec:
					for _, n := range s.Names {
						add(n.Name, span{line: line(n.Pos()), end: line(s.End())})
					}
				}
			}
		}
	}
	return g
}

// symbolProblem checks that the lines a cite gives cover the whole declaration
// of the identifier it names: they start at or before the declaration (a doc
// comment above it may be included) and end at or after its closing line. For a
// type, that is the end of its constructor and methods (see span). Skipped, as
// partial cites: a part of the body after the first line, the first line alone,
// and, for a type, the type alone (from its doc comment or its first line to
// exactly its own closing line). A
// range that stops short, or that sits elsewhere, is stale: the code moved or
// grew since the note was written. It reports nothing when the identifier is
// not one it judges (see the forms above). With several declarations of the
// name (the methods called Draw), one that fits is enough.
func symbolProblem(root, file, ident string, from, to int, cache map[string]*goSymbols) string {
	g, ok := cache[file]
	if !ok {
		g = loadSymbols(filepath.Join(root, file))
		cache[file] = g
	}
	if g == nil {
		return ""
	}
	if i := strings.Index(ident, "["); i >= 0 {
		j := strings.Index(ident, "]")
		ident = ident[:i] + ident[j+1:]
	}
	name := ident
	if q, rest, dotted := strings.Cut(ident, "."); dotted {
		switch {
		case q == g.pkg:
			name = rest
		case g.types[q]:
		default:
			return ""
		}
	}
	at := g.decls[name]
	if len(at) == 0 {
		return ""
	}
	for _, d := range at {
		if from <= d.line && to >= d.end {
			return "" // the range covers it
		}
		if from > d.line && to <= d.end || from == d.line && to == d.line {
			return "" // a part of its body, or only its first line: a partial cite, not judged
		}
		if d.own > 0 && from >= d.docFrom && from <= d.line && to == d.own {
			return "" // the type alone, without its constructor and methods: not judged
		}
	}
	where := make([]string, len(at))
	for i, d := range at {
		where[i] = strconv.Itoa(d.line) + "-" + strconv.Itoa(d.end)
	}
	return "`" + ident + "` is declared at lines " + strings.Join(where, ", ") + " of " + file + ", which the cited " + strconv.Itoa(from) + "-" + strconv.Itoa(to) + " does not cover"
}

// docCiteProblems checks every cite in the notes of the given folders (under
// root) and returns what is wrong, as messages naming the note, its line and
// the cite, with the number of cites it checked.
func docCiteProblems(root string, folders []string) (problems []string, checked int, err error) {
	var files []string
	err = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if d.Name() == ".git" {
				return filepath.SkipDir
			}
			return nil
		}
		rel, err := filepath.Rel(root, p)
		if err != nil {
			return err
		}
		files = append(files, filepath.ToSlash(rel))
		return nil
	})
	if err != nil {
		return nil, 0, err
	}
	lines := map[string]int{}
	symbols := map[string]*goSymbols{}
	for _, folder := range folders {
		notes, err := filepath.Glob(filepath.Join(root, folder, "*.md"))
		if err != nil || len(notes) == 0 {
			return nil, 0, errors.New("no notes in " + folder + ": the folder moved, or the test must be updated")
		}
		for _, note := range notes {
			data, err := os.ReadFile(note)
			if err != nil {
				return nil, 0, err
			}
			note, err = filepath.Rel(root, note)
			if err != nil {
				return nil, 0, err
			}
			note = filepath.ToSlash(note)
			for i, line := range strings.Split(string(data), "\n") {
				named := namedCites(line)
				for _, c := range scanCites(line) {
					checked++
					at := note + ":" + strconv.Itoa(i+1) + ": cite `" + c.text + "`: "
					file, problem := resolveCite(files, c.path)
					if problem != "" {
						problems = append(problems, at+problem)
						continue
					}
					n, ok := lines[file]
					if !ok {
						body, err := os.ReadFile(filepath.Join(root, file))
						if err != nil {
							return nil, 0, err
						}
						n = lineCount(body)
						lines[file] = n
					}
					switch {
					case c.from < 1:
						problems = append(problems, at+"lines start at 1")
					case c.to < c.from:
						problems = append(problems, at+"the range runs backwards")
					case c.to > n:
						problems = append(problems, at+"line "+strconv.Itoa(c.to)+" is past the end of "+file+" ("+strconv.Itoa(n)+" lines)")
					default:
						if ident, ok := named[c.text]; ok && strings.HasSuffix(file, ".go") {
							if p := symbolProblem(root, file, ident, c.from, c.to, symbols); p != "" {
								problems = append(problems, at+p)
							}
						}
					}
				}
			}
		}
	}
	return problems, checked, nil
}

// Every `file:line` and `file:from-to` in the architecture and example notes
// must name a file that exists with its lines inside it, so a note does not
// quietly rot when code moves. It does not check that the line says what the
// note claims: that is read by a person (the docs tickets) and is not here.
func TestDocCitesPointAtLinesThatExist(t *testing.T) {
	problems, checked, err := docCiteProblems(".", docCiteFolders)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range problems {
		t.Error(p)
	}
	t.Logf("%d cites checked", checked)
	if checked == 0 {
		t.Fatal("no cites found in " + strings.Join(docCiteFolders, ", ") + ": the scanner no longer matches the notes")
	}
}

// docFixture writes a repository of files (path to content) into a temporary
// folder and returns it.
func docFixture(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	for name, body := range files {
		p := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

const fixtureGo = `package demo

// Spare comes first.
type Spare struct{}

// Shown is what the notes cite.
type Shown struct{ n int }

func (s *Shown) Draw() {}

func Build() *Shown { return &Shown{} }

func Body() {
	_ = 1
	_ = 2
}

// Sheet is a declaration of several lines, as iconSheet is.
type Sheet struct {
	a int
	b int
}

func newSheet() Sheet { return Sheet{} }

func (s *Sheet) set(i int) {
	s.a = i
}

func Tail() {
}
`

// A cite that names a Go identifier next to it must have the identifier's
// declaration inside the cited range; the failure says where it is now.
func TestDocCitesNameTheirIdentifier(t *testing.T) {
	notes := func(body string) map[string]string {
		return map[string]string{"demo/demo.go": fixtureGo, "docs/architecture/n.md": body}
	}
	problems := func(body string) []string {
		got, _, err := docCiteProblems(docFixture(t, notes(body)), []string{"docs/architecture"})
		if err != nil {
			t.Fatal(err)
		}
		return got
	}
	for _, c := range []struct {
		name, note string
		want       string // a part of the one problem, or "" for none
	}{
		{"a table row, the range of the identifier with its method", "| `Shown` | `demo/demo.go:6-9` | the thing |", ""},
		{"the type alone is a partial cite: skipped", "| `Shown` | `demo/demo.go:6-7` | the thing |", ""},
		{"a table row, the range moved away", "| `Shown` | `demo/demo.go:1-4` | the thing |", "`Shown` is declared at lines 7-9 of demo/demo.go, which the cited 1-4 does not cover"},
		{"a table row with a type parameter and a note", "| `Shown[T]` (`int`) | `demo/demo.go:1-4` | the thing |", "`Shown` is declared at lines 7-9 of demo/demo.go"},
		{"prose in parentheses, right", "`Build` (`demo/demo.go:11`) makes one.", ""},
		{"prose in parentheses, stale", "`Build` (`demo/demo.go:3-4`) makes one.", "`Build` is declared at lines 11-11 of demo/demo.go, which the cited 3-4 does not cover"},
		{"prose after a comma, stale", "It is `Spare`, `demo/demo.go:6-11`.", "`Spare` is declared at lines 4-4 of demo/demo.go, which the cited 6-11 does not cover"},
		{"a method of a type", "`Shown.Draw` (`demo/demo.go:9`)", ""},
		{"a method of a type, stale", "`Shown.Draw` (`demo/demo.go:11`)", "`Shown.Draw` is declared at lines 9-9 of demo/demo.go, which the cited 11-11 does not cover"},
		{"a method by its bare name", "`Draw` (`demo/demo.go:9`)", ""},
		{"two named cites on one line, both right", "`Shown.Draw` (`demo/demo.go:9`) and `Build` (`demo/demo.go:11`)", ""},
		{"a cite of a line in the body of the function named is a partial cite: skipped", "`Body` (`demo/demo.go:15`)", ""},
		{"a cite of a part of the body of a type is skipped", "`Sheet` (`demo/demo.go:20-21`)", ""},
		{"the first line of the declaration alone is a pointer to it: skipped", "| `Sheet` | `demo/demo.go:19` | x |", ""},
		{"the pointer is stale once the declaration moved: the line before its doc comment", "| `Sheet` | `demo/demo.go:17` | x |", "`Sheet` is declared at lines 19-28 of demo/demo.go, which the cited 17-17 does not cover"},
		{"the whole function", "`Body` (`demo/demo.go:13-16`)", ""},
		{"a range that starts at the function and stops short fails", "`Body` (`demo/demo.go:13-14`)", "`Body` is declared at lines 13-16 of demo/demo.go, which the cited 13-14 does not cover"},
		{"a range that reaches the end of the type but not its constructor and method fails", "| `Sheet` | `demo/demo.go:10-22` | x |", "`Sheet` is declared at lines 19-28 of demo/demo.go, which the cited 10-22 does not cover"},
		{"the same cite, corrected to take the doc comment and the last method", "| `Sheet` | `demo/demo.go:18-28` | x |", ""},
		{"a range from the type line to its last method", "| `Sheet` | `demo/demo.go:19-28` | x |", ""},
		{"a wider range covers it", "| `Sheet` | `demo/demo.go:10-28` | x |", ""},
		{"a range that starts after the type's first line and ends past its last line, inside the file, fails", "| `Sheet` | `demo/demo.go:20-30` | x |", "`Sheet` is declared at lines 19-28 of demo/demo.go, which the cited 20-30 does not cover"},
		{"the same for a function: from its body to past its end", "`Body` (`demo/demo.go:14-20`)", "`Body` is declared at lines 13-16 of demo/demo.go, which the cited 14-20 does not cover"},
		{"a range that stops one line short of the end of the type fails", "| `Sheet` | `demo/demo.go:19-21` | x |", "`Sheet` is declared at lines 19-28 of demo/demo.go, which the cited 19-21 does not cover"},
		{"the type with its doc comment and no more is the type alone: skipped", "| `Sheet` | `demo/demo.go:18-22` | x |", ""},
		{"an identifier before two cites is not judged", "`Build` (`demo/demo.go:3-4`, `:6`)", ""},
		{"an identifier before a list of cites is not judged", "`Build`, `demo/demo.go:3-4`, `demo/demo.go:6`", ""},
		{"a code span that is not an identifier is not judged", "| `Build/Body` | `demo/demo.go:3-4` | x |", ""},
		{"a name the file does not declare is not judged", "`Unknown` (`demo/demo.go:3-4`)", ""},
		{"a qualifier that is neither the package nor a type is not judged", "`other.Build` (`demo/demo.go:3-4`)", ""},
		{"a cite with no identifier keeps the old rule", "See `demo/demo.go:3-4`.", ""},
		{"and the old rule still fails it past the end", "See `demo/demo.go:3-40`.", "line 40 is past the end of demo/demo.go"},
	} {
		got := problems(c.note)
		switch {
		case c.want == "" && len(got) != 0:
			t.Errorf("%s: %q: unexpected problems %q", c.name, c.note, got)
		case c.want != "" && (len(got) != 1 || !strings.Contains(got[0], c.want)):
			t.Errorf("%s: %q: problems %q, want one with %q", c.name, c.note, got, c.want)
		case c.want != "" && !strings.HasPrefix(got[0], "docs/architecture/n.md:1: cite `demo/demo.go:"):
			t.Errorf("%s: the problem should name the note and the cite first: %q", c.name, got[0])
		}
	}
}

// The case that made the rule: a note cited iconSheet (its doc comment, type,
// constructor and methods) as lines 92-122; the declaration then grew to
// 113-159. 122 is the closing line of the type, so a rule that looks at the type
// alone passes the stale cite; the rule must read the whole of it.
func TestDocCitesCatchTheIconSheetCase(t *testing.T) {
	src := []string{"package demo"}
	for len(src) < 112 {
		src = append(src, "// padding")
	}
	src[len(src)-1] = "" // so that the padding is not the doc comment
	src = append(src, "// iconSheet holds a set of icons,", "// decoded once, at construction,", "// into one buffer:", "// switching is an index.", "//")
	src = append(src, "type iconSheet struct {", "\ta int", "\tb int", "\tc int", "}", "")
	src = append(src, "func newIconSheet() iconSheet {", "\treturn iconSheet{}", "}", "", "func (s *iconSheet) draw() {")
	for len(src) < 158 {
		src = append(src, "\t_ = 0")
	}
	src = append(src, "}")
	if len(src) != 159 || !strings.HasPrefix(src[117], "type iconSheet") || src[121] != "}" || !strings.HasPrefix(src[112], "// iconSheet holds") {
		t.Fatalf("the fixture is not the shape of the case: %d lines", len(src))
	}
	for _, c := range []struct {
		cite string
		fail bool
	}{
		{"`iconSheet` (`widget/icon.go:92-122`)", true},   // the note as it was: the type ends at 122
		{"`iconSheet` (`widget/icon.go:113-159`)", false}, // the note as it was corrected
		{"| `iconSheet` | `widget/icon.go:118-159` | x |", false},
		{"| `iconSheet` | `widget/icon.go:113-122` | x |", false}, // the type with its doc comment alone: a partial cite
		{"| `iconSheet` | `widget/icon.go:113-158` | x |", true},  // one line short of the last method
	} {
		got, _, err := docCiteProblems(docFixture(t, map[string]string{
			"widget/icon.go":         strings.Join(src, "\n") + "\n",
			"docs/architecture/n.md": c.cite,
		}), []string{"docs/architecture"})
		if err != nil {
			t.Fatal(err)
		}
		if c.fail != (len(got) == 1) || len(got) > 1 {
			t.Errorf("%s: problems %q, want failure=%v", c.cite, got, c.fail)
		}
		if c.fail && len(got) == 1 && !strings.Contains(got[0], "`iconSheet` is declared at lines 118-159 of widget/icon.go") {
			t.Errorf("%s: %q does not say where it is now", c.cite, got[0])
		}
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
