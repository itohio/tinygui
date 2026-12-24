package animation

// Animator describes a time-based interpolator operating on multiple value channels.
type Animator interface {
	// Start begins an animation between start and end channel values at startUnixMicro,
	// in microseconds on the caller's own clock (any steady counter will do, not
	// only the Unix epoch). The provided slices must remain valid until another
	// Start call. start and end must have the same non-zero length: otherwise
	// the animator is left inactive, without an error.
	Start(start, end []float32, startUnixMicro int64)
	// Update advances the animation to nowUnixMicro, writing interpolated values into dst in place and returning true when finished.
	// It also returns true, writing nothing, when nothing is running: Start was
	// not called or refused its slices, or len(dst) is shorter than the channels.
	// A duration of 0 or less finishes on the first call by writing the end values.
	Update(dst []float32, nowUnixMicro int64) bool
}
