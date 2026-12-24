package animation

// linear implements Animator using linear interpolation between channels.
type linear struct {
	start      []float32
	end        []float32
	startUS    int64
	durationUS int64
	active     bool
	ease       func(float32) float32 // the curve; nil is a straight line
}

// NewLinear returns an Animator that interpolates channels linearly over durationUS microseconds.
func NewLinear(durationUS int64) Animator {
	return &linear{durationUS: durationUS}
}

func (l *linear) Start(start, end []float32, startUnixMicro int64) {
	if len(start) == 0 || len(start) != len(end) {
		l.active = false
		l.start, l.end = nil, nil // no channels
		return
	}
	l.start = start
	l.end = end
	l.startUS = startUnixMicro
	l.active = true
}

func (l *linear) Update(dst []float32, nowUnixMicro int64) bool {
	if !l.active || len(l.start) == 0 || len(dst) < len(l.start) {
		return true
	}

	if l.durationUS <= 0 {
		copy(dst[:len(l.start)], l.end[:len(l.start)])
		l.active = false
		return true
	}

	elapsed := nowUnixMicro - l.startUS
	var t float32
	switch {
	case elapsed <= 0:
		t = 0
	case elapsed >= l.durationUS:
		t = 1
	default:
		t = float32(elapsed) / float32(l.durationUS)
	}

	eased := t
	if l.ease != nil {
		eased = l.ease(t)
	}
	for i := 0; i < len(l.start); i++ {
		start := l.start[i]
		dst[i] = start + (l.end[i]-start)*eased
	}

	if t >= 1 {
		copy(dst[:len(l.start)], l.end[:len(l.start)])
		l.active = false
		return true
	}

	return false
}
