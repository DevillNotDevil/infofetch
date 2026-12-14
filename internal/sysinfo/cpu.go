// SPDX-License-Identifier: GPL-3.0-only
// Copyright (C) 2026 Devill

package sysinfo

import (
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"time"
)

type cpuRaw struct {
	Model   string
	Vendor  string
	Logical int
	Cores   int
	MHz     float64
	Flags   []string
}

// parseCPUInfo handles x86, ARM, POWER and s390 style /proc/cpuinfo files.
func parseCPUInfo(data string) cpuRaw {
	var r cpuRaw
	physical := map[string]bool{}
	sockets := map[string]bool{}
	coresPerSocket := 0

	for _, block := range strings.Split(data, "\n\n") {
		fields := map[string]string{}
		for _, line := range strings.Split(block, "\n") {
			k, v, ok := strings.Cut(line, ":")
			if !ok {
				continue
			}
			k, v = strings.TrimSpace(k), strings.TrimSpace(v)
			if k == "" || v == "" {
				continue
			}
			if _, exists := fields[strings.ToLower(k)]; !exists {
				fields[strings.ToLower(k)] = v
			}
		}
		if len(fields) == 0 {
			continue
		}
		if _, ok := fields["processor"]; ok {
			r.Logical++
		}
		if r.Model == "" {
			r.Model = firstNonEmpty(fields["model name"], fields["model"], fields["hardware"], fields["cpu model"], fields["processor"])
		}
		if r.Vendor == "" {
			r.Vendor = firstNonEmpty(fields["vendor_id"], fields["cpu implementer"], fields["vendor"])
		}
		if flags := fields["flags"]; flags != "" {
			r.Flags = append(r.Flags, strings.Fields(flags)...)
		} else if flags := fields["features"]; flags != "" {
			r.Flags = append(r.Flags, strings.Fields(flags)...)
		}
		pid, cid := fields["physical id"], fields["core id"]
		if pid != "" && cid != "" {
			physical[pid+":"+cid] = true
		}
		if pid != "" {
			sockets[pid] = true
		}
		if n, err := strconv.Atoi(fields["cpu cores"]); err == nil && n > coresPerSocket {
			coresPerSocket = n
		}
		if r.MHz == 0 {
			r.MHz = parseFloat(fields["cpu mhz"])
		}
	}
	if len(physical) > 0 {
		r.Cores = len(physical)
	} else if coresPerSocket > 0 {
		if len(sockets) > 0 {
			r.Cores = coresPerSocket * len(sockets)
		} else {
			r.Cores = coresPerSocket
		}
	}
	if r.Cores == 0 {
		r.Cores = r.Logical
	}
	if r.Logical == 0 && r.Cores > 0 {
		r.Logical = r.Cores
	}
	return r
}

func detectCPU(i *Info) bool {
	raw := parseCPUInfo(readText("/proc/cpuinfo"))
	if raw.Logical == 0 {
		raw.Logical = runtime.NumCPU()
	}
	if raw.Cores == 0 {
		raw.Cores = raw.Logical
	}
	if raw.Model == "" {
		raw.Model = firstNonEmpty(readTrim("/sys/firmware/devicetree/base/model"), "Unknown CPU")
	}

	vendor := shortCPUVendor(raw.Vendor, raw.Model)
	if vendor == "" {
		switch {
		case strings.Contains(strings.ToLower(raw.Model), "intel"):
			vendor = "Intel"
		case strings.Contains(strings.ToLower(raw.Model), "amd"):
			vendor = "AMD"
		case strings.Contains(strings.ToLower(raw.Model), "apple"):
			vendor = "Apple"
		}
	}

	mhz := raw.MHz
	if v := readInt("/sys/devices/system/cpu/cpu0/cpufreq/scaling_cur_freq"); v > 0 {
		mhz = float64(v) / 1000
	}
	mhzMax := float64(readInt("/sys/devices/system/cpu/cpu0/cpufreq/cpuinfo_max_freq")) / 1000
	if mhzMax == 0 {
		mhzMax = float64(readInt("/sys/devices/system/cpu/cpu0/cpufreq/scaling_max_freq")) / 1000
	}

	cache := detectCPUCache()
	governor := readTrim("/sys/devices/system/cpu/cpu0/cpufreq/scaling_governor")

	virtual := false
	for _, f := range raw.Flags {
		if strings.EqualFold(f, "hypervisor") {
			virtual = true
			break
		}
	}

	i.CPU = CPU{
		Model:       cleanCPUModel(raw.Model),
		Vendor:      vendor,
		Cores:       raw.Cores,
		Threads:     raw.Logical,
		MHz:         mhz,
		MHzMax:      mhzMax,
		Cache:       cache,
		Governor:    governor,
		Virtualized: virtual,
		Flags:       len(raw.Flags),
	}
	return i.CPU.Model != ""
}

func shortCPUVendor(vendor, model string) string {
	switch strings.ToLower(vendor) {
	case "genuineintel":
		return "Intel"
	case "authenticamd":
		return "AMD"
	case "arm", "0x41":
		return "ARM"
	case "0x51":
		return "Qualcomm"
	case "0x61":
		return "Apple"
	case "0xc0":
		return "Ampere"
	case "ibm":
		return "IBM"
	}
	lower := strings.ToLower(model)
	switch {
	case strings.Contains(lower, "intel"):
		return "Intel"
	case strings.Contains(lower, "amd"):
		return "AMD"
	case strings.Contains(lower, "apple"):
		return "Apple"
	}
	return strings.TrimSpace(vendor)
}

func cleanCPUModel(model string) string {
	model = strings.Join(strings.Fields(model), " ")
	model = strings.TrimSuffix(model, " Processor")
	return model
}

func detectCPUCache() []CacheLevel {
	dirs := globDirs("/sys/devices/system/cpu/cpu0/cache/index*")
	var out []CacheLevel
	for _, dir := range dirs {
		level, err := strconv.Atoi(readTrim(filepath.Join(dir, "level")))
		if err != nil {
			continue
		}
		typ := strings.ToLower(readTrim(filepath.Join(dir, "type")))
		size := parseSize(readTrim(filepath.Join(dir, "size")))
		if size == 0 {
			continue
		}
		out = append(out, CacheLevel{Level: level, Type: typ, Size: size})
	}
	sort.Slice(out, func(a, b int) bool {
		if out[a].Level != out[b].Level {
			return out[a].Level < out[b].Level
		}
		return out[a].Type < out[b].Type
	})
	return out
}

// parseSize understands sysfs cache sizes such as 32K and 2M.
func parseSize(s string) int64 {
	s = strings.TrimSpace(strings.ToUpper(s))
	if s == "" {
		return 0
	}
	mult := int64(1)
	switch s[len(s)-1] {
	case 'K':
		mult = 1024
		s = s[:len(s)-1]
	case 'M':
		mult = 1024 * 1024
		s = s[:len(s)-1]
	case 'G':
		mult = 1024 * 1024 * 1024
		s = s[:len(s)-1]
	}
	n, err := strconv.ParseInt(strings.TrimSpace(s), 10, 64)
	if err != nil {
		return 0
	}
	return n * mult
}

type cpuTimes struct {
	user, nice, system, idle, iowait, irq, softirq, steal int64
}

func (t cpuTimes) total() int64 {
	return t.user + t.nice + t.system + t.idle + t.iowait + t.irq + t.softirq + t.steal
}

func (t cpuTimes) idleAll() int64 { return t.idle + t.iowait }

func parseCPUTimes(data string) map[string]cpuTimes {
	out := map[string]cpuTimes{}
	for _, line := range strings.Split(data, "\n") {
		fields := strings.Fields(line)
		if len(fields) < 5 || !strings.HasPrefix(fields[0], "cpu") {
			continue
		}
		var vals [8]int64
		for idx := 0; idx < 8 && idx+1 < len(fields); idx++ {
			vals[idx], _ = strconv.ParseInt(fields[idx+1], 10, 64)
		}
		out[fields[0]] = cpuTimes{vals[0], vals[1], vals[2], vals[3], vals[4], vals[5], vals[6], vals[7]}
	}
	return out
}

func usageBetween(a, b cpuTimes) float64 {
	total := b.total() - a.total()
	if total <= 0 {
		return 0
	}
	busy := total - (b.idleAll() - a.idleAll())
	pct := float64(busy) / float64(total) * 100
	if pct < 0 {
		pct = 0
	}
	if pct > 100 {
		pct = 100
	}
	return pct
}

func detectCPUUsage(i *Info) bool {
	first := parseCPUTimes(readText("/proc/stat"))
	if len(first) == 0 || first["cpu"].total() == 0 {
		return false
	}
	const interval = 150 * time.Millisecond
	time.Sleep(interval)
	second := parseCPUTimes(readText("/proc/stat"))
	if len(second) == 0 {
		return false
	}
	usage := &CPUUsage{Percent: usageBetween(first["cpu"], second["cpu"]), Interval: interval}
	var names []string
	for name := range second {
		if name != "cpu" {
			names = append(names, name)
		}
	}
	sort.Slice(names, func(a, b int) bool {
		na, _ := strconv.Atoi(strings.TrimPrefix(names[a], "cpu"))
		nb, _ := strconv.Atoi(strings.TrimPrefix(names[b], "cpu"))
		return na < nb
	})
	for _, name := range names {
		if a, ok := first[name]; ok {
			usage.PerCore = append(usage.PerCore, usageBetween(a, second[name]))
		}
	}
	i.CPUUsage = usage
	return true
}
