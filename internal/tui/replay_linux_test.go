//go:build linux

package tui

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/ElenaFri/bootlore/internal/collector"
)

// startWith runs the TUI with the given settings against a pseudo-terminal.
func startWith(t *testing.T, runner collector.Runner, s Settings) *session {
	t.Helper()
	return startSettings(t, runner, s, 100, 12)
}

// With --replay the boot is retold as soon as its history is loaded: the
// status bar shows the replay, then the full list once it has caught up.
func TestRunReplayFlagRetellsTheBoot(t *testing.T) {
	s := startWith(t, replayOf(nmEvent, bootMsg, nmEvent2), Settings{Replay: true, Pace: 10})
	s.pty.WaitFor(t, 0, "replay ")
	s.pty.WaitFor(t, 0, "3/3 events") // replay over: back to the normal status bar
	s.pty.WaitFor(t, 0, "r:replay")

	s.pty.Type(t, "q")
	if err := s.finish(t); err != nil {
		t.Fatalf("Run returned %v", err)
	}
}

// r retells the boot at any time; space skips straight to the end.
func TestRunReplayKeyAndSkip(t *testing.T) {
	s := startWith(t, replayOf(nmEvent, bootMsg, nmEvent2), Settings{Pace: 0.01}) // very slow on purpose
	s.pty.WaitFor(t, 0, "3/3 events")

	mark := s.pty.Mark()
	s.pty.Type(t, "r")
	s.pty.WaitFor(t, mark, "replay 1/3") // first event shown, the rest still pending

	mark = s.pty.Mark()
	s.pty.Type(t, " ")
	s.pty.WaitFor(t, mark, "3/3 events")

	s.pty.Type(t, "q")
	if err := s.finish(t); err != nil {
		t.Fatalf("Run returned %v", err)
	}
}

// Service mode: switching to the monitor's terminal retells the boot.
func TestRunReplaysWhenItsTerminalBecomesActive(t *testing.T) {
	var mu sync.Mutex
	current := 7 // the desktop is on tty7
	restore := activeConsole
	activeConsole = func() func() (int, bool) {
		return func() (int, bool) {
			mu.Lock()
			defer mu.Unlock()
			return current, true
		}
	}
	t.Cleanup(func() { activeConsole = restore })

	s := startWith(t, replayOf(nmEvent, bootMsg, nmEvent2), Settings{VT: 9, Pace: 0.01})
	s.pty.WaitFor(t, 0, "3/3 events") // nobody watching: no replay

	mark := s.pty.Mark()
	mu.Lock()
	current = 9 // the user switches to tty9
	mu.Unlock()
	s.pty.WaitFor(t, mark, "replay 1/3")

	s.pty.Type(t, "q")
	if err := s.finish(t); err != nil {
		t.Fatalf("Run returned %v", err)
	}
}

// watchActivation signals each switch to the terminal, and once at start if
// the terminal is already the active one.
func TestWatchActivation(t *testing.T) {
	seq := []int{9, 9, 7, 7, 9, 9, 9}
	var mu sync.Mutex
	i := 0
	active := func() (int, bool) {
		mu.Lock()
		defer mu.Unlock()
		n := seq[len(seq)-1]
		if i < len(seq) {
			n = seq[i]
			i++
		}
		return n, true
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	ch := make(chan struct{}, 8)
	go watchActivation(ctx, 9, active, time.Millisecond, ch)

	// Two activations: already active at start, then back from tty7.
	for n := 0; n < 2; n++ {
		select {
		case <-ch:
		case <-time.After(2 * time.Second):
			t.Fatalf("activation %d not signalled", n+1)
		}
	}
	time.Sleep(20 * time.Millisecond) // let the poller run past the sequence
	select {
	case <-ch:
		t.Error("staying on the terminal must not signal again")
	default:
	}
}

// An unknown active console (no VT subsystem) never signals.
func TestWatchActivationUnknownConsole(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	ch := make(chan struct{}, 1)
	go watchActivation(ctx, 9, func() (int, bool) { return 0, false }, time.Millisecond, ch)
	select {
	case <-ch:
		t.Error("an unknown console must not count as activation")
	case <-time.After(30 * time.Millisecond):
	}
}
