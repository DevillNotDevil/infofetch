// SPDX-License-Identifier: GPL-3.0-only
// Copyright (C) 2026 Devill

//go:build !linux && !darwin

package sysinfo

// filesystem is unavailable here; disk modules are skipped.
func filesystem(path string) (total, free, avail int64, ok bool) {
	return 0, 0, 0, false
}
