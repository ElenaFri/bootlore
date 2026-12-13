package termcolor

import (
	"bytes"
	"testing"

	"github.com/ElenaFri/bootlore/internal/event"
)

func TestEventStyle(t *testing.T) {
	tests := []struct {
		name         string
		significance event.Significance
		want         Style
	}{
		{name: "normal", significance: event.SignificanceNormal, want: StyleDefault},
		{name: "warning", significance: event.SignificanceWarning, want: StyleWarning},
		{name: "failure", significance: event.SignificanceFailure, want: StyleFailure},
		{name: "unknown", significance: event.SignificanceUnknown, want: StyleDefault},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := EventStyle(event.Event{Significance: tt.significance})
			if got != tt.want {
				t.Errorf("EventStyle() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestPaintEvent(t *testing.T) {
	failure := event.Event{Significance: event.SignificanceFailure}
	if got, want := PaintEvent("boot failed", failure, true), "\x1b[1;31mboot failed\x1b[0m"; got != want {
		t.Errorf("PaintEvent(enabled) = %q, want %q", got, want)
	}
	if got, want := PaintEvent("boot failed", failure, false), "boot failed"; got != want {
		t.Errorf("PaintEvent(disabled) = %q, want %q", got, want)
	}
}

func TestEnabledRejectsNonTerminalWriters(t *testing.T) {
	if Enabled(&bytes.Buffer{}) {
		t.Fatal("Enabled(bytes.Buffer) = true, want false")
	}
}

func TestColorsAllowedHonorsEnvironment(t *testing.T) {
	t.Setenv("TERM", "xterm-256color")
	t.Setenv("NO_COLOR", "1")
	if colorsAllowed() {
		t.Fatal("colorsAllowed() = true with NO_COLOR set")
	}

	t.Setenv("NO_COLOR", "")
	t.Setenv("TERM", "dumb")
	if colorsAllowed() {
		t.Fatal("colorsAllowed() = true with TERM=dumb")
	}
}
