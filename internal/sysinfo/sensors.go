// SPDX-License-Identifier: GPL-3.0-only
// Copyright (C) 2026 Devill

package sysinfo

import (
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

// sensorPriority sorts the useful sensors first.
func sensorPriority(label string) int {
	l := strings.ToLower(label)
	switch {
	case strings.Contains(l, "package") || strings.Contains(l, "tctl") ||
		strings.Contains(l, "tdie") || strings.Contains(l, "coretemp") ||
		strings.Contains(l, "cpu") || strings.Contains(l, "k10temp"):
		return 0
	case strings.Contains(l, "gpu") || strings.Contains(l, "amdgpu") ||
		strings.Contains(l, "radeon") || strings.Contains(l, "nouveau"):
		return 1
	case strings.Contains(l, "nvme") || strings.Contains(l, "composite"):
		return 2
	case strings.Contains(l, "acpi") || strings.Contains(l, "pch"):
		return 4
	default:
		return 3
	}
}

func sensorLabel(label, sensor string) string {
	l := strings.ToLower(label)
	switch {
	case strings.Contains(l, "package id"):
		return "CPU"
	case l == "tctl" || l == "tdie":
		return "CPU"
	case strings.Contains(l, "edge"):
		return "GPU"
	case l == "junction" || l == "mem":
		return "GPU"
	case strings.Contains(l, "composite"):
		return "NVMe"
	}
	if strings.TrimSpace(label) == "" || label == sensor {
		return strings.TrimSpace(sensor)
	}
	return strings.TrimSpace(label)
}

func detectTemps(i *Info) bool {
	type candidate struct {
		temp Temperature
		prio int
	}
	var found []candidate

	for _, dir := range globDirs("/sys/class/hwmon/hwmon*") {
		sensor := readTrim(filepath.Join(dir, "name"))
		inputs := globFiles(filepath.Join(dir, "temp*_input"))
		sort.Strings(inputs)
		for _, input := range inputs {
			base := filepath.Base(input)
			idx := strings.TrimSuffix(strings.TrimPrefix(base, "temp"), "_input")
			if _, err := strconv.Atoi(idx); err != nil {
				continue
			}
			milli := readInt(input)
			if milli <= 0 || milli > 150000 {
				continue
			}
			label := readTrim(filepath.Join(dir, "temp"+idx+"_label"))
			crit := float64(readInt(filepath.Join(dir, "temp"+idx+"_crit"))) / 1000
			t := Temperature{
				Label:    sensorLabel(label, sensor),
				Celsius:  float64(milli) / 1000,
				Critical: crit,
				Sensor:   sensor,
			}
			found = append(found, candidate{temp: t, prio: sensorPriority(label + " " + sensor)})
		}
	}

	if len(found) == 0 {
		for _, dir := range globDirs("/sys/class/thermal/thermal_zone*") {
			milli := readInt(filepath.Join(dir, "temp"))
			if milli <= 0 || milli > 150000 {
				continue
			}
			kind := readTrim(filepath.Join(dir, "type"))
			t := Temperature{Label: sensorLabel(kind, kind), Celsius: float64(milli) / 1000, Sensor: "thermal"}
			found = append(found, candidate{temp: t, prio: sensorPriority(kind)})
		}
	}
	if len(found) == 0 {
		return false
	}

	sort.SliceStable(found, func(a, b int) bool {
		if found[a].prio != found[b].prio {
			return found[a].prio < found[b].prio
		}
		return found[a].temp.Label < found[b].temp.Label
	})
	seen := map[string]bool{}
	for _, c := range found {
		key := c.temp.Label
		if seen[key] {
			continue
		}
		seen[key] = true
		i.Temps = append(i.Temps, c.temp)
		if len(i.Temps) >= 8 {
			break
		}
	}
	return len(i.Temps) > 0
}

func detectFans(i *Info) bool {
	for _, dir := range globDirs("/sys/class/hwmon/hwmon*") {
		sensor := readTrim(filepath.Join(dir, "name"))
		inputs := globFiles(filepath.Join(dir, "fan*_input"))
		sort.Strings(inputs)
		for _, input := range inputs {
			base := filepath.Base(input)
			idx := strings.TrimSuffix(strings.TrimPrefix(base, "fan"), "_input")
			rpm := int(readInt(input))
			if rpm <= 0 {
				continue
			}
			label := readTrim(filepath.Join(dir, "fan"+idx+"_label"))
			if label == "" {
				label = sensor + " fan"
			}
			i.Fans = append(i.Fans, Fan{Label: label, RPM: rpm})
			if len(i.Fans) >= 6 {
				return true
			}
		}
	}
	return len(i.Fans) > 0
}
