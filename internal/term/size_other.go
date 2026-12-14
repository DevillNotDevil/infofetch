// SPDX-License-Identifier: GPL-3.0-only
// Copyright (C) 2026 Devill

//go:build !linux && !darwin

package term

import "os"

// Size is unavailable on this platform; callers fall back to COLUMNS.
func Size(f *os.File) (width, height int) { return 0, 0 }
