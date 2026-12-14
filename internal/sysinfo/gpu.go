// SPDX-License-Identifier: GPL-3.0-only
// Copyright (C) 2026 Devill

package sysinfo

import (
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

var (
	pciOnce    sync.Once
	pciVendors map[string]string
	pciDevices map[string]string
)

func pciNames() (map[string]string, map[string]string) {
	pciOnce.Do(func() {
		pciVendors, pciDevices = map[string]string{}, map[string]string{}
		for _, path := range []string{
			"/usr/share/hwdata/pci.ids",
			"/usr/share/misc/pci.ids",
			"/usr/share/pci.ids",
			"/var/lib/pciutils/pci.ids",
		} {
			if data := readText(path); data != "" {
				pciVendors, pciDevices = parsePCIIDs(data)
				return
			}
		}
	})
	return pciVendors, pciDevices
}

// parsePCIIDs extracts vendor and device names from pci.ids.
func parsePCIIDs(data string) (vendors, devices map[string]string) {
	vendors, devices = map[string]string{}, map[string]string{}
	vendor := ""
	for _, line := range strings.Split(data, "\n") {
		switch {
		case line == "" || strings.HasPrefix(line, "#"):
			continue
		case strings.HasPrefix(line, "\t\t"):
			continue
		case strings.HasPrefix(line, "\t"):
			if vendor == "" {
				continue
			}
			rest := strings.TrimPrefix(line, "\t")
			id, name, ok := strings.Cut(rest, "  ")
			if !ok {
				continue
			}
			id = strings.TrimSpace(id)
			if len(id) == 4 {
				devices[vendor+":"+id] = strings.TrimSpace(name)
			}
		default:
			id, name, ok := strings.Cut(line, "  ")
			if !ok || len(id) != 4 {
				continue
			}
			vendor = strings.ToLower(strings.TrimSpace(id))
			vendors[vendor] = strings.TrimSpace(name)
		}
	}
	return vendors, devices
}

var gpuVendorShort = map[string]string{
	"10de": "NVIDIA",
	"1002": "AMD",
	"1022": "AMD",
	"8086": "Intel",
	"8087": "Intel",
	"13b5": "ARM",
	"106b": "Apple",
	"1af4": "Red Hat",
	"15ad": "VMware",
	"1234": "QEMU",
	"80ee": "VirtualBox",
	"1b36": "QEMU",
}

func detectGPU(i *Info) bool {
	vendors, devices := pciNames()
	dirs, _ := filepath.Glob("/sys/bus/pci/devices/*")
	sort.Strings(dirs)

	for _, dir := range dirs {
		class := strings.TrimPrefix(readTrim(filepath.Join(dir, "class")), "0x")
		if len(class) < 4 || class[:2] != "03" {
			continue
		}
		sub := class[2:4]
		if sub != "00" && sub != "02" && sub != "80" {
			continue
		}
		vendorID := strings.ToLower(strings.TrimPrefix(readTrim(filepath.Join(dir, "vendor")), "0x"))
		deviceID := strings.ToLower(strings.TrimPrefix(readTrim(filepath.Join(dir, "device")), "0x"))

		vendor := gpuVendorShort[vendorID]
		if vendor == "" {
			vendor = vendors[vendorID]
		}
		vendor = strings.TrimSpace(strings.TrimSuffix(strings.TrimSuffix(vendor, " Corporation"), " Inc."))

		name := devices[vendorID+":"+deviceID]
		if name == "" {
			name = vendor + " Graphics"
		}
		name = simplifyGPUName(name)

		driver := ""
		if link, err := filepath.EvalSymlinks(filepath.Join(dir, "driver")); err == nil {
			driver = filepath.Base(link)
		}
		if driver == "" {
			for _, line := range strings.Split(readText(filepath.Join(dir, "uevent")), "\n") {
				if v, ok := strings.CutPrefix(line, "DRIVER="); ok {
					driver = strings.TrimSpace(v)
				}
			}
		}

		var vram int64
		if v := readInt(filepath.Join(dir, "mem_info_vram_total")); v > 0 {
			vram = v
		}
		if vram == 0 {
			info := readText("/proc/driver/nvidia/gpus/" + filepath.Base(dir) + "/information")
			vram = nvidiaVRAM(info)
		}

		kind := "GPU"
		switch sub {
		case "00":
			kind = "VGA"
		case "02":
			kind = "3D"
		case "80":
			kind = "Display"
		}
		i.GPUs = append(i.GPUs, GPU{
			Vendor:  vendor,
			Name:    name,
			Driver:  driver,
			VRAM:    vram,
			Kind:    kind,
			PCIPath: filepath.Base(dir),
		})
	}

	if len(i.GPUs) == 0 {
		i.GPUs = gpusFromLspci()
	}
	return len(i.GPUs) > 0
}

func simplifyGPUName(name string) string {
	name = strings.TrimSpace(name)
	open := strings.Index(name, "[")
	closeBracket := strings.LastIndex(name, "]")
	if open >= 0 && closeBracket > open+1 {
		inner := strings.TrimSpace(name[open+1 : closeBracket])
		if len(inner) > 2 {
			name = inner
		}
	}
	return name
}

func nvidiaVRAM(info string) int64 {
	for _, line := range strings.Split(info, "\n") {
		value, ok := strings.CutPrefix(strings.TrimSpace(line), "Video Memory:")
		if !ok {
			continue
		}
		fields := strings.Fields(value)
		if len(fields) == 0 {
			continue
		}
		mb, err := strconv.ParseInt(fields[0], 10, 64)
		if err == nil {
			return mb * 1024 * 1024
		}
	}
	return 0
}

func gpusFromLspci() []GPU {
	out, err := run(600*time.Millisecond, "lspci")
	if err != nil {
		return nil
	}
	var gpus []GPU
	for _, line := range strings.Split(out, "\n") {
		kind := ""
		switch {
		case strings.Contains(line, "VGA compatible controller"):
			kind = "VGA"
		case strings.Contains(line, "3D controller"):
			kind = "3D"
		case strings.Contains(line, "Display controller"):
			kind = "Display"
		default:
			continue
		}
		_, name, ok := strings.Cut(line, ": ")
		if !ok {
			continue
		}
		if idx := strings.LastIndex(name, "(rev "); idx > 0 {
			name = name[:idx]
		}
		name = simplifyGPUName(strings.TrimSpace(name))
		if name != "" {
			gpus = append(gpus, GPU{Name: name, Kind: kind})
		}
	}
	return gpus
}
