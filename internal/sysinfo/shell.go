// SPDX-License-Identifier: GPL-3.0-only
// Copyright (C) 2026 Devill

package sysinfo

import (
	"os"
	"strings"
	"time"
)

var shellNames = map[string]bool{
	"bash": true, "zsh": true, "fish": true, "dash": true, "sh": true,
	"ksh": true, "ksh93": true, "mksh": true, "oksh": true, "pdksh": true,
	"tcsh": true, "csh": true, "nu": true, "nushell": true, "elvish": true,
	"xonsh": true, "ion": true, "oil": true, "osh": true, "ysh": true,
	"ash": true, "hush": true, "rc": true, "es": true, "pwsh": true,
}

func detectShell(i *Info) bool {
	name, path := "", ""

	for _, pid := range processAncestors() {
		if pid == os.Getpid() {
			continue
		}
		comm := baseName(procComm(pid))
		if shellNames[comm] {
			name, path = comm, procExe(pid)
			break
		}
	}
	if name == "" {
		path = os.Getenv("SHELL")
		name = baseName(path)
	}
	if name == "" {
		return false
	}
	if name == "busybox" {
		name = "busybox sh"
	}

	version := shellEnvVersion(name)
	if version == "" && path != "" {
		out, _ := run(350*time.Millisecond, path, "--version")
		version = parseVersion(out)
	}
	i.Shell = Shell{Name: name, Path: path, Version: version}
	return true
}

func shellEnvVersion(name string) string {
	switch name {
	case "bash":
		return parseVersion(os.Getenv("BASH_VERSION"))
	case "zsh":
		return parseVersion(os.Getenv("ZSH_VERSION"))
	case "ksh", "ksh93", "mksh", "oksh":
		return parseVersion(os.Getenv("KSH_VERSION"))
	case "fish":
		if v := os.Getenv("FISH_VERSION"); v != "" {
			return parseVersion(v)
		}
		if v := os.Getenv("version"); v != "" {
			return parseVersion(v)
		}
	case "nu", "nushell":
		if v := os.Getenv("NU_VERSION"); v != "" {
			return parseVersion(v)
		}
	}
	return ""
}

var terminalProcs = map[string]string{
	"kitty":                 "kitty",
	"alacritty":             "Alacritty",
	"wezterm":               "WezTerm",
	"wezterm-gui":           "WezTerm",
	"foot":                  "foot",
	"footclient":            "foot",
	"konsole":               "Konsole",
	"gnome-terminal":        "GNOME Terminal",
	"gnome-terminal-server": "GNOME Terminal",
	"xfce4-terminal":        "Xfce Terminal",
	"lxterminal":            "LXTerminal",
	"terminator":            "Terminator",
	"tilix":                 "Tilix",
	"urxvt":                 "rxvt-unicode",
	"rxvt":                  "rxvt",
	"st":                    "st",
	"xterm":                 "xterm",
	"contour":               "Contour",
	"ghostty":               "Ghostty",
	"warp":                  "Warp",
	"warp-terminal":         "Warp",
	"hyper":                 "Hyper",
	"tabby":                 "Tabby",
	"terminology":           "Terminology",
	"qterminal":             "QTerminal",
	"deepin-terminal":       "Deepin Terminal",
	"sakura":                "Sakura",
	"guake":                 "Guake",
	"yakuake":               "Yakuake",
	"eterm":                 "Eterm",
	"roxterm":               "ROXTerm",
}

func detectTerminal(i *Info) bool {
	name, version := "", ""

	// Environment first: it survives terminal wrappers.
	if prog := os.Getenv("TERM_PROGRAM"); prog != "" {
		switch strings.ToLower(prog) {
		case "apple_terminal":
			name, version = "Apple Terminal", os.Getenv("TERM_PROGRAM_VERSION")
		case "iterm.app":
			name, version = "iTerm2", os.Getenv("TERM_PROGRAM_VERSION")
		case "vscode":
			name, version = "VS Code", os.Getenv("TERM_PROGRAM_VERSION")
		case "wezterm":
			name, version = "WezTerm", firstNonEmpty(os.Getenv("WEZTERM_VERSION"), os.Getenv("TERM_PROGRAM_VERSION"))
		case "ghostty":
			name, version = "Ghostty", os.Getenv("TERM_PROGRAM_VERSION")
		case "hyper":
			name, version = "Hyper", os.Getenv("TERM_PROGRAM_VERSION")
		case "tabby":
			name, version = "Tabby", os.Getenv("TERM_PROGRAM_VERSION")
		case "warpterminal":
			name, version = "Warp", os.Getenv("TERM_PROGRAM_VERSION")
		case "rio":
			name, version = "Rio", os.Getenv("TERM_PROGRAM_VERSION")
		default:
			name, version = prog, os.Getenv("TERM_PROGRAM_VERSION")
		}
	}
	switch {
	case name == "" && os.Getenv("KITTY_WINDOW_ID") != "":
		name = "kitty"
	case name == "" && os.Getenv("WEZTERM_PANE") != "":
		name = "WezTerm"
	case name == "" && os.Getenv("WT_SESSION") != "":
		name = "Windows Terminal"
	case name == "" && os.Getenv("ALACRITTY_WINDOW_ID") != "":
		name = "Alacritty"
	case name == "" && os.Getenv("TERMUX_VERSION") != "":
		name = "Termux"
	case name == "" && os.Getenv("KONSOLE_VERSION") != "":
		name, version = "Konsole", os.Getenv("KONSOLE_VERSION")
	case name == "" && os.Getenv("VTE_VERSION") != "":
		name = "VTE"
	}

	if name == "" {
		for _, pid := range processAncestors() {
			comm := baseName(procComm(pid))
			if pretty, ok := terminalProcs[comm]; ok {
				name = pretty
				break
			}
		}
	}

	mux := ""
	if os.Getenv("TMUX") != "" {
		mux = "tmux"
		if out, err := run(250*time.Millisecond, "tmux", "-V"); err == nil {
			if v := parseVersion(out); v != "" {
				mux = "tmux " + v
			}
		}
	} else if os.Getenv("STY") != "" {
		mux = "screen"
	}

	if version == "" && name != "" {
		version = terminalVersion(name)
	}
	depth := colorDepthName()
	i.Terminal = Terminal{
		Name:        name,
		Version:     version,
		ColorDepth:  depth,
		Term:        os.Getenv("TERM"),
		Multiplexer: mux,
	}
	return name != "" || i.Terminal.Term != ""
}

func terminalVersion(name string) string {
	type cmd struct {
		bin  string
		args []string
	}
	cmds := map[string]cmd{
		"kitty":          {"kitty", []string{"--version"}},
		"Alacritty":      {"alacritty", []string{"--version"}},
		"WezTerm":        {"wezterm", []string{"--version"}},
		"foot":           {"foot", []string{"--version"}},
		"Konsole":        {"konsole", []string{"--version"}},
		"GNOME Terminal": {"gnome-terminal", []string{"--version"}},
		"Xfce Terminal":  {"xfce4-terminal", []string{"--version"}},
		"Ghostty":        {"ghostty", []string{"--version"}},
		"rxvt-unicode":   {"urxvt", []string{"-version"}},
	}
	c, ok := cmds[name]
	if !ok {
		return ""
	}
	out, err := run(350*time.Millisecond, c.bin, c.args...)
	if err != nil {
		return ""
	}
	return parseVersion(out)
}

func colorDepthName() string {
	ct := strings.ToLower(os.Getenv("COLORTERM"))
	termName := strings.ToLower(os.Getenv("TERM"))
	switch {
	case strings.Contains(ct, "truecolor") || strings.Contains(ct, "24bit"):
		return "24-bit"
	case strings.Contains(termName, "256color"):
		return "256"
	case termName == "" || termName == "dumb":
		return "none"
	default:
		return "16"
	}
}
