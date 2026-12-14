// SPDX-License-Identifier: GPL-3.0-only
// Copyright (C) 2026 Devill

// Package style parses colours and paints text with ANSI escapes.
package style

import (
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
)

// Depths understood by the renderer.
const (
	DepthNone = 0
	Depth16   = 16
	Depth256  = 256
	DepthTrue = 1 << 24
)

// RGB is a 24-bit colour.
type RGB struct{ R, G, B uint8 }

// Hex renders the colour as #rrggbb.
func (c RGB) Hex() string { return fmt.Sprintf("#%02x%02x%02x", c.R, c.G, c.B) }

// IsZero reports whether the colour is pure black.
func (c RGB) IsZero() bool { return c.R == 0 && c.G == 0 && c.B == 0 }

// Mix linearly blends a and b. t=0 returns a, t=1 returns b.
func Mix(a, b RGB, t float64) RGB {
	t = math.Max(0, math.Min(1, t))
	lerp := func(x, y uint8) uint8 {
		return uint8(float64(x) + (float64(y)-float64(x))*t + 0.5)
	}
	return RGB{lerp(a.R, b.R), lerp(a.G, b.G), lerp(a.B, b.B)}
}

// Lighten moves a colour toward white.
func Lighten(c RGB, t float64) RGB { return Mix(c, RGB{255, 255, 255}, t) }

// Darken moves a colour toward black.
func Darken(c RGB, t float64) RGB { return Mix(c, RGB{0, 0, 0}, t) }

// Style describes how a fragment should be painted.
type Style struct {
	FG    RGB
	HasFG bool
	BG    RGB
	HasBG bool
	Bold  bool
	Dim   bool
}

// Theme carries the capabilities of the output stream.
type Theme struct {
	Enabled bool
	Depth   int
}

// Paint wraps text in ANSI escapes according to the theme. Text that already
// contains escapes is passed through untouched when colour is disabled.
func (t Theme) Paint(text string, s Style) string {
	if !t.Enabled || text == "" {
		return text
	}
	var codes []string
	if s.Bold {
		codes = append(codes, "1")
	}
	if s.Dim {
		codes = append(codes, "2")
	}
	if s.HasFG && t.Depth != DepthNone {
		codes = append(codes, t.fgCode(s.FG))
	}
	if s.HasBG && t.Depth != DepthNone {
		codes = append(codes, t.bgCode(s.BG))
	}
	if len(codes) == 0 {
		return text
	}
	return "\x1b[" + strings.Join(codes, ";") + "m" + text + "\x1b[0m"
}

func (t Theme) bgCode(c RGB) string {
	switch {
	case t.Depth >= DepthTrue:
		return fmt.Sprintf("48;2;%d;%d;%d", c.R, c.G, c.B)
	case t.Depth >= Depth256:
		return "48;5;" + strconv.Itoa(To256(c))
	default:
		return strconv.Itoa(To16(c) + 10)
	}
}

func (t Theme) fgCode(c RGB) string {
	switch {
	case t.Depth >= DepthTrue:
		return fmt.Sprintf("38;2;%d;%d;%d", c.R, c.G, c.B)
	case t.Depth >= Depth256:
		return "38;5;" + strconv.Itoa(To256(c))
	default:
		return strconv.Itoa(To16(c))
	}
}

// To256 maps a colour onto the xterm 256-colour cube.
func To256(c RGB) int {
	if c.R == c.G && c.G == c.B {
		if c.R < 8 {
			return 16
		}
		if c.R > 248 {
			return 231
		}
		return 232 + int((float64(c.R)-8)*24/247+0.5)
	}
	q := func(v uint8) int {
		return int(math.Round(float64(v) / 255 * 5))
	}
	return 16 + 36*q(c.R) + 6*q(c.G) + q(c.B)
}

// To16 maps a colour onto the classic 16-colour palette.
func To16(c RGB) int {
	table := Palette16
	best, bestDist := 0, math.MaxFloat64
	for i, p := range table {
		dr := float64(c.R) - float64(p.R)
		dg := float64(c.G) - float64(p.G)
		db := float64(c.B) - float64(p.B)
		d := 0.2126*dr*dr + 0.7152*dg*dg + 0.0722*db*db
		if d < bestDist {
			best, bestDist = i, d
		}
	}
	// Convert palette index to an SGR foreground code (30-37, 90-97).
	if best < 8 {
		return 30 + best
	}
	return 90 + best - 8
}

// Palette16 is the classic ANSI palette used for the colours module.
var Palette16 = []RGB{
	{0x1c, 0x1c, 0x1c}, {0xe0, 0x5a, 0x5a}, {0x4e, 0xc9, 0x6b}, {0xe5, 0xc0, 0x5a},
	{0x3b, 0x82, 0xf6}, {0xb8, 0x6b, 0xe0}, {0x22, 0xb8, 0xd3}, {0xd8, 0xd8, 0xd8},
	{0x6b, 0x72, 0x80}, {0xff, 0x7a, 0x7a}, {0x7d, 0xe8, 0x9a}, {0xff, 0xe0, 0x7a},
	{0x6b, 0xa8, 0xff}, {0xd8, 0x9b, 0xff}, {0x5a, 0xdd, 0xf0}, {0xff, 0xff, 0xff},
}

var named = map[string]RGB{
	"black":     {0x1c, 0x1c, 0x1c},
	"white":     {0xf2, 0xf2, 0xf2},
	"silver":    {0xc0, 0xc0, 0xc0},
	"gray":      {0x88, 0x88, 0x88},
	"grey":      {0x88, 0x88, 0x88},
	"red":       {0xf2, 0x5b, 0x5b},
	"crimson":   {0xdc, 0x14, 0x3c},
	"maroon":    {0x80, 0x00, 0x20},
	"rose":      {0xf4, 0x7a, 0x9d},
	"orange":    {0xf5, 0x9e, 0x0b},
	"peach":     {0xff, 0xb4, 0x7a},
	"gold":      {0xff, 0xd7, 0x00},
	"yellow":    {0xe5, 0xe5, 0x10},
	"lime":      {0xa3, 0xe6, 0x35},
	"green":     {0x4e, 0xc9, 0x6b},
	"emerald":   {0x10, 0xb9, 0x81},
	"mint":      {0x7f, 0xe8, 0xc4},
	"teal":      {0x14, 0xb8, 0xa6},
	"turquoise": {0x40, 0xe0, 0xd0},
	"cyan":      {0x22, 0xd3, 0xee},
	"sky":       {0x7d, 0xd3, 0xfc},
	"azure":     {0x38, 0xbd, 0xf8},
	"blue":      {0x3b, 0x82, 0xf6},
	"navy":      {0x1e, 0x3a, 0x8a},
	"indigo":    {0x63, 0x66, 0xf1},
	"purple":    {0x8b, 0x5c, 0xf6},
	"violet":    {0xa7, 0x8b, 0xfa},
	"magenta":   {0xd9, 0x46, 0xef},
	"pink":      {0xec, 0x48, 0x99},
	"brown":     {0x92, 0x40, 0x0e},
	"bronze":    {0xcd, 0x7f, 0x32},
	"slate":     {0x64, 0x74, 0x8b},
	"charcoal":  {0x36, 0x41, 0x4f},
}

// Names returns the supported colour names, sorted for display.
func Names() []string {
	out := make([]string, 0, len(named))
	for k := range named {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// Parse accepts #rgb, #rrggbb, rrggbb, "r,g,b", "ansi:N" and colour names.
func Parse(s string) (RGB, error) {
	v := strings.ToLower(strings.TrimSpace(s))
	if v == "" || v == "auto" || v == "default" {
		return RGB{}, fmt.Errorf("empty colour")
	}
	if c, ok := named[v]; ok {
		return c, nil
	}
	if strings.HasPrefix(v, "ansi:") {
		n, err := strconv.Atoi(strings.TrimPrefix(v, "ansi:"))
		if err != nil || n < 0 || n > 255 {
			return RGB{}, fmt.Errorf("invalid ANSI colour %q", s)
		}
		return ansi256(n), nil
	}
	if strings.HasPrefix(v, "#") {
		v = v[1:]
	}
	if len(v) == 3 {
		v = string([]byte{v[0], v[0], v[1], v[1], v[2], v[2]})
	}
	if len(v) == 6 {
		n, err := strconv.ParseUint(v, 16, 32)
		if err != nil {
			return RGB{}, fmt.Errorf("invalid hex colour %q", s)
		}
		return RGB{uint8(n >> 16), uint8(n >> 8), uint8(n)}, nil
	}
	if parts := strings.Split(v, ","); len(parts) == 3 {
		var vals [3]uint8
		for i, p := range parts {
			n, err := strconv.Atoi(strings.TrimSpace(p))
			if err != nil || n < 0 || n > 255 {
				return RGB{}, fmt.Errorf("invalid RGB colour %q", s)
			}
			vals[i] = uint8(n)
		}
		return RGB{vals[0], vals[1], vals[2]}, nil
	}
	return RGB{}, fmt.Errorf("unknown colour %q (try #rrggbb, r,g,b, ansi:N or a name like %q)", s, "cyan")
}

func ansi256(n int) RGB {
	if n < 16 {
		base := []RGB{
			{0x00, 0x00, 0x00}, {0x80, 0x00, 0x00}, {0x00, 0x80, 0x00}, {0x80, 0x80, 0x00},
			{0x00, 0x00, 0x80}, {0x80, 0x00, 0x80}, {0x00, 0x80, 0x80}, {0xc0, 0xc0, 0xc0},
			{0x80, 0x80, 0x80}, {0xff, 0x00, 0x00}, {0x00, 0xff, 0x00}, {0xff, 0xff, 0x00},
			{0x00, 0x00, 0xff}, {0xff, 0x00, 0xff}, {0x00, 0xff, 0xff}, {0xff, 0xff, 0xff},
		}
		return base[n]
	}
	if n >= 232 {
		v := uint8((n-232)*10 + 8)
		return RGB{v, v, v}
	}
	n -= 16
	steps := []uint8{0, 95, 135, 175, 215, 255}
	return RGB{steps[(n/36)%6], steps[(n/6)%6], steps[n%6]}
}
