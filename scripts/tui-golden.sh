#!/usr/bin/env bash
# Regenerate both TUI golden sets under internal/ui/tui/testdata/golden.
#
# Usage:
#   scripts/tui-golden.sh            # rewrite every snapshot and report the diff
#   scripts/tui-golden.sh -check     # fail if any snapshot is stale (no writes)
#
# The matrix is committed as text, so it is reviewable in a pull request. This
# script exists so the command lives in the repository instead of in a ticket:
# the same command the snapshots name in their own header.
#
# Snapshots live in:
#   internal/ui/tui/testdata/golden/{color,nocolor}/<screen>.txt       Korean
#   internal/ui/tui/testdata/golden/en/{color,nocolor}/<screen>.txt    English
#
# Every set contains the visible text (escape sequences stripped), so a diff is a
# layout change, not an ANSI byte change. TestGoldenStructureDoesNotDependOnPaint
# proves the painted and colorless sets differ only in paint; the Korean set stays
# byte-identical while the English set is generated with EnglishReady injected.
set -eu

ROOT=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
GO=${GO:-go}
PKG=./internal/ui/tui

check_only=0
case "${1:-}" in
  -check | --check) check_only=1 ;;
  "") ;;
  *)
    echo "tui-golden: unknown argument: $1 (use -check to verify without writing)" >&2
    exit 2
    ;;
esac

if [ "$check_only" = 1 ]; then
  ( cd "$ROOT" && "$GO" test "$PKG" -run 'TestGolden' -count=1 )
  echo "tui-golden: snapshots are current"
  exit 0
fi

( cd "$ROOT" && "$GO" test "$PKG" -run 'TestGolden' -count=1 -update )
echo "tui-golden: rewrote the Korean and English sets under internal/ui/tui/testdata/golden"
