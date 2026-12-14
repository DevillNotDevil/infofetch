// SPDX-License-Identifier: GPL-3.0-only
// Copyright (C) 2026 Devill

package sysinfo

import (
	"strconv"
	"strings"
)

// parseMeminfo converts /proc/meminfo values from kB to bytes.
func parseMeminfo(data string) map[string]int64 {
	out := map[string]int64{}
	for _, line := range strings.Split(data, "\n") {
		k, v, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		fields := strings.Fields(v)
		if len(fields) == 0 {
			continue
		}
		n, err := strconv.ParseInt(fields[0], 10, 64)
		if err != nil {
			continue
		}
		if len(fields) > 1 && strings.EqualFold(fields[1], "kB") {
			n *= 1024
		}
		out[strings.TrimSpace(k)] = n
	}
	return out
}

func detectMemory(i *Info) bool {
	kv := parseMeminfo(readText("/proc/meminfo"))
	if kv["MemTotal"] == 0 {
		return false
	}
	avail := kv["MemAvailable"]
	if avail == 0 {
		avail = kv["MemFree"] + kv["Buffers"] + kv["Cached"] + kv["SReclaimable"]
	}
	used := kv["MemTotal"] - avail
	if used < 0 {
		used = 0
	}
	i.Memory = Memory{
		Total:     kv["MemTotal"],
		Available: avail,
		Free:      kv["MemFree"],
		Buffers:   kv["Buffers"],
		Cached:    kv["Cached"],
		Shared:    kv["Shmem"],
		Used:      used,
	}
	i.Swap = Swap{Total: kv["SwapTotal"], Free: kv["SwapFree"]}
	i.Swap.Used = i.Swap.Total - i.Swap.Free
	return true
}
