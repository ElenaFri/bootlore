package pace

import (
	"testing"
	"time"
)

// At real speed, an event is shown after the real gap that separated it from
// the previous one.
func TestDelayFollowsRealGap(t *testing.T) {
	got := Delay(2*time.Second, 2500*time.Millisecond, 1)
	if want := 500 * time.Millisecond; got != want {
		t.Errorf("Delay(2s, 2.5s, 1x) = %v, want %v", got, want)
	}
}

// The speed factor scales the gap: 2x halves it.
func TestDelayScalesWithSpeed(t *testing.T) {
	got := Delay(2*time.Second, 2500*time.Millisecond, 2)
	if want := 250 * time.Millisecond; got != want {
		t.Errorf("Delay at 2x = %v, want %v", got, want)
	}
}

// Long quiet periods are capped so a replay never stalls on a silent minute.
func TestDelayCapsLongGaps(t *testing.T) {
	if got := Delay(10*time.Second, 70*time.Second, 1); got != MaxGap {
		t.Errorf("Delay over a 60 s gap = %v, want the %v cap", got, MaxGap)
	}
}

// Events logged at the same instant (a kernel ring-buffer flush) still get a
// minimum step, so a burst scrolls visibly instead of appearing all at once.
func TestDelayGivesBurstsAMinimumStep(t *testing.T) {
	if got := Delay(time.Second, time.Second, 1); got != MinStep {
		t.Errorf("Delay with no gap = %v, want %v", got, MinStep)
	}
	if got := Delay(time.Second, time.Second+time.Microsecond, 1); got != MinStep {
		t.Errorf("Delay with a 1µs gap = %v, want %v", got, MinStep)
	}
}

// Out-of-order or unknown timestamps never produce a negative or zero wait.
func TestDelayToleratesUnknownAndBackwardTimestamps(t *testing.T) {
	for _, tc := range []struct {
		name       string
		prev, next time.Duration
	}{
		{"backwards", 5 * time.Second, 4 * time.Second},
		{"unknown previous", 0, 4 * time.Second},
		{"unknown next", 4 * time.Second, 0},
	} {
		if got := Delay(tc.prev, tc.next, 1); got != MinStep {
			t.Errorf("%s: Delay = %v, want %v", tc.name, got, MinStep)
		}
	}
}

// A non-positive speed is treated as real speed rather than dividing by zero.
func TestDelayDefaultsNonPositiveSpeed(t *testing.T) {
	for _, speed := range []float64{0, -3} {
		if got := Delay(time.Second, 1200*time.Millisecond, speed); got != 200*time.Millisecond {
			t.Errorf("Delay at speed %v = %v, want 200ms (real speed)", speed, got)
		}
	}
}
