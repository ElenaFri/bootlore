package tui

import (
	"strings"
	"testing"
	"time"

	"github.com/ElenaFri/bootlore/internal/event"
)

// t0 is the wall-clock instant a replay starts in these tests.
var t0 = time.Date(2026, 12, 13, 12, 0, 0, 0, time.UTC)

// at builds an event logged at the given monotonic offset.
func at(msg string, offset time.Duration) event.Event {
	e := newTestEvent(msg, "")
	e.MonotonicTimestamp = offset
	return e
}

// bootEndAt builds the system manager's startup summary: the boot end.
func bootEndAt(offset time.Duration) event.Event {
	return at("Startup finished in 1.000s (kernel) + 2.000s (userspace) = 3.000s.", offset)
}

// A replay hides the history, then shows the first event at once.
func TestBeginReplayRestartsFromTheFirstEvent(t *testing.T) {
	m := newModel(at("one", 1*time.Second), at("two", 1300*time.Millisecond))
	m.BeginReplay(t0, 1)

	if !m.Replaying() {
		t.Fatal("BeginReplay should start a replay")
	}
	if m.Count() != 0 {
		t.Errorf("before the first tick nothing is shown, got %d", m.Count())
	}
	if !m.RevealDue(t0) || m.Count() != 1 {
		t.Errorf("the first event is due immediately: count = %d, want 1", m.Count())
	}
}

// Each event appears after the real gap that separated it from the previous one.
func TestRevealDueFollowsRealGaps(t *testing.T) {
	m := newModel(
		at("one", 1000*time.Millisecond),
		at("two", 1300*time.Millisecond),
		at("three", 1700*time.Millisecond),
	)
	m.BeginReplay(t0, 1)

	steps := []struct {
		elapsed time.Duration
		want    int
	}{
		{0, 1},
		{299 * time.Millisecond, 1},
		{300 * time.Millisecond, 2},
		{699 * time.Millisecond, 2},
	}
	for _, s := range steps {
		m.RevealDue(t0.Add(s.elapsed))
		if m.Count() != s.want {
			t.Errorf("after %v: count = %d, want %d", s.elapsed, m.Count(), s.want)
		}
	}
	m.RevealDue(t0.Add(700 * time.Millisecond))
	if m.Count() != 3 {
		t.Errorf("after 700ms: count = %d, want 3", m.Count())
	}
	if m.Replaying() {
		t.Error("once every event is shown the replay has caught up and ends")
	}
}

// The speed factor shortens every gap.
func TestRevealDueHonoursSpeed(t *testing.T) {
	m := newModel(at("one", 1000*time.Millisecond), at("two", 1300*time.Millisecond))
	m.BeginReplay(t0, 2)

	m.RevealDue(t0.Add(149 * time.Millisecond))
	if m.Count() != 1 {
		t.Errorf("at 2x the 300ms gap lasts 150ms: count = %d, want 1", m.Count())
	}
	m.RevealDue(t0.Add(150 * time.Millisecond))
	if m.Count() != 2 {
		t.Errorf("at 2x: count = %d, want 2", m.Count())
	}
}

// The replay retells the boot only: once the boot end is shown, everything
// that happened afterwards appears at once and the replay catches up.
func TestReplayStopsRetellingAtBootEnd(t *testing.T) {
	m := newModel(
		at("kernel", 1000*time.Millisecond),
		bootEndAt(1200*time.Millisecond),
		at("later", 30*time.Second),
		at("much later", 3*time.Hour),
	)
	m.BeginReplay(t0, 1)

	m.RevealDue(t0)
	m.RevealDue(t0.Add(200 * time.Millisecond))
	if m.Count() != 4 {
		t.Errorf("after the boot end the rest is shown at once: count = %d, want 4", m.Count())
	}
	if m.Replaying() {
		t.Error("the replay ends at the boot end")
	}
}

// Events that arrive live during a replay join it in order: they are not
// shown ahead of the events the replay has not reached yet.
func TestEventsArrivingDuringReplayArePaced(t *testing.T) {
	m := newModel(at("one", 1000*time.Millisecond), at("two", 1300*time.Millisecond))
	m.BeginReplay(t0, 1)
	m.RevealDue(t0)

	m.Append(at("live", 1500*time.Millisecond))
	if m.Count() != 1 || m.AllCount() != 3 {
		t.Fatalf("a live event waits its turn: count = %d/%d, want 1/3", m.Count(), m.AllCount())
	}
	m.RevealDue(t0.Add(300 * time.Millisecond))
	if m.Count() != 2 {
		t.Errorf("count = %d, want 2", m.Count())
	}
	m.RevealDue(t0.Add(500 * time.Millisecond))
	if m.Count() != 3 || m.Replaying() {
		t.Errorf("the live event comes last, then the replay ends: count = %d, replaying = %v", m.Count(), m.Replaying())
	}
}

// Skipping shows everything at once and ends the replay.
func TestSkipReplay(t *testing.T) {
	m := newModel(at("one", time.Second), at("two", 2*time.Second), at("three", 3*time.Second))
	m.BeginReplay(t0, 1)
	m.RevealDue(t0)

	m.Key(" ")
	if m.Replaying() || m.Count() != 3 {
		t.Errorf("space skips the replay: replaying = %v, count = %d", m.Replaying(), m.Count())
	}
	m.Key(" ") // outside a replay, space is harmless
	if m.Count() != 3 {
		t.Errorf("count = %d, want 3", m.Count())
	}
}

// A filter changed mid-replay applies to what has been shown so far, and to
// what the replay reveals next.
func TestFilterDuringReplay(t *testing.T) {
	net := func(msg string, off time.Duration) event.Event {
		e := at(msg, off)
		e.Category = event.CategoryNetwork
		return e
	}
	m := newModel(
		net("net one", 1000*time.Millisecond),
		at("other", 1100*time.Millisecond),
		net("net two", 1200*time.Millisecond),
	)
	m.BeginReplay(t0, 1)
	m.RevealDue(t0.Add(100 * time.Millisecond))

	if err := m.SetFilter("network"); err != nil {
		t.Fatal(err)
	}
	if m.Count() != 1 {
		t.Errorf("only the revealed network event shows: count = %d, want 1", m.Count())
	}
	m.RevealDue(t0.Add(400 * time.Millisecond))
	if m.Count() != 2 {
		t.Errorf("count = %d, want 2", m.Count())
	}
}

// During a replay the newest event stays on screen, like tail -f; scrolling
// up stops following, so the user can read in peace.
func TestReplayFollowsTheNewestEvent(t *testing.T) {
	var events []event.Event
	for i := 0; i < 40; i++ {
		events = append(events, at("e", time.Second+time.Duration(i)*10*time.Millisecond))
	}
	m := newModel(events...)
	m.BeginReplay(t0, 1)

	m.RevealDue(t0.Add(300 * time.Millisecond))
	if last := m.Count() - 1; m.Cursor() != last {
		t.Fatalf("cursor = %d, want the newest row %d", m.Cursor(), last)
	}
	if m.Cursor() < m.Top() || m.Cursor() >= m.Top()+m.PageSize() {
		t.Errorf("the newest row must be on screen: cursor %d, window [%d,%d)", m.Cursor(), m.Top(), m.Top()+m.PageSize())
	}

	m.Key("k")
	held := m.Cursor()
	m.RevealDue(t0.Add(450 * time.Millisecond)) // one more event revealed
	if m.Cursor() != held {
		t.Errorf("after scrolling up the cursor stays put: %d, want %d", m.Cursor(), held)
	}
}

// After a replay that kept following, live events keep scrolling into view.
func TestFollowingContinuesAfterReplay(t *testing.T) {
	m := newModel(at("one", time.Second), at("two", 1100*time.Millisecond))
	m.BeginReplay(t0, 1)
	m.Key(" ")

	m.Append(at("live", 5*time.Second))
	if m.Cursor() != m.Count()-1 {
		t.Errorf("cursor = %d, want the newest row %d", m.Cursor(), m.Count()-1)
	}
}

// Without a replay, the initial load keeps the cursor at the top: following
// is never switched on by itself.
func TestInitialLoadDoesNotFollow(t *testing.T) {
	m := newModel(at("one", time.Second), at("two", 2*time.Second), at("three", 3*time.Second))
	if m.Cursor() != 0 {
		t.Errorf("cursor = %d, want 0", m.Cursor())
	}
}

// r asks for a replay; it starts as soon as there is something to retell.
func TestReplayRequest(t *testing.T) {
	m := New()
	m.Resize(80, 24)
	m.Key("r")
	if m.StartRequestedReplay(t0) {
		t.Fatal("nothing to retell yet: the replay must wait")
	}
	m.Append(at("one", time.Second))
	if !m.StartRequestedReplay(t0) || !m.Replaying() {
		t.Fatal("the pending request starts once events exist")
	}
	if m.StartRequestedReplay(t0) {
		t.Error("a request starts one replay only")
	}
}

// r during a replay starts it over from the first event.
func TestReplayRestarts(t *testing.T) {
	m := newModel(at("one", time.Second), at("two", 1500*time.Millisecond), at("three", 1900*time.Millisecond))
	m.BeginReplay(t0, 1)
	m.RevealDue(t0.Add(500 * time.Millisecond))

	m.Key("r")
	t1 := t0.Add(10 * time.Second)
	m.StartRequestedReplay(t1)
	m.RevealDue(t1)
	if m.Count() != 1 {
		t.Errorf("a restarted replay begins with the first event: count = %d, want 1", m.Count())
	}
}

// A replay asked for at start holds the history off screen, and the hold is
// released (everything shown) if the awaited replay cannot happen.
func TestHoldForReplay(t *testing.T) {
	m := New()
	m.Resize(80, 24)
	m.HoldForReplay()
	m.Append(at("one", time.Second))
	m.Append(at("two", 2*time.Second))
	if m.Count() != 0 || m.AllCount() != 2 {
		t.Fatalf("held history stays off screen: count = %d/%d, want 0/2", m.Count(), m.AllCount())
	}
	m.ReleaseHold()
	if m.Count() != 2 {
		t.Errorf("released history is shown: count = %d, want 2", m.Count())
	}
	m.ReleaseHold() // nothing held any more: harmless
	if m.Count() != 2 {
		t.Errorf("count = %d, want 2", m.Count())
	}
}

// The held history becomes the replay once it starts.
func TestHeldHistoryIsReplayed(t *testing.T) {
	m := New()
	m.Resize(80, 24)
	m.HoldForReplay()
	m.Append(at("one", time.Second))
	m.Append(at("two", 1200*time.Millisecond))
	m.RequestReplay()
	if !m.StartRequestedReplay(t0) {
		t.Fatal("the replay should start over the held history")
	}
	m.RevealDue(t0)
	if m.Count() != 1 {
		t.Errorf("count = %d, want 1", m.Count())
	}
	m.ReleaseHold() // a running replay is no hold: unaffected
	if m.Count() != 1 || !m.Replaying() {
		t.Errorf("ReleaseHold must not cut a running replay short: count = %d, replaying = %v", m.Count(), m.Replaying())
	}
}

// p pauses the replay; nothing appears while paused, and on resume the wait
// that was left before the next event is kept, not lost or restarted.
func TestPauseFreezesTheReplay(t *testing.T) {
	m := newModel(at("one", 1000*time.Millisecond), at("two", 1300*time.Millisecond), at("three", 1700*time.Millisecond))
	m.BeginReplay(t0, 1)
	m.RevealDue(t0) // "one" shown, "two" due at +300ms

	m.Key("p")
	m.RevealDue(t0.Add(100 * time.Millisecond)) // paused here: 200ms of wait left
	m.RevealDue(t0.Add(5 * time.Second))
	if m.Count() != 1 || !m.ReplayPaused() {
		t.Fatalf("nothing appears while paused: count = %d, paused = %v", m.Count(), m.ReplayPaused())
	}
	if !strings.Contains(statusLine(m), "paused") || !strings.Contains(statusLine(m), "p:resume") {
		t.Errorf("status line %q should show the pause and how to resume", statusLine(m))
	}

	m.Key("p")
	resumed := t0.Add(5 * time.Second)
	m.RevealDue(resumed) // the driver's next frame registers the resume
	m.RevealDue(resumed.Add(199 * time.Millisecond))
	if m.Count() != 1 {
		t.Errorf("the 200ms left must still be waited: count = %d, want 1", m.Count())
	}
	m.RevealDue(resumed.Add(200 * time.Millisecond))
	if m.Count() != 2 {
		t.Errorf("after the remaining wait: count = %d, want 2", m.Count())
	}
}

// p outside a replay does nothing.
func TestPauseOutsideReplay(t *testing.T) {
	m := newModel(at("one", time.Second))
	m.Key("p")
	if m.ReplayPaused() || m.Count() != 1 {
		t.Errorf("p outside a replay must be harmless: paused = %v, count = %d", m.ReplayPaused(), m.Count())
	}
}

// + speeds the replay up while it runs: the wait in progress shrinks too.
func TestSpeedUpDuringReplay(t *testing.T) {
	m := newModel(at("one", 1*time.Second), at("two", 2*time.Second), at("three", 3*time.Second))
	m.BeginReplay(t0, 1)
	m.RevealDue(t0) // "two" due at +1s

	m.Key("+")
	if m.Pace() != 2 {
		t.Fatalf("pace = %v, want 2", m.Pace())
	}
	// The change applies at the next frame (+500ms here): 500ms were left
	// there, and at 2x that becomes 250ms.
	m.RevealDue(t0.Add(500 * time.Millisecond))
	m.RevealDue(t0.Add(749 * time.Millisecond))
	if m.Count() != 1 {
		t.Errorf("count = %d, want 1", m.Count())
	}
	m.RevealDue(t0.Add(750 * time.Millisecond))
	if m.Count() != 2 {
		t.Errorf("the remaining wait halves: count = %d, want 2", m.Count())
	}
	if !strings.Contains(statusLine(m), "2x") {
		t.Errorf("status line %q should show the speed", statusLine(m))
	}
}

// - slows the replay down; = works like + (same key, unshifted, on QWERTY).
func TestSpeedKeys(t *testing.T) {
	m := newModel(at("one", time.Second))
	m.Key("-")
	if m.Pace() != 0.5 {
		t.Errorf("after -: pace = %v, want 0.5", m.Pace())
	}
	m.Key("=")
	if m.Pace() != 1 {
		t.Errorf("after =: pace = %v, want 1", m.Pace())
	}
}

// The speed keys stop at sensible bounds.
func TestSpeedBounds(t *testing.T) {
	m := newModel(at("one", time.Second))
	for i := 0; i < 20; i++ {
		m.Key("+")
	}
	if m.Pace() != MaxPace {
		t.Errorf("pace = %v, want the %v ceiling", m.Pace(), MaxPace)
	}
	for i := 0; i < 20; i++ {
		m.Key("-")
	}
	if m.Pace() != MinPace {
		t.Errorf("pace = %v, want the %v floor", m.Pace(), MinPace)
	}
}

// A starting speed outside the bounds (--pace 100, --pace 0.01) is brought
// back within them by the first press that goes towards them.
func TestSpeedKeysFromOutOfRangeStart(t *testing.T) {
	m := newModel(at("one", time.Second))
	m.SetPace(100)
	m.Key("-")
	if m.Pace() != MaxPace {
		t.Errorf("from 100x, - gives %v, want %v", m.Pace(), MaxPace)
	}
	m.SetPace(0.01)
	m.Key("+")
	if m.Pace() != MinPace {
		t.Errorf("from 0.01x, + gives %v, want %v", m.Pace(), MinPace)
	}
	m.SetPace(0) // ignored: keeps the current speed
	if m.Pace() != MinPace {
		t.Errorf("SetPace(0) must be ignored, pace = %v", m.Pace())
	}
}

// A speed chosen outside a replay is kept for the next one.
func TestSpeedIsKeptForTheNextReplay(t *testing.T) {
	m := newModel(at("one", 1*time.Second), at("two", 2*time.Second))
	m.Key("+")
	m.Key("r")
	m.StartRequestedReplay(t0)
	m.RevealDue(t0)
	m.RevealDue(t0.Add(500 * time.Millisecond))
	if m.Count() != 2 {
		t.Errorf("a 1s gap at 2x lasts 500ms: count = %d, want 2", m.Count())
	}
}

// Nothing to retell: no replay.
func TestBeginReplayOnEmptyHistory(t *testing.T) {
	m := New()
	m.BeginReplay(t0, 1)
	if m.Replaying() || m.RevealDue(t0) {
		t.Error("an empty history cannot be replayed")
	}
}

// The status bar shows the progress and how to skip.
func TestStatusLineDuringReplay(t *testing.T) {
	m := newModel(at("one", time.Second), at("two", 2*time.Second))
	m.BeginReplay(t0, 1)
	m.RevealDue(t0)

	line := statusLine(m)
	for _, want := range []string{"replay", "1/2", "1x", "space:skip", "p:pause", "+/-:speed", "q:quit"} {
		if !strings.Contains(line, want) {
			t.Errorf("status line %q should contain %q", line, want)
		}
	}
	m.Key(" ")
	if strings.Contains(statusLine(m), "space:skip") {
		t.Error("once the replay is over the skip hint goes away")
	}
	if !strings.Contains(statusLine(m), "r:replay") {
		t.Error("outside a replay the status bar should advertise r:replay")
	}
}
