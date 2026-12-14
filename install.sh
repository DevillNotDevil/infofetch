#!/bin/sh
# SPDX-License-Identifier: GPL-3.0-only
# Copyright (C) 2026 Devill

set -eu

prefix=/usr/local
destdir=
user_mode=0
version=1.0.0

usage() {
	cat <<'EOF'
Install Devill's InfoFetch from this checkout.

Usage:
  ./install.sh                 install to /usr/local (may need sudo)
  ./install.sh --user          install to ~/.local
  ./install.sh --prefix DIR    install under DIR
  ./install.sh --destdir DIR   staging directory (packaging)
  ./install.sh --help

The script builds with the Go toolchain, then installs the binary and man page.
EOF
}

while [ $# -gt 0 ]; do
	case "$1" in
	--prefix)
		[ $# -ge 2 ] || { echo "install.sh: --prefix needs a value" >&2; exit 2; }
		prefix=$2
		shift 2
		;;
	--prefix=*)
		prefix=${1#*=}
		shift
		;;
	--destdir)
		[ $# -ge 2 ] || { echo "install.sh: --destdir needs a value" >&2; exit 2; }
		destdir=$2
		shift 2
		;;
	--destdir=*)
		destdir=${1#*=}
		shift
		;;
	--user)
		user_mode=1
		prefix=$HOME/.local
		shift
		;;
	--help|-h)
		usage
		exit 0
		;;
	*)
		echo "install.sh: unknown option $1" >&2
		usage >&2
		exit 2
		;;
	esac
done

command -v go >/dev/null 2>&1 || {
	echo "install.sh: Go 1.23 or newer is required" >&2
	exit 1
}
command -v git >/dev/null 2>&1 && version=$(git describe --tags --always --dirty 2>/dev/null || echo "$version")

bindir="$destdir$prefix/bin"
mandir="$destdir$prefix/share/man/man1"

tmp=$(mktemp -d "${TMPDIR:-/tmp}/infofetch.XXXXXX")
trap 'rm -rf "$tmp"' EXIT INT TERM

echo "Building infofetch $version"
GOFLAGS=${GOFLAGS:-} go build -trimpath \
	-ldflags "-s -w -X github.com/DevillNotDevil/infofetch/internal/version.Version=$version" \
	-o "$tmp/infofetch" ./cmd/infofetch

mkdir -p "$bindir" "$mandir"
install -m 0755 "$tmp/infofetch" "$bindir/infofetch"
if [ -f man/infofetch.1 ]; then
	install -m 0644 man/infofetch.1 "$mandir/infofetch.1"
fi

echo "Installed $bindir/infofetch"
if [ "$user_mode" -eq 1 ] && [ "$destdir" = "" ]; then
	case ":$PATH:" in
	*":$prefix/bin:"*) ;;
	*) echo "Add $prefix/bin to PATH to run 'infofetch' from any directory." ;;
	esac
fi
