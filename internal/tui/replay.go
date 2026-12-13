package tui

import (
	"strconv"
	"time"

	"github.com/ElenaFri/bootlore/internal/pace"
	"github.com/ElenaFri/bootlore/internal/timing"
)

// A paced replay retells the boot slowly enough to be followed: the list is
// emptied, then each event reappears after the real gap that separated it
// from the previous one, never faster than a reading pace (see package pace).
// The user steers it live: p pauses, + and - double or halve the speed, space
// skips to the end. The replay retells the boot only: once the boot end is
// shown, everything logged afterwards appears at once; it also ends whenever
// it has caught up with every event, so live events are never held back.
//
// The model stays pure: time is passed in, so the run loop drives it with the
// wall clock and the tests with fixed instants. Time-dependent key effects
// (pause, speed) are recorded by Key and applied by the next RevealDue, at
// most one frame later.

// Bounds of the replay speed for the + and - keys.
const (
	MinPace = 0.125
	MaxPace = 8
)

// replayState is the part of the model a replay needs.
type replayState struct {
	replaying   bool
	holding     bool      // history kept off screen until a replay starts
	requested   bool      // a replay was asked for; StartRequestedReplay acts on it
	paused      bool      // p toggles it
	pausedAt    time.Time // first frame seen paused; zero while running
	rescaleFrom float64   // speed before a +/- press, applied at the next frame
	nextAt      time.Time // when the next event is due
	revealed    int       // number of all[] events shown so far
	bootEnd     int       // index of the boot end in all[], -1 unknown
}

// Replaying reports whether a paced replay is in progress.
func (m *Model) Replaying() bool { return m.replay.replaying }

// ReplayPaused reports whether the replay in progress is paused.
func (m *Model) ReplayPaused() bool { return m.replay.replaying && m.replay.paused }

// ReplayProgress returns how many events the replay has shown, out of all.
func (m *Model) ReplayProgress() (shown, total int) {
	return m.replay.revealed, len(m.all)
}

// Pace returns the replay speed: 1 is the natural pace, 2 twice as fast. It
// survives across replays, so a speed chosen with + or - is kept.
func (m *Model) Pace() float64 {
	if m.pace <= 0 {
		return 1
	}
	return m.pace
}

// SetPace sets the replay speed; non-positive values are ignored.
func (m *Model) SetPace(speed float64) {
	if speed > 0 {
		m.pace = speed
	}
}

// BeginReplay empties the list and starts retelling the history from its
// first event at the given speed. With no history it does nothing. Starting a
// replay switches following on, so the newest event stays on screen.
func (m *Model) BeginReplay(now time.Time, speed float64) {
	if len(m.all) == 0 {
		return
	}
	m.SetPace(speed)
	m.replay = replayState{replaying: true, nextAt: now, bootEnd: -1}
	if i, ok := timing.BootEnd(m.all); ok {
		m.replay.bootEnd = i
	}
	m.detail = false
	m.follow = true
	m.recompute() // nothing revealed yet: an empty list
}

// RequestReplay asks for a replay (the r key does the same); it starts as
// soon as there is something to retell, see StartRequestedReplay.
func (m *Model) RequestReplay() { m.replay.requested = true }

// HoldForReplay keeps arriving events off screen until a replay begins, so a
// replay asked for at start does not flash the whole history first.
func (m *Model) HoldForReplay() {
	if !m.replay.replaying {
		m.replay.holding = true
		m.recompute()
	}
}

// ReleaseHold shows the history if it is still held back, for when the replay
// it was waiting for cannot happen (the journal failed mid-way).
func (m *Model) ReleaseHold() {
	if m.replay.holding {
		m.finishReplay()
	}
}

// StartRequestedReplay begins a requested replay at the current speed, once
// there is something to retell. It reports whether a replay started.
func (m *Model) StartRequestedReplay(now time.Time) bool {
	if !m.replay.requested || len(m.all) == 0 {
		return false
	}
	m.BeginReplay(now, m.Pace())
	return true
}

// RevealDue shows every event whose turn has come at the given instant, and
// reports whether anything changed.
func (m *Model) RevealDue(now time.Time) bool {
	if !m.replay.replaying {
		return false
	}
	if m.pauseReplay(now) {
		return false
	}
	m.adjustReplayClock(now)
	return m.finishIfCaughtUp(m.revealDueEvents(now))
}

func (m *Model) pauseReplay(now time.Time) bool {
	if !m.replay.paused {
		return false
	}
	if m.replay.pausedAt.IsZero() {
		m.replay.pausedAt = now
	}
	return true
}

func (m *Model) adjustReplayClock(now time.Time) {
	r := &m.replay
	if !r.pausedAt.IsZero() { // resuming: the paused span does not count
		r.nextAt = r.nextAt.Add(now.Sub(r.pausedAt))
		r.pausedAt = time.Time{}
	}
	if r.rescaleFrom == 0 {
		return
	}
	if left := r.nextAt.Sub(now); left > 0 { // speed changed: rescale the wait in progress
		r.nextAt = now.Add(time.Duration(float64(left) * r.rescaleFrom / m.Pace()))
	}
	r.rescaleFrom = 0
}

func (m *Model) revealDueEvents(now time.Time) bool {
	r := &m.replay
	changed := false
	for r.revealed < len(m.all) && !now.Before(r.nextAt) {
		i := r.revealed
		m.reveal(i)
		r.revealed++
		changed = true
		if i == r.bootEnd {
			break // the boot is retold: show the rest at once
		}
		if r.revealed < len(m.all) {
			gap := pace.Delay(m.all[i].MonotonicTimestamp, m.all[i+1].MonotonicTimestamp, m.Pace())
			r.nextAt = r.nextAt.Add(gap)
		}
	}
	return changed
}

func (m *Model) finishIfCaughtUp(changed bool) bool {
	r := &m.replay
	if r.revealed < len(m.all) && (r.bootEnd < 0 || r.revealed <= r.bootEnd) {
		return changed
	}
	m.finishReplay()
	return true
}

// SkipReplay ends a replay at once, showing every event; it also releases a
// history held for a replay that has not started yet.
func (m *Model) SkipReplay() {
	if m.replay.replaying || m.replay.holding {
		m.finishReplay()
	}
}

// togglePause pauses or resumes the replay in progress.
func (m *Model) togglePause() {
	if m.replay.replaying {
		m.replay.paused = !m.replay.paused
	}
}

// changePace multiplies the replay speed by factor, within [MinPace, MaxPace].
// During a replay the wait in progress is rescaled at the next frame.
func (m *Model) changePace(factor float64) {
	old := m.Pace()
	if (factor > 1 && old >= MaxPace) || (factor < 1 && old <= MinPace) {
		return
	}
	next := old * factor
	if next > MaxPace {
		next = MaxPace
	}
	if next < MinPace {
		next = MinPace
	}
	m.pace = next
	if m.replay.replaying && m.replay.rescaleFrom == 0 {
		m.replay.rescaleFrom = old
	}
}

// paceLabel renders the replay speed for the status bar: "1x", "0.5x", "2x".
func paceLabel(speed float64) string {
	return strconv.FormatFloat(speed, 'g', -1, 64) + "x"
}

// reveal shows event i of the history if it passes the filter.
func (m *Model) reveal(i int) {
	if m.filter.Match(m.all[i]) {
		m.visible = append(m.visible, i)
		m.followTail()
	}
}

// finishReplay ends the replay and shows the whole history.
func (m *Model) finishReplay() {
	m.replay = replayState{bootEnd: -1}
	m.recompute()
	m.followTail()
}

// revealLimit is how much of the history the list may show: what a replay has
// revealed so far, nothing while held, or everything.
func (m *Model) revealLimit() int {
	switch {
	case m.replay.replaying:
		return m.replay.revealed
	case m.replay.holding:
		return 0
	}
	return len(m.all)
}

// followTail keeps the newest event selected and on screen while following,
// like tail -f. It never moves the cursor under an open detail pane.
func (m *Model) followTail() {
	if !m.follow || m.detail || len(m.visible) == 0 {
		return
	}
	m.cursor = len(m.visible) - 1
	m.clampWindow()
}
