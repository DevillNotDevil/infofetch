// SPDX-License-Identifier: GPL-3.0-only
// Copyright (C) 2026 Devill

package render

import (
	"encoding/json"
	"time"

	"github.com/DevillNotDevil/infofetch/internal/config"
	"github.com/DevillNotDevil/infofetch/internal/field"
	"github.com/DevillNotDevil/infofetch/internal/sysinfo"
)

// Trace is the machine-readable form of one detection probe.
type Trace struct {
	Name       string `json:"name"`
	Source     string `json:"source"`
	Found      bool   `json:"found"`
	DurationMS int64  `json:"duration_ms"`
	Error      string `json:"error,omitempty"`
}

// Document is the JSON output schema. It is stable: new keys may be added but
// existing ones keep their names and types.
type Document struct {
	GeneratedAt time.Time      `json:"generated_at"`
	Title       string         `json:"title"`
	User        string         `json:"user"`
	Host        string         `json:"host"`
	Platform    string         `json:"platform"`
	OS          sysinfo.OS     `json:"os"`
	Kernel      sysinfo.Kernel `json:"kernel"`
	UptimeSecs  float64        `json:"uptime_seconds"`
	BootTime    *time.Time     `json:"boot_time,omitempty"`
	Fields      []field.Field  `json:"fields"`
	Detection   []Trace        `json:"detection,omitempty"`
	System      *sysinfo.Info  `json:"system,omitempty"`
}

// JSON renders the snapshot as indented JSON.
func JSON(info *sysinfo.Info, fields []field.Field, cfg config.Config) ([]byte, error) {
	doc := Document{
		GeneratedAt: time.Now(),
		Title:       ExpandTitle(cfg.Title, info),
		User:        info.User,
		Host:        info.Hostname,
		Platform:    info.Platform,
		OS:          info.OS,
		Kernel:      info.Kernel,
		UptimeSecs:  info.UptimeSeconds,
		Fields:      fields,
		System:      info,
	}
	if !info.BootTime.IsZero() {
		boot := info.BootTime
		doc.BootTime = &boot
	}
	for _, tr := range info.Traces {
		item := Trace{
			Name:       tr.Name,
			Source:     tr.Source,
			Found:      tr.Found,
			DurationMS: tr.Duration.Milliseconds(),
		}
		if tr.Err != nil {
			item.Error = tr.Err.Error()
		}
		doc.Detection = append(doc.Detection, item)
	}
	if doc.Fields == nil {
		doc.Fields = []field.Field{}
	}
	return json.MarshalIndent(doc, "", "  ")
}
