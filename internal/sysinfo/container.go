// SPDX-License-Identifier: GPL-3.0-only
// Copyright (C) 2026 Devill

package sysinfo

import (
	"os"
	"strings"
)

func detectContainer(i *Info) bool {
	check := func(name string) bool {
		i.Container = name
		return true
	}

	if fileExists("/.dockerenv") {
		return check("Docker")
	}
	if fileExists("/run/.containerenv") {
		kv := parseVars(readText("/run/.containerenv"))
		name := strings.Title(kv["name"]) //nolint:staticcheck // display only
		if name == "" {
			name = "Podman"
		}
		return check(name)
	}
	if env := os.Getenv("container"); env != "" {
		switch strings.ToLower(env) {
		case "docker":
			return check("Docker")
		case "podman", "libpod":
			return check("Podman")
		case "lxc":
			return check("LXC")
		case "systemd-nspawn":
			return check("systemd-nspawn")
		case "kubepods":
			return check("Kubernetes")
		default:
			return check(strings.Title(env)) //nolint:staticcheck // display only
		}
	}

	cgroup := strings.ToLower(readText("/proc/1/cgroup") + "\n" + readText("/proc/self/cgroup"))
	version := strings.ToLower(readText("/proc/version"))
	switch {
	case strings.Contains(cgroup, "kubepods"):
		return check("Kubernetes")
	case strings.Contains(cgroup, "gvisor") || strings.Contains(version, "gvisor"):
		return check("gVisor")
	case strings.Contains(cgroup, "lxc"):
		return check("LXC")
	case strings.Contains(cgroup, "systemd-nspawn") || strings.Contains(cgroup, "machine.slice"):
		return check("systemd-nspawn")
	case strings.Contains(cgroup, "libpod"):
		return check("Podman")
	case strings.Contains(cgroup, "docker"):
		return check("Docker")
	case strings.Contains(cgroup, "crio"):
		return check("CRI-O")
	case strings.Contains(cgroup, "containerd"):
		return check("containerd")
	case fileExists("/proc/vz") && !fileExists("/proc/bc"):
		return check("OpenVZ")
	}
	return false
}
