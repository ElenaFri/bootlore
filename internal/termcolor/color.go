// Package termcolor provides small, dependency-free terminal color helpers.
package termcolor

import (
	"io"
	"os"
	"strings"
	"syscall"
	"unsafe"

	"github.com/ElenaFri/bootlore/internal/event"
)

// Style is the color used to emphasize an event's significance.
type Style uint8

const (
	StyleDefault Style = iota
	StyleWarning
	StyleFailure
)

const reset = "\x1b[0m"

// Begin returns the ANSI foreground sequence for a style, or an empty string.
func Begin(style Style) string {
	switch style {
	case StyleWarning:
		return "\x1b[1;33m"
	case StyleFailure:
		return "\x1b[1;31m"
	default:
		return ""
	}
}

// End resets ANSI styles to the terminal default.
func End() string { return reset }

// EventStyle maps BootLore's assessment to a restrained terminal color.
func EventStyle(e event.Event) Style {
	switch e.Significance {
	case event.SignificanceWarning:
		return StyleWarning
	case event.SignificanceFailure:
		return StyleFailure
	default:
		return StyleDefault
	}
}

// PaintEvent colors noteworthy event lines only when color output is enabled.
func PaintEvent(line string, e event.Event, enabled bool) string {
	if !enabled {
		return line
	}
	if start := Begin(EventStyle(e)); start != "" {
		return start + line + End()
	}
	return line
}

// Enabled reports whether w is a terminal and the environment permits colors.
// NO_COLOR and TERM=dumb always disable ANSI output.
func Enabled(w io.Writer) bool {
	if !colorsAllowed() {
		return false
	}
	f, ok := w.(*os.File)
	if !ok {
		return false
	}
	var termios syscall.Termios
	_, _, errno := syscall.Syscall(
		syscall.SYS_IOCTL,
		f.Fd(),
		uintptr(syscall.TCGETS),
		uintptr(unsafe.Pointer(&termios)),
	)
	return errno == 0
}

func colorsAllowed() bool {
	return os.Getenv("NO_COLOR") == "" && !strings.EqualFold(os.Getenv("TERM"), "dumb")
}
