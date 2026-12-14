# Output formats

InfoFetch has three output modes: the human-readable fetch (default), JSON, and
a template mode for scripts and status bars.

## Human-readable output

Text output is built from styled spans and is always valid UTF-8. When stdout
is not a terminal, colour defaults to off, so pipes do not receive escape
sequences. `--color always` overrides that.

- Keys are left-aligned to the longest visible key, unless `key_width` is set.
- Values wrap on word boundaries and keep the key column for continuation
  lines. A bar is dropped before wrapping if it cannot fit.
- The logo is omitted when fewer than 24 text columns would remain.
- Trailing spaces are never emitted.

## JSON

`--json` writes one indented JSON object:

```json
{
  "generated_at": "2026-12-14T01:05:10Z",
  "title": "devill@workstation",
  "user": "devill",
  "host": "workstation",
  "platform": "linux/amd64",
  "os": {
    "name": "Ubuntu",
    "pretty": "Ubuntu 24.04.5 LTS",
    "id": "ubuntu",
    "id_like": "debian",
    "version": "24.04.5 LTS (Noble Numbat)",
    "version_id": "24.04",
    "codename": "noble",
    "home_url": "https://www.ubuntu.com/",
    "logo": "ubuntu-logo",
    "arch": "x86_64"
  },
  "kernel": {
    "release": "6.8.0-45-generic",
    "arch": "x86_64"
  },
  "uptime_seconds": 93784,
  "boot_time": "2026-12-12T22:55:00Z",
  "fields": [
    {
      "module": "os",
      "key": "OS",
      "value": "Ubuntu 24.04.5 LTS (Noble, x86_64)",
      "data": {
        "name": "Ubuntu",
        "id": "ubuntu",
        "version": "24.04",
        "codename": "noble",
        "arch": "x86_64"
      }
    },
    {
      "module": "memory",
      "key": "Memory",
      "value": "8.0 GiB / 16.0 GiB (50%)",
      "data": {
        "used_bytes": 8589934592,
        "total_bytes": 17179869184,
        "percent": 50,
        "bar": true
      }
    }
  ],
  "detection": [
    {
      "name": "os",
      "source": "/etc/os-release",
      "found": true,
      "duration_ms": 0
    }
  ],
  "system": {
    "platform": "linux/amd64",
    "user": "devill",
    "hostname": "workstation",
    "os": { "name": "Ubuntu", "id": "ubuntu" },
    "cpu": { "model": "Intel(R) Core(TM) i7-1165G7", "cores": 4, "threads": 8 },
    "memory": { "total_bytes": 17179869184, "used_bytes": 8589934592 }
  }
}
```

### Stability

- Existing keys keep their names and types; new keys may be added.
- Byte sizes are integers in bytes. `cpu_usage.interval_ms` is milliseconds;
  battery energy is µWh, power µW, voltage µV, and time-left fields are
  nanoseconds in `system`, while human fields use readable units.
- `fields` follows the configured module order. Modules with no data are
  absent. Repeated modules (`gpu`, `disk`, `battery`) produce one object each
  with distinct `key` values.
- `data` is module-specific; see [MODULES.md](MODULES.md).
- `detection` mirrors `--doctor` and is ordered by probe.
- `system` is the complete snapshot. It is the same structure used internally,
  with `traces` omitted.
- Timestamps are RFC 3339. `generated_at` is local time with the current zone
  offset.

## Templates

`--format` replaces `{name}` placeholders and writes one line:

```sh
infofetch --format '{user}@{host} | {os} | {kernel} | {cpu} | {memory}'
```

- `{title}` expands the configured heading template.
- `{user}`, `{host}` and `{arch}` are always available.
- Every module ID is a placeholder (see `--list-modules`).
- A known module with no data renders as an empty string, so the surrounding
  punctuation stays predictable.
- Repeated modules are joined with ` | `.
- Unknown placeholders are rejected before detection runs, with a
  nearest-match suggestion.
- `\n` and `\t` produce a newline and a tab; other backslash sequences emit
  the character after the backslash.
- Template output is plain text: no logo, no title underline, no colour.

Typical uses:

```sh
# Status bar
infofetch --format '{cpu} · {memory} · {disk}'

# Notification
notify-send "$(infofetch --format '{os} on {host}: {uptime} uptime')"

# CSV-ish record
infofetch --format '{os}|{kernel}|{cpu}|{memory}|{local_ip}'
```

## Doctor

`--doctor` is a report, not a fetch. It contains:

1. version, Go runtime, platform and build date;
2. config path and whether it was loaded;
3. terminal width/height, colour state, depth, `TERM` and `COLORTERM`;
4. OS, terminal, shell and session as detected;
5. configured and registry module counts;
6. one row per probe: name, `found`/`missing`/`error`, duration, source;
7. opt-in probes that were skipped;
8. available logo names.

Probe errors never abort a fetch: each probe is isolated with a panic recover,
recorded in the trace, and treated as missing.
