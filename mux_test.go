package ui_test

import (
	"errors"
	"fmt"
	"io"
	"strings"
	"testing"

	ui "github.com/itohio/tinygui"
)

// readEv is one answer of muxReader: a byte (b >= 0) or none (b < 0), and an error.
type readEv struct {
	b   int
	err error
}

// muxReader answers a mux's reads one event at a time, as a serial port does.
type muxReader struct {
	evs []readEv
	at  int
}

func (r *muxReader) Read(p []byte) (int, error) {
	if r.at >= len(r.evs) {
		return 0, io.EOF
	}
	ev := r.evs[r.at]
	r.at++
	n := 0
	if ev.b >= 0 {
		p[0] = byte(ev.b)
		n = 1
	}
	return n, ev.err
}

// stream is the bytes of s, then EOF.
func stream(s string) []readEv {
	var evs []readEv
	for i := 0; i < len(s); i++ {
		evs = append(evs, readEv{b: int(s[i])})
	}
	return evs
}

var errMuxBoom = errors.New("boom")

// The mux's behaviour lock: a recorded byte stream in, the exact commands dispatched
// out (name and argument, as the handler saw them) and what Run returned. The
// expectations were checked against the code before it was split into a line framer and
// a dispatcher; the split must leave every one of them as it is.
func TestCommandStreamMuxDispatchesAsLocked(t *testing.T) {
	long := strings.Repeat("x", 300)
	cases := []struct {
		name string
		evs  []readEv
		want string
	}{
		{"lf", stream("set 5\ngo\n"), "set(5) go<nil> | EOF"},
		{"crlf: the CR ends the line, the LF is an empty line", stream("set 5\r\ngo\r\n"), "set(5) go<nil> | EOF"},
		{"cr only", stream("go\rset 1\r"), "go<nil> set(1) | EOF"},
		{"partial line at EOF is dispatched", stream("set 7\ngo"), "set(7) go<nil> | EOF"},
		{"partial line with an argument at EOF", stream("set 8"), "set(8) | EOF"},
		{"empty lines are skipped", stream("\n\n\r\ngo\n\r"), "go<nil> | EOF"},
		{"unknown command is skipped", stream("nope 1\nset 2\nnope\n"), "set(2) | EOF"},
		{"a trailing space gives no argument", stream("set \ngo \n"), "set<nil> go<nil> | EOF"},
		{"the argument is everything after the first space", stream("set  a b \n"), "set( a b ) | EOF"},
		{"a leading space is the empty command", stream(" x\n"), "(x) | EOF"},
		{"a line longer than the buffer is kept whole", stream("set " + long + "\ngo\n"), "set(" + long + ") go<nil> | EOF"},
		{"after a long line the next line is not polluted", stream("set " + long + "\nset 9\n"), "set(" + long + ") set(9) | EOF"},
		{"a read error other than EOF drops the partial line", append(stream("set 1\ngo"), readEv{b: -1, err: errMuxBoom}), "set(1) | boom"},
		{"a read that gives nothing is skipped", []readEv{{b: 's'}, {b: -1}, {b: 'e'}, {b: -1}, {b: 't'}, {b: ' '}, {b: '3'}, {b: -1}, {b: '\n'}}, "set(3) | EOF"},
		{"a byte that comes with EOF is dropped", []readEv{{b: 'g'}, {b: 'o'}, {b: '\n'}, {b: 's'}, {b: 'e'}, {b: 't'}, {b: ' '}, {b: '4', err: io.EOF}}, "go<nil> set<nil> | EOF"},
		{"a byte that comes with another error is dropped", []readEv{{b: 'g'}, {b: 'o'}, {b: '\n'}, {b: 'x', err: errMuxBoom}}, "go<nil> | boom"},
		{"nothing at all", nil, " | EOF"},
	}
	for _, c := range cases {
		var got []string
		record := func(name string) func([]byte) {
			return func(arg []byte) {
				if arg == nil {
					got = append(got, name+"<nil>")
					return
				}
				got = append(got, name+"("+string(arg)+")")
			}
		}
		m := ui.NewCommandStreamMux(&muxReader{evs: c.evs}, map[string]func([]byte){
			"set": record("set"), "go": record("go"), "": record(""),
		})
		err := m.Run()
		if fmt.Sprint(err) == "<nil>" {
			t.Fatalf("%s: Run returned nil", c.name)
		}
		have := strings.Join(got, " ") + " | " + err.Error()
		if have != c.want {
			t.Errorf("%s:\n   got  %q\n   want %q", c.name, trim(have), trim(c.want))
		}
	}
}

func trim(s string) string {
	if len(s) > 60 {
		return s[:30] + "…" + s[len(s)-30:]
	}
	return s
}
