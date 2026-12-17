package animation

// NewEaseIn creates an animator with a quadratic ease-in curve.
func NewEaseIn(durationUS int64) Animator {
	return &linear{durationUS: durationUS, ease: func(t float32) float32 {
		return t * t
	}}
}

// NewEaseOut creates an animator with a quadratic ease-out curve.
func NewEaseOut(durationUS int64) Animator {
	return &linear{durationUS: durationUS, ease: func(t float32) float32 {
		inv := 1 - t
		return 1 - inv*inv
	}}
}

// NewEaseInOut creates an animator with a smoothstep ease-in-out curve.
func NewEaseInOut(durationUS int64) Animator {
	return &linear{durationUS: durationUS, ease: func(t float32) float32 {
		return t * t * (3 - 2*t)
	}}
}
