//go:build windows

// Detects a tool started by double click, whose console closes as soon as the tool ends.
package deploytool

import (
	"syscall"
	"unsafe"
)

func OwnsConsole() bool {
	ids := make([]uint32, 2)
	proc := syscall.NewLazyDLL("kernel32.dll").NewProc("GetConsoleProcessList")
	count, _, _ := proc.Call(uintptr(unsafe.Pointer(&ids[0])), uintptr(len(ids)))
	return count == 1
}
