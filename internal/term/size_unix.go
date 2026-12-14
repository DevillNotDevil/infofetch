// SPDX-License-Identifier: GPL-3.0-only
// Copyright (C) 2026 Devill

//go:build linux || darwin

package term

import (
	"os"
	"syscall"
	"unsafe"
)

type winsize struct {
	Row, Col, Xpixel, Ypixel uint16
}

// Size returns the terminal size for f using TIOCGWINSZ.
func Size(f *os.File) (width, height int) {
	if f == nil {
		return 0, 0
	}
	var ws winsize
	_, _, errno := syscall.Syscall(
		syscall.SYS_IOCTL,
		f.Fd(),
		uintptr(syscall.TIOCGWINSZ),
		uintptr(unsafe.Pointer(&ws)),
	)
	if errno != 0 {
		return 0, 0
	}
	return int(ws.Col), int(ws.Row)
}
