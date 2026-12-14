// SPDX-License-Identifier: GPL-3.0-only
// Copyright (C) 2026 Devill

package sysinfo

import (
	"fmt"
	"os"
	"os/user"
	"runtime"
	"strings"
	"time"
)

// Detect probes the system once and records a trace for every probe.
func Detect(opts Options) *Info {
	i := &Info{Platform: runtime.GOOS + "/" + runtime.GOARCH}
	i.User = currentUser()
	i.Hostname = currentHostname()

	i.step("os", "/etc/os-release", func() bool { return detectOS(i) })
	i.step("host", "/sys/class/dmi/id", func() bool { return detectHost(i) })
	i.step("board", "/sys/class/dmi/id/board_*", func() bool { return detectBoard(i) })
	i.step("bios", "/sys/class/dmi/id/bios_*", func() bool { return detectBIOS(i) })
	i.step("kernel", "/proc/sys/kernel", func() bool { return detectKernel(i) })
	i.step("uptime", "/proc/uptime", func() bool { return detectUptime(i) })
	i.step("boot", "/proc/stat btime", func() bool { return detectBoot(i) })
	i.step("packages", "package databases", func() bool { return detectPackages(i) })
	i.step("shell", "/proc/<pid> ancestry", func() bool { return detectShell(i) })
	i.step("terminal", "$TERM_PROGRAM, /proc ancestry", func() bool { return detectTerminal(i) })
	i.step("desktop", "$XDG_*, /proc", func() bool { return detectDesktop(i) })
	i.step("displays", "/sys/class/drm", func() bool { return detectDisplays(i) })
	i.step("themes", "GTK, KDE, Xresources, gsettings", func() bool { return detectThemes(i) })
	i.step("terminal font", "terminal config files", func() bool { return detectTerminalFont(i) })
	i.step("cpu", "/proc/cpuinfo + sysfs", func() bool { return detectCPU(i) })
	if opts.CPUUsage {
		i.step("cpu usage", "/proc/stat sample", func() bool { return detectCPUUsage(i) })
	}
	i.step("gpu", "/sys/bus/pci + pci.ids", func() bool { return detectGPU(i) })
	i.step("memory", "/proc/meminfo", func() bool { return detectMemory(i) })
	i.step("disks", "statfs + /proc/mounts", func() bool { return detectDisks(i, opts) })
	i.step("network", "/proc/net/route + interfaces", func() bool { return detectNetwork(i) })
	if opts.PublicIP {
		i.step("public ip", "api.ipify.org", func() bool { return detectPublicIP(i) })
	}
	i.step("battery", "/sys/class/power_supply", func() bool { return detectBatteries(i) })
	i.step("ac power", "/sys/class/power_supply", func() bool { return detectAC(i) })
	i.step("temperature", "/sys/class/hwmon + thermal", func() bool { return detectTemps(i) })
	i.step("fans", "/sys/class/hwmon", func() bool { return detectFans(i) })
	i.step("sound", "/proc/asound + sockets", func() bool { return detectSound(i) })
	i.step("locale", "$LC_* + /etc/locale.conf", func() bool { return detectLocale(i) })
	i.step("timezone", "$TZ + /etc/localtime", func() bool { return detectTimezone(i) })
	i.step("users", "/var/run/utmp", func() bool { return detectUsers(i) })
	i.step("processes", "/proc", func() bool { return detectProcesses(i) })
	i.step("load", "/proc/loadavg", func() bool { return detectLoad(i) })
	i.step("init", "/proc/1", func() bool { return detectInit(i) })
	i.step("container", "cgroups + env", func() bool { return detectContainer(i) })
	i.step("virtualization", "DMI + cpuinfo", func() bool { return detectVM(i) })
	if opts.Git {
		i.step("git", ".git", func() bool { return detectGit(i, opts.GitDirty) })
	}
	return i
}

func (i *Info) step(name, source string, fn func() bool) {
	start := time.Now()
	tr := Trace{Name: name, Source: source}
	func() {
		defer func() {
			if r := recover(); r != nil {
				tr.Err = fmt.Errorf("panic: %v", r)
			}
		}()
		tr.Found = fn()
	}()
	tr.Duration = time.Since(start)
	i.Traces = append(i.Traces, tr)
}

func currentUser() string {
	if u, err := user.Current(); err == nil && u.Username != "" {
		return u.Username
	}
	return firstNonEmpty(os.Getenv("USER"), os.Getenv("LOGNAME"), "user")
}

func currentHostname() string {
	if h, err := os.Hostname(); err == nil && h != "" {
		return strings.TrimSuffix(h, ".")
	}
	return readTrim("/proc/sys/kernel/hostname")
}
