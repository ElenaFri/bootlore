//go:build linux

// The run loop of the TUI: owns the terminal, feeds the model from the journal
// (replay + live) and redraws on every change.
package tui

import (
	"context"
	"io"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/ElenaFri/bootlore/internal/collector"
	"github.com/ElenaFri/bootlore/internal/event"
	"github.com/ElenaFri/bootlore/internal/interpret"
	"github.com/ElenaFri/bootlore/internal/termcolor"
	"github.com/ElenaFri/bootlore/internal/vt"
)

// Settings are the session options of the boot monitor.
type Settings struct {
	// Filter is the starting category filter ("" for none) and View the
	// starting list representation; both stay switchable in-session.
	Filter string
	View   View
	// Pace is the starting speed of a paced replay: 1 (or 0) is the natural
	// pace, 2 twice as fast; + and - change it in-session.
	Pace float64
	// Replay retells the boot as soon as its history is loaded.
	Replay bool
	// VT, in service mode, is the monitor's virtual terminal: every switch to
	// it retells the boot, so whoever comes to look sees it unfold. 0 is off.
	VT int
}

const (
	// replayFrame is how often a running replay reveals what has become due.
	// Redraws are coalesced, so this also caps the frame rate, which keeps a
	// slow framebuffer console fluid during dense bursts.
	replayFrame = 40 * time.Millisecond
	// activationPoll is how often service mode checks the active console.
	activationPoll = 250 * time.Millisecond
)

// activeConsole returns the probe of the active virtual terminal; tests
// replace it to simulate console switches.
var activeConsole = func() func() (int, bool) { return vt.NewProbe().VTActive }

// Run starts the interactive boot monitor. in and out must be terminals; the
// caller checks with IsTerminalable and reports ErrNotATTY nicely. The
// collector feeds the replay-then-live stream and opt selects the boot; s holds
// the session options (see Settings).
//
// Run returns nil when the user quits (or ctx is canceled, or the terminal
// goes away) and an error when the session could not start: an invalid filter,
// a file that is not a terminal, or a journal backend that failed before
// delivering anything. Once events are on screen a journal problem is shown in
// the status bar instead, so what was collected stays browsable.
func Run(ctx context.Context, in, out *os.File, c *collector.Collector, opt collector.Options, s Settings) error {
	m := New()
	m.SetView(s.View)
	m.SetPace(s.Pace)

	// Validate everything that can be refused before touching the terminal.
	if s.Filter != "" {
		if err := m.SetFilter(s.Filter); err != nil {
			return err
		}
	}
	if s.Replay {
		// Keep the history off screen until the replay starts, so the whole
		// list does not flash first.
		m.HoldForReplay()
	}
	w, h, err := terminalSize(in.Fd())
	if err != nil {
		return err
	}
	m.Resize(w, h)

	raw, err := enterRaw(in.Fd())
	if err != nil {
		return err
	}
	defer raw.restore()

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	io.WriteString(out, enterScreen)
	defer io.WriteString(out, leaveScreen)

	// The redraw request must be wired before any goroutine can issue one.
	wake := make(chan struct{}, 1)
	m.waker = func() {
		select {
		case wake <- struct{}{}:
		default: // a redraw is already pending
		}
	}

	winch := make(chan os.Signal, 1)
	signal.Notify(winch, syscall.SIGWINCH)
	defer signal.Stop(winch)
	go func() {
		for {
			select {
			case <-winch:
				m.requestRedraw()
			case <-ctx.Done():
				return
			}
		}
	}()

	keys := make(chan string, 32)
	go readKeys(in, keys)

	// Paced replay: the driver reveals what has become due, frame by frame.
	kick := make(chan struct{}, 1)
	go driveReplay(ctx, m, kick)

	// Service mode: retell the boot whenever someone switches to its terminal.
	activated := make(chan struct{}, 1)
	if s.VT > 0 {
		go watchActivation(ctx, s.VT, activeConsole(), activationPoll, activated)
	}

	// Journal feed: replay the boot, then follow it live.
	watchErr := make(chan error, 1)
	historyDone := make(chan struct{}, 1)
	go func() {
		watchErr <- c.WatchNotify(ctx, opt, func(ev event.Event) error {
			e := interpret.Interpret(ev)
			m.mu.Lock()
			m.Append(e)
			m.mu.Unlock()
			m.requestRedraw()
			return nil
		}, func() { historyDone <- struct{}{} })
	}()

	colored := termcolor.Enabled(out)

	// draw re-reads the terminal size, so a resize needs no separate handling:
	// the size recorded in the model always comes from this one place.
	draw := func() {
		m.mu.Lock()
		if nw, nh, err := terminalSize(in.Fd()); err == nil {
			m.Resize(nw, nh)
		}
		w, h := m.Size()
		f := Render(m, w, h)
		m.mu.Unlock()
		io.WriteString(out, encodeFrame(f, colored))
	}

	draw()
	for {
		select {
		case <-ctx.Done():
			return nil

		case <-historyDone:
			handleReplaySignal(m, kick, draw, s.Replay)

		case <-activated:
			handleReplaySignal(m, kick, draw, true)

		case err := <-watchErr:
			quit, watchErr := handleJournalResult(m, err, draw)
			if quit {
				return watchErr
			}

		case key, ok := <-keys:
			if !ok {
				return nil // the terminal closed: nothing more to read
			}
			if handleKeyInput(m, key, kick) {
				return nil
			}
			draw()

		case <-wake:
			handleWake(m, kick, draw)
		}
	}
}

// startPendingReplay begins a requested replay once there is history to retell.
// The caller must hold m.mu.
func startPendingReplay(m *Model, kick chan<- struct{}) {
	if !m.StartRequestedReplay(time.Now()) {
		return
	}
	select {
	case kick <- struct{}{}:
	default:
	}
}

func handleReplaySignal(m *Model, kick chan<- struct{}, draw func(), request bool) {
	m.mu.Lock()
	if request {
		m.RequestReplay()
	}
	startPendingReplay(m, kick)
	m.mu.Unlock()
	draw()
}

func handleJournalResult(m *Model, err error, draw func()) (bool, error) {
	m.mu.Lock()
	if err != nil && m.AllCount() == 0 {
		m.mu.Unlock()
		return true, err
	}
	// A replay held at start must not hide what was collected.
	m.ReleaseHold()
	if err != nil {
		m.SetStatus("journal error: " + err.Error())
	} else {
		m.SetStatus("journal stream ended (q to quit)")
	}
	m.mu.Unlock()
	draw()
	return false, nil
}

func handleKeyInput(m *Model, key string, kick chan<- struct{}) bool {
	m.mu.Lock()
	m.Key(key)
	startPendingReplay(m, kick)
	quitting := m.Quitting()
	m.mu.Unlock()
	return quitting
}

func handleWake(m *Model, kick chan<- struct{}, draw func()) {
	m.mu.Lock()
	startPendingReplay(m, kick) // a request made before any history arrived
	m.mu.Unlock()
	draw()
}

// driveReplay reveals, frame by frame, the events whose turn has come in a
// running replay. It idles until kick says a replay may have started.
func driveReplay(ctx context.Context, m *Model, kick <-chan struct{}) {
	tick := time.NewTicker(replayFrame)
	defer tick.Stop()
	for {
		m.mu.Lock()
		active := m.Replaying()
		m.mu.Unlock()
		if !active {
			select {
			case <-kick:
				continue
			case <-ctx.Done():
				return
			}
		}
		select {
		case <-tick.C:
			m.mu.Lock()
			changed := m.RevealDue(time.Now())
			m.mu.Unlock()
			if changed {
				m.requestRedraw()
			}
		case <-ctx.Done():
			return
		}
	}
}

// watchActivation signals on ch each time virtual terminal n becomes the active
// console (and once at start if it already is), polling active every interval.
// An unknown active console never counts as an activation.
func watchActivation(ctx context.Context, n int, active func() (int, bool), interval time.Duration, ch chan<- struct{}) {
	t := time.NewTicker(interval)
	defer t.Stop()
	was := false
	for {
		cur, ok := active()
		is := ok && cur == n
		if is && !was {
			select {
			case ch <- struct{}{}:
			default:
			}
		}
		was = is
		select {
		case <-t.C:
		case <-ctx.Done():
			return
		}
	}
}
