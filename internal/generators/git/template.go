package git

// gitScriptTemplate is the reviewed script body. It contains Korean guidance
// for a human maintainer and English commands. Placeholders are replaced by
// render; the body must stay valid for bash 3.2 (macOS) and modern Linux bash.
const gitScriptTemplate = `#!/usr/bin/env bash
# dcraft locale: {{LOCALE}}
{{HEADER}}
set -euo pipefail

# SELF_DIR uses only bash builtins: a generated script must still reach its
# own guidance when PATH is empty (no dirname, no git). An external command
# inside a command substitution would fail silently here — command
# substitution does not trip "set -e" — and leave SELF_DIR empty.
case "${BASH_SOURCE[0]}" in
  */*) SELF_DIR=${BASH_SOURCE[0]%/*} ;;
  *)   SELF_DIR=. ;;
esac
SELF_DIR=$(CDPATH= cd -- "$SELF_DIR" && pwd -P)

REPO={{REPO_SH}}
REF={{REF_SH}}
REF_KIND={{KIND_SH}}
{{PROJECT_DIR_EXPR}}
{{DEST_EXPR}}

say() { printf '%s\n' "$*"; }
die() { printf '{{DIE_PREFIX}} %s\n' "$*" >&2; exit 1; }

command -v git >/dev/null 2>&1 || die "{{DIE_1}}"

[ -n "$REPO" ] || die "{{DIE_2}}"
case "$REPO" in
  -*) die "{{DIE_3}}" ;;
esac

check_repo_credentials() {
  case "$REPO" in
    *"://"*) ;;
    *) return 0 ;;
  esac
  scheme=${REPO%%://*}
  rest=${REPO#*://}
  authority=${rest%%/*}
  case "$authority" in
    *@*) ;;
    *) return 0 ;;
  esac
  userinfo=${authority%@*}
  case "$scheme" in
    http|https|HTTP|HTTPS)
      die "{{DIE_4}}" ;;
  esac
  case "$userinfo" in
    *:*) die "{{DIE_5}}" ;;
  esac
}
check_repo_credentials

is_full_sha() {
  case "$1" in
    *[!0-9a-fA-F]*) return 1 ;;
  esac
  case "${#1}" in
    40|64) return 0 ;;
    *) return 1 ;;
  esac
}

validate_ref_name() {
  local kind_value="$1"
  local name="$2"
  case "$name" in
    ''|-*) die "{{DIE_6}}" ;;
  esac
  case "$name" in
    *" "*|*"	"*) die "{{DIE_7}}" ;;
  esac
  if [ "$kind_value" = "tag" ]; then
    git check-ref-format "refs/tags/$name" >/dev/null 2>&1 || die "{{DIE_8}}"
  else
    git check-ref-format "refs/heads/$name" >/dev/null 2>&1 || die "{{DIE_9}}"
  fi
}

KIND=''
if [ "$REF_KIND" = "commit" ]; then
  is_full_sha "$REF" || die "{{DIE_10}}"
  KIND=commit
  REF=$(printf '%s' "$REF" | tr 'A-F' 'a-f')
elif [ "$REF_KIND" = "branch" ]; then
  case "$REF" in
    refs/heads/*) REF=${REF#refs/heads/} ;;
    refs/*) die "{{DIE_11}}" ;;
  esac
  validate_ref_name branch "$REF"
  KIND=branch
elif [ "$REF_KIND" = "tag" ]; then
  case "$REF" in
    refs/tags/*) REF=${REF#refs/tags/} ;;
    refs/*) die "{{DIE_12}}" ;;
  esac
  validate_ref_name tag "$REF"
  KIND=tag
elif [ "$REF_KIND" = "auto" ]; then
  if is_full_sha "$REF"; then
    KIND=commit
    REF=$(printf '%s' "$REF" | tr 'A-F' 'a-f')
  else
    case "$REF" in
    refs/heads/*)
      REF=${REF#refs/heads/}
      validate_ref_name branch "$REF"
      KIND=branch
      ;;
    refs/tags/*)
      REF=${REF#refs/tags/}
      validate_ref_name tag "$REF"
      KIND=tag
      ;;
    refs/*)
      die "{{DIE_13}}"
      ;;
    *)
      if [[ "$REF" =~ ^[0-9a-fA-F]{4,39}$ ]]; then
        die "{{DIE_14}}"
      fi
      validate_ref_name branch "$REF"
      has_branch=0
      has_tag=0
      if git ls-remote --exit-code --heads "$REPO" "refs/heads/$REF" >/dev/null 2>&1; then
        has_branch=1
      else
        status=$?
        [ "$status" -eq 2 ] || die "{{DIE_15}}"
      fi
      if git ls-remote --exit-code --tags "$REPO" "refs/tags/$REF" >/dev/null 2>&1; then
        has_tag=1
      else
        status=$?
        [ "$status" -eq 2 ] || die "{{DIE_16}}"
      fi
      if [ "$has_branch" -eq 1 ] && [ "$has_tag" -eq 1 ]; then
        die "{{DIE_17}}"
      elif [ "$has_branch" -eq 1 ]; then
        KIND=branch
      elif [ "$has_tag" -eq 1 ]; then
        validate_ref_name tag "$REF"
        KIND=tag
      else
        die "{{DIE_18}}"
      fi
      ;;
    esac
  fi
else
  die "{{DIE_19}}"
fi

[ -d "$PROJECT_DIR" ] || die "{{DIE_20}}"
DEST_PARENT=$(dirname -- "$DEST")
mkdir -p -- "$DEST_PARENT" || die "{{DIE_21}}"

if [ -e "$DEST" ] || [ -L "$DEST" ]; then
  [ -d "$DEST" ] || die "{{DIE_22}}"
  DEST_REAL=$(CDPATH= cd -- "$DEST" && pwd -P)
else
  DEST_REAL=$(CDPATH= cd -- "$DEST_PARENT" && pwd -P)/$(basename -- "$DEST")
fi
[ "$DEST_REAL" != "$PROJECT_DIR" ] || die "{{DIE_23}}"
case "$SELF_DIR" in
  "$DEST_REAL"|"$DEST_REAL"/*) die "{{DIE_24}}" ;;
esac

MODE=clone
if [ -d "$DEST" ] && [ -n "$(ls -A "$DEST" 2>/dev/null || true)" ]; then
  if git -C "$DEST" rev-parse --show-toplevel >/dev/null 2>&1; then
    ROOT=$(git -C "$DEST" rev-parse --show-toplevel)
    ROOT_REAL=$(CDPATH= cd -- "$ROOT" && pwd -P)
    if [ "$ROOT_REAL" = "$DEST_REAL" ]; then
      MODE=update
    else
      die "{{DIE_25}}"
    fi
  else
    die "{{DIE_26}}"
  fi
fi

if [ "$MODE" = "update" ]; then
  origin=$(git -C "$DEST" remote get-url origin 2>/dev/null) || die "{{DIE_27}}"
  [ "$origin" = "$REPO" ] || die "{{DIE_28}}"
  dirty=$(git -C "$DEST" status --porcelain) || die "{{DIE_29}}"
  if [ -n "$dirty" ]; then
    die "{{DIE_30}}"
  fi
  # A managed destination records the last commit this script checked out. If
  # HEAD moved since then, it may be the user's local commit or checkout;
  # refuse instead of making it hard to find.
  GIT_DIR=$(git -C "$DEST" rev-parse --absolute-git-dir) || die "{{DIE_31}}"
  MARKER="$GIT_DIR/dcraft-git-hook.head"
  if [ -f "$MARKER" ]; then
    LAST_SYNC=$(cat "$MARKER" 2>/dev/null) || die "{{DIE_32}}"
    CURRENT_HEAD=$(git -C "$DEST" rev-parse --verify --quiet HEAD 2>/dev/null || true)
    if [ -n "$CURRENT_HEAD" ] && [ "$CURRENT_HEAD" != "$LAST_SYNC" ]; then
      die "{{DIE_33}}"
    fi
  fi
else
  git clone --quiet --depth 1 --no-checkout -- "$REPO" "$DEST" || die "{{DIE_34}}"
  GIT_DIR=$(git -C "$DEST" rev-parse --absolute-git-dir) || die "{{DIE_35}}"
  MARKER="$GIT_DIR/dcraft-git-hook.head"
fi

case "$KIND" in
  branch) REFSPEC="refs/heads/$REF" ;;
  tag) REFSPEC="refs/tags/$REF" ;;
  commit) REFSPEC="$REF" ;;
  *) die "{{DIE_36}}" ;;
esac

git -C "$DEST" fetch --quiet --depth 1 origin "$REFSPEC" || die "{{DIE_37}}"
COMMIT=$(git -C "$DEST" rev-parse --verify --quiet 'FETCH_HEAD^{commit}') || die "{{DIE_38}}"
OLD_HEAD=$(git -C "$DEST" rev-parse --verify --quiet HEAD 2>/dev/null || true)
if [ -n "$OLD_HEAD" ]; then
  # Keep the previous commit reachable even when the destination was adopted
  # from an older setup. This is a ref write, not a checkout or reset.
  git -C "$DEST" update-ref refs/dcraft/previous "$OLD_HEAD" || say "{{SAY_1}}"
fi
git -C "$DEST" checkout --quiet --detach "$COMMIT" || die "{{DIE_39}}"

HEAD_SHA=$(git -C "$DEST" rev-parse HEAD)
printf '%s\n' "$HEAD_SHA" > "$MARKER" || say "{{SAY_2}}"
say "{{SAY_3}}"
say "{{SAY_4}}"
say "{{SAY_5}}"
`
