#!/bin/sh
# Axiom installer for Linux and macOS (offline, per-user).
#
#   sh install.sh [--dist DIR] [--prefix DIR] [--allow-root]
#   sh install.sh --uninstall [--prefix DIR]
#
# Installs DIST/<os>-<arch>/axiom into PREFIX (default ${XDG_BIN_HOME:-$HOME/.local/bin})
# after checking it against DIST/SHA256SUMS. Never needs root (refused unless
# --allow-root), never edits shell profiles or PATH, never touches the current
# directory or any repository. Uninstall removes only PREFIX/axiom, and only if it is Axiom.
set -eu

die() { echo "ERROR: $1" >&2; exit "${2:-1}"; }
usage() { sed -n '4,5p' "$0" | sed 's/^# *//' >&2; exit 2; }

dist=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
prefix=${XDG_BIN_HOME:-${HOME:?HOME is not set}/.local/bin}
mode=install
allow_root=0
while [ $# -gt 0 ]; do
  case $1 in
    --dist) [ $# -ge 2 ] || usage; dist=$2; shift 2 ;;
    --prefix) [ $# -ge 2 ] || usage; prefix=$2; shift 2 ;;
    --allow-root) allow_root=1; shift ;;
    --uninstall) mode=uninstall; shift ;;
    *) usage ;;
  esac
done
case $prefix in /*) ;; *) die "the prefix (--prefix or XDG_BIN_HOME) must be an absolute path" 2 ;; esac
case $dist in /*) ;; *) dist=$(pwd)/$dist ;; esac
cd / # nothing below reads or writes the caller's directory

if [ "$(id -u)" = 0 ] && [ "$allow_root" = 0 ]; then
  die "refusing to run as root: Axiom installs per user (pass --allow-root to override)" 2
fi
target=$prefix/axiom

is_axiom() { # the file at $1 runs and reports itself as Axiom
  "$1" version 2>/dev/null | grep -q '"command": "version"'
}

if [ "$mode" = uninstall ]; then
  if [ ! -e "$target" ] && [ ! -L "$target" ]; then
    echo "axiom is not installed in $prefix"; exit 0
  fi
  [ -L "$target" ] && die "$target is a symlink: not removed"
  [ -f "$target" ] || die "$target is not a regular file: not removed"
  is_axiom "$target" || die "$target is not Axiom: not removed"
  rm -f -- "$target"
  echo "removed $target"
  exit 0
fi

case $(uname -s) in
  Linux) os=linux ;;
  Darwin) os=darwin ;;
  *) die "unsupported OS $(uname -s); on Windows use install.ps1" ;;
esac
case $(uname -m) in
  x86_64 | amd64) arch=amd64 ;;
  aarch64 | arm64) arch=arm64 ;;
  *) die "unsupported architecture $(uname -m)" ;;
esac
rel=$os-$arch/axiom
src=$dist/$rel
[ -f "$src" ] || die "$src not found (is --dist a distribution built by scripts/dist.py?)"
[ -f "$dist/SHA256SUMS" ] || die "$dist/SHA256SUMS not found"

if command -v sha256sum >/dev/null 2>&1; then
  hash() { sha256sum < "$1" | cut -d' ' -f1; } # stdin: no filename escaping in the output
elif command -v shasum >/dev/null 2>&1; then
  hash() { shasum -a 256 < "$1" | cut -d' ' -f1; }
else
  die "no sha256sum or shasum available to verify the binary"
fi
# tr: a SHA256SUMS written with CRLF line endings is read the same
expected=$(tr -d '\r' < "$dist/SHA256SUMS" | awk -v f="$rel" '$2 == f { print $1 }')
[ -n "$expected" ] || die "$rel is not listed in SHA256SUMS"
[ "$(printf '%s\n' "$expected" | wc -l | tr -d ' ')" = 1 ] || die "$rel is listed more than once in SHA256SUMS"

if [ -L "$target" ] || { [ -e "$target" ] && [ ! -f "$target" ]; }; then
  die "$target exists and is not a regular file: not replaced"
fi
if [ -f "$target" ] && ! is_axiom "$target"; then
  die "$target exists and is not Axiom: not replaced"
fi
mkdir -p -- "$prefix"
[ -d "$prefix" ] || die "$prefix is not a directory"
tmp=$(mktemp "$prefix/.axiom-install.XXXXXX")
trap 'rm -f -- "$tmp"' EXIT
cp -- "$src" "$tmp"
actual=$(hash "$tmp") # the copy that will be installed is the one verified
[ "$actual" = "$expected" ] || die "checksum mismatch for $rel: expected $expected, got $actual"
chmod 755 "$tmp"
is_axiom "$tmp" || die "the verified binary does not run on this machine"
mv -f -- "$tmp" "$target"
trap - EXIT
echo "installed $target ($(cat "$dist/VERSION" 2>/dev/null || echo unknown version))"
case ":${PATH:-}:" in
  *":$prefix:"*) ;;
  *) echo "note: $prefix is not on PATH; add it in your shell profile to run 'axiom'" ;;
esac
