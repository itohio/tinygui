package ui

import (
	"math/rand"
	"time"

	"tinygo.org/x/drivers"
)

var _ Context = (*RandomContext)(nil)

// RandomContext implements randomly shifting context.
// It is especially useful for OLED displays to prevent burn-in.
type RandomContext struct {
	ContextImpl
	dW, dH   int16
	lastTime time.Time
	interval time.Duration
}

// NewRandomContext returns a context that periodically moves the origin within
// the physical display bounds to avoid static burn-in.
func NewRandomContext(d drivers.Displayer, interval time.Duration, w, h uint16) RandomContext {
	dW, dH := d.Size()
	return RandomContext{
		ContextImpl: NewContext(d, w, h, 0, 0),
		lastTime:    time.Now(),
		dW:          dW,
		dH:          dH,
		interval:    interval,
	}
}

// Move shifts the origin to a new random place once interval has passed
// since the last move. It doesn't allocate. ChildContext(&c, …) calls it
// (draw through that instead of Clone, which allocates a context each call);
// an app drawing through &c.ContextImpl calls Move itself, once per frame.
func (c *RandomContext) Move() {
	if time.Since(c.lastTime) <= c.interval {
		return
	}
	dx := int32(c.dW - int16(c.w))
	dy := int32(c.dH - int16(c.h))
	if dx <= 0 {
		dx = 1
	}
	if dy <= 0 {
		dy = 1
	}
	c.x = int16(rand.Int31n(dx))
	c.y = int16(rand.Int31n(dy))
	c.lastTime = time.Now()
}

// Clone moves the context if its time has come (Move), then clones it like
// ContextImpl.Clone.
func (c *RandomContext) Clone(widget Widget, w, h uint16) Context {
	c.Move()
	return c.ContextImpl.Clone(widget, w, h)
}
