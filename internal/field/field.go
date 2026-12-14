// SPDX-License-Identifier: GPL-3.0-only
// Copyright (C) 2026 Devill

// Package field turns a system snapshot into ordered, renderable fields.
package field

import (
	"fmt"
	"strings"

	"github.com/DevillNotDevil/infofetch/internal/sysinfo"
)

// Kind tells the renderer how to draw a field.
type Kind int

const (
	// KV is a normal key/value line.
	KV Kind = iota
	// Colors draws the ANSI palette.
	Colors
	// Break inserts a blank line.
	Break
)

// Field is one rendered line's data.
type Field struct {
	Module string         `json:"module"`
	Key    string         `json:"key"`
	Value  string         `json:"value"`
	Data   map[string]any `json:"data,omitempty"`
	Kind   Kind           `json:"-"`
}

// Options are formatting choices that do not require re-detection.
type Options struct {
	TempUnit     string
	UptimeFormat string
	UsersMax     int
}

// Definition describes one module.
type Definition struct {
	ID      string
	Label   string
	Summary string
	Build   func(*sysinfo.Info, Options) []Field
}

// Registry is the canonical module order. It is also the order used by the
// "full" preset and --list-modules.
var Registry = []Definition{
	{"title", "Title", "user@host heading with an underline", modTitle},
	{"os", "OS", "distribution, release, codename and architecture", modOS},
	{"host", "Host", "firmware model, vendor, version and chassis", modHost},
	{"board", "Board", "mainboard vendor and model", modBoard},
	{"bios", "BIOS", "firmware vendor, version and date", modBIOS},
	{"kernel", "Kernel", "kernel release, build and architecture", modKernel},
	{"uptime", "Uptime", "time since boot in human or short form", modUptime},
	{"boot", "Boot", "local date and time of the last boot", modBoot},
	{"packages", "Packages", "counts from every package manager found", modPackages},
	{"shell", "Shell", "interactive shell and its version", modShell},
	{"terminal", "Terminal", "terminal emulator, version, colour depth and multiplexer", modTerminal},
	{"terminal_font", "Term Font", "font configured by the terminal or desktop", modTerminalFont},
	{"de", "DE", "desktop environment and version", modDE},
	{"wm", "WM", "window manager or compositor and version", modWM},
	{"wm_theme", "WM Theme", "window decoration theme", modWMTheme},
	{"theme", "Theme", "GTK or Plasma theme", modTheme},
	{"icons", "Icons", "icon theme", modIcons},
	{"cursor", "Cursor", "mouse cursor theme", modCursor},
	{"font", "Font", "desktop UI font", modFont},
	{"resolution", "Resolution", "connected displays, refresh rate and layout", modResolution},
	{"session", "Session", "X11, Wayland or tty session type", modSession},
	{"cpu", "CPU", "model, cores, threads, frequency and cache", modCPU},
	{"cpu_usage", "CPU Usage", "sampled CPU utilisation (adds ~150 ms)", modCPUUsage},
	{"gpu", "GPU", "graphics adapters, drivers and video memory", modGPU},
	{"memory", "Memory", "used and available RAM with a usage bar", modMemory},
	{"swap", "Swap", "swap usage with a usage bar", modSwap},
	{"disk", "Disk", "filesystem usage for the root, home and extra mounts", modDisk},
	{"local_ip", "Local IP", "default-route address, interface, link speed and Wi-Fi", modLocalIP},
	{"public_ip", "Public IP", "external address (opt-in, contacts the network)", modPublicIP},
	{"battery", "Battery", "charge, status, remaining time, health and cycles", modBattery},
	{"power", "Power", "AC adapter state", modPower},
	{"temperature", "Temperature", "CPU, GPU and NVMe sensors", modTemperature},
	{"fans", "Fans", "fan speeds from hwmon", modFans},
	{"sound", "Sound", "audio device and sound server", modSound},
	{"locale", "Locale", "active locale and where it came from", modLocale},
	{"timezone", "Timezone", "IANA timezone and abbreviation", modTimezone},
	{"users", "Users", "logged-in users from utmp/who", modUsers},
	{"processes", "Processes", "number of visible processes", modProcesses},
	{"loadavg", "Load", "1, 5 and 15 minute load averages", modLoad},
	{"init", "Init", "PID 1 and its version", modInit},
	{"container", "Container", "container runtime, when inside one", modContainer},
	{"vm", "VM", "virtualisation or WSL, when detected", modVM},
	{"git", "Git", "current repository, branch, commit and dirty state", modGit},
	{"colors", "Colors", "16-colour terminal palette", modColors},
	{"separator", "Separator", "blank line", modBreak},
	{"break", "Break", "alias of separator", modBreak},
}

// DefaultStructure is the curated default layout.
func DefaultStructure() []string {
	return []string{
		"title", "os", "host", "kernel", "uptime", "packages", "shell",
		"de", "wm", "theme", "resolution", "terminal", "cpu", "gpu",
		"memory", "swap", "disk", "local_ip", "battery", "container",
		"vm", "locale", "colors",
	}
}

// AllIDs returns every module id in registry order.
func AllIDs() []string {
	out := make([]string, 0, len(Registry))
	for _, d := range Registry {
		out = append(out, d.ID)
	}
	return out
}

// Lookup finds a module definition by id.
func Lookup(id string) *Definition {
	id = strings.TrimSpace(id)
	for idx := range Registry {
		if Registry[idx].ID == id {
			return &Registry[idx]
		}
	}
	return nil
}

// Build renders the requested modules. Modules without data return no fields.
func Build(ids []string, info *sysinfo.Info, opts Options) ([]Field, error) {
	var out []Field
	for _, id := range ids {
		def := Lookup(id)
		if def == nil {
			err := fmt.Errorf("unknown module %q", id)
			if s := Suggest(id); s != "" {
				err = fmt.Errorf("unknown module %q (did you mean %q?)", id, s)
			}
			return nil, err
		}
		out = append(out, def.Build(info, opts)...)
	}
	return out, nil
}

// Suggest returns the closest known module id, if one is close enough.
func Suggest(id string) string {
	best, bestDist := "", 4
	for _, d := range Registry {
		if dist := levenshtein(strings.ToLower(id), d.ID); dist < bestDist {
			best, bestDist = d.ID, dist
		}
	}
	return best
}

func levenshtein(a, b string) int {
	ar, br := []rune(a), []rune(b)
	if len(ar) == 0 {
		return len(br)
	}
	prev := make([]int, len(br)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(ar); i++ {
		cur := make([]int, len(br)+1)
		cur[0] = i
		for j := 1; j <= len(br); j++ {
			cost := 1
			if ar[i-1] == br[j-1] {
				cost = 0
			}
			cur[j] = min3(cur[j-1]+1, prev[j]+1, prev[j-1]+cost)
		}
		prev = cur
	}
	return prev[len(br)]
}

func min3(a, b, c int) int {
	if a < b {
		if a < c {
			return a
		}
		return c
	}
	if b < c {
		return b
	}
	return c
}
