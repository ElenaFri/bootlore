// Package pace computes the rhythm of a paced replay: retelling a boot at (a
// multiple of) its real pace, each event shown after the real gap that
// separated it from the previous one.
//
// Two adjustments keep the replay watchable: long quiet periods are capped so
// it never stalls, and events logged at the same instant (a kernel ring-buffer
// flush, hundreds of lines with one timestamp) get a minimum step so a burst
// scrolls visibly instead of appearing all at once.
package pace

import "time"

const (
	// MaxGap is the longest wait between two revealed events.
	MaxGap = time.Second
	// MinStep is the shortest wait between two revealed events.
	MinStep = 2 * time.Millisecond
)

// Delay returns how long to wait, at the given speed, before showing an event
// at monotonic offset next when the previous one was at prev. Speed 1 is the
// real pace, 2 twice as fast; a non-positive speed means the real pace.
// Unknown (zero) or backward timestamps yield the minimum step.
func Delay(prev, next time.Duration, speed float64) time.Duration {
	if speed <= 0 {
		speed = 1
	}
	if prev <= 0 || next <= 0 || next <= prev {
		return MinStep
	}
	d := time.Duration(float64(next-prev) / speed)
	switch {
	case d < MinStep:
		return MinStep
	case d > MaxGap:
		return MaxGap
	}
	return d
}
