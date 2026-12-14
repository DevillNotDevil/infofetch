// SPDX-License-Identifier: GPL-3.0-only
// Copyright (C) 2026 Devill

package sysinfo

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

// parseINI parses a small INI-like file into sections -> keys -> values.
func parseINI(data string) map[string]map[string]string {
	out := map[string]map[string]string{}
	section := ""
	for _, line := range strings.Split(data, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, ";") {
			continue
		}
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			section = strings.TrimSpace(line[1 : len(line)-1])
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		k, v = strings.TrimSpace(k), trimQuotes(strings.TrimSpace(v))
		if section == "" {
			if out[""] == nil {
				out[""] = map[string]string{}
			}
			out[""][k] = v
			continue
		}
		if out[section] == nil {
			out[section] = map[string]string{}
		}
		out[section][k] = v
	}
	return out
}

func iniValue(ini map[string]map[string]string, section, key string) string {
	if s, ok := ini[section]; ok {
		return strings.TrimSpace(s[key])
	}
	return ""
}

// parseColonVars parses Xresources-style "Key: value" lines.
func parseColonVars(data string) map[string]string {
	out := map[string]string{}
	for _, line := range strings.Split(data, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "!") || strings.HasPrefix(line, "#") {
			continue
		}
		k, v, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		out[strings.TrimSpace(k)] = strings.TrimSpace(v)
	}
	return out
}

func detectDesktop(i *Info) bool {
	comms := scanComms()
	de, deVersion := detectDE(i, comms)
	wm, wmVersion := detectWM(comms, de, deVersion)
	sessionType := detectSessionType()
	session := firstNonEmpty(
		os.Getenv("XDG_SESSION_DESKTOP"),
		os.Getenv("DESKTOP_SESSION"),
		os.Getenv("XDG_CURRENT_DESKTOP"),
	)

	i.Desktop.DE = de
	i.Desktop.DEVersion = deVersion
	i.Desktop.WM = wm
	i.Desktop.WMVersion = wmVersion
	i.Desktop.SessionType = sessionType
	i.Desktop.Session = session
	return de != "" || wm != "" || sessionType != ""
}

func detectSessionType() string {
	st := strings.ToLower(os.Getenv("XDG_SESSION_TYPE"))
	switch st {
	case "wayland", "x11", "tty", "mir":
		return st
	}
	if os.Getenv("WAYLAND_DISPLAY") != "" {
		return "wayland"
	}
	if os.Getenv("DISPLAY") != "" {
		return "x11"
	}
	if tty := ttyName(); tty != "" {
		return "tty"
	}
	return ""
}

func ttyName() string {
	link, err := os.Readlink("/proc/self/fd/0")
	if err != nil {
		return ""
	}
	if strings.HasPrefix(link, "/dev/pts/") || strings.HasPrefix(link, "/dev/tty") {
		return link
	}
	return ""
}

func deName(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "gnome", "gnome-shell", "gnome-classic", "gnome-xorg", "gnome-wayland":
		return "GNOME"
	case "kde", "plasma", "kde-plasma", "plasmawayland":
		return "KDE Plasma"
	case "xfce", "xfce4":
		return "Xfce"
	case "cinnamon", "x-cinnamon":
		return "Cinnamon"
	case "mate":
		return "MATE"
	case "lxqt":
		return "LXQt"
	case "lxde":
		return "LXDE"
	case "budgie", "budgie-desktop":
		return "Budgie"
	case "pantheon":
		return "Pantheon"
	case "deepin", "dde":
		return "Deepin"
	case "cosmic":
		return "COSMIC"
	case "unity":
		return "Unity"
	case "enlightenment":
		return "Enlightenment"
	case "sway", "hyprland", "i3", "bspwm", "openbox", "fluxbox", "river":
		return "" // window managers, reported by the WM module
	}
	return ""
}

func detectDE(i *Info, comms map[string]bool) (string, string) {
	// Environment variables are authoritative; desktop names are often
	// colon-separated vendor:environment pairs.
	for _, key := range []string{"XDG_CURRENT_DESKTOP", "XDG_SESSION_DESKTOP", "DESKTOP_SESSION", "GDMSESSION"} {
		for _, part := range strings.FieldsFunc(os.Getenv(key), func(r rune) bool {
			return r == ':' || r == ';' || r == ','
		}) {
			if name := deName(part); name != "" {
				return name, deVersion(name)
			}
		}
	}

	fallbacks := []struct {
		comm string
		name string
	}{
		{"gnome-shell", "GNOME"},
		{"plasmashell", "KDE Plasma"},
		{"xfce4-session", "Xfce"},
		{"cinnamon", "Cinnamon"},
		{"mate-session", "MATE"},
		{"lxqt-session", "LXQt"},
		{"lxsession", "LXDE"},
		{"budgie-desktop", "Budgie"},
		{"cosmic-session", "COSMIC"},
		{"deepin-session", "Deepin"},
	}
	for _, f := range fallbacks {
		if comms[f.comm] {
			return f.name, deVersion(f.name)
		}
	}
	return "", ""
}

func deVersion(name string) string {
	type cmd struct {
		bin  string
		args []string
	}
	var c cmd
	switch name {
	case "GNOME":
		c = cmd{"gnome-shell", []string{"--version"}}
	case "KDE Plasma":
		c = cmd{"plasmashell", []string{"--version"}}
	case "Xfce":
		c = cmd{"xfce4-session", []string{"--version"}}
	case "Cinnamon":
		c = cmd{"cinnamon", []string{"--version"}}
	case "MATE":
		c = cmd{"mate-session", []string{"--version"}}
	case "Budgie":
		c = cmd{"budgie-desktop", []string{"--version"}}
	default:
		return ""
	}
	out, err := run(300*time.Millisecond, c.bin, c.args...)
	if err != nil {
		return ""
	}
	return parseVersion(firstLine(out))
}

type wmProbe struct {
	comm string
	name string
	bin  string
	args []string
}

var wmProbes = []wmProbe{
	{"hyprland", "Hyprland", "hyprctl", []string{"version"}},
	{"sway", "Sway", "sway", []string{"--version"}},
	{"niri", "niri", "niri", []string{"--version"}},
	{"labwc", "labwc", "labwc", []string{"--version"}},
	{"wayfire", "Wayfire", "wayfire", []string{"--version"}},
	{"river", "river", "river", []string{"-version"}},
	{"i3", "i3", "i3", []string{"--version"}},
	{"bspwm", "bspwm", "bspwm", []string{"-v"}},
	{"xmonad", "XMonad", "xmonad", []string{"--version"}},
	{"dwm", "dwm", "dwm", []string{"-v"}},
	{"awesome", "Awesome", "awesome", []string{"--version"}},
	{"qtile", "Qtile", "qtile", []string{"--version"}},
	{"herbstluftwm", "herbstluftwm", "herbstluftwm", []string{"--version"}},
	{"openbox", "Openbox", "openbox", []string{"--version"}},
	{"fluxbox", "Fluxbox", "fluxbox", []string{"-version"}},
	{"icewm", "IceWM", "icewm", []string{"--version"}},
	{"jwm", "JWM", "jwm", []string{"-v"}},
	{"pekwm", "pekwm", "pekwm", []string{"--version"}},
	{"berry", "berry", "berry", []string{"-v"}},
	{"cage", "Cage", "cage", []string{"--version"}},
	{"gnome-shell", "Mutter", "", nil},
	{"kwin_wayland", "KWin", "kwin_wayland", []string{"--version"}},
	{"kwin_x11", "KWin", "kwin_x11", []string{"--version"}},
	{"mutter", "Mutter", "", nil},
	{"marco", "Marco", "", nil},
	{"xfwm4", "Xfwm4", "", nil},
	{"muffin", "Muffin", "", nil},
	{"cinnamon", "Muffin", "", nil},
	{"compiz", "Compiz", "compiz", []string{"--version"}},
	{"plasmashell", "KWin", "", nil},
}

func detectWM(comms map[string]bool, de, deVersion string) (string, string) {
	for _, probe := range wmProbes {
		if !comms[probe.comm] {
			continue
		}
		if probe.bin == "" {
			return probe.name, deVersion
		}
		out, err := run(300*time.Millisecond, probe.bin, probe.args...)
		if err != nil {
			return probe.name, ""
		}
		return probe.name, parseVersion(out)
	}
	switch de {
	case "GNOME", "Budgie":
		return "Mutter", deVersion
	case "KDE Plasma":
		return "KWin", deVersion
	case "Xfce":
		return "Xfwm4", ""
	case "MATE":
		return "Marco", ""
	case "Cinnamon":
		return "Muffin", ""
	}
	return "", ""
}

type hyprMonitor struct {
	Name        string  `json:"name"`
	Width       int     `json:"width"`
	Height      int     `json:"height"`
	RefreshRate float64 `json:"refreshRate"`
	Focused     bool    `json:"focused"`
}

var xrandrModeRE = regexp.MustCompile(`^\s+(\d+)x(\d+)\s+([\d.]+)\*`)

func detectDisplays(i *Info) bool {
	connectors, _ := filepath.Glob("/sys/class/drm/card[0-9]*-*")
	sort.Strings(connectors)
	var displays []Display
	seen := map[string]bool{}

	for _, dir := range connectors {
		base := filepath.Base(dir)
		if strings.Contains(base, "Writeback") {
			continue
		}
		if strings.TrimSpace(readText(filepath.Join(dir, "status"))) != "connected" {
			continue
		}
		modes := strings.Fields(readText(filepath.Join(dir, "modes")))
		if len(modes) == 0 {
			continue
		}
		name := base
		if _, rest, ok := strings.Cut(base, "-"); ok {
			name = rest
		}
		if seen[name] {
			continue
		}
		seen[name] = true
		displays = append(displays, Display{Name: name, Resolution: modes[0]})
	}
	if len(displays) == 0 {
		return false
	}

	// Refresh rates live outside DRM; ask the compositor when we can.
	if out, err := run(400*time.Millisecond, "xrandr", "--current"); err == nil {
		var current Display
		for _, line := range strings.Split(out, "\n") {
			if strings.Contains(line, " connected") && !strings.HasPrefix(strings.TrimSpace(line), " ") {
				fields := strings.Fields(line)
				if len(fields) > 0 {
					current = Display{Name: fields[0]}
				}
				continue
			}
			if m := xrandrModeRE.FindStringSubmatch(line); len(m) == 4 {
				rate, _ := strconv.ParseFloat(m[3], 64)
				for idx := range displays {
					if displays[idx].Name == current.Name && displays[idx].Resolution == m[1]+"x"+m[2] {
						displays[idx].Refresh = rate
					}
				}
			}
		}
	}

	if os.Getenv("HYPRLAND_INSTANCE_SIGNATURE") != "" {
		if out, err := run(500*time.Millisecond, "hyprctl", "monitors", "-j"); err == nil {
			var monitors []hyprMonitor
			if json.Unmarshal([]byte(out), &monitors) == nil {
				for _, m := range monitors {
					res := strconv.Itoa(m.Width) + "x" + strconv.Itoa(m.Height)
					for idx := range displays {
						if displays[idx].Name == m.Name || displays[idx].Resolution == res {
							displays[idx].Refresh = m.RefreshRate
						}
					}
				}
			}
		}
	}

	i.Desktop.Displays = displays
	return true
}

func detectThemes(i *Info) bool {
	de := strings.ToLower(i.Desktop.DE)
	gtk := map[string]string{}
	for _, p := range []string{
		homePath(".config/gtk-4.0/settings.ini"),
		homePath(".config/gtk-3.0/settings.ini"),
		homePath(".config/gtk-2.0/settings.ini"),
		homePath(".gtkrc-2.0"),
	} {
		if data := readText(p); data != "" {
			ini := parseINI(data)
			for _, section := range []string{"Settings", ""} {
				for k, v := range ini[section] {
					if gtk[k] == "" && v != "" {
						gtk[k] = v
					}
				}
			}
		}
	}

	kde := map[string]string{}
	for _, p := range []string{homePath(".config/kdeglobals"), "/etc/xdg/kdeglobals"} {
		ini := parseINI(readText(p))
		for section, keys := range ini {
			for k, v := range keys {
				key := section + "/" + k
				if kde[key] == "" {
					kde[key] = v
				}
			}
		}
	}
	kcminput := parseINI(readText(homePath(".config/kcminputrc")))
	kwin := parseINI(readText(homePath(".config/kwinrc")))
	plasma := parseINI(readText(homePath(".config/plasmarc")))

	theme := firstNonEmpty(os.Getenv("GTK_THEME"), gtk["gtk-theme-name"])
	icons := gtk["gtk-icon-theme-name"]
	cursor := gtk["gtk-cursor-theme-name"]
	font := gtk["gtk-font-name"]

	if strings.HasPrefix(de, "kde") {
		theme = firstNonEmpty(iniValue(plasma, "Theme", "name"), kde["General/ColorScheme"], theme)
		icons = firstNonEmpty(kde["Icons/Theme"], icons)
		cursor = firstNonEmpty(iniValue(kcminput, "Mouse", "cursorTheme"), cursor)
		font = firstNonEmpty(kde["General/font"], font)
	}

	// Xresources is still where many X11 users keep their cursor.
	xres := parseColonVars(readText(homePath(".Xresources")))
	cursor = firstNonEmpty(cursor, xres["Xcursor.theme"])

	if have("gsettings") && os.Getenv("DBUS_SESSION_BUS_ADDRESS") != "" {
		get := func(schema, key string) string {
			out, err := run(250*time.Millisecond, "gsettings", "get", schema, key)
			if err != nil {
				return ""
			}
			value := strings.TrimSpace(trimQuotes(out))
			lower := strings.ToLower(value)
			if strings.Contains(lower, "no schemas") || strings.Contains(lower, "not found") ||
				strings.Contains(lower, "no such") {
				return ""
			}
			return value
		}
		if theme == "" {
			theme = get("org.gnome.desktop.interface", "gtk-theme")
		}
		if icons == "" {
			icons = get("org.gnome.desktop.interface", "icon-theme")
		}
		if cursor == "" {
			cursor = get("org.gnome.desktop.interface", "cursor-theme")
		}
		if font == "" {
			font = get("org.gnome.desktop.interface", "font-name")
		}
	}

	wmTheme := firstNonEmpty(
		iniValue(kwin, "org.kde.kdecoration2", "theme"),
	)
	if wmTheme == "" && have("gsettings") && os.Getenv("DBUS_SESSION_BUS_ADDRESS") != "" {
		if out, err := run(250*time.Millisecond, "gsettings", "get", "org.gnome.desktop.wm.preferences", "theme"); err == nil {
			wmTheme = strings.TrimSpace(trimQuotes(out))
		}
	}

	i.Desktop.Theme = theme
	i.Desktop.Icons = icons
	i.Desktop.Cursor = cursor
	i.Desktop.Font = font
	i.Desktop.WMTheme = wmTheme
	return theme != "" || icons != "" || cursor != "" || font != "" || wmTheme != ""
}

func detectTerminalFont(i *Info) bool {
	tname := strings.ToLower(i.Terminal.Name)
	value := ""

	kittyConf := homePath(".config/kitty/kitty.conf")
	if dir := os.Getenv("KITTY_CONFIG_DIRECTORY"); dir != "" {
		kittyConf = filepath.Join(dir, "kitty.conf")
	}
	parseKitty := func() string {
		family, size := "", ""
		for _, line := range strings.Split(readText(kittyConf), "\n") {
			line = strings.TrimSpace(line)
			if line == "" || strings.HasPrefix(line, "#") {
				continue
			}
			key, val, ok := strings.Cut(line, " ")
			if !ok {
				continue
			}
			switch key {
			case "font_family":
				family = strings.TrimSpace(val)
			case "font_size":
				size = strings.TrimSpace(val)
			}
		}
		if family == "" {
			return ""
		}
		if size != "" {
			return family + " " + size
		}
		return family
	}

	switch {
	case strings.Contains(tname, "kitty"):
		value = parseKitty()
	case strings.Contains(tname, "alacritty"):
		value = alacrittyFont()
	case strings.Contains(tname, "foot"):
		value = footFont()
	case strings.Contains(tname, "wezterm"):
		value = weztermFont()
	}

	if value == "" && have("gsettings") && os.Getenv("DBUS_SESSION_BUS_ADDRESS") != "" {
		if out, err := run(250*time.Millisecond, "gsettings", "get", "org.gnome.desktop.interface", "monospace-font-name"); err == nil {
			value = strings.TrimSpace(trimQuotes(out))
		}
	}
	if value == "" {
		value = fontFromXresources()
	}
	i.Terminal.Font = value
	return value != ""
}

func alacrittyFont() string {
	for _, p := range []string{
		homePath(".config/alacritty/alacritty.toml"),
		homePath(".alacritty.toml"),
		homePath(".config/alacritty/alacritty.yml"),
		homePath(".alacritty.yml"),
	} {
		data := readText(p)
		if data == "" {
			continue
		}
		family, size := "", ""
		for _, line := range strings.Split(data, "\n") {
			line = strings.TrimSpace(line)
			if strings.HasPrefix(line, "family") {
				if _, v, ok := strings.Cut(line, "="); ok {
					family = trimQuotes(strings.TrimSpace(v))
				} else if _, v, ok := strings.Cut(line, ":"); ok {
					family = trimQuotes(strings.TrimSpace(v))
				}
			}
			if strings.HasPrefix(line, "size") && size == "" {
				if _, v, ok := strings.Cut(line, "="); ok {
					size = trimQuotes(strings.TrimSpace(v))
				} else if _, v, ok := strings.Cut(line, ":"); ok {
					size = trimQuotes(strings.TrimSpace(v))
				}
			}
		}
		if family != "" {
			if size != "" {
				return family + " " + size
			}
			return family
		}
	}
	return ""
}

func footFont() string {
	data := readText(homePath(".config/foot/foot.ini"))
	ini := parseINI(data)
	font := iniValue(ini, "main", "font")
	if font == "" {
		return ""
	}
	name, opts, _ := strings.Cut(font, ":")
	if size := regexp.MustCompile(`size=(\d+)`).FindStringSubmatch(opts); len(size) == 2 {
		return strings.TrimSpace(name) + " " + size[1]
	}
	return strings.TrimSpace(name)
}

var weztermFamilyRE = regexp.MustCompile(`family\s*=\s*["']([^"']+)["']`)

func weztermFont() string {
	for _, p := range []string{homePath(".config/wezterm/wezterm.lua"), homePath(".wezterm.lua")} {
		if m := weztermFamilyRE.FindStringSubmatch(readText(p)); len(m) == 2 {
			return m[1]
		}
	}
	return ""
}

func fontFromXresources() string {
	data := readText(homePath(".Xresources"))
	for _, line := range strings.Split(data, "\n") {
		line = strings.TrimSpace(line)
		for _, key := range []string{"URxvt.font:", "XTerm*faceName:", "Xft.font:"} {
			if strings.HasPrefix(line, key) {
				return strings.TrimSpace(strings.TrimPrefix(line, key))
			}
		}
	}
	return ""
}
