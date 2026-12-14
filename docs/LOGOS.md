# Logos

Every logo is plain text, embedded into the binary at build time. Nothing is
downloaded and no distribution artwork is copied; the 32 built-in marks are
original to this project.

```sh
infofetch --list-logos
infofetch --logo arch
infofetch --logo small
infofetch --logo none
infofetch --logo ~/pictures/my-logo.txt
```

## Built-in names

| Group | Names |
| --- | --- |
| InfoFetch | `infofetch`, `infofetch-small` (also `small`) |
| Linux | `ubuntu`, `debian`, `arch`, `fedora`, `mint`, `opensuse`, `alpine`, `nixos`, `gentoo`, `void`, `manjaro`, `pop`, `elementary`, `zorin`, `kali`, `endeavouros`, `artix`, `rocky`, `alma`, `centos`, `redhat`, `slackware`, `raspbian`, `garuda`, `steamdeck` |
| Mobile | `android`, `termux` |
| Other | `freebsd`, `macos`, `windows` |

Aliases cover common IDs: `linuxmint` → `mint`, `pop_os` → `pop`, `rhel` →
`redhat`, `opensuse-leap`/`opensuse-tumbleweed` → `opensuse`, `archlinux` →
`arch`, `cachyos`/`arcolinux` → `arch`, `steamos` → `steamdeck`,
`raspberrypi`/`raspberry-pi-os` → `raspbian`, `darwin` → `macos`,
`almalinux` → `alma`, and more. See `internal/logos/logos.go` for the full map.

## Automatic selection

With `logo = auto` (the default), the order is:

1. `LOGO` from `/etc/os-release`, if it names a built-in logo;
2. `ID` from `/etc/os-release`;
3. each token from `ID_LIKE`;
4. `infofetch` as a fallback.

Termux and Android are special-cased during OS detection.

## Custom logos

Place a UTF-8 text file in one of these directories:

```text
$XDG_CONFIG_HOME/infofetch/logos/NAME.txt
~/.config/infofetch/logos/NAME.txt
~/.local/share/infofetch/logos/NAME.txt
```

Then use `--logo NAME` or `logo = NAME`. A path containing `/` (or ending in
`.txt`) is loaded directly and wins over a name.

Guidelines:

- Keep art at 24 columns or fewer so the field column stays readable.
- Up to 40 lines are used.
- Tabs are expanded to four spaces.
- Trailing blank lines are ignored.
- Leading and trailing spaces are preserved.

### Colour tokens

Built-in logos use a two-colour distro palette. Custom art can opt into the
active palette:

```text
   {c1}.-.
  {c2}/   \{c1}
 {c1}|  o  |
  {c2}\   /{c1}
   {c1}'-'
```

| Token | Result |
| --- | --- |
| `{c1}` | First palette colour (the accent) |
| `{c2}` | Second palette colour |
| `{c3}` | Third colour (a darker variant when derived from one colour) |
| `{/}` or `{reset}` | Back to the terminal default |

Without tokens, each line is painted with the palette in sequence, which
produces a gentle gradient. `logo_color` forces one colour; otherwise the
palette comes from the detected distribution, and `accent` overrides the first
colour.

## Layout

`logo_position` accepts `left`, `right`, `top` and `none`. `logo_padding`
controls the gap (default 3). If the terminal is too narrow to fit the logo and
at least 24 columns of text, the logo is omitted rather than forcing lines past
`width` — this keeps narrow panes and split terminals readable.
