// SPDX-License-Identifier: GPL-3.0-only
// Copyright (C) 2026 Devill

// Command infofetch prints detailed system information.
package main

import (
	"os"

	"github.com/DevillNotDevil/infofetch/internal/app"
)

func main() {
	os.Exit(app.Run(os.Args[1:], os.Stdout, os.Stderr))
}
