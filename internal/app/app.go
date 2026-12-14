// SPDX-License-Identifier: GPL-3.0-only
// Copyright (C) 2026 Devill

// Package app wires the command line, configuration, detection and rendering.
package app

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/DevillNotDevil/infofetch/internal/cli"
	"github.com/DevillNotDevil/infofetch/internal/config"
	"github.com/DevillNotDevil/infofetch/internal/field"
	"github.com/DevillNotDevil/infofetch/internal/logos"
	"github.com/DevillNotDevil/infofetch/internal/render"
	"github.com/DevillNotDevil/infofetch/internal/style"
	"github.com/DevillNotDevil/infofetch/internal/sysinfo"
	"github.com/DevillNotDevil/infofetch/internal/term"
	"github.com/DevillNotDevil/infofetch/internal/version"
)

// Run executes one InfoFetch invocation and returns a process exit code.
func Run(args []string, stdout, stderr io.Writer) int {
	flags, err := cli.Parse(args)
	if err != nil {
		fmt.Fprintf(stderr, "%s: %v\n", version.Slug, err)
		return 2
	}
	if flags.ShowHelp {
		fmt.Fprint(stdout, cli.Help())
		return 0
	}
	if flags.ShowVersion {
		fmt.Fprintln(stdout, version.Full())
		return 0
	}

	theme := currentTheme(modeFromFlags(flags))

	switch {
	case flags.ListModules:
		fmt.Fprint(stdout, cli.Modules())
		return 0
	case flags.ListLogos:
		fmt.Fprint(stdout, cli.Logos())
		return 0
	case flags.ListPresets:
		fmt.Fprint(stdout, cli.Presets())
		return 0
	case flags.ListColors:
		fmt.Fprint(stdout, cli.Colours(theme))
		return 0
	}

	cfg := config.Default()
	loadedPath := flags.ConfigPath
	if !flags.GenConfig {
		var configErr error
		loadedPath, configErr = loadConfig(&cfg, flags)
		if configErr != nil {
			fmt.Fprintf(stderr, "%s: %v\n", version.Slug, configErr)
			return 1
		}
	}
	if err := cli.ApplyOverrides(&cfg, flags); err != nil {
		fmt.Fprintf(stderr, "%s: %v (try --help)\n", version.Slug, err)
		return 2
	}
	cfg.LogoPadding = maxInt(cfg.LogoPadding, 0)
	expandPaths(&cfg)

	if flags.GenConfig {
		if err := writeConfig(cfg, flags, loadedPath, stdout); err != nil {
			fmt.Fprintf(stderr, "%s: %v\n", version.Slug, err)
			return 1
		}
		return 0
	}
	if flags.PrintConfig {
		fmt.Fprint(stdout, cfg.Render())
		return 0
	}
	if flags.JSON && flags.Format != "" {
		fmt.Fprintf(stderr, "%s: --json and --format cannot be combined\n", version.Slug)
		return 2
	}

	// Validate a format template before spending time on detection.
	if flags.Format != "" {
		if err := render.ValidateFormat(flags.Format); err != nil {
			fmt.Fprintf(stderr, "%s: %v\n", version.Slug, err)
			return 2
		}
	}

	theme = currentTheme(cfg.Color)
	width := cfg.Width
	if width <= 0 {
		width = term.Width()
	}

	info := sysinfo.Detect(sysinfo.Options{
		PublicIP:    cfg.PublicIP,
		CPUUsage:    cfg.CPUUsage,
		DiskFolders: cfg.DiskFolders,
		DiskAll:     cfg.DiskAll,
		Git:         cfg.Git,
		GitDirty:    cfg.GitDirty,
	})

	if flags.Doctor {
		fmt.Fprint(stdout, doctorReport(info, cfg, theme, width, loadedPath))
		return 0
	}

	fields, err := field.Build(cfg.Structure, info, field.Options{
		TempUnit:     cfg.TempUnit,
		UptimeFormat: cfg.UptimeFormat,
		UsersMax:     cfg.UsersMax,
	})
	if err != nil {
		fmt.Fprintf(stderr, "%s: %v (try --list-modules)\n", version.Slug, err)
		return 2
	}

	switch {
	case flags.JSON:
		data, err := render.JSON(info, fields, cfg)
		if err != nil {
			fmt.Fprintf(stderr, "%s: %v\n", version.Slug, err)
			return 1
		}
		fmt.Fprintln(stdout, string(data))
	case flags.Format != "":
		out, err := render.Format(flags.Format, info, fields, cfg)
		if err != nil {
			fmt.Fprintf(stderr, "%s: %v\n", version.Slug, err)
			return 2
		}
		fmt.Fprintln(stdout, out)
	default:
		fmt.Fprint(stdout, render.Text(info, fields, render.Options{
			Config: cfg,
			Theme:  theme,
			Width:  width,
			Height: term.Height(),
		}))
	}
	return 0
}

// loadConfig resolves and merges the configuration file.
func loadConfig(cfg *config.Config, flags *cli.Flags) (string, error) {
	if flags.NoConfig {
		return "", nil
	}
	path, optional := config.ResolvePath(flags.ConfigPath)
	if path == "" {
		return "", nil
	}
	if _, err := os.Stat(path); err != nil {
		if os.IsNotExist(err) && optional {
			return "", nil
		}
		return path, fmt.Errorf("config %s: %w", path, err)
	}
	if err := cfg.ApplyFile(path); err != nil {
		return path, err
	}
	return path, nil
}

func modeFromFlags(flags *cli.Flags) string {
	if flags.Set["color"] {
		return flags.Color
	}
	return "auto"
}

func currentTheme(mode string) style.Theme {
	enabled := term.ColorEnabled(os.Stdout, mode)
	depth := term.Depth()
	if enabled && depth == 0 {
		depth = style.Depth16
	}
	if !enabled {
		depth = style.DepthNone
	}
	return style.Theme{Enabled: enabled, Depth: depth}
}

func expandPaths(cfg *config.Config) {
	cfg.Logo = expandHome(cfg.Logo)
	for i := range cfg.Structure {
		cfg.Structure[i] = strings.TrimSpace(cfg.Structure[i])
	}
	folders := cfg.DiskFolders[:0]
	for _, f := range cfg.DiskFolders {
		if f = expandHome(f); f != "" {
			folders = append(folders, f)
		}
	}
	cfg.DiskFolders = folders
}

func expandHome(p string) string {
	if p == "" || p[0] != '~' {
		return p
	}
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return p
	}
	if p == "~" {
		return home
	}
	if strings.HasPrefix(p, "~/") {
		return filepath.Join(home, p[2:])
	}
	return p
}

func writeConfig(cfg config.Config, flags *cli.Flags, loadedPath string, stdout io.Writer) error {
	target := loadedPath
	if flags.ConfigPath != "" {
		target = flags.ConfigPath
	}
	if target == "" {
		target = config.DefaultPath()
	}
	if target == "" {
		return fmt.Errorf("cannot determine a config path; pass --config")
	}
	if target == "-" {
		_, err := io.WriteString(stdout, config.Generate())
		return err
	}
	if _, err := os.Stat(target); err == nil && !flags.Force {
		return fmt.Errorf("%s exists (use --force to overwrite)", target)
	}
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(target, []byte(config.Generate()), 0o644); err != nil {
		return err
	}
	fmt.Fprintf(stdout, "Wrote %s\n", target)
	return nil
}

func doctorReport(info *sysinfo.Info, cfg config.Config, theme style.Theme, width int, loadedPath string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s %s\n", version.Name, version.Short())
	fmt.Fprintf(&b, "Go %s, %s/%s, built %s\n", runtime.Version(), runtime.GOOS, runtime.GOARCH, buildDate())
	if loadedPath != "" {
		fmt.Fprintf(&b, "Config:  %s (loaded)\n", loadedPath)
	} else if path := config.DefaultPath(); path != "" {
		fmt.Fprintf(&b, "Config:  %s (not loaded)\n", path)
	}
	depth := "none"
	switch {
	case theme.Depth >= style.DepthTrue:
		depth = "24-bit"
	case theme.Depth >= style.Depth256:
		depth = "256"
	case theme.Depth >= style.Depth16:
		depth = "16"
	}
	colour := "off"
	if theme.Enabled {
		colour = "on"
	}
	fmt.Fprintf(&b, "Output:  %dx%d, colour %s (%s), TERM=%q COLORTERM=%q\n",
		width, term.Height(), colour, depth, os.Getenv("TERM"), os.Getenv("COLORTERM"))
	fmt.Fprintf(&b, "Site:    %s, terminal %s, shell %s, session %s\n",
		firstNonEmpty(info.OS.Pretty, info.Platform),
		firstNonEmpty(info.Terminal.Name, info.Terminal.Term),
		info.Shell.Name, info.Desktop.SessionType)
	fmt.Fprintf(&b, "Modules: %d in structure, %d in registry\n\n", len(cfg.Structure), len(field.Registry))

	b.WriteString("PROBE               RESULT   TIME      SOURCE\n")
	for _, tr := range info.Traces {
		result := "missing"
		if tr.Err != nil {
			result = "error"
		} else if tr.Found {
			result = "found"
		}
		fmt.Fprintf(&b, "%-19s %-8s %-9s %s\n", tr.Name, result, fmt.Sprintf("%.2fms", float64(tr.Duration.Microseconds())/1000), tr.Source)
		if tr.Err != nil {
			fmt.Fprintf(&b, "  error: %v\n", tr.Err)
		}
	}
	var skipped []string
	if !cfg.PublicIP {
		skipped = append(skipped, "public ip")
	}
	if !cfg.CPUUsage {
		skipped = append(skipped, "cpu usage")
	}
	if !cfg.Git {
		skipped = append(skipped, "git")
	}
	if len(skipped) > 0 {
		fmt.Fprintf(&b, "\nSkipped opt-in probes: %s\n", strings.Join(skipped, ", "))
	}
	b.WriteString("\nLogos:  " + strings.Join(logos.List(), ", ") + "\n")
	return b.String()
}

func buildDate() string {
	if version.BuildDate != "" {
		return version.BuildDate
	}
	return "source build"
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return "unknown"
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
