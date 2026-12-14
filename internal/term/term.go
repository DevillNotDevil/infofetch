// SPDX-License-Identifier: GPL-3.0-only
// Copyright (C) 2026 Devill

// Package term answers questions about the connected terminal.
package term

import (
	"os"
	"strconv"
	"strings"
)

// IsTerminal reports whether f is a character device (a tty).
func IsTerminal(f *os.File) bool {
	if f == nil {
		return false
	}
	st, err := f.Stat()
	if err != nil {
		return false
	}
	return st.Mode()&os.ModeCharDevice != 0
}

// Width returns the usable width, consulting COLUMNS when the ioctl is not
// available.
func Width() int {
	if w, _ := Size(os.Stdout); w > 0 {
		return w
	}
	if v := os.Getenv("COLUMNS"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 10 {
			return n
		}
	}
	return 80
}

// Height is the terminal height, or 24 when unknown.
func Height() int {
	if _, h := Size(os.Stdout); h > 0 {
		return h
	}
	if v := os.Getenv("LINES"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 4 {
			return n
		}
	}
	return 24
}

// Depth guesses how many colours the terminal can show.
func Depth() int {
	ct := strings.ToLower(os.Getenv("COLORTERM"))
	if strings.Contains(ct, "truecolor") || strings.Contains(ct, "24bit") {
		return 1 << 24
	}
	termName := strings.ToLower(os.Getenv("TERM"))
	switch {
	case strings.Contains(termName, "256color"):
		return 256
	case termName == "" || termName == "dumb":
		return 0
	default:
		return 16
	}
}

// ColorEnabled resolves NO_COLOR / CLICOLOR_FORCE / tty state. mode is
// auto, always, or never.
func ColorEnabled(f *os.File, mode string) bool {
	switch mode {
	case "always", "yes", "true", "on":
		return true
	case "never", "no", "false", "off":
		return false
	}
	if _, ok := os.LookupEnv("NO_COLOR"); ok {
		return false
	}
	if v := os.Getenv("CLICOLOR_FORCE"); v != "" && v != "0" {
		return true
	}
	if v := os.Getenv("CLICOLOR"); v == "0" {
		return false
	}
	return IsTerminal(f)
}
