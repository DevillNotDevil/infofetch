// SPDX-License-Identifier: GPL-3.0-only
// Copyright (C) 2026 Devill

package app

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func run(t *testing.T, args ...string) (int, string, string) {
	t.Helper()
	var out, errOut bytes.Buffer
	code := Run(args, &out, &errOut)
	return code, out.String(), errOut.String()
}

func TestRunText(t *testing.T) {
	code, out, errOut := run(t, "--no-config", "--structure", "os,kernel,memory",
		"--no-title", "--logo", "none", "--no-bars")
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errOut)
	}
	for _, want := range []string{"OS", "Kernel", "Memory"} {
		if !strings.Contains(out, want) {
			t.Errorf("output missing %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "\x1b") {
		t.Error("non-TTY output contains escapes")
	}
}

func TestRunJSON(t *testing.T) {
	code, out, errOut := run(t, "--no-config", "--json", "--load-does-not-exist")
	if code != 2 {
		t.Fatalf("expected flag error, got %d: %s", code, errOut)
	}
	code, out, errOut = run(t, "--no-config", "--json")
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errOut)
	}
	var doc map[string]any
	if err := json.Unmarshal([]byte(out), &doc); err != nil {
		t.Fatalf("JSON: %v\n%s", err, out)
	}
	if doc["platform"] == "" {
		t.Error("platform missing")
	}
}

func TestRunFormat(t *testing.T) {
	code, out, errOut := run(t, "--no-config", "--format", "{os} | {kernel}")
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errOut)
	}
	if !strings.Contains(out, "|") {
		t.Errorf("format output = %q", out)
	}
	code, _, errOut = run(t, "--no-config", "--format", "{kernal}")
	if code != 2 || !strings.Contains(errOut, "kernel") {
		t.Errorf("typo: exit %d, err %q", code, errOut)
	}
}

func TestRunDoctorAndCatalogues(t *testing.T) {
	code, out, _ := run(t, "--no-config", "--doctor")
	if code != 0 || !strings.Contains(out, "PROBE") || !strings.Contains(out, "os") {
		t.Errorf("doctor exit %d:\n%s", code, out)
	}
	for _, arg := range []string{"--list-modules", "--list-logos", "--list-presets", "--list-colors"} {
		code, out, errOut := run(t, "--no-config", arg)
		if code != 0 || out == "" {
			t.Errorf("%s: exit %d, err %q", arg, code, errOut)
		}
	}
}

func TestRunGenConfig(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.ini")
	code, out, errOut := run(t, "--gen-config", "--config", path)
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errOut)
	}
	if !strings.Contains(out, path) {
		t.Errorf("gen output = %q", out)
	}
	data, err := os.ReadFile(path)
	if err != nil || !strings.Contains(string(data), "[general]") {
		t.Fatalf("config not written: %v", err)
	}
	// Refuse to overwrite without --force.
	code, _, errOut = run(t, "--gen-config", "--config", path)
	if code == 0 || !strings.Contains(errOut, "--force") {
		t.Errorf("overwrite allowed: exit %d, err %q", code, errOut)
	}
	code, _, _ = run(t, "--gen-config", "--config", path, "--force")
	if code != 0 {
		t.Errorf("--force failed with %d", code)
	}
}

func TestRunBadModule(t *testing.T) {
	code, _, errOut := run(t, "--no-config", "--structure", "os,nope")
	if code != 2 || !strings.Contains(errOut, "unknown module") {
		t.Errorf("exit %d, err %q", code, errOut)
	}
}
