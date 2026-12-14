// SPDX-License-Identifier: GPL-3.0-only
// Copyright (C) 2026 Devill

// Package render turns a system snapshot and its fields into terminal or
// machine-readable output. It knows nothing about flags or detection.
package render

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/DevillNotDevil/infofetch/internal/config"
	"github.com/DevillNotDevil/infofetch/internal/field"
	"github.com/DevillNotDevil/infofetch/internal/logos"
	"github.com/DevillNotDevil/infofetch/internal/style"
	"github.com/DevillNotDevil/infofetch/internal/sysinfo"
)

// Options controls the text renderer.
type Options struct {
	Config config.Config
	Theme  style.Theme
	Width  int
	Height int
}

type span struct {
	text string
	st   style.Style
}

type line []span

// Text renders the full fetch layout.
func Text(info *sysinfo.Info, fields []field.Field, opts Options) string {
	cfg := opts.Config
	width := opts.Width
	if width <= 0 {
		width = 80
	}
	accent := accentColour(cfg, info)
	keyColour, _ := colourOr(cfg.KeyColor, accent, true)
	valueColour, valueHas := colourOr(cfg.ValueColor, style.RGB{}, false)
	titleColour, _ := colourOr(cfg.TitleColor, accent, true)

	content := buildBody(info, fields, cfg, opts.Theme.Enabled, accent, keyColour, valueColour, valueHas)
	if cfg.ShowTitle {
		content = append(titleLines(info, cfg, titleColour), content...)
	}
	content = trimBlankEdges(content)

	logo, ok := resolveLogo(cfg, info)
	logoPosition := strings.ToLower(cfg.LogoPosition)
	if !ok || logoPosition == "none" || strings.EqualFold(cfg.Logo, "none") {
		return joinLines(wrapLines(content, width), opts.Theme)
	}

	palette := logo.Palette
	if c, err := style.Parse(cfg.LogoColor); err == nil {
		palette = []style.RGB{c, style.Lighten(c, 0.25), style.Darken(c, 0.2)}
	} else if cfg.Accent != "" && !strings.EqualFold(cfg.Accent, "auto") {
		if c, err := style.Parse(cfg.Accent); err == nil {
			palette = []style.RGB{c, style.Lighten(c, 0.25), style.Darken(c, 0.2)}
		}
	}
	logoLines := paintLogo(logo.Lines, palette)
	logoWidth := 0
	for _, l := range logoLines {
		logoWidth = maxInt(logoWidth, lineWidth(l))
	}
	pad := strings.Repeat(" ", maxInt(cfg.LogoPadding, 0))
	bodyWidth := maxInt(20, width-logoWidth-len(pad))
	if width-logoWidth-len(pad) < 24 {
		// A logo would leave too little room for values; drop it instead of
		// producing lines that ignore --width.
		return joinLines(wrapLines(content, width), opts.Theme)
	}

	switch logoPosition {
	case "right":
		content = wrapLines(content, bodyWidth)
		lineWidthBody := 0
		for _, l := range content {
			lineWidthBody = maxInt(lineWidthBody, lineWidth(l))
		}
		content = composeRight(content, lineWidthBody, logoLines, pad)
	case "top":
		content = wrapLines(content, width)
		out := make([]line, 0, len(logoLines)+1+len(content))
		out = append(out, logoLines...)
		out = append(out, nil)
		out = append(out, content...)
		content = out
	default:
		content = wrapLines(content, bodyWidth)
		content = composeLeft(content, logoLines, logoWidth, pad)
	}
	return joinLines(content, opts.Theme)
}

// buildBody converts fields into spans. Values are wrapped later so that the
// logo width can be taken into account.
func buildBody(info *sysinfo.Info, fields []field.Field, cfg config.Config, colorEnabled bool, accent, keyColour, valueColour style.RGB, valueHas bool) []line {
	keyWidth := cfg.KeyWidth
	if keyWidth <= 0 {
		for _, f := range fields {
			if f.Kind == field.KV {
				keyWidth = maxInt(keyWidth, textWidth(f.Key))
			}
		}
	}
	separator := cfg.Separator
	if !cfg.Unicode {
		separator = strings.NewReplacer("›", ">", "·", "-", "…", "...").Replace(separator)
	}

	var out []line
	for _, f := range fields {
		switch f.Kind {
		case field.Break:
			out = append(out, nil)
		case field.Colors:
			out = append(out, colourLines(cfg, colorEnabled)...)
		default:
			key := f.Key
			if p := keyWidth - textWidth(key); p > 0 {
				key += strings.Repeat(" ", p)
			}
			ln := line{
				{text: "  "},
				{text: key, st: style.Style{FG: keyColour, HasFG: true, Bold: true}},
				{text: separator},
			}
			if f.Value != "" {
				ln = append(ln, span{text: f.Value, st: style.Style{FG: valueColour, HasFG: valueHas}})
			}
			if cfg.Bars {
				if v, ok := f.Data["bar"].(bool); ok && v {
					if p, ok := percentFrom(f); ok {
						ln = append(ln, span{text: " "})
						ln = append(ln, barSpan(p, cfg, accent)...)
					}
				}
			}
			out = append(out, ln)
		}
	}
	return out
}

func trimBlankEdges(lines []line) []line {
	for len(lines) > 0 && len(lines[0]) == 0 {
		lines = lines[1:]
	}
	for len(lines) > 0 && len(lines[len(lines)-1]) == 0 {
		lines = lines[:len(lines)-1]
	}
	return lines
}

func percentFrom(f field.Field) (float64, bool) {
	if f.Data == nil {
		return 0, false
	}
	switch v := f.Data["percent"].(type) {
	case float64:
		return v, true
	case int:
		return float64(v), true
	}
	return 0, false
}

func barSpan(p float64, cfg config.Config, accent style.RGB) []span {
	width := cfg.BarWidth
	if width <= 0 {
		width = 12
	}
	if p < 0 {
		p = 0
	}
	if p > 100 {
		p = 100
	}
	filled := int(p/100*float64(width) + 0.5)
	full, empty := "█", "░"
	if !cfg.Unicode {
		full, empty = "#", "-"
	}
	out := []span{{text: "["}}
	if filled > 0 {
		out = append(out, span{text: strings.Repeat(full, filled), st: style.Style{FG: accent, HasFG: true}})
	}
	if filled < width {
		out = append(out, span{text: strings.Repeat(empty, width-filled), st: style.Style{Dim: true}})
	}
	out = append(out, span{text: "]"})
	return out
}

func colourLines(cfg config.Config, colorEnabled bool) []line {
	var top, bottom line
	for i, c := range style.Palette16 {
		var block string
		var st style.Style
		if colorEnabled && cfg.Unicode {
			block = "  "
			st = style.Style{BG: c, HasBG: true}
		} else {
			block = padLeft(itoa(i), 2) + " "
		}
		if i < 8 {
			top = append(top, span{text: block, st: st})
		} else {
			bottom = append(bottom, span{text: block, st: st})
		}
	}
	return []line{top, bottom}
}

func titleLines(info *sysinfo.Info, cfg config.Config, colour style.RGB) []line {
	title := ExpandTitle(cfg.Title, info)
	if title == "" {
		return nil
	}
	first := line{{text: "  "}, {text: title, st: style.Style{FG: colour, HasFG: true, Bold: true}}}
	out := []line{first}
	if cfg.TitleUnderline {
		ch := "─"
		if !cfg.Unicode {
			ch = "-"
		}
		out = append(out, line{{text: "  "}, {text: strings.Repeat(ch, textWidth(title)), st: style.Style{FG: colour, HasFG: true, Dim: true}}})
	}
	out = append(out, nil)
	return out
}

// ExpandTitle substitutes the supported placeholders in a title template.
func ExpandTitle(tmpl string, info *sysinfo.Info) string {
	replacer := strings.NewReplacer(
		"{user}", info.User,
		"{host}", info.Hostname,
		"{hostname}", info.Hostname,
		"{os}", info.OS.Name,
		"{distro}", info.OS.Name,
		"{kernel}", info.Kernel.Release,
		"{arch}", firstNonEmpty(info.OS.Arch, info.Kernel.Arch),
		"{shell}", info.Shell.Name,
		"{term}", info.Terminal.Name,
		"\\n", "\n",
	)
	return strings.TrimSpace(replacer.Replace(tmpl))
}

func resolveLogo(cfg config.Config, info *sysinfo.Info) (logos.Logo, bool) {
	name := strings.TrimSpace(cfg.Logo)
	if name == "" || strings.EqualFold(name, "auto") {
		ids := []string{info.OS.Logo, info.OS.ID}
		for _, part := range strings.Fields(strings.ReplaceAll(info.OS.Like, ",", " ")) {
			ids = append(ids, part)
		}
		return logos.Auto(ids...), true
	}
	logo, err := logos.Get(name)
	if err != nil {
		return logos.Logo{}, false
	}
	if strings.EqualFold(logo.Name, "none") {
		return logo, false
	}
	return logo, true
}

func paintLogo(lines []string, palette []style.RGB) []line {
	if len(palette) == 0 {
		palette = logos.DefaultPalette
	}
	out := make([]line, 0, len(lines))
	for idx, raw := range lines {
		if strings.TrimSpace(raw) == "" {
			out = append(out, nil)
			continue
		}
		if !logos.Tokens(raw) {
			c := palette[idx%len(palette)]
			out = append(out, line{{text: raw, st: style.Style{FG: c, HasFG: true}}})
			continue
		}
		var ln line
		current, has := palette[0], true
		for len(raw) > 0 {
			switch {
			case strings.HasPrefix(raw, "{c1}"):
				current, has, raw = palette[0], true, raw[4:]
			case strings.HasPrefix(raw, "{c2}"):
				current, has, raw = palette[1%len(palette)], true, raw[4:]
			case strings.HasPrefix(raw, "{c3}"):
				current, has, raw = palette[2%len(palette)], true, raw[4:]
			case strings.HasPrefix(raw, "{/}"):
				has, raw = false, raw[3:]
			case strings.HasPrefix(raw, "{reset}"):
				has, raw = false, raw[7:]
			default:
				next := strings.Index(raw, "{c")
				if next < 0 {
					ln = append(ln, span{text: raw, st: style.Style{FG: current, HasFG: has}})
					raw = ""
					break
				}
				if next > 0 {
					ln = append(ln, span{text: raw[:next], st: style.Style{FG: current, HasFG: has}})
					raw = raw[next:]
				} else {
					ln = append(ln, span{text: raw[:1], st: style.Style{FG: current, HasFG: has}})
					raw = raw[1:]
				}
			}
		}
		out = append(out, ln)
	}
	return out
}

func composeLeft(body []line, logo []line, logoWidth int, pad string) []line {
	rows := maxInt(len(body), len(logo))
	out := make([]line, 0, rows)
	for i := 0; i < rows; i++ {
		var ln line
		if i < len(logo) {
			ln = append(ln, logo[i]...)
			ln = append(ln, span{text: strings.Repeat(" ", maxInt(0, logoWidth-lineWidth(logo[i])))})
		} else {
			ln = append(ln, span{text: strings.Repeat(" ", logoWidth)})
		}
		ln = append(ln, span{text: pad})
		if i < len(body) {
			ln = append(ln, body[i]...)
		}
		out = append(out, ln)
	}
	return out
}

func composeRight(body []line, bodyWidth int, logo []line, pad string) []line {
	rows := maxInt(len(body), len(logo))
	out := make([]line, 0, rows)
	for i := 0; i < rows; i++ {
		var ln line
		if i < len(body) {
			ln = append(ln, body[i]...)
			ln = append(ln, span{text: strings.Repeat(" ", maxInt(0, bodyWidth-lineWidth(body[i])))})
		} else {
			ln = append(ln, span{text: strings.Repeat(" ", bodyWidth)})
		}
		ln = append(ln, span{text: pad})
		if i < len(logo) {
			ln = append(ln, logo[i]...)
		}
		out = append(out, ln)
	}
	return out
}

// wrapLines wraps long lines at word boundaries. Field lines keep their key
// column so continuation text stays aligned.
func wrapLines(lines []line, width int) []line {
	if width <= 0 {
		return lines
	}
	var out []line
	for _, ln := range lines {
		if lineWidth(ln) > width && hasBar(ln) {
			ln = stripBar(ln)
		}
		if lineWidth(ln) <= width || hasBar(ln) {
			out = append(out, ln)
			continue
		}
		prefix, content := splitKeyValue(ln)
		limit := width - lineWidth(prefix)
		if limit < 8 {
			out = append(out, ln)
			continue
		}
		chunks := wrapText(spansText(content), limit)
		if len(chunks) <= 1 {
			out = append(out, ln)
			continue
		}
		st := style.Style{}
		if len(content) > 0 {
			st = content[len(content)-1].st
		}
		first := append(append(line{}, prefix...), span{text: chunks[0], st: st})
		out = append(out, first)
		indent := strings.Repeat(" ", lineWidth(prefix))
		for _, chunk := range chunks[1:] {
			out = append(out, line{{text: indent}, {text: chunk, st: st}})
		}
	}
	return out
}

func hasBar(ln line) bool {
	s := spansText(ln)
	return strings.Contains(s, "[") && strings.Contains(s, "]") && (strings.Contains(s, "█") || strings.Contains(s, "#"))
}

// stripBar removes a trailing usage bar so the remaining value can wrap.
func stripBar(ln line) line {
	if len(ln) == 0 || ln[len(ln)-1].text != "]" {
		return ln
	}
	for i := len(ln) - 1; i >= 0; i-- {
		if ln[i].text == "[" {
			cut := i
			if cut > 0 && ln[cut-1].text == " " {
				cut--
			}
			return ln[:cut]
		}
	}
	return ln
}

// splitKeyValue splits a field line into its styled prefix and its value.
func splitKeyValue(ln line) (line, line) {
	if len(ln) >= 4 && ln[0].text == "  " {
		return ln[:3], ln[3:]
	}
	if len(ln) >= 2 {
		return ln[:1], ln[1:]
	}
	return ln, nil
}

func wrapText(s string, limit int) []string {
	words := strings.Fields(s)
	if len(words) == 0 {
		return []string{s}
	}
	var out []string
	cur := ""
	for _, w := range words {
		for textWidth(w) > limit {
			cut, used := 0, 0
			for cut < len(w) {
				r, size := utf8.DecodeRuneInString(w[cut:])
				rw := runeWidth(r)
				if used+rw > limit && cut > 0 {
					break
				}
				used += rw
				cut += size
			}
			if cut == 0 {
				break
			}
			if cur != "" {
				out = append(out, cur)
				cur = ""
			}
			out = append(out, w[:cut])
			w = w[cut:]
		}
		if cur == "" {
			cur = w
			continue
		}
		if textWidth(cur)+1+textWidth(w) > limit {
			out = append(out, cur)
			cur = w
		} else {
			cur += " " + w
		}
	}
	if cur != "" {
		out = append(out, cur)
	}
	return out
}

func joinLines(lines []line, theme style.Theme) string {
	var b strings.Builder
	for _, ln := range lines {
		for _, s := range ln {
			if s.text == "" {
				continue
			}
			b.WriteString(theme.Paint(s.text, s.st))
		}
		b.WriteString("\n")
	}
	return strings.TrimRight(b.String(), "\n") + "\n"
}

func spansText(ln line) string {
	var b strings.Builder
	for _, s := range ln {
		b.WriteString(s.text)
	}
	return b.String()
}

// textWidth counts printable columns, ignoring ANSI escapes and palette tokens.
func textWidth(s string) int {
	w := 0
	for i := 0; i < len(s); {
		if s[i] == 0x1b {
			i = skipEscape(s, i)
			continue
		}
		r, size := utf8.DecodeRuneInString(s[i:])
		if r == '{' {
			if end := strings.IndexByte(s[i:], '}'); end > 0 {
				switch s[i : i+end+1] {
				case "{c1}", "{c2}", "{c3}", "{/}", "{reset}":
					i += end + 1
					continue
				}
			}
		}
		w += runeWidth(r)
		i += size
	}
	return w
}

func lineWidth(ln line) int {
	w := 0
	for _, s := range ln {
		w += textWidth(s.text)
	}
	return w
}

func skipEscape(s string, i int) int {
	if i+1 < len(s) && s[i+1] == '[' {
		j := i + 2
		for j < len(s) {
			c := s[j]
			j++
			if c >= 0x40 && c <= 0x7e {
				return j
			}
		}
		return j
	}
	if i+1 < len(s) {
		return i + 2
	}
	return i + 1
}

func runeWidth(r rune) int {
	switch {
	case r == 0:
		return 0
	case unicode.Is(unicode.Mn, r) || unicode.Is(unicode.Me, r) || unicode.Is(unicode.Cf, r):
		return 0
	case isWide(r):
		return 2
	default:
		return 1
	}
}

func isWide(r rune) bool {
	return (r >= 0x1100 && r <= 0x115f) ||
		(r >= 0x2e80 && r <= 0xa4cf && r != 0x303f) ||
		(r >= 0xac00 && r <= 0xd7a3) ||
		(r >= 0xf900 && r <= 0xfaff) ||
		(r >= 0xfe10 && r <= 0xfe19) ||
		(r >= 0xfe30 && r <= 0xfe6f) ||
		(r >= 0xff00 && r <= 0xff60) ||
		(r >= 0xffe0 && r <= 0xffe6) ||
		(r >= 0x1f300 && r <= 0x1faff) ||
		(r >= 0x20000 && r <= 0x3fffd)
}

func accentColour(cfg config.Config, info *sysinfo.Info) style.RGB {
	if cfg.Accent != "" && !strings.EqualFold(cfg.Accent, "auto") {
		if c, err := style.Parse(cfg.Accent); err == nil {
			return c
		}
	}
	if info.OS.ANSI != "" {
		if c, err := style.Parse(info.OS.ANSI); err == nil {
			return c
		}
	}
	logo, ok := resolveLogo(cfg, info)
	if ok && len(logo.Palette) > 0 {
		return logo.Palette[0]
	}
	return style.RGB{R: 0x22, G: 0xd3, B: 0xee}
}

func colourOr(value string, fallback style.RGB, fallbackOn bool) (style.RGB, bool) {
	if value != "" && !strings.EqualFold(value, "auto") {
		if c, err := style.Parse(value); err == nil {
			return c, true
		}
	}
	return fallback, fallbackOn
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return ""
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var buf [8]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	return string(buf[i:])
}

func padLeft(s string, n int) string {
	if len(s) >= n {
		return s
	}
	return strings.Repeat(" ", n-len(s)) + s
}
