// Package pace computes the rhythm of a paced replay: retelling a boot slowly
// enough to be followed.
//
// A real boot is far too dense to read live: hundreds of events a second, and
// kernel ring-buffer flushes of hundreds of lines sharing one timestamp. So at
// speed 1 each event is shown after the real gap that separated it from the
// previous one, but never sooner than ReadStep (about the time to read one
// line) and never later than MaxGap (a quiet minute does not stall the
// replay). The speed factor then divides the whole thing, reading floor
// included: 2 is twice as fast everywhere, bursts too.
package pace

import "time"

const (
	// ReadStep is the shortest wait between two events at speed 1: a replay
	// shows at most five events a second, one line every 200ms.
	ReadStep = 200 * time.Millisecond
	// MaxGap is the longest wait between two events at speed 1.
	MaxGap = time.Second
)

// Delay returns how long to wait, at the given speed, before showing an event
// at monotonic offset next when the previous one was at prev. Unknown (zero)
// or backward timestamps count as no gap; a non-positive speed means 1.
func Delay(prev, next time.Duration, speed float64) time.Duration {
	if speed <= 0 {
		speed = 1
	}
	var gap time.Duration
	if prev > 0 && next > prev {
		gap = next - prev
	}
	switch {
	case gap < ReadStep:
		gap = ReadStep
	case gap > MaxGap:
		gap = MaxGap
	}
	return time.Duration(float64(gap) / speed)
}
