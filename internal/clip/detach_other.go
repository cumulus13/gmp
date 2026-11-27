//go:build !windows

package clip

import (
	"os/exec"
	"syscall"
)

// detach starts the child in its own session so it survives the parent.
func detach(c *exec.Cmd) {
	c.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
}
