package pace

import (
	"testing"
	"time"
)

// A replay must stay readable: at speed 1 it never shows more than five
// events a second, however dense the boot (a real boot logs hundreds a second).
func TestReadStepKeepsTheReplayReadable(t *testing.T) {
	if perSecond := time.Second / ReadStep; perSecond > 5 {
		t.Errorf("ReadStep %v allows %d events a second; a readable replay shows at most 5", ReadStep, perSecond)
	}
}

// Above the reading floor, an event is shown after the real gap that
// separated it from the previous one.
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

// Events logged at the same instant (a kernel ring-buffer flush, hundreds of
// lines) are shown no faster than one per reading step.
func TestDelayNeverFasterThanReading(t *testing.T) {
	if got := Delay(time.Second, time.Second, 1); got != ReadStep {
		t.Errorf("Delay with no gap = %v, want %v", got, ReadStep)
	}
	if got := Delay(time.Second, time.Second+time.Microsecond, 1); got != ReadStep {
		t.Errorf("Delay with a 1µs gap = %v, want %v", got, ReadStep)
	}
}

// Speed scales the reading floor and the cap too, so a faster replay really is
// faster everywhere, bursts included.
func TestDelaySpeedScalesFloorAndCap(t *testing.T) {
	if got, want := Delay(time.Second, time.Second, 2), ReadStep/2; got != want {
		t.Errorf("burst step at 2x = %v, want %v", got, want)
	}
	if got, want := Delay(10*time.Second, 70*time.Second, 4), MaxGap/4; got != want {
		t.Errorf("capped gap at 4x = %v, want %v", got, want)
	}
	if got, want := Delay(time.Second, time.Second, 0.5), 2*ReadStep; got != want {
		t.Errorf("burst step at 0.5x = %v, want %v", got, want)
	}
}

// Out-of-order or unknown timestamps count as no gap: one reading step.
func TestDelayToleratesUnknownAndBackwardTimestamps(t *testing.T) {
	for _, tc := range []struct {
		name       string
		prev, next time.Duration
	}{
		{"backwards", 5 * time.Second, 4 * time.Second},
		{"unknown previous", 0, 4 * time.Second},
		{"unknown next", 4 * time.Second, 0},
	} {
		if got := Delay(tc.prev, tc.next, 1); got != ReadStep {
			t.Errorf("%s: Delay = %v, want %v", tc.name, got, ReadStep)
		}
	}
}

// A non-positive speed is treated as speed 1 rather than dividing by zero.
func TestDelayDefaultsNonPositiveSpeed(t *testing.T) {
	for _, speed := range []float64{0, -3} {
		if got := Delay(time.Second, 1200*time.Millisecond, speed); got != 200*time.Millisecond {
			t.Errorf("Delay at speed %v = %v, want 200ms (speed 1)", speed, got)
		}
	}
}
