// SPDX-License-Identifier: GPL-3.0-only
// Copyright (C) 2026 Devill

package logos

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestListAndGet(t *testing.T) {
	names := List()
	want := map[string]bool{"infofetch": false, "ubuntu": false, "arch": false, "mint": false}
	for _, n := range names {
		if _, ok := want[n]; ok {
			want[n] = true
		}
	}
	for name, found := range want {
		if !found {
			t.Errorf("List missing %q", name)
		}
	}
	logo, err := Get("ubuntu")
	if err != nil {
		t.Fatal(err)
	}
	if len(logo.Lines) < 4 || len(logo.Palette) < 2 {
		t.Errorf("ubuntu logo = %+v", logo)
	}
	if logo.Palette[0].Hex() != "#e95420" {
		t.Errorf("ubuntu palette = %v", logo.Palette[0].Hex())
	}
}

func TestAliases(t *testing.T) {
	cases := map[string]string{
		"linuxmint":     "mint",
		"pop_os":        "pop",
		"rhel":          "redhat",
		"archlinux":     "arch",
		"opensuse-leap": "opensuse",
	}
	for in, want := range cases {
		logo, err := Get(in)
		if err != nil {
			t.Errorf("Get(%q): %v", in, err)
			continue
		}
		if logo.Name != want {
			t.Errorf("Get(%q).Name = %q, want %q", in, logo.Name, want)
		}
	}
}

func TestSpecialNames(t *testing.T) {
	none, err := Get("none")
	if err != nil || none.Name != "none" {
		t.Errorf("none = %+v, %v", none, err)
	}
	small, err := Get("small")
	if err != nil {
		t.Fatal(err)
	}
	if len(small.Lines) > 5 {
		t.Errorf("small logo has %d lines", len(small.Lines))
	}
	if _, err := Get("does-not-exist"); err == nil {
		t.Error("unknown logo accepted")
	}
}

func TestCustomFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "custom.txt")
	if err := os.WriteFile(path, []byte("  {c1}AB{c2}CD{/}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	logo, err := Get(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(logo.Lines) != 1 || !Tokens(logo.Lines[0]) {
		t.Errorf("custom logo = %+v", logo)
	}
	if got := StripTokens(logo.Lines[0]); strings.TrimSpace(got) != "ABCD" {
		t.Errorf("StripTokens = %q", got)
	}
}

func TestAuto(t *testing.T) {
	if got := Auto("ubuntu", "debian").Name; got != "ubuntu" {
		t.Errorf("Auto = %q", got)
	}
	if got := Auto("unknown-distro").Name; got != "infofetch" {
		t.Errorf("fallback = %q", got)
	}
	if got := Auto("linuxmint").Name; got != "mint" {
		t.Errorf("alias Auto = %q", got)
	}
}

func TestHas(t *testing.T) {
	if !Has("arch") {
		t.Error("Has(arch) = false")
	}
	if Has("not-a-logo") {
		t.Error("Has(not-a-logo) = true")
	}
}
