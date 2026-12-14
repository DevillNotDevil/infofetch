// SPDX-License-Identifier: GPL-3.0-only
// Copyright (C) 2026 Devill

package render

import (
	"fmt"
	"strings"

	"github.com/DevillNotDevil/infofetch/internal/config"
	"github.com/DevillNotDevil/infofetch/internal/field"
	"github.com/DevillNotDevil/infofetch/internal/sysinfo"
)

// Format renders a user template such as "{os} · {kernel} · {memory}".
// Placeholders name modules; {title}, {user} and {host} are always available.
func Format(tmpl string, info *sysinfo.Info, fields []field.Field, cfg config.Config) (string, error) {
	values := map[string]string{
		"title": ExpandTitle(cfg.Title, info),
		"user":  info.User,
		"host":  info.Hostname,
		"arch":  firstNonEmpty(info.OS.Arch, info.Kernel.Arch),
	}
	seenModule := map[string]bool{}
	for _, f := range fields {
		if f.Kind != field.KV {
			continue
		}
		if seenModule[f.Module] {
			values[f.Module] += " | " + f.Value
		} else {
			values[f.Module] = f.Value
			seenModule[f.Module] = true
		}
	}

	var b strings.Builder
	for i := 0; i < len(tmpl); i++ {
		c := tmpl[i]
		switch c {
		case '\\':
			if i+1 < len(tmpl) {
				i++
				switch tmpl[i] {
				case 'n':
					b.WriteByte('\n')
				case 't':
					b.WriteByte('\t')
				default:
					b.WriteByte(tmpl[i])
				}
				continue
			}
			b.WriteByte(c)
		case '{':
			end := strings.IndexByte(tmpl[i:], '}')
			if end < 0 {
				return "", fmt.Errorf("unclosed { in format template")
			}
			name := strings.TrimSpace(tmpl[i+1 : i+end])
			if name == "" {
				return "", fmt.Errorf("empty placeholder {} in format template")
			}
			value, ok := values[name]
			if !ok {
				if field.Lookup(name) != nil || name == "arch" {
					// Known module with no data on this system: render nothing.
					value = ""
				} else if s := field.Suggest(name); s != "" {
					return "", fmt.Errorf("unknown placeholder {%s} (did you mean {%s}?)", name, s)
				} else {
					return "", fmt.Errorf("unknown placeholder {%s} (try --list-modules)", name)
				}
			}
			b.WriteString(value)
			i += end
		default:
			b.WriteByte(c)
		}
	}
	return b.String(), nil
}

// FormatModules lists the modules that can be used in a format template.
func FormatModules() []string {
	ids := field.AllIDs()
	out := make([]string, 0, len(ids)+3)
	out = append(out, "title", "user", "host")
	out = append(out, ids...)
	return out
}

// ValidateFormat checks placeholder names without needing a system snapshot.
func ValidateFormat(tmpl string) error {
	known := map[string]bool{"title": true, "user": true, "host": true, "arch": true}
	for _, d := range field.Registry {
		known[d.ID] = true
	}
	for i := 0; i < len(tmpl); i++ {
		if tmpl[i] != '{' {
			continue
		}
		end := strings.IndexByte(tmpl[i:], '}')
		if end < 0 {
			return fmt.Errorf("unclosed { in format template")
		}
		name := strings.TrimSpace(tmpl[i+1 : i+end])
		if name == "" {
			return fmt.Errorf("empty placeholder {} in format template")
		}
		if !known[name] {
			if s := field.Suggest(name); s != "" {
				return fmt.Errorf("unknown placeholder {%s} (did you mean {%s}?)", name, s)
			}
			return fmt.Errorf("unknown placeholder {%s} (try --list-modules)", name)
		}
		i += end
	}
	return nil
}
