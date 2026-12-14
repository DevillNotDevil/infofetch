// SPDX-License-Identifier: GPL-3.0-only
// Copyright (C) 2026 Devill

// Package version holds build-time identity for InfoFetch.
package version

import (
	"fmt"
	"runtime"
)

const (
	// Name is the human-facing project name.
	Name = "Devill's InfoFetch"
	// Slug is the binary and repository name.
	Slug = "infofetch"
)

// These are overridable with -ldflags at build time.
var (
	Version   = "1.0.0"
	Commit    = ""
	BuildDate = ""
)

// Short returns a compact version string such as "1.0.0".
func Short() string { return Version }

// Full returns a release line with platform and toolchain details.
func Full() string {
	v := Version
	if Commit != "" {
		v += " (" + Commit + ")"
	}
	return fmt.Sprintf("%s %s [%s/%s, %s]", Slug, v, runtime.GOOS, runtime.GOARCH, runtime.Version())
}
