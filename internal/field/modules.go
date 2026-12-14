// SPDX-License-Identifier: GPL-3.0-only
// Copyright (C) 2026 Devill

package field

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/DevillNotDevil/infofetch/internal/sysinfo"
)

func modTitle(_ *sysinfo.Info, _ Options) []Field { return nil }

func modBreak(_ *sysinfo.Info, _ Options) []Field {
	return []Field{{Module: "break", Kind: Break}}
}

func one(kind Kind, module, key, value string, data map[string]any) []Field {
	return []Field{{Module: module, Key: key, Value: value, Data: data, Kind: kind}}
}

func modOS(i *sysinfo.Info, _ Options) []Field {
	value := strings.TrimSpace(i.OS.Pretty)
	if value == "" {
		return nil
	}
	arch := firstNonEmpty(i.OS.Arch, i.Kernel.Arch)
	var extras []string
	if i.OS.Codename != "" && !strings.Contains(strings.ToLower(value), strings.ToLower(i.OS.Codename)) {
		extras = append(extras, titleWords(i.OS.Codename))
	}
	if arch != "" {
		extras = append(extras, arch)
	}
	if len(extras) > 0 {
		value += " (" + strings.Join(extras, ", ") + ")"
	}
	data := map[string]any{
		"name":     i.OS.Name,
		"id":       i.OS.ID,
		"version":  firstNonEmpty(i.OS.VersionID, i.OS.Version),
		"codename": i.OS.Codename,
		"arch":     arch,
		"id_like":  i.OS.Like,
		"build_id": i.OS.BuildID,
		"home_url": i.OS.HomeURL,
	}
	return one(KV, "os", "OS", value, data)
}

func modHost(i *sysinfo.Info, _ Options) []Field {
	h := i.Host
	name := strings.TrimSpace(h.Model)
	if h.Vendor != "" && !containsFold(name, h.Vendor) {
		name = strings.TrimSpace(h.Vendor + " " + name)
	}
	if name == "" {
		return nil
	}
	if v := cleanVersion(h.Version); v != "" {
		name += " (" + v + ")"
	}
	if h.Chassis != "" && !strings.EqualFold(h.Chassis, "Unknown") &&
		!strings.EqualFold(h.Chassis, "Other") && !strings.EqualFold(h.Chassis, "Default string") {
		name += " · " + h.Chassis
	}
	return one(KV, "host", "Host", name, map[string]any{
		"vendor": h.Vendor, "model": h.Model, "version": h.Version,
		"chassis": h.Chassis, "family": h.Family,
	})
}

func modBoard(i *sysinfo.Info, _ Options) []Field {
	b := i.Board
	if b.Name == "" && b.Vendor == "" {
		return nil
	}
	value := b.Name
	if b.Vendor != "" && !containsFold(value, b.Vendor) {
		value = strings.TrimSpace(b.Vendor + " " + value)
	}
	if v := cleanVersion(b.Version); v != "" {
		value += " (" + v + ")"
	}
	return one(KV, "board", "Board", strings.TrimSpace(value), map[string]any{
		"vendor": b.Vendor, "name": b.Name, "version": b.Version,
	})
}

func modBIOS(i *sysinfo.Info, _ Options) []Field {
	b := i.BIOS
	if b.Vendor == "" && b.Version == "" {
		return nil
	}
	value := strings.TrimSpace(b.Vendor + " " + cleanVersion(b.Version))
	if b.Date != "" {
		value += " (" + b.Date + ")"
	}
	return one(KV, "bios", "BIOS", strings.TrimSpace(value), map[string]any{
		"vendor": b.Vendor, "version": b.Version, "date": b.Date,
	})
}

func modKernel(i *sysinfo.Info, _ Options) []Field {
	k := i.Kernel
	if k.Release == "" {
		return nil
	}
	value := k.Release
	if k.Arch != "" {
		value += " (" + k.Arch + ")"
	}
	return one(KV, "kernel", "Kernel", value, map[string]any{
		"release": k.Release, "version": k.Version, "arch": k.Arch,
	})
}

func modUptime(i *sysinfo.Info, opts Options) []Field {
	if i.UptimeSeconds <= 0 {
		return nil
	}
	return one(KV, "uptime", "Uptime", formatUptime(i.UptimeSeconds, opts.UptimeFormat), map[string]any{
		"seconds": i.UptimeSeconds,
	})
}

func modBoot(i *sysinfo.Info, _ Options) []Field {
	if i.BootTime.IsZero() {
		return nil
	}
	return one(KV, "boot", "Boot", i.BootTime.Format("Mon 02 Jan 2006 15:04"), map[string]any{
		"unix": i.BootTime.Unix(),
	})
}

func modPackages(i *sysinfo.Info, _ Options) []Field {
	if len(i.Packages) == 0 {
		return nil
	}
	var parts []string
	var data []map[string]any
	for _, p := range i.Packages {
		parts = append(parts, fmt.Sprintf("%s (%s)", formatCount(p.Count), p.Manager))
		data = append(data, map[string]any{"manager": p.Manager, "count": p.Count})
	}
	return one(KV, "packages", "Packages", strings.Join(parts, ", "), map[string]any{"managers": data})
}

func modShell(i *sysinfo.Info, _ Options) []Field {
	s := i.Shell
	if s.Name == "" {
		return nil
	}
	value := strings.TrimSpace(s.Name + " " + s.Version)
	return one(KV, "shell", "Shell", value, map[string]any{
		"name": s.Name, "version": s.Version, "path": s.Path,
	})
}

func modTerminal(i *sysinfo.Info, _ Options) []Field {
	t := i.Terminal
	name := t.Name
	if name == "" {
		name = t.Term
	}
	if name == "" {
		return nil
	}
	if t.Version != "" {
		name += " " + t.Version
	}
	if t.ColorDepth != "" && t.ColorDepth != "none" {
		name += " (" + t.ColorDepth + ")"
	}
	if t.Multiplexer != "" {
		name = t.Multiplexer + " › " + name
	}
	return one(KV, "terminal", "Terminal", name, map[string]any{
		"name": t.Name, "version": t.Version, "term": t.Term,
		"color_depth": t.ColorDepth, "multiplexer": t.Multiplexer,
	})
}

func modTerminalFont(i *sysinfo.Info, _ Options) []Field {
	if i.Terminal.Font == "" {
		return nil
	}
	return one(KV, "terminal_font", "Term Font", i.Terminal.Font, map[string]any{"font": i.Terminal.Font})
}

func modDE(i *sysinfo.Info, _ Options) []Field {
	d := i.Desktop
	if d.DE == "" {
		return nil
	}
	value := strings.TrimSpace(d.DE + " " + d.DEVersion)
	return one(KV, "de", "DE", value, map[string]any{
		"name": d.DE, "version": d.DEVersion, "session": d.Session,
	})
}

func modWM(i *sysinfo.Info, _ Options) []Field {
	d := i.Desktop
	if d.WM == "" {
		return nil
	}
	value := strings.TrimSpace(d.WM + " " + d.WMVersion)
	return one(KV, "wm", "WM", value, map[string]any{
		"name": d.WM, "version": d.WMVersion, "session_type": d.SessionType,
	})
}

func modWMTheme(i *sysinfo.Info, _ Options) []Field {
	if i.Desktop.WMTheme == "" {
		return nil
	}
	return one(KV, "wm_theme", "WM Theme", i.Desktop.WMTheme, nil)
}

func modTheme(i *sysinfo.Info, _ Options) []Field {
	if i.Desktop.Theme == "" {
		return nil
	}
	return one(KV, "theme", "Theme", i.Desktop.Theme, nil)
}

func modIcons(i *sysinfo.Info, _ Options) []Field {
	if i.Desktop.Icons == "" {
		return nil
	}
	return one(KV, "icons", "Icons", i.Desktop.Icons, nil)
}

func modCursor(i *sysinfo.Info, _ Options) []Field {
	if i.Desktop.Cursor == "" {
		return nil
	}
	return one(KV, "cursor", "Cursor", i.Desktop.Cursor, nil)
}

func modFont(i *sysinfo.Info, _ Options) []Field {
	if i.Desktop.Font == "" {
		return nil
	}
	return one(KV, "font", "Font", i.Desktop.Font, nil)
}

func modResolution(i *sysinfo.Info, _ Options) []Field {
	if len(i.Desktop.Displays) == 0 {
		return nil
	}
	order := []string{}
	counts := map[string]int{}
	for _, d := range i.Desktop.Displays {
		key := d.Resolution
		if d.Refresh > 0 {
			key += " @ " + trimFloat(d.Refresh, 2) + " Hz"
		}
		if counts[key] == 0 {
			order = append(order, key)
		}
		counts[key]++
	}
	var parts []string
	for _, key := range order {
		if counts[key] > 1 {
			key += fmt.Sprintf(" (x%d)", counts[key])
		}
		parts = append(parts, key)
	}
	var displays []map[string]any
	for _, d := range i.Desktop.Displays {
		displays = append(displays, map[string]any{
			"name": d.Name, "resolution": d.Resolution, "refresh_hz": d.Refresh,
		})
	}
	return one(KV, "resolution", "Resolution", strings.Join(parts, " · "), map[string]any{"displays": displays})
}

func modSession(i *sysinfo.Info, _ Options) []Field {
	d := i.Desktop
	if d.SessionType == "" && d.Session == "" {
		return nil
	}
	value := titleWords(d.SessionType)
	if value == "" {
		value = d.Session
	}
	if value == "" {
		return nil
	}
	return one(KV, "session", "Session", value, map[string]any{
		"type": d.SessionType, "desktop": d.Session,
	})
}

func modCPU(i *sysinfo.Info, _ Options) []Field {
	c := i.CPU
	if c.Model == "" {
		return nil
	}
	label := c.Model
	if c.Vendor != "" && !containsFold(label, c.Vendor) {
		label = c.Vendor + " " + label
	}
	value := label
	if c.Cores > 0 && c.Threads > 0 {
		if c.Cores == c.Threads {
			value += fmt.Sprintf(" (%d cores)", c.Cores)
		} else {
			value += fmt.Sprintf(" (%dC/%dT)", c.Cores, c.Threads)
		}
	}
	freq := c.MHzMax
	if freq == 0 {
		freq = c.MHz
	}
	if freq > 0 {
		value += " @ " + formatMHz(freq)
	}

	var cache []map[string]any
	for _, level := range c.Cache {
		cache = append(cache, map[string]any{
			"level": level.Level, "type": level.Type, "size_bytes": level.Size,
		})
	}
	return one(KV, "cpu", "CPU", value, map[string]any{
		"model": c.Model, "vendor": c.Vendor, "cores": c.Cores, "threads": c.Threads,
		"mhz": c.MHz, "mhz_max": c.MHzMax, "cache": cache, "governor": c.Governor,
		"virtualized": c.Virtualized, "flags": c.Flags,
	})
}

func modCPUUsage(i *sysinfo.Info, _ Options) []Field {
	u := i.CPUUsage
	if u == nil {
		return nil
	}
	value := fmt.Sprintf("%.1f%%", u.Percent)
	if len(u.PerCore) > 0 {
		value += fmt.Sprintf(" · %d threads", len(u.PerCore))
	}
	return one(KV, "cpu_usage", "CPU Usage", value, map[string]any{
		"percent": u.Percent, "per_core": u.PerCore, "interval_ms": u.Interval.Milliseconds(),
		"bar": true,
	})
}

func modGPU(i *sysinfo.Info, _ Options) []Field {
	if len(i.GPUs) == 0 {
		return nil
	}
	var out []Field
	for idx, g := range i.GPUs {
		label := g.Name
		if g.Vendor != "" && !containsFold(label, g.Vendor) {
			label = strings.TrimSpace(g.Vendor + " " + label)
		}
		if label == "" {
			label = g.Vendor + " Graphics"
		}
		var extras []string
		if g.Driver != "" {
			extras = append(extras, "driver: "+g.Driver)
		}
		if g.VRAM > 0 {
			extras = append(extras, humanBytes(g.VRAM))
		}
		if len(extras) > 0 {
			label += " (" + strings.Join(extras, ", ") + ")"
		}
		key := "GPU"
		if idx > 0 {
			key = fmt.Sprintf("GPU %d", idx+1)
		}
		out = append(out, Field{
			Module: "gpu", Key: key, Value: label,
			Data: map[string]any{
				"vendor": g.Vendor, "name": g.Name, "driver": g.Driver,
				"vram_bytes": g.VRAM, "kind": g.Kind, "pci": g.PCIPath,
			},
		})
	}
	return out
}

func modMemory(i *sysinfo.Info, _ Options) []Field {
	m := i.Memory
	if m.Total <= 0 {
		return nil
	}
	p := percent(m.Used, m.Total)
	value := fmt.Sprintf("%s / %s (%.0f%%)", humanBytes(m.Used), humanBytes(m.Total), p)
	return one(KV, "memory", "Memory", value, map[string]any{
		"used_bytes": m.Used, "total_bytes": m.Total, "available_bytes": m.Available,
		"free_bytes": m.Free, "cached_bytes": m.Cached, "buffers_bytes": m.Buffers,
		"shared_bytes": m.Shared, "percent": p, "bar": true,
	})
}

func modSwap(i *sysinfo.Info, _ Options) []Field {
	s := i.Swap
	if s.Total <= 0 {
		return nil
	}
	p := percent(s.Used, s.Total)
	value := fmt.Sprintf("%s / %s (%.0f%%)", humanBytes(s.Used), humanBytes(s.Total), p)
	return one(KV, "swap", "Swap", value, map[string]any{
		"used_bytes": s.Used, "total_bytes": s.Total, "free_bytes": s.Free,
		"percent": p, "bar": true,
	})
}

func modDisk(i *sysinfo.Info, _ Options) []Field {
	var out []Field
	for _, d := range i.Disks {
		p := percent(d.Used, d.Used+d.Free)
		value := fmt.Sprintf("%s / %s (%.0f%%)", humanBytes(d.Used), humanBytes(d.Total), p)
		if d.FSType != "" {
			value += " · " + d.FSType
		}
		out = append(out, Field{
			Module: "disk", Key: "Disk (" + d.Mount + ")", Value: value,
			Data: map[string]any{
				"mount": d.Mount, "device": d.Device, "fstype": d.FSType,
				"used_bytes": d.Used, "total_bytes": d.Total, "free_bytes": d.Free,
				"percent": p, "bar": true,
			},
		})
	}
	return out
}

func modLocalIP(i *sysinfo.Info, _ Options) []Field {
	n := i.Net
	if n.Interface == "" && n.IPv4 == "" && n.IPv6 == "" {
		return nil
	}
	primary := firstNonEmpty(n.IPv4, n.IPv6)
	if primary == "" {
		primary = "no address"
	}
	var meta []string
	if n.Interface != "" {
		meta = append(meta, n.Interface)
	}
	if n.Speed > 0 {
		meta = append(meta, humanRate(n.Speed))
	}
	if n.SSID != "" {
		meta = append(meta, "Wi-Fi: "+n.SSID)
	}
	value := primary
	if len(meta) > 0 {
		value += " (" + strings.Join(meta, ", ") + ")"
	}
	if n.IPv4 != "" && n.IPv6 != "" {
		value += " · " + n.IPv6
	}
	return one(KV, "local_ip", "Local IP", value, map[string]any{
		"interface": n.Interface, "ipv4": n.IPv4, "ipv6": n.IPv6,
		"mac": n.MAC, "speed_mbps": n.Speed, "wireless": n.Wireless,
		"ssid": n.SSID, "gateway": n.Gateway,
	})
}

func modPublicIP(i *sysinfo.Info, _ Options) []Field {
	if i.PublicIP == "" {
		return nil
	}
	return one(KV, "public_ip", "Public IP", i.PublicIP, map[string]any{"ip": i.PublicIP})
}

func modBattery(i *sysinfo.Info, _ Options) []Field {
	var out []Field
	for idx, b := range i.Batteries {
		head := fmt.Sprintf("%.0f%%", b.Capacity)
		var details []string
		if b.Status != "" && !strings.EqualFold(b.Status, "Unknown") {
			details = append(details, b.Status)
		}
		if b.TimeLeft > 0 {
			details = append(details, durationShort(b.TimeLeft)+" left")
		}
		if len(details) > 0 {
			head += " (" + strings.Join(details, ", ") + ")"
		}
		if b.Health > 0 && b.Health < 101 && math.Abs(b.Health-100) > 0.5 {
			head += fmt.Sprintf(" · %.0f%% health", b.Health)
		}
		key := "Battery"
		if idx > 0 {
			key = fmt.Sprintf("Battery %d", idx+1)
		}
		out = append(out, Field{
			Module: "battery", Key: key, Value: head,
			Data: map[string]any{
				"name": b.Name, "percent": b.Capacity, "status": b.Status,
				"technology": b.Technology, "health_percent": b.Health,
				"cycles": b.Cycles, "power_now_uw": b.PowerNow,
				"energy_now_uwh": b.EnergyNow, "energy_full_uwh": b.EnergyFull,
				"design_uwh": b.DesignCapacity, "bar": true,
			},
		})
	}
	return out
}

func modPower(i *sysinfo.Info, _ Options) []Field {
	ac := i.AC
	if ac == nil {
		return nil
	}
	value := "AC disconnected"
	if ac.Online {
		value = "AC connected"
	}
	return one(KV, "power", "Power", value, map[string]any{
		"name": ac.Name, "online": ac.Online, "type": ac.Type,
	})
}

func modTemperature(i *sysinfo.Info, opts Options) []Field {
	if len(i.Temps) == 0 {
		return nil
	}
	var parts []string
	var data []map[string]any
	for idx, t := range i.Temps {
		if idx >= 4 {
			break
		}
		s := formatTemp(t.Celsius, opts.TempUnit)
		if t.Label != "" {
			s = t.Label + ": " + s
		}
		parts = append(parts, s)
		data = append(data, map[string]any{
			"label": t.Label, "celsius": t.Celsius, "critical": t.Critical, "sensor": t.Sensor,
		})
	}
	return one(KV, "temperature", "Temperature", strings.Join(parts, " · "), map[string]any{"sensors": data})
}

func modFans(i *sysinfo.Info, _ Options) []Field {
	if len(i.Fans) == 0 {
		return nil
	}
	var parts []string
	var data []map[string]any
	for idx, f := range i.Fans {
		if idx >= 4 {
			break
		}
		parts = append(parts, fmt.Sprintf("%s: %d RPM", f.Label, f.RPM))
		data = append(data, map[string]any{"label": f.Label, "rpm": f.RPM})
	}
	return one(KV, "fans", "Fans", strings.Join(parts, " · "), map[string]any{"fans": data})
}

func modSound(i *sysinfo.Info, _ Options) []Field {
	s := i.Sound
	if s.Card == "" && s.Server == "" {
		return nil
	}
	value := s.Card
	if s.Server != "" {
		if value != "" {
			value += " · "
		}
		value += s.Server
	}
	return one(KV, "sound", "Sound", value, map[string]any{
		"card": s.Card, "driver": s.Driver, "server": s.Server,
	})
}

func modLocale(i *sysinfo.Info, _ Options) []Field {
	l := i.Locale
	value := firstNonEmpty(l.LCAll, l.Lang)
	if value == "" {
		return nil
	}
	return one(KV, "locale", "Locale", value, map[string]any{
		"lang": l.Lang, "lc_all": l.LCAll, "source": l.Source,
	})
}

func modTimezone(i *sysinfo.Info, _ Options) []Field {
	if i.Timezone == "" {
		return nil
	}
	value := i.Timezone
	abbr := time.Now().Format("MST")
	if abbr != "" && !strings.Contains(value, abbr) {
		value += " (" + abbr + ")"
	}
	return one(KV, "timezone", "Timezone", value, map[string]any{"zone": i.Timezone, "abbreviation": abbr})
}

func modUsers(i *sysinfo.Info, opts Options) []Field {
	users := sysinfo.UniqueUsers(i.Users)
	if len(users) == 0 && i.User != "" {
		users = []string{i.User}
	}
	if len(users) == 0 {
		return nil
	}
	max := opts.UsersMax
	if max <= 0 {
		max = 4
	}
	value := fmt.Sprintf("%d (%s)", len(users), humanList(users, max))
	return one(KV, "users", "Users", value, map[string]any{"count": len(users), "users": users})
}

func modProcesses(i *sysinfo.Info, _ Options) []Field {
	if i.Processes == 0 {
		return nil
	}
	return one(KV, "processes", "Processes", formatCount(i.Processes), map[string]any{
		"count": i.Processes, "running": i.Load.Running, "threads": i.Load.Total,
	})
}

func modLoad(i *sysinfo.Info, _ Options) []Field {
	l := i.Load
	if l.One == 0 && l.Five == 0 && l.Fifteen == 0 && l.Total == 0 {
		return nil
	}
	value := fmt.Sprintf("%.2f %.2f %.2f", l.One, l.Five, l.Fifteen)
	if l.Total > 0 {
		value += fmt.Sprintf(" (%d/%d tasks)", l.Running, l.Total)
	}
	return one(KV, "loadavg", "Load", value, map[string]any{
		"one": l.One, "five": l.Five, "fifteen": l.Fifteen,
		"running": l.Running, "total": l.Total,
	})
}

func modInit(i *sysinfo.Info, _ Options) []Field {
	if i.Init.Name == "" {
		return nil
	}
	value := strings.TrimSpace(i.Init.Name + " " + i.Init.Version)
	return one(KV, "init", "Init", value, map[string]any{
		"name": i.Init.Name, "version": i.Init.Version, "path": i.Init.Path,
	})
}

func modContainer(i *sysinfo.Info, _ Options) []Field {
	if i.Container == "" {
		return nil
	}
	return one(KV, "container", "Container", i.Container, map[string]any{"runtime": i.Container})
}

func modVM(i *sysinfo.Info, _ Options) []Field {
	if i.VM == "" {
		return nil
	}
	return one(KV, "vm", "VM", i.VM, map[string]any{"type": i.VM})
}

func modGit(i *sysinfo.Info, _ Options) []Field {
	g := i.Git
	if g.Repo == "" {
		return nil
	}
	value := g.Repo
	if g.Branch != "" {
		value += " @ " + g.Branch
	}
	if g.Commit != "" {
		value += " (" + g.Commit
		if g.Dirty != nil && *g.Dirty {
			value += "*"
		}
		value += ")"
	}
	if g.Remote != "" {
		value += " · " + g.Remote
	}
	data := map[string]any{
		"repo": g.Repo, "branch": g.Branch, "commit": g.Commit, "remote": g.Remote,
	}
	if g.Dirty != nil {
		data["dirty"] = *g.Dirty
	}
	return one(KV, "git", "Git", value, data)
}

func modColors(i *sysinfo.Info, _ Options) []Field {
	return one(Colors, "colors", "Colors", "16 colors", map[string]any{"count": 16})
}

// ---- formatting helpers -------------------------------------------------

func humanBytes(n int64) string {
	if n < 1024 {
		return fmt.Sprintf("%d B", n)
	}
	units := []string{"KiB", "MiB", "GiB", "TiB", "PiB"}
	v := float64(n)
	unit := -1
	for v >= 1024 && unit < len(units)-1 {
		v /= 1024
		unit++
	}
	if v >= 100 || v == math.Trunc(v) {
		return fmt.Sprintf("%.0f %s", v, units[unit])
	}
	return fmt.Sprintf("%.1f %s", v, units[unit])
}

func humanRate(mbps int64) string {
	if mbps >= 1000 {
		return trimFloat(float64(mbps)/1000, 1) + " Gb/s"
	}
	return strconv.FormatInt(mbps, 10) + " Mb/s"
}

func formatCount(n int) string {
	s := strconv.Itoa(n)
	if n < 1000 {
		return s
	}
	var b strings.Builder
	start := len(s) % 3
	if start == 0 {
		start = 3
	}
	b.WriteString(s[:start])
	for i := start; i < len(s); i += 3 {
		b.WriteByte(',')
		b.WriteString(s[i : i+3])
	}
	return b.String()
}

func formatUptime(seconds float64, style string) string {
	style = strings.ToLower(strings.TrimSpace(style))
	if style == "seconds" {
		return strconv.FormatInt(int64(seconds), 10) + "s"
	}
	total := int64(seconds)
	days := total / 86400
	hours := (total % 86400) / 3600
	mins := (total % 3600) / 60
	secs := total % 60

	if style == "short" {
		var parts []string
		if days > 0 {
			parts = append(parts, fmt.Sprintf("%dd", days))
		}
		if hours > 0 {
			parts = append(parts, fmt.Sprintf("%dh", hours))
		}
		if mins > 0 {
			parts = append(parts, fmt.Sprintf("%dm", mins))
		}
		if len(parts) == 0 {
			parts = append(parts, fmt.Sprintf("%ds", secs))
		}
		return strings.Join(parts, " ")
	}

	var parts []string
	if days > 0 {
		parts = append(parts, plural(days, "day"))
	}
	if hours > 0 {
		parts = append(parts, plural(hours, "hour"))
	}
	if mins > 0 && days == 0 {
		parts = append(parts, plural(mins, "min"))
	}
	if len(parts) == 0 {
		parts = append(parts, plural(secs, "sec"))
	}
	return strings.Join(parts, ", ")
}

func plural(n int64, unit string) string {
	if n == 1 {
		return fmt.Sprintf("%d %s", n, unit)
	}
	return fmt.Sprintf("%d %ss", n, unit)
}

func durationShort(d time.Duration) string {
	mins := int(d.Minutes())
	if mins < 1 {
		return "<1m"
	}
	h := mins / 60
	m := mins % 60
	if h > 0 && m > 0 {
		return fmt.Sprintf("%dh %dm", h, m)
	}
	if h > 0 {
		return fmt.Sprintf("%dh", h)
	}
	return fmt.Sprintf("%dm", m)
}

func formatMHz(mhz float64) string {
	if mhz <= 0 {
		return ""
	}
	if mhz >= 1000 {
		return trimFloat(mhz/1000, 2) + " GHz"
	}
	return trimFloat(mhz, 0) + " MHz"
}

func formatTemp(celsius float64, unit string) string {
	v, suffix := celsius, "°C"
	switch strings.ToLower(strings.TrimSpace(unit)) {
	case "f", "fahrenheit":
		v, suffix = celsius*9/5+32, "°F"
	case "k", "kelvin":
		v, suffix = celsius+273.15, "K"
	}
	if math.Abs(v-math.Round(v)) < 0.05 {
		return fmt.Sprintf("%.0f%s", v, suffix)
	}
	return fmt.Sprintf("%.1f%s", v, suffix)
}

func trimFloat(v float64, places int) string {
	s := strconv.FormatFloat(v, 'f', places, 64)
	if !strings.Contains(s, ".") {
		return s
	}
	s = strings.TrimRight(s, "0")
	return strings.TrimRight(s, ".")
}

func percent(used, total int64) float64 {
	if total <= 0 {
		return 0
	}
	p := float64(used) / float64(total) * 100
	if p < 0 {
		return 0
	}
	if p > 100 {
		return 100
	}
	return p
}

func titleWords(s string) string {
	fields := strings.Fields(s)
	for idx, f := range fields {
		r := []rune(f)
		if len(r) > 0 {
			r[0] = []rune(strings.ToUpper(string(r[0])))[0]
			fields[idx] = string(r)
		}
	}
	return strings.Join(fields, " ")
}

func cleanVersion(v string) string {
	v = strings.TrimSpace(v)
	switch strings.ToLower(v) {
	case "", "none", "not specified", "to be filled by o.e.m.", "system version", "default string":
		return ""
	}
	return v
}

func containsFold(haystack, needle string) bool {
	return needle != "" && strings.Contains(strings.ToLower(haystack), strings.ToLower(needle))
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return ""
}

func humanList(values []string, max int) string {
	if max > 0 && len(values) > max {
		return strings.Join(values[:max], ", ") + fmt.Sprintf(" +%d", len(values)-max)
	}
	return strings.Join(values, ", ")
}
