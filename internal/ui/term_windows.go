//go:build windows

package ui

import (
	"os"
	"syscall"
	"unsafe"
)

// EnableVT turns on ANSI escape processing and UTF-8 output (emoji) for
// legacy Windows consoles. Windows Terminal already supports both.
func EnableVT() {
	k := syscall.NewLazyDLL("kernel32.dll")
	k.NewProc("SetConsoleOutputCP").Call(65001)
	get := k.NewProc("GetConsoleMode")
	set := k.NewProc("SetConsoleMode")
	for _, f := range []*os.File{os.Stdout, os.Stderr} {
		var mode uint32
		if r, _, _ := get.Call(f.Fd(), uintptr(unsafe.Pointer(&mode))); r != 0 {
			set.Call(f.Fd(), uintptr(mode|0x0004)) // ENABLE_VIRTUAL_TERMINAL_PROCESSING
		}
	}
}
