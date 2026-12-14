// SPDX-License-Identifier: GPL-3.0-only
// Copyright (C) 2026 Devill

package config

import (
	"strings"
	"testing"
)

func TestDefaultIsValid(t *testing.T) {
	c := Default()
	if err := c.Validate(); err != nil {
		t.Fatalf("default config: %v", err)
	}
	if len(c.Structure) == 0 {
		t.Fatal("default structure is empty")
	}
}

func TestApply(t *testing.T) {
	t.Setenv("HOME", "/home/tester")
	c := Default()
	err := c.Apply(`
[general]
logo = arch
logo_padding = 5
color = never
separator = " :: "
bars = no
unicode = false
temp_unit = f
width = 100
[modules]
structure = os, kernel, memory, disk
[disk]
folders = /, "/mnt/data", $HOME
all = true
[network]
public_ip = true
[cpu]
usage = yes
[git]
enabled = true
dirty = true
`, "test.ini")
	if err != nil {
		t.Fatalf("Apply: %v", err)
	}
	if c.Logo != "arch" || c.LogoPadding != 5 || c.Color != "never" {
		t.Errorf("general not applied: %+v", c)
	}
	if c.Separator != " :: " || c.Bars || c.Unicode || c.TempUnit != "f" || c.Width != 100 {
		t.Errorf("general options wrong: %+v", c)
	}
	if strings.Join(c.Structure, ",") != "os,kernel,memory,disk" {
		t.Errorf("structure = %v", c.Structure)
	}
	if !c.DiskAll || len(c.DiskFolders) != 3 {
		t.Errorf("disk = %+v", c.DiskFolders)
	}
	if len(c.DiskFolders) == 3 && c.DiskFolders[2] != "/home/tester" {
		t.Errorf("$HOME not expanded: %v", c.DiskFolders)
	}
	if !c.PublicIP || !c.CPUUsage || !c.Git || !c.GitDirty {
		t.Errorf("opt-in flags not applied: %+v", c)
	}
}

func TestApplyErrors(t *testing.T) {
	cases := []struct {
		name string
		ini  string
		want string
	}{
		{"unknown section", "[nope]\nx = 1\n", "unknown section"},
		{"unknown key", "[general]\nnope = 1\n", "unknown key"},
		{"bad bool", "[general]\nwrap = maybe\n", "expected true/false"},
		{"bad number", "[general]\nbar_width = wide\n", "expected a number"},
		{"bad module", "[modules]\nstructure = os, kernal\n", "did you mean"},
		{"bad colour", "[general]\naccent = notacolour\n", "accent"},
	}
	for _, tc := range cases {
		c := Default()
		err := c.Apply(tc.ini, "test.ini")
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: err = %v, want %q", tc.name, err, tc.want)
		}
	}
}

func TestPresets(t *testing.T) {
	for _, name := range PresetNames() {
		c := Default()
		if err := c.ApplyPreset(name); err != nil {
			t.Fatalf("preset %q: %v", name, err)
		}
		if err := c.Validate(); err != nil {
			t.Errorf("preset %q invalid: %v", name, err)
		}
	}
	c := Default()
	if err := c.ApplyPreset("nope"); err == nil {
		t.Error("unknown preset accepted")
	}
}

func TestRenderRoundTrip(t *testing.T) {
	orig := Default()
	orig.Logo = "ubuntu"
	orig.Accent = "#e95420"
	orig.Structure = []string{"title", "os", "kernel"}
	orig.DiskFolders = []string{"/", "/mnt/my disk"}
	orig.CPUUsage = true

	c := Default()
	if err := c.Apply(orig.Render(), "rendered.ini"); err != nil {
		t.Fatalf("re-apply rendered config: %v", err)
	}
	if c.Logo != orig.Logo || c.Accent != orig.Accent {
		t.Errorf("logo/accent lost: %+v", c)
	}
	if strings.Join(c.Structure, ",") != strings.Join(orig.Structure, ",") {
		t.Errorf("structure lost: %v", c.Structure)
	}
	if len(c.DiskFolders) != 2 || c.DiskFolders[1] != "/mnt/my disk" {
		t.Errorf("disk folders lost: %v", c.DiskFolders)
	}
	if !c.CPUUsage {
		t.Error("cpu usage lost")
	}
}

func TestGenerate(t *testing.T) {
	text := Generate()
	if strings.Contains(text, "{{") {
		t.Error("template placeholders left in generated config")
	}
	if !strings.Contains(text, "[general]") || !strings.Contains(text, "[modules]") {
		t.Error("generated config lacks sections")
	}
}
