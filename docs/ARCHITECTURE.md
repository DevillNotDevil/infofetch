# Architecture

InfoFetch is a single binary with no third-party modules. The code is split so
that detection, formatting and presentation can be tested independently.

```text
argv
  │
  ▼
internal/cli ── parse flags, help, catalogues
  │
  ▼
internal/config ── defaults + INI file + CLI overrides + presets
  │
  ▼
internal/sysinfo ── probe once, record a trace per probe
  │
  ▼
internal/field ── turn the snapshot into ordered key/value fields
  │
  ▼
internal/render ── text, JSON or template
  │
  ▼
stdout
```

`internal/app` owns this pipeline, the meta commands (`--doctor`,
`--list-*`, `--gen-config`) and process exit codes.

## Package responsibilities

| Package | Responsibility |
| --- | --- |
| `cmd/infofetch` | Entry point; passes `os.Args[1:]` to `app.Run`. |
| `internal/version` | Name, version and build-time variables set with `-ldflags`. |
| `internal/term` | TTY detection, terminal size and colour-depth heuristics. |
| `internal/style` | Colour parsing, palette conversion and ANSI painting. |
| `internal/config` | INI parser, validation, presets, renderer and generator. |
| `internal/cli` | Flag definitions, override application, help and catalogue text. |
| `internal/sysinfo` | All system probes and the `Info` snapshot. |
| `internal/field` | Module registry, builders and value formatting. |
| `internal/logos` | Embedded art, palettes, aliases and custom-logo loading. |
| `internal/render` | Layout composition, wrapping, JSON and template expansion. |
| `internal/app` | Orchestration and diagnostics. |

## Detection rules

1. **Prefer files over programs.** Anything in `/proc`, `/sys`, DMI, utmp or a
   config file is read directly. Helper binaries are only invoked when the file
   interface cannot answer the question.
2. **No cgo, no libc bindings.** This keeps cross-compilation trivial and the
   binary static by default.
3. **Isolate every probe.** `Info.step` runs a probe with a panic recover,
   measures its duration, and records `found`/`missing`/`error` in `Traces`.
   One broken probe cannot abort a fetch.
4. **Opt in to slow or networked work.** CPU sampling, public IP and git are
   flags/config options, never defaults.
5. **Return empty instead of guessing.** A probe returns `false` when its data
   is unavailable; the corresponding field is omitted.
6. **Keep output deterministic.** Modules follow registry order, maps are never
   ranged for display, and lists are sorted where the kernel does not guarantee
   an order.

Linux receives the deepest detection. Other platforms compile and run; probes
that depend on Linux interfaces simply report nothing. Filesystem statistics
have `linux || darwin` and fallback implementations selected by build tags.

## Rendering pipeline

1. `field.Build` produces `Field` values with `Module`, `Key`, `Value`, `Data`
   and a `Kind` (`KV`, `Colors`, `Break`).
2. `render.Text` computes the key column, builds styled spans, prepends the
   title, and wraps values against the available width.
3. The logo is painted with its palette (or custom tokens), padded, and merged
   on the left, right or top. Too-narrow layouts drop the logo.
4. Spans are painted once at join time. Width calculations always use plain
   text, never escape sequences, so ANSI do not corrupt alignment.
5. `render.JSON` emits a stable document; `render.Format` expands placeholders.

## Adding a field

1. Add the data to `sysinfo.Info` and write a probe in `internal/sysinfo`.
2. Register the probe in `Detect` so it appears in `--doctor`.
3. Add a `Definition` to `field.Registry` and a builder in `field/modules.go`.
4. Add the data keys to [MODULES.md](MODULES.md) and a test.
5. Run `make check`.

## Adding a logo

Create `internal/logos/assets/logos/NAME.txt`, add palette entries and aliases
in `internal/logos/logos.go`, and add the name to the documentation. The file
is embedded automatically by `go:embed`.

## Testing

- Parsers are tested with captured file contents (`cpuinfo`, `meminfo`,
  `mounts`, `pci.ids`, `utmp`, INI, Xresources).
- Renderer tests assert widths, wrapping, colour depth, JSON tags and template
  errors.
- `internal/app` tests exercise the real pipeline end to end with `--no-config`
  so the developer's config cannot affect results.
- `make check` runs `gofmt -l`, `go vet` and `go test ./...`.
