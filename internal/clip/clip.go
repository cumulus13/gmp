// Package clip copies text to the system clipboard using native tools
// (clip, pbcopy, wl-copy, xclip, xsel) and can wipe it again after a delay.
package clip

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"time"
)

// ClearCmd is the hidden argv[1] used by the detached clipboard cleaner.
const ClearCmd = "__clear"

var errNoTool = errors.New("no usable clipboard tool found")

// Copy puts s on the clipboard.
func Copy(s string) error {
	var cmds [][]string
	switch runtime.GOOS {
	case "windows":
		cmds = [][]string{{"clip"}}
	case "darwin":
		cmds = [][]string{{"pbcopy"}}
	default:
		cmds = [][]string{
			{"wl-copy"},
			{"xclip", "-selection", "clipboard"},
			{"xsel", "--clipboard", "--input"},
		}
	}
	last := errNoTool
	for _, c := range cmds {
		if _, err := exec.LookPath(c[0]); err != nil {
			last = err
			continue
		}
		cmd := exec.Command(c[0], c[1:]...)
		cmd.Stdin = strings.NewReader(s)
		if err := cmd.Run(); err != nil {
			last = err
			continue
		}
		return nil
	}
	return last
}

// Paste returns the current clipboard text.
func Paste() (string, error) {
	var cmds [][]string
	switch runtime.GOOS {
	case "windows":
		cmds = [][]string{{"powershell", "-NoProfile", "-NonInteractive", "-Command", "Get-Clipboard -Raw"}}
	case "darwin":
		cmds = [][]string{{"pbpaste"}}
	default:
		cmds = [][]string{
			{"wl-paste", "-n"},
			{"xclip", "-o", "-selection", "clipboard"},
			{"xsel", "--clipboard", "--output"},
		}
	}
	last := errNoTool
	for _, c := range cmds {
		if _, err := exec.LookPath(c[0]); err != nil {
			last = err
			continue
		}
		out, err := exec.Command(c[0], c[1:]...).Output()
		if err != nil {
			last = err
			continue
		}
		return string(out), nil
	}
	return "", last
}

// Hash returns the SHA-256 (hex) of the whitespace-trimmed string. It lets the
// background cleaner recognise the copied secret without receiving it on its
// command line.
func Hash(s string) string {
	h := sha256.Sum256([]byte(strings.TrimSpace(s)))
	return hex.EncodeToString(h[:])
}

// ScheduleClear starts a detached copy of this executable that, after secs
// seconds, empties the clipboard — but only if it still holds secret.
func ScheduleClear(secret string, secs int) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	cmd := exec.Command(exe, ClearCmd, strconv.Itoa(secs), Hash(secret))
	detach(cmd)
	if err := cmd.Start(); err != nil {
		return err
	}
	return cmd.Process.Release()
}

// RunClear is the body of the detached cleaner process.
func RunClear(secs int, wantHash string) {
	time.Sleep(time.Duration(secs) * time.Second)
	cur, err := Paste()
	if err != nil {
		return
	}
	if Hash(cur) == wantHash {
		_ = Copy("")
	}
}
