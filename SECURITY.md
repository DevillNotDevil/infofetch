# Security

## Supported versions

Security fixes are applied to the latest release on the `main` branch.

## Reporting

Please report suspected vulnerabilities privately to **contact@dvx.asia** rather
than opening a public issue. Include the version (`infofetch --version`), platform,
the exact command, and the relevant part of `infofetch --doctor`. Allow a
reasonable amount of time for a fix before disclosure.

## Privacy model

- No telemetry, analytics, crash reporting or update checks.
- No network access by default.
- `--public-ip` performs one HTTPS request to `api.ipify.org` (falling back to
  `icanhazip.com`) with a two-second timeout. Only the standard request headers
  and a descriptive `User-Agent` are sent.
- `--git` reads the current repository; `--git-dirty` runs `git status`. No
  repository data leaves the machine.
- Detection reads world-readable system files. InfoFetch does not require
  root, does not write outside the configuration directory, and does not modify
  system state.

## Attack surface

- **Configuration parsing** is strict: unknown sections, keys, values and
  modules are errors. There is no code execution, include mechanism or shell
  expansion beyond `$VAR`/`~` path expansion for logo and disk paths.
- **Logo files** are read as UTF-8 text and truncated to 40 lines. Palette
  tokens are interpreted by the renderer; no terminal escape sequences from a
  custom file are filtered, so only use logo files you trust.
- **Helper programs** (`gsettings`, `xrandr`, `hyprctl`, `iwgetid`, `lspci`,
  `git`, `who`, package managers) are executed with fixed argument vectors,
  never through a shell. Output is parsed, not evaluated.
- **No privilege boundary**: like every fetch tool, it reports information the
  invoking user can already read.

## Dependencies

The binary uses only the Go standard library. Building with a current Go
toolchain is recommended so that standard-library security fixes are included.
