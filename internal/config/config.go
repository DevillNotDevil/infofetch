// SPDX-License-Identifier: GPL-3.0-only
// Copyright (C) 2026 Devill

// Package config loads InfoFetch's small INI configuration file.
package config

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/DevillNotDevil/infofetch/internal/field"
	"github.com/DevillNotDevil/infofetch/internal/style"
)

// Config is the merged configuration used by the renderer.
type Config struct {
	// General
	Logo           string
	LogoPosition   string
	LogoPadding    int
	LogoColor      string
	Color          string
	Accent         string
	KeyColor       string
	ValueColor     string
	TitleColor     string
	Separator      string
	KeyWidth       int
	Wrap           bool
	ShowTitle      bool
	Title          string
	TitleUnderline bool
	Bars           bool
	BarWidth       int
	Unicode        bool
	Width          int
	TempUnit       string
	UptimeFormat   string
	UsersMax       int

	// Modules
	Structure []string

	// Disk
	DiskFolders []string
	DiskAll     bool

	// Network
	PublicIP bool

	// CPU
	CPUUsage bool

	// Git
	Git      bool
	GitDirty bool
}

// Default returns the built-in configuration.
func Default() Config {
	return Config{
		Logo:           "auto",
		LogoPosition:   "left",
		LogoPadding:    3,
		Color:          "auto",
		Accent:         "auto",
		Separator:      "  ›  ",
		Wrap:           true,
		ShowTitle:      true,
		Title:          "{user}@{host}",
		TitleUnderline: true,
		Bars:           true,
		BarWidth:       12,
		Unicode:        true,
		TempUnit:       "c",
		UptimeFormat:   "human",
		UsersMax:       4,
		Structure:      field.DefaultStructure(),
	}
}

// DefaultPath is $XDG_CONFIG_HOME/infofetch/config.ini.
func DefaultPath() string {
	if xdg := os.Getenv("XDG_CONFIG_HOME"); xdg != "" {
		return filepath.Join(xdg, "infofetch", "config.ini")
	}
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return ""
	}
	return filepath.Join(home, ".config", "infofetch", "config.ini")
}

// ResolvePath returns the config path to use and whether it is optional.
func ResolvePath(explicit string) (path string, optional bool) {
	if explicit != "" {
		return explicit, false
	}
	if env := os.Getenv("INFOFETCH_CONFIG"); env != "" {
		return env, false
	}
	return DefaultPath(), true
}

// ApplyFile reads path into c.
func (c *Config) ApplyFile(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return c.Apply(string(data), path)
}

// Apply parses INI text and merges it into c.
func (c *Config) Apply(data, source string) error {
	section := "general"
	for idx, raw := range strings.Split(data, "\n") {
		line := strings.TrimSpace(strings.TrimSuffix(raw, "\r"))
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, ";") {
			continue
		}
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			section = strings.ToLower(strings.TrimSpace(line[1 : len(line)-1]))
			switch section {
			case "general", "modules", "disk", "network", "cpu", "git":
			default:
				return fmt.Errorf("%s:%d: unknown section [%s]", source, idx+1, section)
			}
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			return fmt.Errorf("%s:%d: expected key = value", source, idx+1)
		}
		key := strings.ToLower(strings.TrimSpace(k))
		val := strings.TrimSpace(v)
		var err error
		switch section {
		case "general":
			err = c.setGeneral(key, val)
		case "modules":
			err = c.setModules(key, val)
		case "disk":
			err = c.setDisk(key, val)
		case "network":
			err = c.setNetwork(key, val)
		case "cpu":
			err = c.setCPU(key, val)
		case "git":
			err = c.setGit(key, val)
		}
		if err != nil {
			return fmt.Errorf("%s:%d: %w", source, idx+1, err)
		}
	}
	return c.Validate()
}

func (c *Config) setGeneral(key, val string) error {
	str := func() string { return expand(unquote(val)) }
	switch key {
	case "logo":
		c.Logo = str()
	case "logo_position":
		c.LogoPosition = strings.ToLower(str())
	case "logo_padding":
		n, err := parseInt(val)
		if err != nil {
			return err
		}
		c.LogoPadding = n
	case "logo_color":
		c.LogoColor = str()
	case "color":
		c.Color = strings.ToLower(str())
	case "accent":
		c.Accent = str()
	case "key_color":
		c.KeyColor = str()
	case "value_color":
		c.ValueColor = str()
	case "title_color":
		c.TitleColor = str()
	case "separator":
		c.Separator = unquote(val)
	case "key_width":
		n, err := parseInt(val)
		if err != nil {
			return err
		}
		c.KeyWidth = n
	case "wrap":
		b, err := parseBool(val)
		if err != nil {
			return err
		}
		c.Wrap = b
	case "show_title":
		b, err := parseBool(val)
		if err != nil {
			return err
		}
		c.ShowTitle = b
	case "title":
		c.Title = unquote(val)
	case "title_underline":
		b, err := parseBool(val)
		if err != nil {
			return err
		}
		c.TitleUnderline = b
	case "bars":
		b, err := parseBool(val)
		if err != nil {
			return err
		}
		c.Bars = b
	case "bar_width":
		n, err := parseInt(val)
		if err != nil {
			return err
		}
		c.BarWidth = n
	case "unicode":
		b, err := parseBool(val)
		if err != nil {
			return err
		}
		c.Unicode = b
	case "width":
		n, err := parseInt(val)
		if err != nil {
			return err
		}
		c.Width = n
	case "temp_unit", "temperature_unit":
		c.TempUnit = strings.ToLower(str())
	case "uptime_format":
		c.UptimeFormat = strings.ToLower(str())
	case "users_max":
		n, err := parseInt(val)
		if err != nil {
			return err
		}
		c.UsersMax = n
	default:
		return fmt.Errorf("unknown key %q in [general]", key)
	}
	return nil
}

func (c *Config) setModules(key, val string) error {
	switch key {
	case "structure":
		ids := splitList(val)
		if len(ids) == 1 && !strings.Contains(val, ",") {
			ids = strings.Fields(val)
		}
		c.Structure = ids
	case "preset":
		if err := c.ApplyPreset(unquote(val)); err != nil {
			return err
		}
	default:
		return fmt.Errorf("unknown key %q in [modules]", key)
	}
	return nil
}

func (c *Config) setDisk(key, val string) error {
	switch key {
	case "folders", "mounts":
		var folders []string
		for _, f := range splitList(val) {
			if f = expand(strings.TrimSpace(f)); f != "" {
				folders = append(folders, f)
			}
		}
		c.DiskFolders = folders
	case "all":
		b, err := parseBool(val)
		if err != nil {
			return err
		}
		c.DiskAll = b
	default:
		return fmt.Errorf("unknown key %q in [disk]", key)
	}
	return nil
}

func (c *Config) setNetwork(key, val string) error {
	switch key {
	case "public_ip":
		b, err := parseBool(val)
		if err != nil {
			return err
		}
		c.PublicIP = b
	default:
		return fmt.Errorf("unknown key %q in [network]", key)
	}
	return nil
}

func (c *Config) setCPU(key, val string) error {
	switch key {
	case "usage":
		b, err := parseBool(val)
		if err != nil {
			return err
		}
		c.CPUUsage = b
	default:
		return fmt.Errorf("unknown key %q in [cpu]", key)
	}
	return nil
}

func (c *Config) setGit(key, val string) error {
	switch key {
	case "enabled":
		b, err := parseBool(val)
		if err != nil {
			return err
		}
		c.Git = b
	case "dirty":
		b, err := parseBool(val)
		if err != nil {
			return err
		}
		c.GitDirty = b
	default:
		return fmt.Errorf("unknown key %q in [git]", key)
	}
	return nil
}

// ApplyPreset replaces the structure with a named preset.
func (c *Config) ApplyPreset(name string) error {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "", "default":
		c.Structure = field.DefaultStructure()
	case "minimal":
		c.Structure = []string{"title", "os", "kernel", "uptime", "shell", "cpu", "memory"}
	case "server":
		c.Structure = []string{
			"title", "os", "host", "kernel", "uptime", "packages", "loadavg",
			"processes", "memory", "swap", "disk", "local_ip", "init", "session",
			"container", "vm",
		}
	case "gaming":
		c.Structure = []string{
			"title", "os", "host", "kernel", "uptime", "cpu", "gpu", "memory",
			"disk", "resolution", "de", "wm", "battery", "temperature",
		}
	case "dev":
		c.Structure = []string{
			"title", "os", "kernel", "shell", "terminal", "de", "wm", "cpu",
			"memory", "disk", "git", "locale", "local_ip",
		}
		c.Git = true
	case "full":
		c.Structure = field.AllIDs()
		c.CPUUsage = true
		c.Git = true
		c.DiskAll = true
	default:
		return fmt.Errorf("unknown preset %q (choose one of: %s)", name, strings.Join(PresetNames(), ", "))
	}
	return nil
}

// PresetNames lists presets for help text.
func PresetNames() []string {
	names := []string{"default", "dev", "full", "gaming", "minimal", "server"}
	sort.Strings(names)
	return names
}

// Validate checks values and module ids.
func (c *Config) Validate() error {
	switch c.LogoPosition {
	case "left", "right", "top", "none":
	default:
		return fmt.Errorf("logo_position must be left, right, top or none")
	}
	switch c.Color {
	case "auto", "always", "never":
	default:
		return fmt.Errorf("color must be auto, always or never")
	}
	switch strings.ToLower(c.TempUnit) {
	case "c", "f", "k", "celsius", "fahrenheit", "kelvin":
	default:
		return fmt.Errorf("temp_unit must be c, f or k")
	}
	switch c.UptimeFormat {
	case "human", "short", "seconds":
	default:
		return fmt.Errorf("uptime_format must be human, short or seconds")
	}
	if c.LogoPadding < 0 || c.LogoPadding > 40 {
		return fmt.Errorf("logo_padding must be between 0 and 40")
	}
	if c.KeyWidth < 0 || c.KeyWidth > 60 {
		return fmt.Errorf("key_width must be between 0 and 60")
	}
	if c.BarWidth < 4 || c.BarWidth > 60 {
		return fmt.Errorf("bar_width must be between 4 and 60")
	}
	if c.UsersMax < 0 || c.UsersMax > 50 {
		return fmt.Errorf("users_max must be between 0 and 50")
	}
	if c.Width < 0 || c.Width > 1000 {
		return fmt.Errorf("width must be between 0 and 1000")
	}
	for _, c := range []struct{ name, value string }{
		{"accent", c.Accent},
		{"key_color", c.KeyColor},
		{"value_color", c.ValueColor},
		{"title_color", c.TitleColor},
		{"logo_color", c.LogoColor},
	} {
		if c.value == "" || strings.EqualFold(c.value, "auto") {
			continue
		}
		if _, err := style.Parse(c.value); err != nil {
			return fmt.Errorf("%s: %w", c.name, err)
		}
	}
	if len(c.Structure) == 0 {
		return fmt.Errorf("structure is empty")
	}
	for _, id := range c.Structure {
		if field.Lookup(id) == nil {
			if s := field.Suggest(id); s != "" {
				return fmt.Errorf("unknown module %q in structure (did you mean %q?)", id, s)
			}
			return fmt.Errorf("unknown module %q in structure", id)
		}
	}
	return nil
}

// Render returns the effective configuration as INI (used by --print-config).
func (c Config) Render() string {
	var b strings.Builder
	b.WriteString("[general]\n")
	writeStr := func(k, v string, quote bool) {
		b.WriteString(k + " = ")
		if quote {
			b.WriteString(strconv.Quote(v))
		} else {
			b.WriteString(v)
		}
		b.WriteString("\n")
	}
	writeStr("logo", c.Logo, needQuote(c.Logo))
	writeStr("logo_position", c.LogoPosition, false)
	fmt.Fprintf(&b, "logo_padding = %d\n", c.LogoPadding)
	writeStr("logo_color", c.LogoColor, needQuote(c.LogoColor))
	writeStr("color", c.Color, false)
	writeStr("accent", c.Accent, needQuote(c.Accent))
	writeStr("key_color", c.KeyColor, needQuote(c.KeyColor))
	writeStr("value_color", c.ValueColor, needQuote(c.ValueColor))
	writeStr("title_color", c.TitleColor, needQuote(c.TitleColor))
	writeStr("separator", c.Separator, true)
	fmt.Fprintf(&b, "key_width = %d\n", c.KeyWidth)
	fmt.Fprintf(&b, "wrap = %t\n", c.Wrap)
	fmt.Fprintf(&b, "show_title = %t\n", c.ShowTitle)
	writeStr("title", c.Title, needQuote(c.Title))
	fmt.Fprintf(&b, "title_underline = %t\n", c.TitleUnderline)
	fmt.Fprintf(&b, "bars = %t\n", c.Bars)
	fmt.Fprintf(&b, "bar_width = %d\n", c.BarWidth)
	fmt.Fprintf(&b, "unicode = %t\n", c.Unicode)
	fmt.Fprintf(&b, "width = %d\n", c.Width)
	writeStr("temp_unit", c.TempUnit, false)
	writeStr("uptime_format", c.UptimeFormat, false)
	fmt.Fprintf(&b, "users_max = %d\n", c.UsersMax)

	b.WriteString("\n[modules]\nstructure = ")
	for i, id := range c.Structure {
		if i > 0 {
			b.WriteString(", ")
		}
		b.WriteString(id)
	}
	b.WriteString("\n")
	b.WriteString("\n[disk]\nfolders = ")
	for i, f := range c.DiskFolders {
		if i > 0 {
			b.WriteString(", ")
		}
		b.WriteString(quoteItem(f))
	}
	b.WriteString("\n")
	fmt.Fprintf(&b, "all = %t\n", c.DiskAll)
	fmt.Fprintf(&b, "\n[network]\npublic_ip = %t\n", c.PublicIP)
	fmt.Fprintf(&b, "\n[cpu]\nusage = %t\n", c.CPUUsage)
	fmt.Fprintf(&b, "\n[git]\nenabled = %t\ndirty = %t\n", c.Git, c.GitDirty)
	return b.String()
}

// Generate returns the annotated starter configuration.
func Generate() string {
	var b strings.Builder
	b.WriteString("# Devill's InfoFetch configuration\n")
	b.WriteString("# Docs: https://github.com/DevillNotDevil/infofetch/blob/main/docs/CONFIGURATION.md\n")
	b.WriteString("# Every key below is optional; delete a line to use the built-in default.\n\n")
	b.WriteString("# Logo: auto, none, small, a distro name, or a path to a text file.\n")
	b.WriteString("# logo_position: left, right, top or none.\n")
	b.WriteString("# color: auto (only on a TTY), always or never. NO_COLOR is respected.\n")
	b.WriteString("# accent: auto takes the distro colour; otherwise #rrggbb or a name.\n")
	b.WriteString("# separator is printed between the key and the value.\n")
	b.WriteString("# key_width = 0 aligns keys automatically. width = 0 uses the terminal.\n")
	b.WriteString("# temp_unit: c, f or k. uptime_format: human, short or seconds.\n\n")
	c := Default()
	b.WriteString(c.Render())
	b.WriteString("\n# Presets for [modules]: default, minimal, server, gaming, dev, full.\n")
	b.WriteString("# Add more modules with --add, or set structure = title, os, host, ...\n")
	b.WriteString("# CPU usage sampling and public IP lookup are opt-in for speed/privacy.\n")
	return b.String()
}

func splitList(s string) []string {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	var out []string
	var cur strings.Builder
	var quote rune
	for _, r := range s {
		switch {
		case quote != 0:
			if r == quote {
				quote = 0
			} else {
				cur.WriteRune(r)
			}
		case r == '"' || r == '\'':
			quote = r
		case r == ',' || r == ';':
			if v := strings.TrimSpace(cur.String()); v != "" {
				out = append(out, v)
			}
			cur.Reset()
		default:
			cur.WriteRune(r)
		}
	}
	if v := strings.TrimSpace(cur.String()); v != "" {
		out = append(out, v)
	}
	return out
}

func parseBool(s string) (bool, error) {
	switch strings.ToLower(strings.TrimSpace(unquote(s))) {
	case "1", "true", "yes", "on", "enabled":
		return true, nil
	case "0", "false", "no", "off", "disabled":
		return false, nil
	}
	return false, fmt.Errorf("expected true/false, got %q", strings.TrimSpace(s))
}

func parseInt(s string) (int, error) {
	n, err := strconv.Atoi(strings.TrimSpace(unquote(s)))
	if err != nil {
		return 0, fmt.Errorf("expected a number, got %q", strings.TrimSpace(s))
	}
	return n, nil
}

func unquote(s string) string {
	s = strings.TrimSpace(s)
	if len(s) >= 2 && ((s[0] == '"' && s[len(s)-1] == '"') || (s[0] == '\'' && s[len(s)-1] == '\'')) {
		if s[0] == '"' {
			if v, err := strconv.Unquote(s); err == nil {
				return v
			}
		}
		return s[1 : len(s)-1]
	}
	return s
}

func expand(s string) string { return os.ExpandEnv(s) }

func needQuote(s string) bool {
	return s == "" || strings.TrimSpace(s) != s || strings.ContainsAny(s, "#;\"\n\t")
}

func quoteItem(s string) string {
	if needQuote(s) || strings.ContainsAny(s, ", ") {
		return strconv.Quote(s)
	}
	return s
}
