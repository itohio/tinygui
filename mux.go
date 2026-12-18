package ui

import (
	"bytes"
	"io"
	"runtime"
	"unsafe"
)

// CommandStreamMux reads line-based commands from an io.Reader and dispatches
// them to registered handlers without extra allocations.
type CommandStreamMux struct {
	// the mux reads bytes; the framer cuts them into lines and the dispatcher
	// runs the handler a line names
	r      io.Reader
	buf    []byte
	framer lineFramer
	disp   commandDispatcher
}

// NewCommandStreamMux builds a mux for the provided reader and command map.
func NewCommandStreamMux(r io.Reader, commands map[string]func([]byte)) *CommandStreamMux {
	return &CommandStreamMux{
		r:      r,
		buf:    make([]byte, 1), // Buffer for reading chunks
		framer: lineFramer{line: make([]byte, 0, 128)},
		disp:   commandDispatcher{c: commands},
	}
}

// Run reads commands from the reader and executes the mapped functions.
// It minimizes allocations by reusing buffers for line reading and parsing.
func (m *CommandStreamMux) Run() error {
	for {
		runtime.Gosched()
		// Read a chunk from the reader
		n, err := m.r.Read(m.buf)
		if err != nil {
			// Handle EOF or other errors
			if err == io.EOF {
				// Process any remaining data in line buffer
				m.framer.flush(&m.disp)
				return err
			}
			// For other errors, simply return
			return err
		}

		// Process the read chunk
		if n > 0 {
			m.framer.feed(m.buf[:n], &m.disp)
		}
	}
}

// lineFramer cuts a byte stream into lines: a line ends at '\n' or '\r' (so "\r\n"
// is a line and an empty one), and a partial line is kept between chunks. It
// knows nothing of commands: every line goes to the sink it is fed with.
type lineFramer struct {
	line []byte // the partial line; its capacity is kept
}

// lineSink takes one complete line, which is only valid during the call.
type lineSink interface {
	dispatch(line []byte)
}

// feed adds a chunk and hands each line it completes to sink.
func (f *lineFramer) feed(chunk []byte, sink lineSink) {
	start := 0
	for i, b := range chunk {
		if b == '\n' || b == '\r' {
			// Add the segment before newline to our line buffer
			f.line = append(f.line, chunk[start:i]...)

			// Process the complete line
			sink.dispatch(f.line)

			// Reset line buffer by setting length to 0 but keeping capacity
			f.line = f.line[:0]

			start = i + 1
		}
	}

	// Add any remaining partial line data
	if start < len(chunk) {
		f.line = append(f.line, chunk[start:]...)
	}
}

// flush hands the partial line, if any, to sink: the stream ended.
func (f *lineFramer) flush(sink lineSink) { sink.dispatch(f.line) }

// commandDispatcher runs the handler named by the first word of a line.
type commandDispatcher struct {
	c map[string]func([]byte)
}

var _ lineSink = (*commandDispatcher)(nil)

// dispatch parses a complete line and executes the appropriate command function
func (d *commandDispatcher) dispatch(line []byte) {
	// Skip empty lines
	if len(line) == 0 {
		return
	}

	// Find the command/argument separator (space)
	end := bytes.IndexByte(line, ' ')
	var arg []byte
	if end == -1 {
		end = len(line) // no space: the whole line is the command
	} else if end+1 < len(line) {
		arg = line[end+1:]
	}

	// The key is a view of the line, not a copy: a lookup never keeps its
	// key, and string(line) allocated a string per line under TinyGo (which
	// doesn't elide the copy even inside the index expression).
	if fn, exists := d.c[unsafe.String(&line[0], end)]; exists {
		fn(arg)
	}
}
