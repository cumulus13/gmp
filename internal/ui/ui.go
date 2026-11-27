// Package ui contains terminal styling helpers: truecolor text, emoji status
// messages and TTY detection.
package ui

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"unicode/utf8"
)

// UseColor controls whether ANSI colors are emitted.
var UseColor = true

// Palette used for status messages.
const (
	ColWarn = "#FFD166"
	ColErr  = "#FF5555"
	ColOK   = "#50FA7B"
	ColInfo = "#8BE9FD"
)

// Init prepares the terminal (ANSI/UTF-8 on Windows) and decides on color use.
// Color is disabled when stdout is not a terminal or NO_COLOR is set.
func Init() {
	EnableVT()
	UseColor = IsTTY(os.Stdout) && os.Getenv("NO_COLOR") == ""
}

// HexRGB parses "#RRGGBB" or "#RGB".
func HexRGB(h string) (int, int, int, bool) {
	h = strings.TrimPrefix(strings.TrimSpace(h), "#")
	if len(h) == 3 {
		h = string([]byte{h[0], h[0], h[1], h[1], h[2], h[2]})
	}
	if len(h) != 6 {
		return 0, 0, 0, false
	}
	v, err := strconv.ParseUint(h, 16, 32)
	if err != nil {
		return 0, 0, 0, false
	}
	return int(v>>16) & 255, int(v>>8) & 255, int(v) & 255, true
}

// RGB wraps s in a truecolor foreground escape for the given hex color.
func RGB(hex, s string) string {
	if !UseColor {
		return s
	}
	r, g, b, ok := HexRGB(hex)
	if !ok {
		return s
	}
	return fmt.Sprintf("\x1b[38;2;%d;%d;%dm%s\x1b[0m", r, g, b, s)
}

// Bold makes s bold.
func Bold(s string) string {
	if !UseColor {
		return s
	}
	return "\x1b[1m" + s + "\x1b[22m"
}

// Dim renders s in a muted gray.
func Dim(s string) string { return RGB("#7A7A7A", s) }

// Pad right-pads s with spaces to n runes.
func Pad(s string, n int) string {
	if d := n - utf8.RuneCountInString(s); d > 0 {
		return s + strings.Repeat(" ", d)
	}
	return s
}

// IsTTY reports whether f is an interactive terminal.
func IsTTY(f *os.File) bool {
	fi, err := f.Stat()
	return err == nil && fi.Mode()&os.ModeCharDevice != 0
}

// Warnf prints a yellow warning to stderr.
func Warnf(f string, a ...any) {
	fmt.Fprintln(os.Stderr, RGB(ColWarn, "⚠️  WARNING: "+fmt.Sprintf(f, a...)))
}

// Failf prints a red error to stderr.
func Failf(f string, a ...any) {
	fmt.Fprintln(os.Stderr, RGB(ColErr, "❌ ERROR: "+fmt.Sprintf(f, a...)))
}

// OKf prints a green success message to stderr.
func OKf(f string, a ...any) {
	fmt.Fprintln(os.Stderr, RGB(ColOK, "✅ "+fmt.Sprintf(f, a...)))
}

// Infof prints a cyan informational message to stderr.
func Infof(f string, a ...any) {
	fmt.Fprintln(os.Stderr, RGB(ColInfo, "ℹ️  "+fmt.Sprintf(f, a...)))
}

// Die prints an error and exits with status 1.
func Die(f string, a ...any) {
	Failf(f, a...)
	os.Exit(1)
}
