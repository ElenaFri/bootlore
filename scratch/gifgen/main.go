// Command gifgen drives the real TUI model over the current boot's journal and
// prints each replayed frame as text (reverse/style tag + line), so a rendering
// script can turn them into a GIF. It is throwaway demo tooling: not part of
// the shipped project.
package main

import (
	"context"
	"fmt"
	"io"
	"net"
	"os"
	"regexp"
	"strings"
	"time"

	"github.com/ElenaFri/bootlore/internal/collector"
	"github.com/ElenaFri/bootlore/internal/interpret"
	"github.com/ElenaFri/bootlore/internal/termcolor"
	"github.com/ElenaFri/bootlore/internal/timing"
	"github.com/ElenaFri/bootlore/internal/tui"
)

const (
	cols, rows = 150, 28 // GIF "terminal" size
	speed      = 0.2     // the replay pace to show
	excerpt    = 45      // events retold in the GIF, ending at the boot end
)

func main() {
	outPath := "scratch/frames.txt"
	if len(os.Args) > 1 {
		outPath = os.Args[1]
	}

	c := collector.New(collector.NewExecRunner())
	events, err := c.Collect(context.Background(), collector.Options{})
	must(err)

	end, ok := timing.BootEnd(events)
	if !ok {
		end = len(events) - 1
	}
	if end >= 0 && end+1 < len(events) {
		// The replay demo is about boot, not the user's later journal activity.
		events = events[:end+1]
	}
	start := end - excerpt
	if start < 0 {
		start = 0
	}

	m := tui.New()
	m.Resize(cols, rows)
	m.SetView(tui.ViewHuman)
	m.SetPace(speed)
	for _, ev := range events {
		m.Append(interpret.Interpret(ev))
	}

	out, err := os.Create(outPath)
	must(err)
	defer out.Close()

	// The replay runs on a fake clock, exactly like the model tests do.
	t0 := time.Time{}
	m.BeginReplay(t0, speed)

	// Fast-forward (500ms steps) to the excerpt start: nobody wants 30
	// minutes of BIOS memory map in the GIF.
	now := t0
	for shown, _ := m.ReplayProgress(); shown < start; {
		now = now.Add(500 * time.Millisecond)
		m.RevealDue(now)
		shown, _ = m.ReplayProgress()
	}

	frame(out, 1200, m) // opening hold
	prev := now
	for m.Replaying() {
		now = now.Add(500 * time.Millisecond)
		if m.RevealDue(now) {
			frame(out, millis(now.Sub(prev)), m)
			prev = now
		}
	}
	frame(out, 4000, m) // closing hold, after the catch-up

	fmt.Fprintf(os.Stderr, "boot end: event %d/%d, excerpt from %d, frames written, pace %v\n",
		end+1, len(events), start+1, speed)
}

var (
	macAddress     = regexp.MustCompile(`(?i)\b(?:[0-9a-f]{2}:){1,5}[0-9a-f]{0,2}(?:…)?`)
	ipv4Address    = regexp.MustCompile(`\b(?:[0-9]{1,3}\.){3}[0-9]{1,3}\b`)
	ipv6Candidate  = regexp.MustCompile(`(?i)\b[0-9a-f:]{2,}\b`)
	ssidInAuth     = regexp.MustCompile(`(?i)SSID=.*`)
	ssidInConfig   = regexp.MustCompile(`(?i)(^|[^a-z0-9_])(ssid' value ').*`)
	supplicantID   = regexp.MustCompile(`(?i)(sup-iface\[)[0-9a-f]{16}(,)`)
	wifiInterface  = regexp.MustCompile(`\bwlp[[:alnum:]_]+\b`)
	bluetoothInput = regexp.MustCompile(`(?i)(input: ).*?\bMouse\b`)
	bluetoothLabel = regexp.MustCompile(`(?i)(Mouse )\[[^\]]+\]`)
)

func redact(text string) string {
	text = ssidInAuth.ReplaceAllString(text, "[redacted]")
	text = ssidInConfig.ReplaceAllString(text, `${1}${2}[redacted]`)
	text = macAddress.ReplaceAllString(text, "[MAC]")
	text = ipv4Address.ReplaceAllString(text, "[IPv4]")
	text = ipv6Candidate.ReplaceAllStringFunc(text, func(candidate string) string {
		if net.ParseIP(candidate) != nil {
			return "[IPv6]"
		}
		return candidate
	})
	text = supplicantID.ReplaceAllString(text, `${1}ID${2}`)
	text = wifiInterface.ReplaceAllString(text, "wifi0")
	text = bluetoothInput.ReplaceAllString(text, `${1}[Bluetooth mouse]`)
	return bluetoothLabel.ReplaceAllString(text, `${1}[Bluetooth device]`)
}

func frame(w io.Writer, durationMs int64, m *tui.Model) {
	fmt.Fprintf(w, "FRAME %d\n", durationMs)
	f := tui.Render(m, cols, rows)
	for _, ln := range f.Lines {
		tag := "N"
		if ln.Reverse {
			tag = "R"
		} else {
			switch ln.Style {
			case termcolor.StyleWarning:
				tag = "W"
			case termcolor.StyleFailure:
				tag = "F"
			}
		}
		fmt.Fprintf(w, "%s\t%s\n", tag, strings.ReplaceAll(redact(ln.Text), "\t", "    "))
	}
	fmt.Fprintln(w, "END")
}

func millis(d time.Duration) int64 { return d.Milliseconds() }

func must(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "gifgen:", err)
		os.Exit(1)
	}
}
