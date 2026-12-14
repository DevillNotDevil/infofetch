// SPDX-License-Identifier: GPL-3.0-only
// Copyright (C) 2026 Devill

//go:build linux || darwin

package sysinfo

import "syscall"

// filesystem returns total, free and available bytes for a path.
func filesystem(path string) (total, free, avail int64, ok bool) {
	var st syscall.Statfs_t
	if err := syscall.Statfs(path, &st); err != nil {
		return 0, 0, 0, false
	}
	bsize := int64(st.Bsize)
	return int64(st.Blocks) * bsize, int64(st.Bfree) * bsize, int64(st.Bavail) * bsize, true
}
