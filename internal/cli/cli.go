// SPDX-License-Identifier: GPL-3.0-only
// Copyright (C) 2026 Devill

// Package cli parses InfoFetch's command line. It performs no detection and
// does not touch configuration files; app applies the resulting overrides.
package cli

import (
	"flag"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/DevillNotDevil/infofetch/internal/config"
	"github.com/DevillNotDevil/infofetch/internal/field"
	"github.com/DevillNotDevil/infofetch/internal/logos"
	"github.com/DevillNotDevil/infofetch/internal/style"
	"github.com/DevillNotDevil/infofetch/internal/version"
)

// Flags is the raw result of parsing argv.
type Flags struct {
	Set map[string]bool

	ConfigPath string
	NoConfig   bool

	Logo         string
	NoLogo       bool
	LogoPosition string
	LogoPadding  int
	Color        string
	Accent       string
	KeyColor     string
	ValueColor   string
	TitleColor   string
	Separator    string
	KeyWidth     int
	Width        int
	NoWrap       bool
	NoUnicode    bool
	NoTitle      bool
	NoBars       bool
	BarWidth     int
	TempUnit     string
	UptimeFormat string
	UsersMax     int

	Structure string
	Add       []string
	Remove    []string
	Preset    string

	DiskFolders string
	DiskAll     bool
	PublicIP    bool
	CPUUsage    bool
	Git         bool
	GitDirty    bool

	JSON        bool
	Format      string
	Doctor      bool
	ListModules bool
	ListLogos   bool
	ListPresets bool
	ListColors  bool
	GenConfig   bool
	PrintConfig bool
	Force       bool
	ShowVersion bool
	ShowHelp    bool

	Positional []string
}

type stringList []string

func (s *stringList) String() string { return strings.Join(*s, ",") }
func (s *stringList) Set(v string) error {
	*s = append(*s, v)
	return nil
}

// Parse reads argv (without the program name).
func Parse(args []string) (*Flags, error) {
	f := &Flags{Set: map[string]bool{}}
	fs := flag.NewFlagSet("infofetch", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	fs.StringVar(&f.ConfigPath, "config", "", "read configuration from this file")
	fs.BoolVar(&f.NoConfig, "no-config", false, "ignore configuration files")
	fs.BoolVar(&f.Force, "force", false, "overwrite existing files (with --gen-config)")

	fs.StringVar(&f.Logo, "logo", "", "logo name, 'auto', 'none', or a path")
	fs.BoolVar(&f.NoLogo, "no-logo", false, "hide the logo (same as --logo none)")
	fs.StringVar(&f.LogoPosition, "logo-position", "", "left, right, top or none")
	fs.IntVar(&f.LogoPadding, "logo-padding", 0, "spaces between logo and text")
	fs.StringVar(&f.Color, "color", "", "auto, always or never")
	fs.StringVar(&f.Accent, "accent", "", "accent colour (name, #rrggbb, ansi:N)")
	fs.StringVar(&f.KeyColor, "key-color", "", "key colour")
	fs.StringVar(&f.ValueColor, "value-color", "", "value colour")
	fs.StringVar(&f.TitleColor, "title-color", "", "title colour")
	fs.StringVar(&f.Separator, "separator", "", "text between key and value")
	fs.IntVar(&f.KeyWidth, "key-width", 0, "fixed key column width (0 = auto)")
	fs.IntVar(&f.Width, "width", 0, "output width (0 = terminal)")
	fs.BoolVar(&f.NoWrap, "no-wrap", false, "never wrap long values")
	fs.BoolVar(&f.NoUnicode, "no-unicode", false, "use ASCII-only glyphs")
	fs.BoolVar(&f.NoTitle, "no-title", false, "hide the user@host heading")
	fs.BoolVar(&f.NoBars, "no-bars", false, "hide usage bars")
	fs.IntVar(&f.BarWidth, "bar-width", 0, "usage bar width in cells")
	fs.StringVar(&f.TempUnit, "temp-unit", "", "c, f or k")
	fs.StringVar(&f.UptimeFormat, "uptime-format", "", "human, short or seconds")
	fs.IntVar(&f.UsersMax, "users-max", 0, "maximum usernames to list")

	fs.StringVar(&f.Structure, "structure", "", "comma-separated module list")
	var add, remove stringList
	fs.Var(&add, "add", "add a module (repeatable)")
	fs.Var(&remove, "remove", "remove a module (repeatable)")
	fs.StringVar(&f.Preset, "preset", "", "default, minimal, server, gaming, dev or full")

	fs.StringVar(&f.DiskFolders, "disk-folders", "", "comma-separated mount points")
	fs.BoolVar(&f.DiskAll, "disk-all", false, "show every real filesystem")
	fs.BoolVar(&f.PublicIP, "public-ip", false, "look up the public IP address")
	fs.BoolVar(&f.CPUUsage, "cpu-usage", false, "sample CPU utilisation")
	fs.BoolVar(&f.Git, "git", false, "show the current git repository")
	fs.BoolVar(&f.GitDirty, "git-dirty", false, "check whether the git tree is dirty")

	fs.BoolVar(&f.JSON, "json", false, "write JSON")
	fs.StringVar(&f.Format, "format", "", "render a template of {module} placeholders")
	fs.BoolVar(&f.Doctor, "doctor", false, "show detection diagnostics")
	fs.BoolVar(&f.ListModules, "list-modules", false, "list modules and exit")
	fs.BoolVar(&f.ListLogos, "list-logos", false, "list logos and exit")
	fs.BoolVar(&f.ListPresets, "list-presets", false, "list presets and exit")
	fs.BoolVar(&f.ListColors, "list-colors", false, "list colour names and exit")
	fs.BoolVar(&f.GenConfig, "gen-config", false, "write a starter configuration")
	fs.BoolVar(&f.PrintConfig, "print-config", false, "print the effective configuration")
	fs.BoolVar(&f.ShowVersion, "version", false, "print version information")
	fs.BoolVar(&f.ShowVersion, "v", false, "alias of --version")
	fs.BoolVar(&f.ShowHelp, "help", false, "show help")
	fs.BoolVar(&f.ShowHelp, "h", false, "alias of --help")

	if err := fs.Parse(args); err != nil {
		if strings.Contains(err.Error(), "help requested") {
			f.ShowHelp = true
			return f, nil
		}
		return nil, fmt.Errorf("%w (try --help)", err)
	}
	fs.Visit(func(fl *flag.Flag) { f.Set[fl.Name] = true })
	f.Add = add
	f.Remove = remove
	f.Positional = fs.Args()
	return f, nil
}

// ModuleList resolves structure/add/remove and positional modules after config
// merging. add and remove accept commas and spaces.
func (f *Flags) ModuleList(current []string) []string {
	out := append([]string(nil), current...)
	if len(f.Positional) > 0 {
		out = nil
		for _, a := range f.Positional {
			out = append(out, SplitList(a)...)
		}
	}
	if f.Set["structure"] {
		out = SplitList(f.Structure)
	}
	for _, a := range f.Add {
		out = append(out, SplitList(a)...)
	}
	remove := map[string]bool{}
	for _, r := range f.Remove {
		for _, id := range SplitList(r) {
			remove[id] = true
		}
	}
	if len(remove) > 0 {
		kept := out[:0]
		for _, id := range out {
			if !remove[id] {
				kept = append(kept, id)
			}
		}
		out = kept
	}
	return out
}

// SplitList splits comma, semicolon and whitespace separated names.
func SplitList(s string) []string {
	return strings.FieldsFunc(s, func(r rune) bool {
		return r == ',' || r == ';' || r == ' ' || r == '\t'
	})
}

// ApplyOverrides writes only the flags the user actually set into cfg.
func ApplyOverrides(cfg *config.Config, f *Flags) error {
	set := func(name string) bool { return f.Set[name] }
	if set("logo") {
		cfg.Logo = f.Logo
	}
	if set("no-logo") && f.NoLogo {
		cfg.Logo = "none"
	}
	if set("logo-position") {
		cfg.LogoPosition = f.LogoPosition
	}
	if set("logo-padding") {
		cfg.LogoPadding = f.LogoPadding
	}
	if set("color") {
		cfg.Color = f.Color
	}
	if set("accent") {
		cfg.Accent = f.Accent
	}
	if set("key-color") {
		cfg.KeyColor = f.KeyColor
	}
	if set("value-color") {
		cfg.ValueColor = f.ValueColor
	}
	if set("title-color") {
		cfg.TitleColor = f.TitleColor
	}
	if set("separator") {
		cfg.Separator = f.Separator
	}
	if set("key-width") {
		cfg.KeyWidth = f.KeyWidth
	}
	if set("width") {
		cfg.Width = f.Width
	}
	if set("no-wrap") {
		cfg.Wrap = !f.NoWrap
	}
	if set("no-unicode") {
		cfg.Unicode = !f.NoUnicode
	}
	if set("no-title") {
		cfg.ShowTitle = !f.NoTitle
	}
	if set("no-bars") {
		cfg.Bars = !f.NoBars
	}
	if set("bar-width") {
		cfg.BarWidth = f.BarWidth
	}
	if set("temp-unit") {
		cfg.TempUnit = f.TempUnit
	}
	if set("uptime-format") {
		cfg.UptimeFormat = f.UptimeFormat
	}
	if set("users-max") {
		cfg.UsersMax = f.UsersMax
	}
	if set("disk-folders") {
		cfg.DiskFolders = SplitList(f.DiskFolders)
	}
	if set("disk-all") {
		cfg.DiskAll = f.DiskAll
	}
	if set("public-ip") {
		cfg.PublicIP = f.PublicIP
	}
	if set("cpu-usage") {
		cfg.CPUUsage = f.CPUUsage
	}
	if set("git") {
		cfg.Git = f.Git
	}
	if set("git-dirty") {
		cfg.GitDirty = f.GitDirty
	}
	if set("preset") {
		if err := cfg.ApplyPreset(f.Preset); err != nil {
			return err
		}
	}
	cfg.Structure = f.ModuleList(cfg.Structure)
	return cfg.Validate()
}

// Help is the full --help text.
func Help() string {
	var b strings.Builder
	b.WriteString(version.Name + " " + version.Short() + " — detailed, fast system information\n\n")
	b.WriteString("Usage:\n  infofetch [options] [module ...]\n\n")
	b.WriteString("Layout:\n")
	b.WriteString("  --logo NAME            auto, none, small, a distro or a file path\n")
	b.WriteString("  --no-logo              hide the logo (same as --logo none)\n")
	b.WriteString("  --logo-position POS    left (default), right, top or none\n")
	b.WriteString("  --logo-padding N       spaces between logo and text (default 3)\n")
	b.WriteString("  --no-title             hide the user@host heading\n")
	b.WriteString("  --separator TEXT       key/value separator\n")
	b.WriteString("  --key-width N          fixed key column (0 = auto)\n")
	b.WriteString("  --width N              output width (0 = terminal)\n")
	b.WriteString("  --no-wrap              do not wrap long values\n")
	b.WriteString("  --no-unicode           ASCII-only underline and bars\n")
	b.WriteString("  --no-bars, --bar-width N\n\n")
	b.WriteString("Colour:\n")
	b.WriteString("  --color MODE           auto (default), always or never\n")
	b.WriteString("  --accent COLOUR        auto or a name / #rrggbb / ansi:N\n")
	b.WriteString("  --key-color, --value-color, --title-color COLOUR\n")
	b.WriteString("  --list-colors          show supported colour names\n\n")
	b.WriteString("Modules:\n")
	b.WriteString("  --structure LIST       comma-separated module list\n")
	b.WriteString("  --add LIST             add modules (repeatable)\n")
	b.WriteString("  --remove LIST          remove modules (repeatable)\n")
	b.WriteString("  --preset NAME          default, minimal, server, gaming, dev, full\n")
	b.WriteString("  --list-modules         list every module\n")
	b.WriteString("  --disk-folders LIST    mount points for the disk module\n")
	b.WriteString("  --disk-all             include every real filesystem\n")
	b.WriteString("  --public-ip            opt in to an external IP lookup\n")
	b.WriteString("  --cpu-usage            sample CPU utilisation (~150 ms)\n")
	b.WriteString("  --git, --git-dirty     show the current repository\n\n")
	b.WriteString("Output:\n")
	b.WriteString("  --json                 machine-readable output\n")
	b.WriteString("  --format TEMPLATE      e.g. '{os} {kernel} {memory}'\n")
	b.WriteString("  --temp-unit c|f|k      temperature unit\n")
	b.WriteString("  --uptime-format FMT    human, short or seconds\n")
	b.WriteString("  --users-max N          usernames to list (default 4)\n\n")
	b.WriteString("Configuration:\n")
	b.WriteString("  --config PATH          use this file\n")
	b.WriteString("  --no-config            ignore config files\n")
	b.WriteString("  --gen-config           write a starter config\n")
	b.WriteString("  --force                overwrite with --gen-config\n")
	b.WriteString("  --print-config         print the effective config\n\n")
	b.WriteString("Diagnostics:\n")
	b.WriteString("  --doctor               show probes, timings and terminal details\n")
	b.WriteString("  --list-logos, --list-presets\n")
	b.WriteString("  -v, --version          print version\n")
	b.WriteString("  -h, --help             show this help\n\n")
	b.WriteString("Environment:\n")
	b.WriteString("  INFOFETCH_CONFIG       configuration path\n")
	b.WriteString("  NO_COLOR               disable colour\n")
	b.WriteString("  CLICOLOR_FORCE         force colour\n")
	b.WriteString("  COLUMNS, LINES         terminal size override\n\n")
	b.WriteString("Examples:\n")
	b.WriteString("  infofetch\n")
	b.WriteString("  infofetch --preset full --logo arch\n")
	b.WriteString("  infofetch os kernel memory disk --no-title\n")
	b.WriteString("  infofetch --format '{os} · {kernel} · {cpu}'\n")
	b.WriteString("  infofetch --json | jq .fields\n\n")
	b.WriteString("Config: " + config.DefaultPath() + "\n")
	return b.String()
}

// Modules renders the --list-modules table.
func Modules() string {
	var b strings.Builder
	b.WriteString("ID              NAME            DESCRIPTION\n")
	for _, d := range field.Registry {
		fmt.Fprintf(&b, "%-15s %-15s %s\n", d.ID, d.Label, d.Summary)
	}
	b.WriteString("\nUse with --structure, --add, --remove or a format template.\n")
	return b.String()
}

// Logos renders the --list-logos output.
func Logos() string {
	names := logos.List()
	var b strings.Builder
	b.WriteString("Built-in logos:\n")
	for _, name := range names {
		b.WriteString("  " + name + "\n")
	}
	b.WriteString("\nCustom logos live in ~/.config/infofetch/logos/NAME.txt\n")
	return b.String()
}

// Presets renders every preset with its module list.
func Presets() string {
	var b strings.Builder
	for _, name := range config.PresetNames() {
		c := config.Default()
		_ = c.ApplyPreset(name)
		fmt.Fprintf(&b, "%-8s %s\n", name, strings.Join(c.Structure, ", "))
	}
	return b.String()
}

// Colours renders a swatch for every supported colour name.
func Colours(theme style.Theme) string {
	var b strings.Builder
	b.WriteString("Colour names (pass to --accent, --key-color, ...):\n")
	for _, name := range style.Names() {
		c, err := style.Parse(name)
		if err != nil {
			continue
		}
		fmt.Fprintf(&b, "  %-10s %s  %s\n", name, c.Hex(), theme.Paint("████", style.Style{FG: c, HasFG: true}))
	}
	return b.String()
}

// Value is a small helper for tests and callers that need a flag default.
func Value(f *Flags, name string) string {
	if !f.Set[name] {
		return ""
	}
	switch name {
	case "logo":
		return f.Logo
	case "logo-position":
		return f.LogoPosition
	case "color":
		return f.Color
	}
	return ""
}

// ParseInt exists so callers can validate numeric strings without duplicating
// the error wording.
func ParseInt(name, value string) (int, error) {
	n, err := strconv.Atoi(value)
	if err != nil {
		return 0, fmt.Errorf("%s expects a number, got %q", name, value)
	}
	return n, nil
}
