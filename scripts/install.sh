#!/bin/sh
# Install dcraft from GitHub releases without sudo.
# Usage: scripts/install.sh [--dir <path>] [--version <tag>] [--help]
set -eu

usage() {
  printf '%s\n' \
    'Install dcraft from GitHub releases.' \
    '' \
    'Usage:' \
    '  install.sh [--dir <path>] [--version <tag>] [--help]' \
    '' \
    'Options:' \
    '  --dir <path>      Install directory (default: /usr/local/bin if writable, else ~/.local/bin).' \
    '  --version <tag>   Install a specific release tag (default: the latest release).' \
    '  --help            Show this help.' \
    '' \
    'Environment:' \
    '  DCRAFT_INSTALL_DIR, DCRAFT_INSTALL_VERSION' \
    '      Same as --dir and --version.' \
    '  DCRAFT_INSTALL_SYSTEM_DIR' \
    '      System directory to try first (default: /usr/local/bin).' \
    '' \
    'The script verifies the published SHA-256 checksum before installing, replaces an' \
    'existing install in place, and never uses sudo or requests elevation.'
}

die() {
  printf 'install: %s\n' "$1" >&2
  exit 1
}

validate_version() {
  case "$1" in
    "" | . | ..)
      die "invalid version tag: $1"
      ;;
    *[!A-Za-z0-9._+-]*)
      die "invalid version tag: $1 (allowed: letters, digits, '.', '_', '+', '-')"
      ;;
  esac
}

dir=${DCRAFT_INSTALL_DIR:-}
version=${DCRAFT_INSTALL_VERSION:-}

while [ "$#" -gt 0 ]; do
  case "$1" in
    --dir)
      [ "$#" -ge 2 ] || die "option --dir requires a value"
      [ -n "$2" ] || die "option --dir requires a non-empty value"
      dir=$2
      shift 2
      ;;
    --dir=*)
      dir=${1#--dir=}
      [ -n "$dir" ] || die "option --dir requires a non-empty value"
      shift
      ;;
    --version)
      [ "$#" -ge 2 ] || die "option --version requires a value"
      [ -n "$2" ] || die "option --version requires a non-empty value"
      version=$2
      shift 2
      ;;
    --version=*)
      version=${1#--version=}
      [ -n "$version" ] || die "option --version requires a non-empty value"
      shift
      ;;
    --help | -h)
      usage
      exit 0
      ;;
    --)
      shift
      [ "$#" -eq 0 ] || die "unexpected argument: $1"
      ;;
    -*)
      usage >&2
      die "unknown option: $1"
      ;;
    *)
      usage >&2
      die "unexpected argument: $1"
      ;;
  esac
done

if [ -n "$version" ]; then
  validate_version "$version"
fi

# Check every required tool group before touching the network or the filesystem.
have_curl=0
have_wget=0
have_sha256sum=0
have_shasum=0
have_install=0
if command -v curl >/dev/null 2>&1; then have_curl=1; fi
if command -v wget >/dev/null 2>&1; then have_wget=1; fi
if command -v sha256sum >/dev/null 2>&1; then have_sha256sum=1; fi
if command -v shasum >/dev/null 2>&1; then have_shasum=1; fi
if command -v install >/dev/null 2>&1; then have_install=1; fi

missing=
if [ "$have_curl" -eq 0 ] && [ "$have_wget" -eq 0 ]; then
  missing="${missing}curl or wget, "
fi
if [ "$have_sha256sum" -eq 0 ] && [ "$have_shasum" -eq 0 ]; then
  missing="${missing}sha256sum or shasum, "
fi
if [ "$have_install" -eq 0 ]; then
  missing="${missing}install, "
fi
if [ -n "$missing" ]; then
  missing=${missing%, }
  printf 'install: missing required tools: %s\n' "$missing" >&2
  printf 'install: install them with your package manager, then run this script again.\n' >&2
  exit 1
fi

if [ -n "${DCRAFT_INSTALL_OS:-}" ]; then
  raw_os=$DCRAFT_INSTALL_OS
else
  if ! raw_os=$(uname -s); then
    die "could not detect the operating system with uname -s; set DCRAFT_INSTALL_OS"
  fi
fi
case "$raw_os" in
  Darwin | darwin) os=darwin ;;
  Linux | linux) os=linux ;;
  *)
    die "unsupported operating system: $raw_os (supported: darwin and linux; on Windows use WSL2)"
    ;;
esac

if [ -n "${DCRAFT_INSTALL_ARCH:-}" ]; then
  raw_arch=$DCRAFT_INSTALL_ARCH
else
  if ! raw_arch=$(uname -m); then
    die "could not detect the CPU architecture with uname -m; set DCRAFT_INSTALL_ARCH"
  fi
fi
case "$raw_arch" in
  x86_64 | amd64) arch=amd64 ;;
  arm64 | aarch64) arch=arm64 ;;
  *)
    die "unsupported CPU architecture: $raw_arch (supported: x86_64/amd64 and arm64/aarch64)"
    ;;
esac

releases_root=${DCRAFT_INSTALL_BASE_URL:-https://github.com/rootmyself/dcraft/releases}
case "$releases_root" in
  */) releases_root=${releases_root%/} ;;
esac
if [ -n "$version" ]; then
  base=$releases_root/download/$version
else
  base=$releases_root/latest/download
fi

tmp=
staged=
cleanup() {
  if [ -n "$tmp" ]; then
    rm -rf "$tmp"
  fi
  if [ -n "$staged" ]; then
    rm -f "$staged"
  fi
}
trap cleanup 0
trap 'exit 1' 1 2 3 15

if ! tmp=$(mktemp -d "${TMPDIR:-/tmp}/dcraft-install.XXXXXX"); then
  tmp=
  die "could not create a temporary directory under ${TMPDIR:-/tmp}"
fi

download() {
  if [ "$have_curl" -eq 1 ]; then
    curl -fsSL -o "$2" "$1"
  else
    wget -q -O "$2" "$1"
  fi
}

sha256_of() {
  digest_output=
  if [ "$have_sha256sum" -eq 1 ]; then
    digest_output=$(sha256sum "$1") || return 1
  else
    digest_output=$(shasum -a 256 "$1") || return 1
  fi
  printf '%s\n' "${digest_output%% *}"
}

sums_url=$base/SHA256SUMS
printf 'install: fetching %s\n' "$sums_url" >&2
if ! download "$sums_url" "$tmp/SHA256SUMS"; then
  die "could not download the checksum list: $sums_url"
fi

if [ -n "$version" ]; then
  versioned_asset="dcraft_${version}_${os}_${arch}"
  checksum=
  while read -r sum name _ignored || [ -n "$sum" ]; do
    if [ "$name" = "$versioned_asset" ]; then
      checksum=$sum
      break
    fi
  done <"$tmp/SHA256SUMS"
  [ -n "$checksum" ] || die "SHA256SUMS has no $versioned_asset entry"
else
  checksum=
  version=
  count=0
  while read -r sum name _ignored || [ -n "$sum" ]; do
    rest=${name#dcraft_}
    if [ "$rest" = "$name" ]; then
      continue
    fi
    tag=${rest%_${os}_${arch}}
    if [ "$tag" = "$rest" ] || [ -z "$tag" ]; then
      continue
    fi
    checksum=$sum
    version=$tag
    count=$((count + 1))
  done <"$tmp/SHA256SUMS"

  case "$count" in
    0)
      die "SHA256SUMS has no dcraft_*_${os}_${arch} entry; cannot determine the release version"
      ;;
    1) ;;
    *)
      die "SHA256SUMS has more than one dcraft_*_${os}_${arch} entry; cannot choose a release"
      ;;
  esac
  validate_version "$version"
  printf 'install: resolved release %s\n' "$version" >&2
fi

case "$checksum" in
  *[!0-9a-f]*)
    die "SHA256SUMS has an invalid checksum for dcraft_${os}_${arch}"
    ;;
esac
if [ "${#checksum}" -ne 64 ]; then
  die "SHA256SUMS has an invalid checksum for dcraft_${os}_${arch}"
fi

asset="dcraft_${os}_${arch}"
asset_url=$base/$asset
printf 'install: downloading %s\n' "$asset_url" >&2
if ! download "$asset_url" "$tmp/dcraft"; then
  die "could not download $asset_url"
fi

if ! actual_checksum=$(sha256_of "$tmp/dcraft"); then
  die "could not compute a SHA-256 checksum for the downloaded binary"
fi
if [ "$actual_checksum" != "$checksum" ]; then
  die "SHA-256 checksum mismatch for $asset: expected $checksum, got $actual_checksum"
fi

if ! chmod +x "$tmp/dcraft"; then
  die "could not make the downloaded binary executable"
fi
if ! temp_version=$("$tmp/dcraft" --version 2>&1); then
  die "the downloaded binary failed to run: $tmp/dcraft --version"
fi
if [ -z "$temp_version" ]; then
  die "the downloaded binary did not print a version"
fi

if [ -z "$dir" ]; then
  system_dir=${DCRAFT_INSTALL_SYSTEM_DIR:-/usr/local/bin}
  if [ -d "$system_dir" ] && [ -w "$system_dir" ]; then
    dir=$system_dir
  else
    if [ -z "${HOME:-}" ]; then
      die "no writable install directory: $system_dir is not writable and HOME is not set; pass --dir <path>"
    fi
    dir=$HOME/.local/bin
  fi
fi

if ! mkdir -p "$dir"; then
  printf 'install: cannot create %s\n' "$dir" >&2
  printf 'install: choose a writable directory with --dir <path>; no sudo is used. Nothing was installed.\n' >&2
  exit 1
fi
if ! dir_abs=$(CDPATH= cd "$dir" && pwd); then
  die "cannot enter the install directory: $dir"
fi
dir=$dir_abs
if [ ! -w "$dir" ]; then
  printf 'install: cannot write to %s\n' "$dir" >&2
  printf 'install: check the directory ownership and permissions, or choose another location with --dir <path>. Nothing was installed.\n' >&2
  exit 1
fi

staged=$dir/.dcraft-install.$$
if ! install -m 0755 "$tmp/dcraft" "$staged"; then
  printf 'install: cannot write to %s\n' "$dir" >&2
  printf 'install: check the directory ownership and permissions, or choose another location with --dir <path>. Nothing was installed.\n' >&2
  exit 1
fi
# Validate the exact file that will be renamed into place. A failure removes
# only the staged file, so an existing install keeps running.
if ! staged_version=$("$staged" --version 2>&1); then
  failed_staged=$staged
  rm -f "$staged"
  staged=
  die "the staged binary failed to run: $failed_staged --version; existing install was not changed"
fi
if [ -z "$staged_version" ]; then
  failed_staged=$staged
  rm -f "$staged"
  staged=
  die "the staged binary did not print a version; existing install was not changed ($failed_staged)"
fi
if ! mv -f "$staged" "$dir/dcraft"; then
  die "could not replace $dir/dcraft"
fi
staged=

printf 'install: installed dcraft to %s\n' "$dir/dcraft"
printf '%s\n' "$staged_version"

case ":${PATH:-}:" in
  *":$dir:"*) ;;
  *)
    printf '\n'
    printf 'install: %s is not in your PATH.\n' "$dir"
    printf 'install: add this line to your shell profile (~/.zshrc, ~/.bashrc, or ~/.profile), then open a new terminal:\n'
    printf '  export PATH="%s:$PATH"\n' "$dir"
    ;;
esac
