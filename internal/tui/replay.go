package tui

import (
	"time"

	"github.com/ElenaFri/bootlore/internal/pace"
	"github.com/ElenaFri/bootlore/internal/timing"
)

// A paced replay retells the boot at (a multiple of) its real pace: the list
// is emptied, then each event reappears after the real gap that separated it
// from the previous one (see package pace). The replay retells the boot only:
// once the boot end is shown, everything logged afterwards appears at once,
// and the replay also ends whenever it has caught up with every event, so live
// events are never delayed for long.
//
// The model stays pure: time is passed in, so the run loop drives it with the
// wall clock and the tests with fixed instants.

// replayState is the part of the model a replay needs.
type replayState struct {
	replaying bool
	holding   bool            // history kept off screen until a replay starts
	requested bool            // a replay was asked for; StartRequestedReplay acts on it
	start     time.Time       // wall-clock instant the replay began
	speed     float64         // 1 = real pace
	due       []time.Duration // per-event due offsets for all[:len(due)]
	revealed  int             // number of all[] events shown so far
	bootEnd   int             // index of the boot end in all[], -1 unknown
}

// Replaying reports whether a paced replay is in progress.
func (m *Model) Replaying() bool { return m.replay.replaying }

// ReplayProgress returns how many events the replay has shown, out of all.
func (m *Model) ReplayProgress() (shown, total int) {
	return m.replay.revealed, len(m.all)
}

// BeginReplay empties the list and starts retelling the history from its
// first event, at the given speed (1 = real pace). With no history it does
// nothing. Starting a replay switches following on, so the newest event stays
// on screen.
func (m *Model) BeginReplay(now time.Time, speed float64) {
	if len(m.all) == 0 {
		return
	}
	m.replay = replayState{
		replaying: true,
		start:     now,
		speed:     speed,
		bootEnd:   -1,
	}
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

// StartRequestedReplay begins a requested replay once there is something to
// retell. It reports whether a replay started.
func (m *Model) StartRequestedReplay(now time.Time, speed float64) bool {
	if !m.replay.requested || len(m.all) == 0 {
		return false
	}
	m.BeginReplay(now, speed)
	return true
}

// RevealDue shows every event whose turn has come at the given instant, and
// reports whether anything changed.
func (m *Model) RevealDue(now time.Time) bool {
	r := &m.replay
	if !r.replaying {
		return false
	}
	m.extendSchedule()
	elapsed := now.Sub(r.start)
	changed := false
	for r.revealed < len(m.all) && r.due[r.revealed] <= elapsed {
		i := r.revealed
		m.reveal(i)
		r.revealed++
		changed = true
		if i == r.bootEnd {
			break // the boot is retold: show the rest at once
		}
	}
	if r.revealed == len(m.all) || (r.bootEnd >= 0 && r.revealed > r.bootEnd) {
		m.finishReplay()
		return true
	}
	return changed
}

// SkipReplay ends a replay at once, showing every event; it also releases a
// history held for a replay that has not started yet.
func (m *Model) SkipReplay() {
	if m.replay.replaying || m.replay.holding {
		m.finishReplay()
	}
}

// extendSchedule computes the due offset of every event not scheduled yet,
// including events that arrived during the replay.
func (m *Model) extendSchedule() {
	r := &m.replay
	for len(r.due) < len(m.all) {
		n := len(r.due)
		if n == 0 {
			r.due = append(r.due, 0)
			continue
		}
		gap := pace.Delay(m.all[n-1].MonotonicTimestamp, m.all[n].MonotonicTimestamp, r.speed)
		r.due = append(r.due, r.due[n-1]+gap)
	}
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
// revealed so far, or everything.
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
