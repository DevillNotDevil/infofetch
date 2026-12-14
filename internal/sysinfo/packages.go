// SPDX-License-Identifier: GPL-3.0-only
// Copyright (C) 2026 Devill

package sysinfo

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

// detectPackages counts packages from local databases. Managers are queried
// concurrently so a slow rpm database cannot stall the rest of detection.
func detectPackages(i *Info) bool {
	type job struct {
		name string
		fn   func() (int, error)
	}
	jobs := []job{
		{"dpkg", countDpkg},
		{"pacman", countPacman},
		{"apk", countApk},
		{"rpm", countRPM},
		{"flatpak", countFlatpak},
		{"snap", countSnap},
		{"brew", countBrew},
		{"portage", countPortage},
		{"eopkg", countEopkg},
	}
	results := make([]Package, len(jobs))
	var wg sync.WaitGroup
	for idx := range jobs {
		wg.Add(1)
		go func(idx int, j job) {
			defer wg.Done()
			n, err := j.fn()
			if err == nil && n > 0 {
				results[idx] = Package{Manager: j.name, Count: n}
			}
		}(idx, jobs[idx])
	}
	wg.Wait()

	out := results[:0]
	for _, p := range results {
		if p.Count > 0 {
			out = append(out, p)
		}
	}
	sort.Slice(out, func(a, b int) bool {
		if out[a].Count != out[b].Count {
			return out[a].Count > out[b].Count
		}
		return out[a].Manager < out[b].Manager
	})
	i.Packages = out
	return len(out) > 0
}

func countDpkg() (int, error) {
	data := readText("/var/lib/dpkg/status")
	if data == "" {
		return 0, os.ErrNotExist
	}
	n := 0
	hasPackage, installed := false, false
	flush := func() {
		if hasPackage && installed {
			n++
		}
		hasPackage, installed = false, false
	}
	for _, line := range strings.Split(data, "\n") {
		switch {
		case strings.TrimSpace(line) == "":
			flush()
		case strings.HasPrefix(line, "Package: "):
			hasPackage = true
		case strings.HasPrefix(line, "Status: ") && strings.HasSuffix(strings.TrimSpace(line), " installed"):
			installed = true
		}
	}
	flush()
	return n, nil
}

func countPacman() (int, error) {
	dirs := globDirs("/var/lib/pacman/local/*")
	return len(dirs), nil
}

func countApk() (int, error) {
	for _, p := range []string{"/lib/apk/db/installed", "/var/lib/apk/db/installed"} {
		data := readText(p)
		if data == "" {
			continue
		}
		n := 0
		for _, line := range strings.Split(data, "\n") {
			if strings.HasPrefix(line, "P:") {
				n++
			}
		}
		return n, nil
	}
	return 0, os.ErrNotExist
}

func countRPM() (int, error) {
	if !dirExists("/var/lib/rpm") || !have("rpm") {
		return 0, os.ErrNotExist
	}
	out, err := run(900*time.Millisecond, "rpm", "-qa", "--qf", "%{NAME}\n")
	if err != nil {
		return 0, err
	}
	n := 0
	for _, line := range strings.Split(out, "\n") {
		if strings.TrimSpace(line) != "" {
			n++
		}
	}
	return n, nil
}

func countFlatpak() (int, error) {
	n := 0
	for _, base := range []string{"/var/lib/flatpak/app", homePath(".local/share/flatpak/app")} {
		n += len(globDirs(filepath.Join(base, "*")))
	}
	return n, nil
}

func countSnap() (int, error) {
	return len(globFiles("/var/lib/snapd/snaps/*.snap")), nil
}

func countBrew() (int, error) {
	n := 0
	for _, base := range []string{
		"/home/linuxbrew/.linuxbrew/Cellar",
		"/opt/homebrew/Cellar",
		"/usr/local/Cellar",
		homePath(".linuxbrew/Cellar"),
	} {
		n += len(globDirs(filepath.Join(base, "*")))
	}
	return n, nil
}

func countPortage() (int, error) {
	dirs := globDirs("/var/db/pkg/*/*")
	return len(dirs), nil
}

func countEopkg() (int, error) {
	dirs := globDirs("/var/lib/eopkg/package/*")
	return len(dirs), nil
}

// homePath joins a path under the current home directory.
func homePath(parts ...string) string {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return ""
	}
	return filepath.Join(append([]string{home}, parts...)...)
}
