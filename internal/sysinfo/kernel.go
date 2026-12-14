// SPDX-License-Identifier: GPL-3.0-only
// Copyright (C) 2026 Devill

package sysinfo

import "runtime"

func detectKernel(i *Info) bool {
	i.Kernel = Kernel{
		Release: firstNonEmpty(
			readTrim("/proc/sys/kernel/osrelease"),
			readTrim("/proc/version"),
		),
		Version: readTrim("/proc/sys/kernel/version"),
		Arch:    archName(runtime.GOARCH),
	}
	return i.Kernel.Release != ""
}

func detectUptime(i *Info) bool {
	i.UptimeSeconds = readUptime()
	return i.UptimeSeconds > 0
}

func detectBoot(i *Info) bool {
	i.BootTime = bootTime(i.UptimeSeconds)
	return !i.BootTime.IsZero()
}
