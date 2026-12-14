// SPDX-License-Identifier: GPL-3.0-only
// Copyright (C) 2026 Devill

package sysinfo

import (
	"path"
	"sort"
	"strings"
)

type mountEntry struct {
	Device string
	Mount  string
	FSType string
}

// parseMounts parses /proc/self/mounts (or /etc/mtab).
func parseMounts(data string) []mountEntry {
	var out []mountEntry
	for _, line := range strings.Split(data, "\n") {
		fields := strings.Fields(line)
		if len(fields) < 3 {
			continue
		}
		out = append(out, mountEntry{
			Device: unescapeMount(fields[0]),
			Mount:  unescapeMount(fields[1]),
			FSType: fields[2],
		})
	}
	return out
}

func mountFor(target string, mounts []mountEntry) mountEntry {
	clean := path.Clean(target)
	best := mountEntry{Mount: clean}
	bestLen := -1
	for _, m := range mounts {
		mp := path.Clean(m.Mount)
		if clean == mp || strings.HasPrefix(clean, mp+"/") || mp == "/" {
			if len(mp) > bestLen {
				best, bestLen = m, len(mp)
			}
		}
	}
	return best
}

var pseudoFS = map[string]bool{
	"proc": true, "sysfs": true, "devtmpfs": true, "devpts": true,
	"tmpfs": true, "ramfs": true, "cgroup": true, "cgroup2": true,
	"pstore": true, "bpf": true, "tracefs": true, "debugfs": true,
	"securityfs": true, "configfs": true, "fusectl": true, "mqueue": true,
	"hugetlbfs": true, "autofs": true, "squashfs": true, "nsfs": true,
	"binfmt_misc": true, "rpc_pipefs": true, "overlay": true, "fuse.gvfsd-fuse": true,
	"fuse.portal": true, "efivarfs": true, "systemd-1": true,
}

func allMountFolders(mounts []mountEntry) []string {
	var out []string
	seen := map[string]bool{}
	for _, m := range mounts {
		if pseudoFS[m.FSType] {
			continue
		}
		if !strings.HasPrefix(m.Device, "/dev/") && m.FSType != "zfs" && m.FSType != "btrfs" {
			continue
		}
		if seen[m.Device] {
			continue
		}
		seen[m.Device] = true
		out = append(out, m.Mount)
	}
	sort.Strings(out)
	return out
}

func detectDisks(i *Info, opts Options) bool {
	mounts := parseMounts(readText("/proc/self/mounts"))
	folders := opts.DiskFolders
	if len(folders) == 0 {
		folders = []string{"/"}
		if dirExists("/home") {
			if mountFor("/home", mounts).Mount != mountFor("/", mounts).Mount {
				folders = append(folders, "/home")
			}
		}
	}
	if opts.DiskAll {
		folders = allMountFolders(mounts)
	}

	seen := map[string]bool{}
	var disks []Disk
	for _, folder := range folders {
		m := mountFor(folder, mounts)
		key := m.Mount
		if key == "" {
			key = folder
		}
		if seen[key] {
			continue
		}
		total, free, avail, ok := filesystem(folder)
		if !ok || total == 0 {
			continue
		}
		seen[key] = true
		disks = append(disks, Disk{
			Mount:  key,
			Device: m.Device,
			FSType: m.FSType,
			Total:  total,
			Used:   total - free,
			Free:   avail,
		})
	}
	if len(disks) > 10 {
		disks = disks[:10]
	}
	i.Disks = disks
	return len(disks) > 0
}
