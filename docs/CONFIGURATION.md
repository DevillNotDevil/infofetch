# Configuration

InfoFetch reads one optional INI file. Anything omitted keeps its built-in
default, so the smallest useful configuration is an empty file.

## Location and precedence

1. Built-in defaults.
2. The configuration file:
   - `--config PATH`,
   - else `$INFOFETCH_CONFIG`,
   - else `$XDG_CONFIG_HOME/infofetch/config.ini`,
   - else `~/.config/infofetch/config.ini`.
3. Command-line flags.

`--no-config` skips the file entirely. `--print-config` prints the merged,
effective configuration. `--gen-config` writes a documented starter file (add
`--force` to overwrite, or `--config -` to print it to stdout).

An explicitly named file that does not exist is an error; a missing default
file is silently ignored. Unknown sections, keys and values are errors with a
line number, which keeps typos from being silently ignored.

## Syntax

```ini
# comment
; also a comment

[general]
logo = arch
separator = "  ::  "
```

- Values may be bare, single-quoted or double-quoted.
- Double-quoted values support Go-style escapes (`\n`, `\t`, `\"`).
- `$VAR` and `${VAR}` in `logo` and `[disk] folders` are expanded from the
  environment.
- `~` at the start of `logo` or a disk folder expands to the home directory.
- Lists accept commas, semicolons or whitespace. Quoted items may contain
  spaces, e.g. `folders = /, "/mnt/my disk"`.
- Booleans accept `true/false`, `yes/no`, `on/off`, `1/0` and
  `enabled/disabled`.
- Colours accept names (`cyan`), `#rgb`, `#rrggbb`, `rrggbb`, `r,g,b` and
  `ansi:N` (0–255). Run `infofetch --list-colors`.

## `[general]`

| Key | Default | Meaning |
| --- | --- | --- |
| `logo` | `auto` | Logo name, `auto`, `none`, `small`, or a path to a text file. |
| `logo_position` | `left` | `left`, `right`, `top` or `none`. |
| `logo_padding` | `3` | Spaces between the logo and the text (0–40). |
| `logo_color` | *(auto)* | Single colour for the logo; overrides the distro palette. |
| `color` | `auto` | `auto` (TTY only), `always` or `never`. |
| `accent` | `auto` | Accent colour; `auto` uses the distro/logo colour. |
| `key_color` | *(accent)* | Colour of the module names. |
| `value_color` | *(terminal default)* | Colour of the values. |
| `title_color` | *(accent)* | Colour of the heading. |
| `separator` | `"  ›  "` | Text between a key and its value. |
| `key_width` | `0` | Fixed key column; `0` aligns to the longest key. |
| `wrap` | `true` | Wrap values that exceed the output width. |
| `show_title` | `true` | Show the `user@host` heading. |
| `title` | `"{user}@{host}"` | Heading template. |
| `title_underline` | `true` | Underline the heading. |
| `bars` | `true` | Draw usage bars for memory, swap, disk, battery and CPU usage. |
| `bar_width` | `12` | Bar width in cells (4–60). |
| `unicode` | `true` | Use `─`, `█` and `░`; `false` switches to ASCII. |
| `width` | `0` | Output width; `0` uses the terminal (or `$COLUMNS`). |
| `temp_unit` | `c` | `c`, `f` or `k`. Alias: `temperature_unit`. |
| `uptime_format` | `human` | `human`, `short` or `seconds`. |
| `users_max` | `4` | Usernames shown before `+N` (0–50). |

Title placeholders: `{user}`, `{host}`, `{hostname}`, `{os}`, `{distro}`,
`{kernel}`, `{arch}`, `{shell}`, `{term}`. `\n` starts a new line.

## `[modules]`

| Key | Default | Meaning |
| --- | --- | --- |
| `structure` | curated list | Ordered module list. |
| `preset` | — | Apply a named preset before `structure`. |

The built-in structure is:

```text
title, os, host, kernel, uptime, packages, shell, de, wm, theme, resolution,
terminal, cpu, gpu, memory, swap, disk, local_ip, battery, container, vm,
locale, colors
```

Presets:

| Preset | Modules |
| --- | --- |
| `default` | The curated list above. |
| `minimal` | title, os, kernel, uptime, shell, cpu, memory |
| `server` | title, os, host, kernel, uptime, packages, load, processes, memory, swap, disk, local ip, init, session, container, vm |
| `gaming` | title, os, host, kernel, uptime, cpu, gpu, memory, disk, resolution, de, wm, battery, temperature |
| `dev` | title, os, kernel, shell, terminal, de, wm, cpu, memory, disk, git, locale, local ip |
| `full` | Every module in registry order; also enables CPU usage, git and all disks. |

Command-line equivalents: `--preset`, `--structure`, `--add`, `--remove`, or
positional module names. Positional names replace the whole structure.

## `[disk]`

| Key | Default | Meaning |
| --- | --- | --- |
| `folders` | `/` plus `/home` if separate | Mount points to report. Alias: `mounts`. |
| `all` | `false` | Include every real local filesystem. |

Pseudo-filesystems (proc, sysfs, tmpfs, overlay, …), network mounts and
duplicate devices are excluded by `all`. Output is capped at ten filesystems.

## `[network]`

| Key | Default | Meaning |
| --- | --- | --- |
| `public_ip` | `false` | Look up the external address over HTTPS. |

Enabling this makes one request to `api.ipify.org` with a two-second timeout,
then `icanhazip.com` if the first fails. Nothing is sent except the HTTP
request itself. Local IP detection is always offline.

## `[cpu]`

| Key | Default | Meaning |
| --- | --- | --- |
| `usage` | `false` | Sample `/proc/stat` for roughly 150 ms and show utilisation. |

## `[git]`

| Key | Default | Meaning |
| --- | --- | --- |
| `enabled` | `false` | Show the repository containing the working directory. |
| `dirty` | `false` | Run `git status --porcelain` to mark uncommitted changes. |

Without the `git` binary the module can still read `.git/HEAD`, refs,
`packed-refs` and the origin URL directly. `dirty` needs the binary.

## Examples

A compact, colourless server layout:

```ini
[general]
logo = none
color = never
unicode = false
separator = " | "
key_color = cyan

[modules]
structure = title, os, host, kernel, uptime, loadavg, processes, memory, swap, disk, local_ip, init
```

A developer desktop with every disk and a git summary:

```ini
[modules]
preset = dev
structure = title, os, host, kernel, shell, terminal, de, wm, cpu, memory, disk, git, local_ip

[disk]
all = true

[git]
enabled = true
dirty = true
```

## Errors and exit codes

| Code | Meaning |
| --- | --- |
| `0` | Success, including `--doctor` and listing commands. |
| `1` | Configuration or file error. |
| `2` | Usage error: unknown flag, invalid value, unknown module or placeholder. |
