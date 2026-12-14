# Modules

Modules are the building blocks of the layout. They run in the order given by
`structure`; a module that finds no data produces nothing, so the same
configuration works on a laptop, a container and a headless server.

Use `infofetch --list-modules` for the live table and
`infofetch --structure os,kernel,cpu` to choose modules. `--add` and `--remove`
edit the configured list without rewriting it.

## Registry

| ID | Value shown | Structured data (`data` in JSON) |
| --- | --- | --- |
| `title` | `user@host` heading plus underline | — (controlled by `[general] title`) |
| `os` | Pretty name, codename, architecture | `name`, `id`, `version`, `codename`, `arch`, `id_like`, `build_id`, `home_url` |
| `host` | Vendor, model, version, chassis | `vendor`, `model`, `version`, `chassis`, `family` |
| `board` | Mainboard vendor and model | `vendor`, `name`, `version` |
| `bios` | Firmware vendor, version, date | `vendor`, `version`, `date` |
| `kernel` | Release and architecture | `release`, `version`, `arch` |
| `uptime` | Human, short or seconds form | `seconds` |
| `boot` | Local date and time of last boot | `unix` |
| `packages` | Count per package manager | `managers[]` (`manager`, `count`) |
| `shell` | Shell name and version | `name`, `version`, `path` |
| `terminal` | Emulator, version, colour depth, multiplexer | `name`, `version`, `term`, `color_depth`, `multiplexer` |
| `terminal_font` | Font configured by the terminal | `font` |
| `de` | Desktop environment and version | `name`, `version`, `session` |
| `wm` | Window manager/compositor and version | `name`, `version`, `session_type` |
| `wm_theme` | Window decoration theme | — |
| `theme` | GTK or Plasma theme | — |
| `icons` | Icon theme | — |
| `cursor` | Cursor theme | — |
| `font` | Desktop UI font | — |
| `resolution` | Displays and refresh rates, merged when identical | `displays[]` (`name`, `resolution`, `refresh_hz`) |
| `session` | X11, Wayland, tty or Mir | `type`, `desktop` |
| `cpu` | Model, cores/threads, top frequency, cache | `model`, `vendor`, `cores`, `threads`, `mhz`, `mhz_max`, `cache[]`, `governor`, `virtualized`, `flags` |
| `cpu_usage` | Sampled utilisation and thread count | `percent`, `per_core[]`, `interval_ms` |
| `gpu` | Adapter, driver and video memory (one line per GPU) | `vendor`, `name`, `driver`, `vram_bytes`, `kind`, `pci` |
| `memory` | Used / total and percentage | `used_bytes`, `total_bytes`, `available_bytes`, `free_bytes`, `cached_bytes`, `buffers_bytes`, `shared_bytes`, `percent` |
| `swap` | Used / total and percentage | `used_bytes`, `total_bytes`, `free_bytes`, `percent` |
| `disk` | Used / total, percentage and filesystem (one line per mount) | `mount`, `device`, `fstype`, `used_bytes`, `total_bytes`, `free_bytes`, `percent` |
| `local_ip` | Default-route address, interface, speed, SSID | `interface`, `ipv4`, `ipv6`, `mac`, `speed_mbps`, `wireless`, `ssid`, `gateway` |
| `public_ip` | External address (opt-in) | `ip` |
| `battery` | Charge, status, remaining time, health (one line per battery) | `name`, `percent`, `status`, `technology`, `health_percent`, `cycles`, `power_now_uw`, `energy_now_uwh`, `energy_full_uwh`, `design_uwh` |
| `power` | AC adapter state | `name`, `online`, `type` |
| `temperature` | Up to four CPU/GPU/NVMe sensors | `sensors[]` (`label`, `celsius`, `critical`, `sensor`) |
| `fans` | Up to four fan speeds | `fans[]` (`label`, `rpm`) |
| `sound` | Card and sound server | `card`, `driver`, `server` |
| `locale` | Active locale and source | `lang`, `lc_all`, `source` |
| `timezone` | IANA zone and abbreviation | `zone`, `abbreviation` |
| `users` | Logged-in user count and names | `count`, `users[]` |
| `processes` | Visible process count | `count`, `running`, `threads` |
| `loadavg` | 1/5/15-minute load and task counts | `one`, `five`, `fifteen`, `running`, `total` |
| `init` | PID 1 and version | `name`, `version`, `path` |
| `container` | Container runtime when inside one | `runtime` |
| `vm` | Hypervisor or WSL when detected | `type` |
| `git` | Repository, branch, short commit, remote, dirty marker | `repo`, `branch`, `commit`, `remote`, `dirty` |
| `colors` | 16-colour palette (two rows, or indices without colour) | `count` |
| `separator` | Blank line | — (alias: `break`) |

## Detection notes

- **CPU.** Parses x86, ARM, POWER and s390 `/proc/cpuinfo` layouts, counts
  physical cores from `physical id`/`core id`, reads frequency and governor from
  cpufreq, cache sizes from `cpu0/cache`, and detects hypervisor flags.
- **GPU.** Walks `/sys/bus/pci/devices` for class `03xx`, resolves names from
  `pci.ids` when installed, reads the bound driver and VRAM from `mem_info_*`
  or the NVIDIA proc interface. Falls back to `lspci`.
- **Displays.** Reads connected DRM connectors, prefers the primary/largest
  mode, and uses `xrandr` or `hyprctl` as fallbacks. Identical outputs are
  merged as `(x2)`.
- **Themes and fonts.** GTK 2/3/4 settings, KDE globals, Plasma config,
  Xresources and `gsettings` (only when a D-Bus session exists). Error output
  from tools is never treated as a theme name.
- **Battery.** Understands both energy (µWh) and charge (µAh) batteries, AC
  adapters, cycle counts and health, and computes remaining time when the
  kernel exposes power draw.
- **Network.** Reads the default route from `/proc/net/route`, then interface
  addresses, MAC, link speed, wireless state and SSID. Docker, veth, bridge,
  VPN and loopback interfaces are skipped when choosing the primary one.
- **Virtualisation.** Checks DMI strings, kernel release and CPU flags for
  QEMU, KVM, VMware, VirtualBox, Hyper-V, Xen, Parallels, Proxmox, WSL and
  common cloud platforms.
- **Containers.** Checks `/.dockerenv`, `/run/.containerenv`, `$container` and
  cgroup paths for Docker, Podman, LXC, systemd-nspawn, Kubernetes, CRI-O,
  containerd, gVisor and OpenVZ.
- **Users.** Parses `/var/run/utmp` directly (no cgo) and falls back to `who`.
- **Sound.** Reads `/proc/asound/cards` and detects PipeWire/PulseAudio sockets
  or processes.
- **Git.** Reads `.git` directly, follows worktree `gitdir:` files, resolves
  loose and packed refs, and only runs `git status` when `dirty` is enabled.

## Bars

`memory`, `swap`, `disk`, `battery` and `cpu_usage` set `"bar": true` in their
data and a `percent`. When `[general] bars = true`, the renderer appends a bar.
If the line would exceed the output width, the bar is dropped before wrapping
so values stay readable.

## Adding modules

The registry lives in `internal/field/field.go`; the builders are in
`internal/field/modules.go`. Add a `Definition` and a `modX` function, then
extend the detection layer in `internal/sysinfo` if new data is required.
Unknown IDs in a configuration produce an error with a nearest-match
suggestion.
