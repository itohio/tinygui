// Package animation interpolates values over time for transitions such as a
// gauge settling on a new reading or a page sliding in. An Animator is made with
// NewLinear, NewEaseIn, NewEaseOut or NewEaseInOut, started between two sets of
// channel values, and advanced from the caller's own clock; it allocates only
// when it is made.
package animation
