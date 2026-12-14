// SPDX-License-Identifier: GPL-3.0-only
// Copyright (C) 2026 Devill

package sysinfo

import (
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"
)

func parseLoadavg(data string) Load {
	fields := strings.Fields(data)
	var l Load
	if len(fields) > 0 {
		l.One = parseFloat(fields[0])
	}
	if len(fields) > 1 {
		l.Five = parseFloat(fields[1])
	}
	if len(fields) > 2 {
		l.Fifteen = parseFloat(fields[2])
	}
	if len(fields) > 3 {
		running, total, ok := strings.Cut(fields[3], "/")
		if ok {
			l.Running, _ = strconv.Atoi(running)
			l.Total, _ = strconv.Atoi(total)
		}
	}
	return l
}

func detectLoad(i *Info) bool {
	l := parseLoadavg(readText("/proc/loadavg"))
	if l.One == 0 && l.Five == 0 && l.Fifteen == 0 && l.Total == 0 {
		return false
	}
	i.Load = l
	return true
}

func detectProcesses(i *Info) bool {
	entries, err := os.ReadDir("/proc")
	if err != nil {
		return false
	}
	count := 0
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		if _, err := strconv.Atoi(e.Name()); err == nil {
			count++
		}
	}
	i.Processes = count
	return count > 0
}

var initVersionRE = regexp.MustCompile(`^v?(\d+(?:\.\d+)*)$`)

func detectInit(i *Info) bool {
	comm := baseName(readTrim("/proc/1/comm"))
	exe, _ := os.Readlink("/proc/1/exe")
	name := comm
	switch strings.ToLower(comm) {
	case "systemd":
		name = "systemd"
	case "init":
		if dirExists("/run/systemd/system") {
			name = "systemd"
		} else if have("openrc") || fileExists("/sbin/openrc") {
			name = "OpenRC"
		} else {
			name = "init"
		}
	case "openrc-init":
		name = "OpenRC"
	case "runit-init":
		name = "runit"
	case "s6-svscan":
		name = "s6"
	case "dinit":
		name = "dinit"
	case "procd":
		name = "procd"
	}
	if name == "" {
		return false
	}
	version := ""
	switch name {
	case "systemd":
		version = firstCommandVersion("systemctl", "--version")
	case "OpenRC":
		version = firstCommandVersion("openrc", "--version")
	case "dinit":
		version = firstCommandVersion("dinit", "--version")
	}
	i.Init = Init{Name: name, Version: version, Path: exe}
	return true
}

func firstCommandVersion(bin string, args ...string) string {
	out, err := run(300*time.Millisecond, bin, args...)
	if err != nil {
		return ""
	}
	fields := strings.Fields(firstLine(out))
	for _, f := range fields {
		if m := initVersionRE.FindStringSubmatch(f); len(m) == 2 {
			return m[1]
		}
	}
	return parseVersion(firstLine(out))
}
