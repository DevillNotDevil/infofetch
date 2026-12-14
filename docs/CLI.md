# Command-line reference

```text
infofetch [options] [module ...]
```

Positional module names replace the configured structure. Flags override the
configuration file; order does not matter.

## Layout

| Flag | Default | Description |
| --- | --- | --- |
| `--logo NAME` | `auto` | `auto`, `none`, `small`, a built-in name, or a file path. |
| `--no-logo` | off | Hide the logo; same as `--logo none`. |
| `--logo-position POS` | `left` | `left`, `right`, `top` or `none`. |
| `--logo-padding N` | `3` | Spaces between the logo and the text. |
| `--no-title` | off | Hide the `user@host` heading. |
| `--separator TEXT` | `"  ›  "` | Text between key and value. |
| `--key-width N` | `0` | Fixed key column; `0` aligns automatically. |
| `--width N` | `0` | Output width; `0` uses the terminal or `$COLUMNS`. |
| `--no-wrap` | off | Never wrap long values. |
| `--no-unicode` | off | ASCII underline, bars and separator substitutions. |
| `--no-bars` | off | Hide memory, swap, disk, battery and CPU usage bars. |
| `--bar-width N` | `12` | Bar width in cells (4–60). |

## Colour

| Flag | Default | Description |
| --- | --- | --- |
| `--color MODE` | `auto` | `auto` (TTY only), `always` or `never`. |
| `--accent COLOUR` | `auto` | Accent; `auto` follows the distro/logo. |
| `--key-color COLOUR` | accent | Module names. |
| `--value-color COLOUR` | terminal | Values. |
| `--title-color COLOUR` | accent | Heading. |
| `--list-colors` | — | Print names with swatches and exit. |

Colour values: `cyan`, `#22d3ee`, `#2de`, `34,211,238`, `ansi:80`.
`NO_COLOR`, `CLICOLOR` and `CLICOLOR_FORCE` are respected. `--color always`
works even when stdout is a pipe (useful for screenshots and CI artifacts).
The renderer picks 24-bit, 256-colour or 16-colour escapes from `COLORTERM`
and `TERM`.

## Modules

| Flag | Description |
| --- | --- |
| `--structure LIST` | Comma/space separated module list. |
| `--add LIST` | Append modules (repeatable). |
| `--remove LIST` | Remove modules (repeatable). |
| `--preset NAME` | `default`, `minimal`, `server`, `gaming`, `dev`, `full`. |
| `--list-modules` | Print IDs, labels and descriptions. |
| `--list-presets` | Print every preset and its modules. |
| `--disk-folders LIST` | Mount points for the disk module. |
| `--disk-all` | Include every real local filesystem. |
| `--public-ip` | Enable the external IP lookup. |
| `--cpu-usage` | Enable the ~150 ms CPU sample. |
| `--git` | Show the current git repository. |
| `--git-dirty` | Mark uncommitted changes (implies the `git status` call). |

## Output

| Flag | Description |
| --- | --- |
| `--json` | Emit the JSON document described in [OUTPUT.md](OUTPUT.md). |
| `--format TEMPLATE` | Render `{module}` placeholders (mutually exclusive with `--json`). |
| `--temp-unit c\|f\|k` | Temperature unit. |
| `--uptime-format human\|short\|seconds` | Uptime style. |
| `--users-max N` | Usernames before `+N`. |

## Configuration and diagnostics

| Flag | Description |
| --- | --- |
| `--config PATH` | Use this file (must exist). |
| `--no-config` | Ignore configuration files. |
| `--gen-config` | Write a starter config; refuses to overwrite. |
| `--force` | Allow `--gen-config` to overwrite. |
| `--print-config` | Print the effective config and exit. |
| `--doctor` | Probe report with timings and terminal details. |
| `--list-logos` | Print built-in and user logo names. |
| `-v`, `--version` | Print version, platform and Go runtime. |
| `-h`, `--help` | Print help. |

`--gen-config --config -` prints the starter file to stdout instead of writing
it.

## Environment

| Variable | Effect |
| --- | --- |
| `INFOFETCH_CONFIG` | Configuration path (same precedence as `--config`). |
| `NO_COLOR` | Disable colour in `auto` mode. |
| `CLICOLOR_FORCE` | Force colour when non-empty and not `0`. |
| `CLICOLOR=0` | Disable colour in `auto` mode. |
| `COLUMNS`, `LINES` | Width and height fallbacks when stdout is not a TTY. |
| `COLORTERM`, `TERM` | Colour depth detection. |

## Exit codes

| Code | Meaning |
| --- | --- |
| `0` | Success. |
| `1` | Configuration or file error. |
| `2` | Usage error: flag, value, module or placeholder. |

## Examples

```sh
# Pipe-safe output for a log or a plain-text note
infofetch --color never --no-unicode --no-bars

# Wide terminal with everything
infofetch --preset full --width 140

# Right-aligned art, no heading
infofetch --logo-position right --no-title

# Specific modules in a custom order
infofetch os host kernel uptime cpu gpu memory disk

# Add a module without touching the config
infofetch --add temperature --add fans

# A one-line summary for a status bar
infofetch --format '{user}@{host} · {os} · {kernel} · {memory}'

# JSON for scripts
infofetch --json | jq -r '.fields[] | "\(.key): \(.value)"'

# Diagnose a missing module
infofetch --doctor
```
