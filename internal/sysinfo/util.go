// SPDX-License-Identifier: GPL-3.0-only
// Copyright (C) 2026 Devill

package sysinfo

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// readText returns a file's contents, or "" when it cannot be read.
func readText(path string) string {
	b, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	return string(b)
}

// readTrim returns a trimmed single value, with NUL bytes removed so
// device-tree strings behave.
func readTrim(path string) string {
	return strings.TrimSpace(strings.Trim(string(readText(path)), "\x00"))
}

// readInt reads a decimal integer from a sysfs-style file.
func readInt(path string) int64 {
	s := strings.TrimSpace(readText(path))
	if s == "" {
		return 0
	}
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		f, ferr := strconv.ParseFloat(s, 64)
		if ferr != nil {
			return 0
		}
		return int64(f)
	}
	return n
}

func fileExists(path string) bool {
	st, err := os.Stat(path)
	return err == nil && !st.IsDir()
}

func dirExists(path string) bool {
	st, err := os.Stat(path)
	return err == nil && st.IsDir()
}

// parseVars parses KEY=VALUE files such as os-release and locale.conf.
func parseVars(data string) map[string]string {
	out := map[string]string{}
	for _, line := range strings.Split(data, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, ";") {
			continue
		}
		if strings.HasPrefix(line, "export ") {
			line = strings.TrimSpace(strings.TrimPrefix(line, "export "))
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		k = strings.TrimSpace(k)
		v = strings.TrimSpace(v)
		if len(v) >= 2 && ((v[0] == '"' && v[len(v)-1] == '"') || (v[0] == '\'' && v[len(v)-1] == '\'')) {
			v = v[1 : len(v)-1]
		}
		v = strings.ReplaceAll(v, `\"`, `"`)
		v = strings.ReplaceAll(v, `\\`, `\`)
		out[k] = v
	}
	return out
}

// loadVars merges KEY=VALUE files, first file wins.
func loadVars(paths ...string) map[string]string {
	out := map[string]string{}
	for _, p := range paths {
		if data := readText(p); data != "" {
			for k, v := range parseVars(data) {
				if _, seen := out[k]; !seen {
					out[k] = v
				}
			}
		}
	}
	return out
}

// run executes a helper program with a timeout and returns trimmed stdout.
func run(timeout time.Duration, name string, args ...string) (string, error) {
	if _, err := exec.LookPath(name); err != nil {
		return "", err
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, name, args...)
	var buf bytes.Buffer
	cmd.Stdout = &buf
	cmd.Stderr = &buf
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return strings.TrimSpace(buf.String()), fmt.Errorf("%s: timed out", name)
		}
		return strings.TrimSpace(buf.String()), err
	}
	return strings.TrimSpace(buf.String()), nil
}

func have(name string) bool {
	_, err := exec.LookPath(name)
	return err == nil
}

var versionRE = regexp.MustCompile(`(?i)(?:version\s*|v)?(\d+(?:\.\d+){1,3})`)

// parseVersion pulls the first dotted version out of free-form output.
func parseVersion(s string) string {
	if m := versionRE.FindStringSubmatch(s); len(m) > 1 {
		return m[1]
	}
	return ""
}

// firstLine returns the first non-empty line.
func firstLine(s string) string {
	for _, l := range strings.Split(s, "\n") {
		l = strings.TrimSpace(l)
		if l != "" {
			return l
		}
	}
	return ""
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

// globDirs expands a glob and keeps directories.
func globDirs(pattern string) []string {
	items, err := filepath.Glob(pattern)
	if err != nil {
		return nil
	}
	out := make([]string, 0, len(items))
	for _, p := range items {
		if dirExists(p) {
			out = append(out, p)
		}
	}
	return out
}

func globFiles(pattern string) []string {
	items, err := filepath.Glob(pattern)
	if err != nil {
		return nil
	}
	out := make([]string, 0, len(items))
	for _, p := range items {
		if fileExists(p) {
			out = append(out, p)
		}
	}
	return out
}

func parseFloat(s string) float64 {
	f, _ := strconv.ParseFloat(strings.TrimSpace(s), 64)
	return f
}

func trimQuotes(s string) string {
	s = strings.TrimSpace(s)
	if len(s) >= 2 && ((s[0] == '"' && s[len(s)-1] == '"') || (s[0] == '\'' && s[len(s)-1] == '\'')) {
		return s[1 : len(s)-1]
	}
	return s
}

func unescapeMount(s string) string {
	return strings.NewReplacer(`\040`, " ", `\011`, "\t", `\012`, "\n", `\134`, `\`).Replace(s)
}

// readUptime parses /proc/uptime.
func readUptime() float64 {
	fields := strings.Fields(readText("/proc/uptime"))
	if len(fields) == 0 {
		return 0
	}
	return parseFloat(fields[0])
}

// nowAndUptime returns a boot timestamp, preferring /proc/stat btime.
func bootTime(uptime float64) time.Time {
	for _, line := range strings.Split(readText("/proc/stat"), "\n") {
		if strings.HasPrefix(line, "btime ") {
			if n, err := strconv.ParseInt(strings.TrimSpace(strings.TrimPrefix(line, "btime ")), 10, 64); err == nil {
				return time.Unix(n, 0)
			}
		}
	}
	if uptime > 0 {
		return time.Now().Add(-time.Duration(uptime * float64(time.Second)))
	}
	return time.Time{}
}

func archName(goarch string) string {
	switch goarch {
	case "amd64":
		return "x86_64"
	case "386":
		return "i686"
	case "arm64":
		return "aarch64"
	case "arm":
		return "armv7l"
	case "ppc64":
		return "ppc64"
	case "ppc64le":
		return "ppc64le"
	case "riscv64":
		return "riscv64"
	case "s390x":
		return "s390x"
	case "loong64":
		return "loongarch64"
	default:
		return goarch
	}
}
