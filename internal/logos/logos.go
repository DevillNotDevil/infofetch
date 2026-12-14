// SPDX-License-Identifier: GPL-3.0-only
// Copyright (C) 2026 Devill

// Package logos loads built-in and user ASCII logos.
package logos

import (
	"embed"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/DevillNotDevil/infofetch/internal/style"
)

//go:embed assets/logos/*.txt
var assets embed.FS

// Logo is one piece of ASCII art and its two-tone palette.
type Logo struct {
	Name    string
	Lines   []string
	Palette []style.RGB
}

// DefaultPalette is used for custom art without a known distro.
var DefaultPalette = []style.RGB{
	{R: 0x22, G: 0xd3, B: 0xee},
	{R: 0xa7, G: 0x8b, B: 0xfa},
}

var palettes = map[string][2]string{
	"infofetch":   {"#22d3ee", "#a78bfa"},
	"ubuntu":      {"#e95420", "#77216f"},
	"debian":      {"#d70a53", "#a80030"},
	"arch":        {"#1793d1", "#0f5e8c"},
	"fedora":      {"#51a2da", "#294172"},
	"mint":        {"#87cf3e", "#4e9a06"},
	"opensuse":    {"#73ba25", "#35b9ab"},
	"alpine":      {"#0d597f", "#2b7bbd"},
	"nixos":       {"#5277c3", "#7ebae4"},
	"gentoo":      {"#a78bfa", "#54487a"},
	"void":        {"#478061", "#a0d8b3"},
	"manjaro":     {"#35bf5c", "#0d8a3c"},
	"pop":         {"#48b9c7", "#faa41a"},
	"elementary":  {"#3689e6", "#64baff"},
	"zorin":       {"#15a6f0", "#0c7bc0"},
	"kali":        {"#268bee", "#0f4c81"},
	"endeavouros": {"#7c3aed", "#a855f7"},
	"artix":       {"#10a0cc", "#0b6e8c"},
	"rocky":       {"#10b981", "#065f46"},
	"alma":        {"#0f6cbf", "#da1e28"},
	"centos":      {"#932279", "#f2a900"},
	"redhat":      {"#ee0000", "#a30000"},
	"slackware":   {"#94a3b8", "#64748b"},
	"freebsd":     {"#ab2b28", "#d9534f"},
	"macos":       {"#a2aaad", "#f5f5f7"},
	"windows":     {"#0078d4", "#00bcf2"},
	"android":     {"#3ddc84", "#a4c639"},
	"termux":      {"#00b4d8", "#48cae4"},
	"steamdeck":   {"#1a9fff", "#66c0f4"},
	"raspbian":    {"#c51a4a", "#e23d6e"},
	"garuda":      {"#f5a623", "#d97706"},
}

var aliases = map[string]string{
	"pop_os":              "pop",
	"pop-os":              "pop",
	"linuxmint":           "mint",
	"lmde":                "mint",
	"opensuse-leap":       "opensuse",
	"opensuse-tumbleweed": "opensuse",
	"suse":                "opensuse",
	"sles":                "opensuse",
	"endeavour":           "endeavouros",
	"endeavour-os":        "endeavouros",
	"rhel":                "redhat",
	"red-hat":             "redhat",
	"almalinux":           "alma",
	"rocky-linux":         "rocky",
	"steamos":             "steamdeck",
	"steam-os":            "steamdeck",
	"raspberrypi":         "raspbian",
	"raspberry-pi-os":     "raspbian",
	"darwin":              "macos",
	"osx":                 "macos",
	"windows-nt":          "windows",
	"archlinux":           "arch",
	"arcolinux":           "arch",
	"cachyos":             "arch",
	"manjaro-linux":       "manjaro",
	"kali-linux":          "kali",
	"alpine-linux":        "alpine",
	"nixos-unstable":      "nixos",
	"gentoo-linux":        "gentoo",
	"void-linux":          "void",
	"elementary-os":       "elementary",
	"zorin-os":            "zorin",
	"artix-linux":         "artix",
	"slackware-linux":     "slackware",
	"freebsd-version":     "freebsd",
	"android-x86":         "android",
	"fedora-linux":        "fedora",
	"debian-gnu-linux":    "debian",
	"ubuntu-linux":        "ubuntu",
	"centos-stream":       "centos",
	"centos-linux":        "centos",
	"garuda-linux":        "garuda",
}

// List returns available logo names, including user-supplied ones.
func List() []string {
	seen := map[string]bool{}
	var out []string
	add := func(name string) {
		if name == "" || strings.HasSuffix(name, "-small") || seen[name] {
			return
		}
		seen[name] = true
		out = append(out, name)
	}
	entries, _ := assets.ReadDir("assets/logos")
	for _, e := range entries {
		add(strings.TrimSuffix(e.Name(), ".txt"))
	}
	for _, dir := range userDirs() {
		files, _ := filepath.Glob(filepath.Join(dir, "*.txt"))
		for _, f := range files {
			add(strings.TrimSuffix(filepath.Base(f), ".txt"))
		}
	}
	sort.Strings(out)
	return out
}

// Has reports whether a named logo exists.
func Has(name string) bool {
	_, err := Get(name)
	return err == nil
}

// Get loads a logo by name, alias or file path.
func Get(name string) (Logo, error) {
	raw := strings.TrimSpace(name)
	if raw == "" || strings.EqualFold(raw, "auto") {
		raw = "infofetch"
	}
	if strings.EqualFold(raw, "none") {
		return Logo{Name: "none"}, nil
	}
	if strings.EqualFold(raw, "small") {
		raw = "infofetch-small"
	}
	key := strings.ToLower(strings.TrimSuffix(filepath.Base(raw), ".txt"))
	if alias, ok := aliases[key]; ok {
		key = alias
	}

	var data []byte
	loaded := false

	// An explicit path always wins.
	if looksLikePath(raw) {
		b, err := os.ReadFile(raw)
		if err != nil {
			return Logo{}, fmt.Errorf("read logo %s: %w", raw, err)
		}
		data, loaded = b, true
		key = "custom"
	} else {
		for _, dir := range userDirs() {
			if b, err := os.ReadFile(filepath.Join(dir, key+".txt")); err == nil {
				data, loaded = b, true
				break
			}
		}
		if !loaded {
			b, err := assets.ReadFile("assets/logos/" + key + ".txt")
			if err != nil {
				return Logo{}, fmt.Errorf("unknown logo %q (try --list-logos)", name)
			}
			data, loaded = b, true
		}
	}

	lines := strings.Split(strings.ReplaceAll(strings.TrimRight(string(data), "\n"), "\t", "    "), "\n")
	if len(lines) > 40 {
		lines = lines[:40]
	}
	return Logo{Name: key, Lines: lines, Palette: paletteFor(key)}, nil
}

// Auto picks the best logo for the given ids, falling back to infofetch.
func Auto(ids ...string) Logo {
	for _, id := range ids {
		id = strings.ToLower(strings.TrimSpace(id))
		if id == "" {
			continue
		}
		if alias, ok := aliases[id]; ok {
			id = alias
		}
		if _, err := assets.ReadFile("assets/logos/" + id + ".txt"); err == nil {
			logo, _ := Get(id)
			return logo
		}
	}
	logo, _ := Get("infofetch")
	return logo
}

func paletteFor(key string) []style.RGB {
	pair, ok := palettes[key]
	if !ok {
		return DefaultPalette
	}
	a, errA := style.Parse(pair[0])
	b, errB := style.Parse(pair[1])
	if errA != nil || errB != nil {
		return DefaultPalette
	}
	return []style.RGB{a, b}
}

func userDirs() []string {
	var dirs []string
	if xdg := os.Getenv("XDG_CONFIG_HOME"); xdg != "" {
		dirs = append(dirs, filepath.Join(xdg, "infofetch", "logos"))
	}
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		dirs = append(dirs, filepath.Join(home, ".config", "infofetch", "logos"))
		dirs = append(dirs, filepath.Join(home, ".local", "share", "infofetch", "logos"))
	}
	return dirs
}

func looksLikePath(name string) bool {
	if strings.ContainsAny(name, `/\`) || strings.HasSuffix(strings.ToLower(name), ".txt") {
		if st, err := os.Stat(name); err == nil && !st.IsDir() {
			return true
		}
	}
	return false
}

// StripTokens removes colour tokens for width calculations.
func StripTokens(line string) string {
	for _, token := range []string{"{c1}", "{c2}", "{c3}", "{/}", "{reset}"} {
		line = strings.ReplaceAll(line, token, "")
	}
	return line
}

// Tokens reports whether a line contains palette tokens.
func Tokens(line string) bool {
	return strings.Contains(line, "{c") || strings.Contains(line, "{/}")
}
