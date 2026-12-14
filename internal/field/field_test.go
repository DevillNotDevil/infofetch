// SPDX-License-Identifier: GPL-3.0-only
// Copyright (C) 2026 Devill

package field

import (
	"strings"
	"testing"
	"time"

	"github.com/DevillNotDevil/infofetch/internal/sysinfo"
)

func sample() *sysinfo.Info {
	dirty := true
	return &sysinfo.Info{
		Platform: "linux/amd64",
		User:     "devill",
		Hostname: "workstation",
		OS: sysinfo.OS{
			Name: "Ubuntu", Pretty: "Ubuntu 24.04 LTS", ID: "ubuntu",
			VersionID: "24.04", Codename: "noble", Arch: "x86_64",
		},
		Host:          sysinfo.Host{Vendor: "LENOVO", Model: "ThinkPad X1", Version: "7", Chassis: "Notebook"},
		Board:         sysinfo.Board{Vendor: "LENOVO", Name: "21CB", Version: "SDK0J40697"},
		BIOS:          sysinfo.BIOS{Vendor: "LENOVO", Version: "N34ET57W", Date: "2024-01-01"},
		Kernel:        sysinfo.Kernel{Release: "6.8.0-45-generic", Arch: "x86_64"},
		UptimeSeconds: 93784,
		BootTime:      time.Date(2026, 1, 2, 3, 4, 0, 0, time.UTC),
		Packages:      []sysinfo.Package{{Manager: "dpkg", Count: 3456}, {Manager: "snap", Count: 12}},
		Shell:         sysinfo.Shell{Name: "bash", Version: "5.2.21", Path: "/bin/bash"},
		Terminal:      sysinfo.Terminal{Name: "kitty", Version: "0.35", ColorDepth: "24-bit", Term: "xterm-kitty", Font: "JetBrains Mono 11"},
		Desktop: sysinfo.Desktop{
			DE: "GNOME", DEVersion: "46", WM: "Mutter", SessionType: "wayland",
			Theme: "Adwaita-dark", Icons: "Papirus", Cursor: "Breeze", Font: "Inter 11",
			WMTheme: "Adwaita", Displays: []sysinfo.Display{{Resolution: "2560x1440", Refresh: 165}, {Resolution: "2560x1440", Refresh: 165}},
		},
		CPU: sysinfo.CPU{
			Model: "Intel(R) Core(TM) i7-1165G7", Vendor: "Intel", Cores: 4, Threads: 8,
			MHz: 2800, MHzMax: 4700, Governor: "powersave",
			Cache: []sysinfo.CacheLevel{{Level: 1, Type: "Data", Size: 48 * 1024}, {Level: 3, Type: "Unified", Size: 12 * 1024 * 1024}},
		},
		CPUUsage:  &sysinfo.CPUUsage{Percent: 23.5, PerCore: []float64{10, 20}, Interval: 150 * time.Millisecond},
		GPUs:      []sysinfo.GPU{{Vendor: "Intel", Name: "TigerLake-LP GT2", Driver: "i915", VRAM: 1024, Kind: "VGA"}},
		Memory:    sysinfo.Memory{Total: 16 << 30, Used: 8 << 30, Available: 8 << 30},
		Swap:      sysinfo.Swap{Total: 2 << 30, Used: 1 << 30, Free: 1 << 30},
		Disks:     []sysinfo.Disk{{Mount: "/", Device: "/dev/nvme0n1p2", FSType: "ext4", Total: 500 << 30, Used: 200 << 30, Free: 300 << 30}},
		Net:       sysinfo.Network{Interface: "wlan0", IPv4: "192.168.1.5", IPv6: "2001:db8::1", SSID: "home", Speed: 866, Wireless: true},
		PublicIP:  "203.0.113.7",
		Batteries: []sysinfo.Battery{{Name: "BAT0", Status: "Discharging", Capacity: 72, Health: 91, Cycles: 120, TimeLeft: 2*time.Hour + 30*time.Minute}},
		AC:        &sysinfo.ACPower{Name: "AC", Online: false, Type: "Mains"},
		Temps:     []sysinfo.Temperature{{Label: "CPU", Celsius: 48.5}, {Label: "NVMe", Celsius: 38}},
		Fans:      []sysinfo.Fan{{Label: "cpu_fan", RPM: 2100}},
		Sound:     sysinfo.Sound{Card: "HDA Intel PCH", Driver: "snd_hda_intel", Server: "PipeWire"},
		Locale:    sysinfo.Locale{Lang: "en_GB.UTF-8", Source: "/etc/locale.conf"},
		Timezone:  "Europe/London",
		Users:     []sysinfo.UtmpUser{{User: "devill", Line: "pts/0"}},
		Processes: 321,
		Load:      sysinfo.Load{One: 1.2, Five: 1.1, Fifteen: 0.9, Running: 2, Total: 800},
		Init:      sysinfo.Init{Name: "systemd", Version: "255"},
		Container: "Docker",
		VM:        "QEMU",
		Git:       sysinfo.Git{Repo: "infofetch", Branch: "main", Commit: "abc1234", Dirty: &dirty},
	}
}

func TestBuildAll(t *testing.T) {
	info := sample()
	opts := Options{TempUnit: "c", UptimeFormat: "human", UsersMax: 2}
	fields, err := Build(AllIDs(), info, opts)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	seen := map[string]bool{}
	for _, f := range fields {
		seen[f.Module] = true
		if f.Kind == KV && f.Value == "" {
			t.Errorf("module %q produced an empty value", f.Module)
		}
		if strings.ContainsRune(f.Value, '\n') {
			t.Errorf("module %q value contains newline: %q", f.Module, f.Value)
		}
	}
	for _, id := range AllIDs() {
		if id == "title" || id == "break" || id == "separator" {
			continue
		}
		if !seen[id] {
			t.Errorf("module %q produced no field", id)
		}
	}
}

func TestUnknownModule(t *testing.T) {
	_, err := Build([]string{"os", "kernal"}, sample(), Options{})
	if err == nil || !strings.Contains(err.Error(), "did you mean") {
		t.Fatalf("err = %v", err)
	}
	if got := Suggest("memroy"); got != "memory" {
		t.Errorf("Suggest = %q", got)
	}
}

func TestFormattingHelpers(t *testing.T) {
	if got := humanBytes(1536); got != "1.5 KiB" {
		t.Errorf("humanBytes = %q", got)
	}
	if got := humanBytes(16 << 30); got != "16 GiB" {
		t.Errorf("humanBytes = %q", got)
	}
	if got := formatUptime(93784, "human"); got != "1 day, 2 hours" {
		t.Errorf("formatUptime human = %q", got)
	}
	if got := formatUptime(93784, "short"); got != "1d 2h 3m" {
		t.Errorf("formatUptime short = %q", got)
	}
	if got := formatUptime(42, "seconds"); got != "42s" {
		t.Errorf("formatUptime seconds = %q", got)
	}
	if got := formatTemp(100, "f"); got != "212°F" {
		t.Errorf("formatTemp = %q", got)
	}
	if got := formatCount(3456); got != "3,456" {
		t.Errorf("formatCount = %q", got)
	}
	if got := formatMHz(4700); got != "4.7 GHz" {
		t.Errorf("formatMHz = %q", got)
	}
}

func TestValues(t *testing.T) {
	info := sample()
	fields, err := Build([]string{"os", "memory", "disk", "gpu", "battery", "resolution", "users"}, info, Options{UsersMax: 1})
	if err != nil {
		t.Fatal(err)
	}
	byModule := map[string][]Field{}
	for _, f := range fields {
		byModule[f.Module] = append(byModule[f.Module], f)
	}
	if !strings.Contains(byModule["os"][0].Value, "Ubuntu 24.04 LTS") {
		t.Errorf("os = %q", byModule["os"][0].Value)
	}
	if !strings.Contains(byModule["memory"][0].Value, "50%") {
		t.Errorf("memory = %q", byModule["memory"][0].Value)
	}
	if byModule["disk"][0].Key != "Disk (/)" {
		t.Errorf("disk key = %q", byModule["disk"][0].Key)
	}
	if !strings.Contains(byModule["resolution"][0].Value, "x2") {
		t.Errorf("resolution did not merge duplicates: %q", byModule["resolution"][0].Value)
	}
	if !strings.Contains(byModule["battery"][0].Value, "2h 30m") {
		t.Errorf("battery = %q", byModule["battery"][0].Value)
	}
	if !strings.Contains(byModule["users"][0].Value, "+0") && !strings.Contains(byModule["users"][0].Value, "1 (") {
		t.Errorf("users = %q", byModule["users"][0].Value)
	}
}
