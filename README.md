# Devill's InfoFetch

[![CI](https://github.com/DevillNotDevil/infofetch/actions/workflows/ci.yml/badge.svg)](https://github.com/DevillNotDevil/infofetch/actions/workflows/ci.yml)

A detailed, fast system-information fetch for the terminal — written from
scratch in Go, with no cgo and no third-party dependencies.

InfoFetch is inspired by the ideas behind [neofetch](https://github.com/dylanaraps/neofetch)
and [fastfetch](https://github.com/fastfetch-cli/fastfetch), but it is an
independent implementation: every probe, renderer and configuration option in
this repository was written for this project.

Example output (illustrative hardware):

```
      .-''''-.         devill@workstation
    .'  .--.  '.       ──────────────────
   /   /    \   \      OS          ›  Ubuntu 24.04.5 LTS (Noble, x86_64)
  |   |  ()  |   |     Host        ›  LENOVO ThinkPad X1 Carbon (7) · Notebook
   \   \    /   /      Kernel      ›  6.8.0-45-generic (x86_64)
    '.  '--'  .'       Uptime      ›  1 day, 2 hours
      '-....-'         Packages    ›  3,456 (dpkg), 12 (snap)
                       Shell       ›  bash 5.2.21
                       DE          ›  GNOME 46
                       WM          ›  Mutter
                       Theme       ›  Adwaita-dark
                       Resolution  ›  2560x1440 @ 165 Hz (x2)
                       Terminal    ›  kitty 0.35 (24-bit)
                       CPU         ›  Intel Core i7-1165G7 (4C/8T) @ 4.7 GHz
                       GPU         ›  Intel TigerLake-LP GT2 (driver: i915)
                       Memory      ›  8.0 GiB / 16.0 GiB (50%) [██████░░░░░░]
                       Disk (/)    ›  200 GiB / 500 GiB (40%) · ext4 [████░░░░░░░░]
                       Local IP    ›  192.168.1.5 (wlan0, Wi-Fi: home)
                       Battery     ›  72% (Discharging, 2h 30m left) · 91% health
```

## Highlights

- **Deep detection, straight from the source.** Reads `/proc`, `/sys`, DMI,
  DRM, hwmon, utmp, PCI IDs and desktop configuration directly. Optional
  helpers such as `gsettings`, `xrandr`, `hyprctl`, `iwgetid`, `lspci` and
  `systemctl` are only called when present and only when their data is needed.
- **40+ modules.** OS, firmware, board, BIOS, kernel, boot time, packages,
  shell, terminal, terminal font, DE, WM, themes, icons, cursor, UI font,
  displays, session, CPU, live CPU usage, GPUs, memory, swap, disks, local and
  public IP, battery, AC, temperatures, fans, sound, locale, timezone, users,
  processes, load, init, container, VM, git and the ANSI palette.
- **A layout that adapts.** Logo on the left, right or top; automatic width
  wrapping; optional usage bars; Unicode or strict ASCII; colour names,
  hex, RGB and 256-colour values; automatic distro accent colour.
- **Configuration that stays readable.** A small INI file with sections,
  presets (`default`, `minimal`, `server`, `gaming`, `dev`, `full`), and
  command-line overrides.
- **Machine-readable output.** Stable JSON with every structured value, plus a
  `--format` template mode for status bars and scripts.
- **Honest diagnostics.** `--doctor` shows every probe, where it looked, how
  long it took and whether it found anything.
- **Private by default.** No telemetry, no network access unless you pass
  `--public-ip`, no shelling out for data that can be read locally.

## Install

Requirements: Go 1.23 or newer to build. The resulting binary has no runtime
dependencies.

```sh
# From a checkout
make build            # -> ./bin/infofetch
sudo make install     # -> /usr/local/bin/infofetch

# Or with the Go toolchain
go install github.com/DevillNotDevil/infofetch/cmd/infofetch@latest

# Or the POSIX installer (builds, then copies)
./install.sh                # /usr/local
./install.sh --user         # ~/.local
./install.sh --prefix /opt  # custom prefix
```

Run `infofetch` for the default fetch, or `infofetch --help` for every option.

## Usage

```sh
infofetch                                  # curated default layout
infofetch --preset full                    # every available module
infofetch --preset server --no-logo        # headless-friendly view
infofetch os kernel memory disk            # positional module selection
infofetch --add gpu --add temperature      # extend the configured layout
infofetch --remove colors --no-title
infofetch --logo arch --logo-position right
infofetch --color never --no-unicode       # pipe-safe ASCII output
infofetch --format '{os} | {kernel} | {memory}'
infofetch --json | jq '.fields[] | select(.module == "memory")'
infofetch --doctor                         # probe timings and terminal details
infofetch --gen-config                     # write a starter config.ini
```

Options are grouped in `--help`; the full reference lives in
[docs/CLI.md](docs/CLI.md).

## Configuration

The default path is `$XDG_CONFIG_HOME/infofetch/config.ini` (usually
`~/.config/infofetch/config.ini`). Precedence is:

1. built-in defaults,
2. the configuration file (`--config`, `$INFOFETCH_CONFIG`, or the default),
3. command-line flags.

```ini
[general]
logo = auto
logo_position = left
accent = auto
color = auto
separator = "  ›  "
bars = true
bar_width = 12
wrap = true
temp_unit = c

[modules]
structure = title, os, host, kernel, uptime, packages, shell, cpu, gpu, memory, disk, local_ip

[disk]
folders = /, /home
all = false

[network]
public_ip = false

[cpu]
usage = false

[git]
enabled = false
dirty = false
```

Every key, default and accepted value is documented in
[docs/CONFIGURATION.md](docs/CONFIGURATION.md). A commented example is in
[examples/config.ini](examples/config.ini).

## Modules

`infofetch --list-modules` prints the canonical table. A module produces no line
when the system cannot supply the data, so the layout stays clean on servers,
containers and minimal systems. See [docs/MODULES.md](docs/MODULES.md) for the
JSON keys each module exposes.

## JSON and templates

JSON output contains the title, user, host, structured OS and kernel data, the
ordered field list (with per-module data), detection timings and the complete
system snapshot under `system`. New keys may be added, but existing names and
types are stable. See [docs/OUTPUT.md](docs/OUTPUT.md).

`--format` accepts module names as `{placeholders}`:

```sh
infofetch --format '{user}@{host}: {os} · {kernel} · {cpu} · {memory}'
```

Placeholders that are unavailable render as an empty string; unknown
placeholders are rejected with a suggestion.

## Logos

32 original ASCII logos are built in, including Ubuntu, Debian, Arch, Fedora,
Linux Mint, openSUSE, Alpine, NixOS, Gentoo, Void, Manjaro, Pop!_OS,
elementary, Zorin, Kali, EndeavourOS, Artix, Rocky, Alma, CentOS, Red Hat,
Slackware, FreeBSD, macOS, Windows, Android, Termux, Steam Deck, Raspbian and
Garuda. Drop your own art in `~/.config/infofetch/logos/NAME.txt`. The
`{c1}`, `{c2}`, `{c3}` and `{/}` tokens let a custom logo use the active
palette. See [docs/LOGOS.md](docs/LOGOS.md).

## Doctor

```sh
infofetch --doctor
```

This reports the version, Go runtime, config path, terminal size and colour
capability, then one row per probe with `found` / `missing` / `error`, the
source it consulted and the elapsed time. It is the first thing to attach to a
bug report.

## Compatibility

Linux is the primary target and receives the deepest detection. macOS, the
BSD family and Windows build and run, but modules that depend on Linux
interfaces simply report nothing. The code is pure Go and cross-compiles
cleanly:

```sh
make cross
```

## Performance and privacy

A default run is a few milliseconds of file reads. Opt-in probes are explicit:

- `--cpu-usage` samples `/proc/stat` for about 150 ms.
- `--public-ip` makes one HTTPS request to `api.ipify.org`, then `icanhazip.com`
  as a fallback. It is never enabled by default.
- `--git`/`--git-dirty` inspect the repository containing the current
  directory. Nothing is sent anywhere.

No telemetry, analytics or update checks exist in the codebase.

## Development

```sh
make check      # gofmt, go vet and tests
make test
make build
make cross      # linux/darwin/windows/freebsd builds
```

The layout is intentionally small:

```
cmd/infofetch     entry point
internal/app      orchestration and exit codes
internal/cli      flag parsing and help
internal/config   INI parser, presets and generator
internal/field    module registry and formatting
internal/logos    embedded logos and palettes
internal/render   text, JSON and template renderers
internal/style    colour parsing and ANSI painting
internal/sysinfo  detection layer
internal/term     tty, size and colour depth
```

See [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) for the data flow and the
rules that keep detection side-effect free.

## Contributing

InfoFetch is developed solely by its author. External code contributions are
not accepted; bug reports are welcome through the issue tracker. See
[CONTRIBUTING.md](CONTRIBUTING.md).

## License

Devill's InfoFetch is free software licensed under the **GNU General Public
License, version 3 only** (GPL-3.0-only).

- [LICENSE](LICENSE) — the full GPL-3.0 text
- [NOTICE](NOTICE) — copyright, third-party components and credits
- [FAQ-LICENSING.md](FAQ-LICENSING.md) — practical answers about sharing and
  modifying
- [ALTERNATIVE-LICENSING.md](ALTERNATIVE-LICENSING.md) — separate licensing
  options
- [CONTRIBUTING.md](CONTRIBUTING.md) — contribution policy (owner-only)

There are no bundled third-party libraries or copied source files. Names such
as Ubuntu, Arch, Fedora and Windows belong to their respective owners; the
original logo art in this repository is not a copy of any distribution's
official artwork.

## Credits

Inspired by neofetch (MIT) and fastfetch (MIT). Both demonstrated how much
useful information a single command can show. InfoFetch shares that goal but
contains no code from either project — it is an independent Go implementation,
with its own detection, rendering and configuration layers.
