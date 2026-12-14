// SPDX-License-Identifier: GPL-3.0-only
// Copyright (C) 2026 Devill

package sysinfo

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

// procPPID reads the parent PID from /proc/<pid>/stat.
func procPPID(pid int) int {
	data := readText(fmt.Sprintf("/proc/%d/stat", pid))
	end := strings.LastIndex(data, ")")
	if end < 0 || end+1 >= len(data) {
		return 0
	}
	fields := strings.Fields(data[end+1:])
	if len(fields) < 2 {
		return 0
	}
	n, _ := strconv.Atoi(fields[1])
	return n
}

func procComm(pid int) string {
	return strings.TrimSpace(readText(fmt.Sprintf("/proc/%d/comm", pid)))
}

func procExe(pid int) string {
	path, err := os.Readlink(fmt.Sprintf("/proc/%d/exe", pid))
	if err != nil {
		return ""
	}
	return path
}

// processAncestors walks from the current process up to init.
func processAncestors() []int {
	var pids []int
	pid := os.Getpid()
	for hops := 0; pid > 1 && hops < 16; hops++ {
		pids = append(pids, pid)
		next := procPPID(pid)
		if next == pid || next <= 0 {
			break
		}
		pid = next
	}
	return pids
}

// scanComms returns the set of process command names, capped to keep this
// cheap on very busy machines.
func scanComms() map[string]bool {
	out := map[string]bool{}
	entries, err := os.ReadDir("/proc")
	if err != nil {
		return out
	}
	n := 0
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		pid, err := strconv.Atoi(e.Name())
		if err != nil {
			continue
		}
		if comm := procComm(pid); comm != "" {
			out[comm] = true
		}
		n++
		if n > 4000 {
			break
		}
	}
	return out
}

func baseName(s string) string {
	s = strings.TrimSpace(s)
	if i := strings.LastIndexByte(s, '/'); i >= 0 {
		return s[i+1:]
	}
	return s
}
