package s3

// The generated scripts are plain bash reviewed by a human maintainer. Comments
// are Korean; commands and flag names stay English. The bodies are valid for
// bash 3.2 (macOS) and modern Linux bash.

const syncScriptTemplate = `#!/usr/bin/env bash
# dcraft locale: {{LOCALE}}
{{HEADER}}
set -euo pipefail

SRC={{SOURCE_SH}}
PROFILE={{PROFILE_SH}}
SELF_DIR=$(CDPATH= cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd -P)
{{PROJECT_DIR_EXPR}}
{{DEST_EXPR}}

say() { printf '%s\n' "$*"; }
die() { printf '{{DIE_PREFIX}} %s\n' "$*" >&2; exit 1; }

command -v aws >/dev/null 2>&1 || die "{{DIE_1}}"

check_source() {
  [ -n "$SRC" ] || die "{{DIE_2}}"
  case "$SRC" in
    s3://*) ;;
    *) die "{{DIE_3}}" ;;
  esac
  case "$SRC" in
    *"?"*|*"#"*) die "{{DIE_4}}" ;;
  esac
  authority=${SRC#s3://}
  authority=${authority%%/*}
  case "$authority" in
    ''|*@*) die "{{DIE_5}}" ;;
  esac
  case "$SRC" in
    *.tar.gz) die "{{DIE_6}}" ;;
  esac
}

refuse_destination_links() {
  local links
  if ! links=$(find "$DEST" -type l -print -quit 2>/dev/null); then
    die "{{DIE_7}}"
  fi
  if [ -n "$links" ]; then
    die "{{DIE_8}}"
  fi
}

prepare_destination() {
  local rel part cur
  [ -d "$PROJECT_DIR" ] || die "{{DIE_9}}"
  if [ -L "$DEST" ]; then
    die "{{DIE_10}}"
  fi
  if [ -e "$DEST" ] && [ ! -d "$DEST" ]; then
    die "{{DIE_11}}"
  fi
  rel=$DEST
  case "$rel" in
    "$PROJECT_DIR"/*) rel=${rel#"$PROJECT_DIR"/} ;;
    *) rel='' ;;
  esac
  cur=$PROJECT_DIR
  while [ -n "$rel" ]; do
    case "$rel" in
      */*) part=${rel%%/*}; rel=${rel#*/} ;;
      *) part=$rel; rel='' ;;
    esac
    case "$part" in
      ''|'.') continue ;;
    esac
    cur="$cur/$part"
    if [ -L "$cur" ]; then
      die "{{DIE_12}}"
    fi
  done
  mkdir -p -- "$DEST" || die "{{DIE_13}}"
  DEST_REAL=$(CDPATH= cd -- "$DEST" && pwd -P) || die "{{DIE_14}}"
  [ "$DEST_REAL" != "$PROJECT_DIR" ] || die "{{DIE_15}}"
  case "$DEST_REAL" in
    "$PROJECT_DIR"|"$PROJECT_DIR"/*) ;;
    *) die "{{DIE_16}}" ;;
  esac
  case "$SELF_DIR" in
    "$DEST_REAL"|"$DEST_REAL"/*) die "{{DIE_17}}" ;;
  esac
  refuse_destination_links
}

check_source
prepare_destination

say "{{SAY_1}}"
say "{{SAY_2}}"
say "{{SAY_3}}"
if [ -n "$PROFILE" ]; then
  say "{{SAY_4}}"
  if ! aws s3 sync "$SRC" "$DEST" --profile "$PROFILE" --only-show-errors --no-progress; then
    die "{{DIE_18}}"
  fi
else
  if ! aws s3 sync "$SRC" "$DEST" --only-show-errors --no-progress; then
    die "{{DIE_18}}"
  fi
fi
say "{{SAY_5}}"
say "{{SAY_6}}"
`

const tarScriptTemplate = `#!/usr/bin/env bash
# dcraft locale: {{LOCALE}}
{{HEADER_2}}
set -euo pipefail

SRC={{SOURCE_SH}}
PROFILE={{PROFILE_SH}}
SELF_DIR=$(CDPATH= cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd -P)
{{PROJECT_DIR_EXPR}}
{{DEST_EXPR}}

say() { printf '%s\n' "$*"; }
die() { printf '{{DIE_PREFIX}} %s\n' "$*" >&2; exit 1; }

command -v aws >/dev/null 2>&1 || die "{{DIE_1}}"
command -v tar >/dev/null 2>&1 || die "{{DIE_2_2}}"
command -v gzip >/dev/null 2>&1 || die "{{DIE_3_2}}"

check_source() {
  [ -n "$SRC" ] || die "{{DIE_2}}"
  case "$SRC" in
    s3://*) ;;
    *) die "{{DIE_3}}" ;;
  esac
  case "$SRC" in
    *"?"*|*"#"*) die "{{DIE_4}}" ;;
  esac
  authority=${SRC#s3://}
  authority=${authority%%/*}
  case "$authority" in
    ''|*@*) die "{{DIE_5}}" ;;
  esac
  case "$SRC" in
    *.tar.gz) ;;
    *) die "{{DIE_8_2}}" ;;
  esac
}

refuse_destination_links() {
  local links
  if ! links=$(find "$DEST" -type l -print -quit 2>/dev/null); then
    die "{{DIE_7}}"
  fi
  if [ -n "$links" ]; then
    die "{{DIE_8}}"
  fi
}

validate_destination() {
  local rel part cur
  [ -d "$PROJECT_DIR" ] || die "{{DIE_9}}"
  case "$DEST" in
    "$PROJECT_DIR"/*) ;;
    *) die "{{DIE_12_2}}" ;;
  esac
  [ "$DEST" != "$PROJECT_DIR" ] || die "{{DIE_15}}"
  rel=${DEST#"$PROJECT_DIR"/}
  cur=$PROJECT_DIR
  while [ -n "$rel" ]; do
    case "$rel" in
      */*) part=${rel%%/*}; rel=${rel#*/} ;;
      *) part=$rel; rel='' ;;
    esac
    case "$part" in
      ''|'.') continue ;;
      '..') die "{{DIE_14_2}}" ;;
    esac
    cur="$cur/$part"
    if [ -L "$cur" ]; then
      die "{{DIE_12}}"
    fi
  done
  if [ -L "$DEST" ]; then
    die "{{DIE_10}}"
  fi
  if [ -e "$DEST" ] && [ ! -d "$DEST" ]; then
    die "{{DIE_11}}"
  fi
  case "$SELF_DIR" in
    "$DEST"|"$DEST"/*) die "{{DIE_17}}" ;;
  esac
  if [ -d "$DEST" ]; then
    DEST_REAL=$(CDPATH= cd -- "$DEST" && pwd -P) || die "{{DIE_14}}"
    case "$DEST_REAL" in
      "$PROJECT_DIR"|"$PROJECT_DIR"/*) ;;
      *) die "{{DIE_16}}" ;;
    esac
    refuse_destination_links
  fi
}

prepare_destination() {
  validate_destination
  mkdir -p -- "$DEST" || die "{{DIE_13}}"
  DEST_REAL=$(CDPATH= cd -- "$DEST" && pwd -P) || die "{{DIE_14}}"
  case "$DEST_REAL" in
    "$PROJECT_DIR"|"$PROJECT_DIR"/*) ;;
    *) die "{{DIE_16}}" ;;
  esac
  case "$SELF_DIR" in
    "$DEST_REAL"|"$DEST_REAL"/*) die "{{DIE_17}}" ;;
  esac
  refuse_destination_links
}

check_source
validate_destination

WORK=$(mktemp -d "${TMPDIR:-/tmp}/dcraft-s3-hook.XXXXXX") || die "{{DIE_25}}"
cleanup() {
  case "${WORK:-}" in
    '') return 0 ;;
  esac
  rm -rf -- "$WORK" 2>/dev/null || true
}
trap cleanup EXIT
trap 'exit 130' HUP INT TERM
ARCHIVE=$WORK/artifact.tar.gz
STAGE=$WORK/stage
mkdir -m 700 -- "$STAGE" || die "{{DIE_26}}"

say "{{SAY_1}}"
say "{{SAY_2}}"
say "{{SAY_3_2}}"
if [ -n "$PROFILE" ]; then
  say "{{SAY_4}}"
  if ! aws s3 cp "$SRC" "$ARCHIVE" --profile "$PROFILE" --only-show-errors --no-progress; then
    die "{{DIE_27}}"
  fi
else
  if ! aws s3 cp "$SRC" "$ARCHIVE" --only-show-errors --no-progress; then
    die "{{DIE_27}}"
  fi
fi
[ -s "$ARCHIVE" ] || die "{{DIE_29}}"
if ! gzip -t "$ARCHIVE"; then
  die "{{DIE_30}}"
fi

ENTRIES=$WORK/entries.txt
if ! tar -tzf "$ARCHIVE" > "$ENTRIES" 2>/dev/null; then
  die "{{DIE_31}}"
fi
[ -s "$ENTRIES" ] || die "{{DIE_32}}"

validate_entry() {
  local entry check rest part
  entry=$1
  case "$entry" in
    /*) die "{{DIE_33}}" ;;
  esac
  check=$entry
  case "$check" in
    */) check=${check%/} ;;
  esac
  [ -n "$check" ] || die "{{DIE_34}}"
  rest=$check
  while [ -n "$rest" ]; do
    case "$rest" in
      */*) part=${rest%%/*}; rest=${rest#*/} ;;
      *) part=$rest; rest='' ;;
    esac
    case "$part" in
      '') die "{{DIE_35}}" ;;
      '..') die "{{DIE_36}}" ;;
    esac
  done
}
while IFS= read -r entry; do
  validate_entry "$entry"
done < "$ENTRIES"

VERBOSE=$WORK/entries.verbose
if ! tar -tvzf "$ARCHIVE" > "$VERBOSE" 2>/dev/null; then
  die "{{DIE_37}}"
fi
while IFS= read -r line; do
  [ -n "$line" ] || continue
  kind=${line%"${line#?}"}
  case "$kind" in
    -|d|l) ;;
    h) die "{{DIE_38}}" ;;
    *) die "{{DIE_39}}" ;;
  esac
  case "$line" in
    *" -> "*)
      if [ "$kind" = "-" ]; then
        die "{{DIE_38}}"
      fi
      ;;
  esac
done < "$VERBOSE"

if ! tar -xzf "$ARCHIVE" -C "$STAGE"; then
  die "{{DIE_41}}"
fi

target_inside() {
  local link target dir rel rest part depth
  link=$1
  target=$2
  dir=$(dirname -- "$link")
  rel=${dir#"$STAGE"}
  depth=0
  rest=$rel
  while [ -n "$rest" ]; do
    case "$rest" in
      */*) part=${rest%%/*}; rest=${rest#*/} ;;
      *) part=$rest; rest='' ;;
    esac
    case "$part" in
      ''|'.') ;;
      *) depth=$((depth + 1)) ;;
    esac
  done
  rest=$target
  while [ -n "$rest" ]; do
    case "$rest" in
      */*) part=${rest%%/*}; rest=${rest#*/} ;;
      *) part=$rest; rest='' ;;
    esac
    case "$part" in
      ''|'.') ;;
      '..') depth=$((depth - 1)); if [ "$depth" -lt 0 ]; then return 1; fi ;;
      *) depth=$((depth + 1)) ;;
    esac
  done
  return 0
}

TREE=$WORK/tree.bin
if ! find "$STAGE" -print0 > "$TREE" 2>/dev/null; then
  die "{{DIE_42}}"
fi
while IFS= read -r -d '' path; do
  case "$path" in
    *$'\n'*|*$'\r'*) die "{{DIE_43}}" ;;
  esac
  if [ -L "$path" ]; then
    target=$(readlink -- "$path") || die "{{DIE_44}}"
    case "$target" in
      /*) die "{{DIE_45}}" ;;
    esac
    if ! target_inside "$path" "$target"; then
      die "{{DIE_46}}"
    fi
  elif [ ! -f "$path" ] && [ ! -d "$path" ]; then
    die "{{DIE_47}}"
  fi
done < "$TREE"

prepare_destination
if ! cp -R "$STAGE"/. "$DEST"/; then
  die "{{DIE_48}}"
fi
say "{{SAY_5}}"
say "{{SAY_6_2}}"
say "{{SAY_7}}"
`
