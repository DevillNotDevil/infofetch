// SPDX-License-Identifier: GPL-3.0-only
// Copyright (C) 2026 Devill

package render

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/DevillNotDevil/infofetch/internal/config"
	"github.com/DevillNotDevil/infofetch/internal/field"
	"github.com/DevillNotDevil/infofetch/internal/style"
	"github.com/DevillNotDevil/infofetch/internal/sysinfo"
)

func fixture() (*sysinfo.Info, []field.Field) {
	info := &sysinfo.Info{
		User:     "devill",
		Hostname: "box",
		OS:       sysinfo.OS{Name: "Ubuntu", ID: "ubuntu", Logo: "ubuntu", Pretty: "Ubuntu 24.04"},
		Kernel:   sysinfo.Kernel{Release: "6.8.0", Arch: "x86_64"},
		Memory:   sysinfo.Memory{Total: 16 << 30, Used: 8 << 30},
	}
	fields := []field.Field{
		{Module: "os", Key: "OS", Value: "Ubuntu 24.04 (x86_64)"},
		{Module: "memory", Key: "Memory", Value: "8 GiB / 16 GiB (50%)", Data: map[string]any{"percent": 50.0, "bar": true}},
		{Module: "separator", Kind: field.Break},
	}
	return info, fields
}

func TestTextWidth(t *testing.T) {
	cases := map[string]int{
		"abc":                3,
		"\x1b[31mred\x1b[0m": 3,
		"{c1}ab{c2}c{/}":     3,
		"日本語":                6,
		"e\u0301":            1,
	}
	for in, want := range cases {
		if got := textWidth(in); got != want {
			t.Errorf("textWidth(%q) = %d, want %d", in, got, want)
		}
	}
}

func TestWrapText(t *testing.T) {
	got := wrapText("alpha beta gamma delta", 12)
	want := []string{"alpha beta", "gamma delta"}
	if len(got) != len(want) {
		t.Fatalf("wrapText = %#v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("line %d = %q, want %q", i, got[i], want[i])
		}
	}
	long := wrapText("abcdefghijklmnop", 5)
	for _, line := range long {
		if textWidth(line) > 5 {
			t.Errorf("hard break produced %q", line)
		}
	}
}

func TestExpandTitle(t *testing.T) {
	info, _ := fixture()
	if got := ExpandTitle("{user}@{host} ({os})", info); got != "devill@box (Ubuntu)" {
		t.Errorf("title = %q", got)
	}
	if got := ExpandTitle("line\\nnext", info); got != "line\nnext" {
		t.Errorf("escaped title = %q", got)
	}
}

func TestText(t *testing.T) {
	info, fields := fixture()
	cfg := config.Default()
	cfg.Logo = "none"
	cfg.Bars = true
	out := Text(info, fields, Options{Config: cfg, Theme: style.Theme{Depth: style.DepthNone}, Width: 100})
	if strings.Contains(out, "\x1b") {
		t.Error("disabled theme emitted escapes")
	}
	for _, want := range []string{"devill@box", "OS", "Ubuntu 24.04", "Memory", "[█", "["} {
		if !strings.Contains(out, want) {
			t.Errorf("output missing %q:\n%s", want, out)
		}
	}
}

func TestTextLogoAndNarrowWidth(t *testing.T) {
	info, fields := fixture()
	cfg := config.Default()
	out := Text(info, fields, Options{Config: cfg, Theme: style.Theme{Depth: style.DepthNone}, Width: 100})
	if !strings.Contains(out, ".-''''-.") {
		t.Errorf("auto logo missing:\n%s", out)
	}

	out = Text(info, fields, Options{Config: cfg, Theme: style.Theme{Depth: style.DepthNone}, Width: 34})
	if strings.Contains(out, ".-''''-.") {
		t.Errorf("logo kept at narrow width:\n%s", out)
	}
	for _, line := range strings.Split(out, "\n") {
		if textWidth(line) > 34 && !strings.Contains(line, "[") {
			t.Errorf("line exceeds width: %q (%d)", line, textWidth(line))
		}
	}
}

func TestColourOutput(t *testing.T) {
	info, fields := fixture()
	cfg := config.Default()
	cfg.Logo = "none"
	cfg.Unicode = true
	out := Text(info, fields, Options{Config: cfg, Theme: style.Theme{Enabled: true, Depth: style.DepthTrue}, Width: 100})
	if !strings.Contains(out, "\x1b[") {
		t.Error("colour output has no escapes")
	}
	if !strings.Contains(out, "38;2;") {
		t.Error("truecolor output missing 38;2")
	}
}

func TestJSON(t *testing.T) {
	info, fields := fixture()
	cfg := config.Default()
	data, err := JSON(info, fields, cfg)
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]any
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	osObj, ok := doc["os"].(map[string]any)
	if !ok {
		t.Fatalf("os = %#v", doc["os"])
	}
	if osObj["pretty"] != "Ubuntu 24.04" {
		t.Errorf("os.pretty = %v (JSON tags not applied?)", osObj["pretty"])
	}
	if _, ok := doc["fields"]; !ok {
		t.Error("fields missing")
	}
	if _, ok := doc["system"]; !ok {
		t.Error("system missing")
	}
}

func TestFormat(t *testing.T) {
	info, fields := fixture()
	cfg := config.Default()
	out, err := Format("{user}@{host} | {os} | {memory}\\n", info, fields, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if out != "devill@box | Ubuntu 24.04 (x86_64) | 8 GiB / 16 GiB (50%)\n" {
		t.Errorf("format = %q", out)
	}
	if err := ValidateFormat("{os} {kernal}"); err == nil {
		t.Error("ValidateFormat accepted a typo")
	}
	if err := ValidateFormat("{unclosed"); err == nil {
		t.Error("ValidateFormat accepted an unclosed brace")
	}
}

func TestStripBar(t *testing.T) {
	_, fields := fixture()
	var ln line
	for _, f := range fields {
		if f.Module == "memory" {
			ln = line{
				{text: "  "},
				{text: "Memory"},
				{text: "  ›  "},
				{text: f.Value},
				{text: " "},
				{text: "["},
				{text: "████"},
				{text: "░░░░"},
				{text: "]"},
			}
		}
	}
	if !hasBar(ln) {
		t.Fatal("bar not detected")
	}
	got := spansText(stripBar(ln))
	if strings.Contains(got, "[") || !strings.Contains(got, "Memory") {
		t.Errorf("stripBar = %q", got)
	}
}
