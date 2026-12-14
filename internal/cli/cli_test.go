// SPDX-License-Identifier: GPL-3.0-only
// Copyright (C) 2026 Devill

package cli

import (
	"strings"
	"testing"

	"github.com/DevillNotDevil/infofetch/internal/config"
)

func TestParseDefaults(t *testing.T) {
	f, err := Parse(nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(f.Set) != 0 {
		t.Errorf("unexpected set flags: %v", f.Set)
	}
	if len(f.Positional) != 0 {
		t.Errorf("positional = %v", f.Positional)
	}
}

func TestParseFlags(t *testing.T) {
	f, err := Parse([]string{
		"--preset", "dev", "--add", "gpu", "--add", "temperature",
		"--remove", "git", "--no-bars", "--color", "always",
		"--temp-unit", "f", "--bar-width", "20", "os", "kernel",
	})
	if err != nil {
		t.Fatal(err)
	}
	cfg := config.Default()
	if err := ApplyOverrides(&cfg, f); err != nil {
		t.Fatalf("ApplyOverrides: %v", err)
	}
	if cfg.Bars {
		t.Error("--no-bars did not disable bars")
	}
	if cfg.Color != "always" || cfg.TempUnit != "f" || cfg.BarWidth != 20 {
		t.Errorf("overrides missing: %+v", cfg)
	}
	want := "os,kernel,gpu,temperature"
	if got := strings.Join(cfg.Structure, ","); got != want {
		t.Errorf("structure = %q, want %q", got, want)
	}
}

func TestStructureAndRemove(t *testing.T) {
	f, err := Parse([]string{"--structure", "os,kernel,memory,disk", "--remove", "disk,memory"})
	if err != nil {
		t.Fatal(err)
	}
	cfg := config.Default()
	if err := ApplyOverrides(&cfg, f); err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(cfg.Structure, ","); got != "os,kernel" {
		t.Errorf("structure = %q", got)
	}
}

func TestNoLogo(t *testing.T) {
	f, err := Parse([]string{"--no-logo"})
	if err != nil {
		t.Fatal(err)
	}
	cfg := config.Default()
	if err := ApplyOverrides(&cfg, f); err != nil {
		t.Fatal(err)
	}
	if cfg.Logo != "none" {
		t.Errorf("logo = %q, want none", cfg.Logo)
	}
	if err := cfg.Validate(); err != nil {
		t.Errorf("validated config rejected --no-logo: %v", err)
	}
}

func TestParseErrors(t *testing.T) {
	if _, err := Parse([]string{"--nope"}); err == nil {
		t.Error("unknown flag accepted")
	}
	if _, err := Parse([]string{"--bar-width", "wide"}); err == nil {
		t.Error("bad number accepted")
	}
	f := &Flags{Set: map[string]bool{"accent": true}, Accent: "notacolour"}
	cfg := config.Default()
	if err := ApplyOverrides(&cfg, f); err == nil {
		t.Error("bad colour accepted")
	}
}

func TestHelpAndCatalogues(t *testing.T) {
	help := Help()
	for _, want := range []string{"--doctor", "--gen-config", "--structure", "Examples:", "INFOFETCH_CONFIG"} {
		if !strings.Contains(help, want) {
			t.Errorf("help missing %q", want)
		}
	}
	mods := Modules()
	for _, want := range []string{"cpu", "memory", "git", "colors"} {
		if !strings.Contains(mods, want) {
			t.Errorf("module table missing %q", want)
		}
	}
	if p := Presets(); !strings.Contains(p, "server") || !strings.Contains(p, "full") {
		t.Errorf("presets = %q", p)
	}
	if l := Logos(); !strings.Contains(l, "ubuntu") || !strings.Contains(l, "arch") {
		t.Errorf("logos = %q", l)
	}
}
