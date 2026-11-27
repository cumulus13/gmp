//go:build windows

package clip

import (
	"os/exec"
	"syscall"
)

// detach lets the child outlive the parent without flashing a console window.
func detach(c *exec.Cmd) {
	// CREATE_NEW_PROCESS_GROUP | CREATE_NO_WINDOW
	c.SysProcAttr = &syscall.SysProcAttr{CreationFlags: 0x00000200 | 0x08000000}
}
