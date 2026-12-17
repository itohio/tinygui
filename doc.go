// Package ui is the core of tinygui, a small GUI library for TinyGo displays
// that does only UI: it draws what it is given onto a display it is handed and
// reads the commands it is handed, and carries no chip code (a board's pins,
// buses and clocks stay in the program; examples/board shows one way).
//
// The package holds what every screen shares: the Widget and Context interfaces
// (a widget draws itself into a context that knows its size and origin), the
// UserCommand set that inputs are mapped to, the Navigator that moves between
// screens, a line-command mux for serial control, text and bitmap helpers, and
// Render, which draws one frame in the order clear, shift, draw, display.
// Screens are composed from the packages beside it: widget, container, list,
// valuepage, draw, layout and animation; fb holds the framebuffers; input and
// gesture turn pin levels into commands; png decodes PNGs, kept out of this
// package so an app that draws none links no decoder.
//
// A screen allocates when it is set up and not while it draws. uitest asserts
// that in one line.
//
// The smallest complete program is examples/hello. examples/fire runs on a
// laptop with no board and writes an animated GIF.
package ui
