// SPDX-License-Identifier: GPL-3.0-only
// Copyright (C) 2026 Devill

package sysinfo

import "time"

// OS describes the distribution or operating system.
type OS struct {
	Name      string `json:"name"`
	Pretty    string `json:"pretty"`
	ID        string `json:"id"`
	Like      string `json:"id_like,omitempty"`
	Version   string `json:"version,omitempty"`
	VersionID string `json:"version_id,omitempty"`
	Variant   string `json:"variant,omitempty"`
	Codename  string `json:"codename,omitempty"`
	BuildID   string `json:"build_id,omitempty"`
	ANSI      string `json:"ansi_color,omitempty"`
	HomeURL   string `json:"home_url,omitempty"`
	Logo      string `json:"logo,omitempty"`
	Arch      string `json:"arch,omitempty"`
}

// Host is the machine model reported by firmware.
type Host struct {
	Vendor  string `json:"vendor,omitempty"`
	Model   string `json:"model,omitempty"`
	Version string `json:"version,omitempty"`
	Chassis string `json:"chassis,omitempty"`
	Family  string `json:"family,omitempty"`
}

// Board describes the mainboard.
type Board struct {
	Vendor  string `json:"vendor,omitempty"`
	Name    string `json:"name,omitempty"`
	Version string `json:"version,omitempty"`
}

// BIOS describes the firmware.
type BIOS struct {
	Vendor  string `json:"vendor,omitempty"`
	Version string `json:"version,omitempty"`
	Date    string `json:"date,omitempty"`
}

// Kernel describes the running kernel.
type Kernel struct {
	Release   string `json:"release,omitempty"`
	Version   string `json:"version,omitempty"`
	Arch      string `json:"arch,omitempty"`
	BuildDate string `json:"build_date,omitempty"`
}

// Package is the package count for one manager.
type Package struct {
	Manager string `json:"manager"`
	Count   int    `json:"count"`
}

// Shell is the interactive shell in the process ancestry.
type Shell struct {
	Name    string `json:"name,omitempty"`
	Path    string `json:"path,omitempty"`
	Version string `json:"version,omitempty"`
}

// Terminal is the emulator hosting the session.
type Terminal struct {
	Name        string `json:"name,omitempty"`
	Version     string `json:"version,omitempty"`
	Font        string `json:"font,omitempty"`
	ColorDepth  string `json:"color_depth,omitempty"`
	Term        string `json:"term,omitempty"`
	Multiplexer string `json:"multiplexer,omitempty"`
}

// Display is one connected monitor.
type Display struct {
	Name       string  `json:"name,omitempty"`
	Resolution string  `json:"resolution,omitempty"`
	Refresh    float64 `json:"refresh_hz,omitempty"`
	Primary    bool    `json:"primary,omitempty"`
}

// Desktop groups desktop environment, window manager and theming.
type Desktop struct {
	DE          string    `json:"de,omitempty"`
	DEVersion   string    `json:"de_version,omitempty"`
	WM          string    `json:"wm,omitempty"`
	WMVersion   string    `json:"wm_version,omitempty"`
	SessionType string    `json:"session_type,omitempty"`
	Session     string    `json:"session,omitempty"`
	Theme       string    `json:"theme,omitempty"`
	Icons       string    `json:"icons,omitempty"`
	Cursor      string    `json:"cursor,omitempty"`
	Font        string    `json:"font,omitempty"`
	WMTheme     string    `json:"wm_theme,omitempty"`
	Displays    []Display `json:"displays,omitempty"`
}

// CacheLevel is one CPU cache.
type CacheLevel struct {
	Level int    `json:"level"`
	Type  string `json:"type"`
	Size  int64  `json:"size_bytes"`
}

// CPU describes the processor package.
type CPU struct {
	Model       string       `json:"model,omitempty"`
	Vendor      string       `json:"vendor,omitempty"`
	Cores       int          `json:"cores,omitempty"`
	Threads     int          `json:"threads,omitempty"`
	MHz         float64      `json:"mhz,omitempty"`
	MHzMax      float64      `json:"mhz_max,omitempty"`
	Cache       []CacheLevel `json:"cache,omitempty"`
	Governor    string       `json:"governor,omitempty"`
	Virtualized bool         `json:"virtualized,omitempty"`
	Flags       int          `json:"flag_count,omitempty"`
}

// CPUUsage is a point-in-time CPU utilisation sample.
type CPUUsage struct {
	Percent  float64       `json:"percent"`
	PerCore  []float64     `json:"per_core,omitempty"`
	Interval time.Duration `json:"interval_ns,omitempty"`
}

// GPU is one graphics adapter.
type GPU struct {
	Vendor  string `json:"vendor,omitempty"`
	Name    string `json:"name,omitempty"`
	Driver  string `json:"driver,omitempty"`
	VRAM    int64  `json:"vram_bytes,omitempty"`
	Kind    string `json:"kind,omitempty"`
	PCIPath string `json:"pci_path,omitempty"`
}

// Memory is physical RAM in bytes.
type Memory struct {
	Total     int64 `json:"total_bytes"`
	Available int64 `json:"available_bytes"`
	Free      int64 `json:"free_bytes"`
	Buffers   int64 `json:"buffers_bytes"`
	Cached    int64 `json:"cached_bytes"`
	Shared    int64 `json:"shared_bytes"`
	Used      int64 `json:"used_bytes"`
}

// Swap is swap space in bytes.
type Swap struct {
	Total int64 `json:"total_bytes"`
	Free  int64 `json:"free_bytes"`
	Used  int64 `json:"used_bytes"`
}

// Disk is one mounted filesystem.
type Disk struct {
	Mount  string `json:"mount"`
	Device string `json:"device,omitempty"`
	FSType string `json:"fstype,omitempty"`
	Total  int64  `json:"total_bytes"`
	Used   int64  `json:"used_bytes"`
	Free   int64  `json:"free_bytes"`
}

// Network is the active network interface.
type Network struct {
	Interface string `json:"interface,omitempty"`
	IPv4      string `json:"ipv4,omitempty"`
	IPv6      string `json:"ipv6,omitempty"`
	MAC       string `json:"mac,omitempty"`
	SSID      string `json:"ssid,omitempty"`
	Speed     int64  `json:"speed_mbps,omitempty"`
	Wireless  bool   `json:"wireless,omitempty"`
	Gateway   string `json:"gateway,omitempty"`
}

// Battery is one battery.
type Battery struct {
	Name           string        `json:"name,omitempty"`
	Status         string        `json:"status,omitempty"`
	Technology     string        `json:"technology,omitempty"`
	Capacity       float64       `json:"capacity_percent,omitempty"`
	EnergyNow      float64       `json:"energy_now_uwh,omitempty"`
	EnergyFull     float64       `json:"energy_full_uwh,omitempty"`
	DesignCapacity float64       `json:"design_uwh,omitempty"`
	PowerNow       float64       `json:"power_now_uw,omitempty"`
	Voltage        float64       `json:"voltage_uv,omitempty"`
	Cycles         int           `json:"cycles,omitempty"`
	Health         float64       `json:"health_percent,omitempty"`
	TimeLeft       time.Duration `json:"time_left_ns,omitempty"`
}

// ACPower is the mains adapter state.
type ACPower struct {
	Name   string `json:"name,omitempty"`
	Online bool   `json:"online"`
	Type   string `json:"type,omitempty"`
}

// Temperature is one thermal sensor in Celsius.
type Temperature struct {
	Label    string  `json:"label,omitempty"`
	Celsius  float64 `json:"celsius"`
	Critical float64 `json:"critical_celsius,omitempty"`
	Sensor   string  `json:"sensor,omitempty"`
}

// Fan is one cooling fan.
type Fan struct {
	Label string `json:"label,omitempty"`
	RPM   int    `json:"rpm"`
}

// Sound describes the audio device and server.
type Sound struct {
	Card   string `json:"card,omitempty"`
	Driver string `json:"driver,omitempty"`
	Server string `json:"server,omitempty"`
}

// Locale is the active locale configuration.
type Locale struct {
	Lang   string `json:"lang,omitempty"`
	LCAll  string `json:"lc_all,omitempty"`
	Source string `json:"source,omitempty"`
}

// Load is the system load average and task counts.
type Load struct {
	One     float64 `json:"one"`
	Five    float64 `json:"five"`
	Fifteen float64 `json:"fifteen"`
	Running int     `json:"running"`
	Total   int     `json:"total"`
}

// Init is PID 1.
type Init struct {
	Name    string `json:"name,omitempty"`
	Version string `json:"version,omitempty"`
	Path    string `json:"path,omitempty"`
}

// Git is the repository containing the working directory.
type Git struct {
	Repo   string `json:"repo,omitempty"`
	Branch string `json:"branch,omitempty"`
	Commit string `json:"commit,omitempty"`
	Remote string `json:"remote,omitempty"`
	Dirty  *bool  `json:"dirty,omitempty"`
}

// UtmpUser is one logged-in user from utmp.
type UtmpUser struct {
	User string `json:"user"`
	Line string `json:"line,omitempty"`
	Host string `json:"host,omitempty"`
}

// Trace records one detection probe for the doctor.
type Trace struct {
	Name     string        `json:"name"`
	Source   string        `json:"source"`
	Duration time.Duration `json:"duration_ns"`
	Found    bool          `json:"found"`
	Err      error         `json:"-"`
	Detail   string        `json:"detail,omitempty"`
}

// Options controls probes that are opt-in for speed or privacy.
type Options struct {
	PublicIP    bool
	CPUUsage    bool
	DiskFolders []string
	DiskAll     bool
	Git         bool
	GitDirty    bool
}

// Info is the complete snapshot rendered by InfoFetch.
type Info struct {
	Platform string `json:"platform"`

	User     string `json:"user"`
	Hostname string `json:"hostname"`

	OS     OS     `json:"os"`
	Host   Host   `json:"host"`
	Board  Board  `json:"board"`
	BIOS   BIOS   `json:"bios"`
	Kernel Kernel `json:"kernel"`

	UptimeSeconds float64   `json:"uptime_seconds"`
	BootTime      time.Time `json:"boot_time"`

	Packages []Package `json:"packages,omitempty"`
	Shell    Shell     `json:"shell"`
	Terminal Terminal  `json:"terminal"`
	Desktop  Desktop   `json:"desktop"`
	CPU      CPU       `json:"cpu"`
	CPUUsage *CPUUsage `json:"cpu_usage,omitempty"`
	GPUs     []GPU     `json:"gpus,omitempty"`
	Memory   Memory    `json:"memory"`
	Swap     Swap      `json:"swap"`
	Disks    []Disk    `json:"disks,omitempty"`
	Net      Network   `json:"network"`
	PublicIP string    `json:"public_ip,omitempty"`

	Batteries []Battery     `json:"batteries,omitempty"`
	AC        *ACPower      `json:"ac_power,omitempty"`
	Temps     []Temperature `json:"temperatures,omitempty"`
	Fans      []Fan         `json:"fans,omitempty"`
	Sound     Sound         `json:"sound"`
	Locale    Locale        `json:"locale"`
	Timezone  string        `json:"timezone,omitempty"`
	Users     []UtmpUser    `json:"users,omitempty"`
	Processes int           `json:"processes,omitempty"`
	Load      Load          `json:"load"`
	Init      Init          `json:"init"`
	Container string        `json:"container,omitempty"`
	VM        string        `json:"vm,omitempty"`
	Git       Git           `json:"git"`

	Traces []Trace `json:"-"`
}
