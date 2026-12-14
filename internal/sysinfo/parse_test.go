// SPDX-License-Identifier: GPL-3.0-only
// Copyright (C) 2026 Devill

package sysinfo

import (
	"encoding/binary"
	"testing"
)

const cpuinfoX86 = `processor	: 0
vendor_id	: GenuineIntel
model name	: Intel(R) Core(TM) i7-8650U CPU @ 1.90GHz
cpu MHz		: 2100.000
physical id	: 0
core id		: 0
cpu cores	: 2
flags		: fpu vme de hypervisor

processor	: 1
vendor_id	: GenuineIntel
model name	: Intel(R) Core(TM) i7-8650U CPU @ 1.90GHz
physical id	: 0
core id		: 1
cpu cores	: 2
`

func TestParseCPUInfo(t *testing.T) {
	got := parseCPUInfo(cpuinfoX86)
	if got.Model != "Intel(R) Core(TM) i7-8650U CPU @ 1.90GHz" {
		t.Errorf("model = %q", got.Model)
	}
	if got.Logical != 2 || got.Cores != 2 {
		t.Errorf("logical/cores = %d/%d, want 2/2", got.Logical, got.Cores)
	}
	if got.MHz != 2100 {
		t.Errorf("MHz = %v", got.MHz)
	}
	if len(got.Flags) != 4 {
		t.Errorf("flags = %v", got.Flags)
	}
	if shortCPUVendor(got.Vendor, got.Model) != "Intel" {
		t.Errorf("vendor = %q", shortCPUVendor(got.Vendor, got.Model))
	}
}

func TestParseMeminfo(t *testing.T) {
	kv := parseMeminfo("MemTotal:       16384 kB\nMemFree:  1024 kB\nHugePages_Total: 0\n")
	if kv["MemTotal"] != 16384*1024 {
		t.Errorf("MemTotal = %d", kv["MemTotal"])
	}
	if kv["HugePages_Total"] != 0 {
		t.Errorf("HugePages_Total = %d", kv["HugePages_Total"])
	}
}

func TestMounts(t *testing.T) {
	data := `/dev/sda1 / ext4 rw 0 0
/dev/sdb1 /home ext4 rw 0 0
tmpfs /tmp tmpfs rw 0 0
server:/export /mnt/nfs nfs4 rw 0 0
/dev/sda1 /var/lib ext4 rw 0 0
`
	mounts := parseMounts(data)
	if len(mounts) != 5 {
		t.Fatalf("mounts = %d", len(mounts))
	}
	if got := mountFor("/home/user", mounts).Mount; got != "/home" {
		t.Errorf("mountFor(/home/user) = %q", got)
	}
	if got := mountFor("/", mounts).Mount; got != "/" {
		t.Errorf("mountFor(/) = %q", got)
	}
	all := allMountFolders(mounts)
	for _, bad := range []string{"/tmp", "/mnt/nfs", "/var/lib"} {
		for _, f := range all {
			if f == bad {
				t.Errorf("allMountFolders kept %q", bad)
			}
		}
	}
	if len(all) != 2 {
		t.Errorf("allMountFolders = %v", all)
	}
}

func TestParsePCIIDs(t *testing.T) {
	data := `# comment
10de  NVIDIA Corporation
	1b80  GP104 [GeForce GTX 1080]
	1b81  GP104 [GeForce GTX 1070]
1002  Advanced Micro Devices, Inc. [AMD/ATI]
	73ff  Navi 23 [Radeon RX 6600]
`
	vendors, devices := parsePCIIDs(data)
	if vendors["10de"] != "NVIDIA Corporation" {
		t.Errorf("vendor 10de = %q", vendors["10de"])
	}
	if devices["10de:1b80"] != "GP104 [GeForce GTX 1080]" {
		t.Errorf("device = %q", devices["10de:1b80"])
	}
	if devices["1002:73ff"] == "" {
		t.Error("AMD device missing")
	}
}

func TestParseLoadavg(t *testing.T) {
	l := parseLoadavg("0.52 0.60 0.71 2/345 12345\n")
	if l.One != 0.52 || l.Five != 0.6 || l.Fifteen != 0.71 {
		t.Errorf("load = %+v", l)
	}
	if l.Running != 2 || l.Total != 345 {
		t.Errorf("tasks = %d/%d", l.Running, l.Total)
	}
}

func TestParseUtmp(t *testing.T) {
	records := make([]byte, utmpSize*2)
	write := func(off int, typ uint16, user, line, host string) {
		binary.NativeEndian.PutUint16(records[off+utType:], typ)
		copy(records[off+utUser:off+utUser+32], user)
		copy(records[off+utLine:off+utLine+32], line)
		copy(records[off+utHost:off+utHost+256], host)
	}
	write(0, 7, "alice", "pts/0", "10.0.0.2")
	write(utmpSize, 7, "alice", "pts/0", "10.0.0.2")
	users := parseUtmp(records)
	if len(users) != 1 {
		t.Fatalf("users = %+v", users)
	}
	if users[0].User != "alice" || users[0].Line != "pts/0" {
		t.Errorf("user = %+v", users[0])
	}
	if got := UniqueUsers(users); len(got) != 1 || got[0] != "alice" {
		t.Errorf("UniqueUsers = %v", got)
	}
}

func TestParseVarsAndINI(t *testing.T) {
	kv := parseVars("NAME=\"Ubuntu\"\nID=ubuntu\nexport FOO='bar'\n")
	if kv["NAME"] != "Ubuntu" || kv["ID"] != "ubuntu" || kv["FOO"] != "bar" {
		t.Errorf("vars = %v", kv)
	}
	ini := parseINI("[Settings]\ngtk-theme-name = Adwaita\n\n[Other]\nx=1\n")
	if ini["Settings"]["gtk-theme-name"] != "Adwaita" {
		t.Errorf("ini = %v", ini)
	}
	xres := parseColonVars("Xcursor.theme: Breeze\n! comment\n")
	if xres["Xcursor.theme"] != "Breeze" {
		t.Errorf("xres = %v", xres)
	}
}

func TestParseSizeAndArch(t *testing.T) {
	cases := map[string]int64{"32K": 32768, "2M": 2 << 20, "1G": 1 << 30, "512": 512, "": 0}
	for in, want := range cases {
		if got := parseSize(in); got != want {
			t.Errorf("parseSize(%q) = %d, want %d", in, got, want)
		}
	}
	if archName("amd64") != "x86_64" || archName("arm64") != "aarch64" {
		t.Error("archName mapping broken")
	}
}

func TestUsageBetween(t *testing.T) {
	a := cpuTimes{user: 100, idle: 100}
	b := cpuTimes{user: 150, idle: 150}
	if got := usageBetween(a, b); got < 49 || got > 51 {
		t.Errorf("usage = %v, want ~50", got)
	}
}
