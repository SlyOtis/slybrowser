#!/usr/bin/env bash
set -euo pipefail

plan=0
urls=()
for a in "$@"; do
  case "$a" in
    --plan) plan=1 ;;
    -h|--help) echo "testing.sh [--plan] <url>...   reuse the project's Testing space, group and tabs, open what is missing, make Zen available"; exit 0 ;;
    *) urls+=("$a") ;;
  esac
done

command -v slyb >/dev/null || { echo "testing: slyb is not installed" >&2; exit 1; }
root=$(git rev-parse --show-toplevel 2>/dev/null) || { echo "testing: not inside a git repository" >&2; exit 2; }
name=$(basename "$root")

run() { if [ "$plan" = 1 ]; then printf 'would\t%s\n' "$*"; else "$@" >/dev/null; fi; }

workspace=$(slyb project get --json | jq -r --arg p "$root" '.projects[] | select(.path == $p) | .space // empty' | head -1)
[ -n "$workspace" ] || { echo "testing: slyb knows no workspace for $root; run 'slyb project sync' or tie its folder with 'slyb workspace folder create'" >&2; exit 3; }

space_of() { slyb space get --workspace "$workspace" --json | jq -r '.[] | select(.name == "Testing") | .id' | head -1; }
space=$(space_of)
if [ -n "$space" ]; then printf 'reused\tspace\tTesting\t%s\n' "$space"
else
  run slyb space create Testing --workspace "$workspace"
  space=$(space_of); printf 'created\tspace\tTesting\t%s\n' "${space:-planned}"
fi

group_of() { [ -n "$space" ] || return 0; slyb group get --workspace "$workspace" --json | jq -r --arg t "$name" --arg s "$space" '.[] | select(.title == $t and .space_id == $s) | .id' | head -1; }
group=$(group_of)
if [ -n "$group" ]; then printf 'reused\tgroup\t%s\t%s\n' "$name" "$group"
else
  run slyb group create "$name"
  if [ "$plan" = 0 ]; then
    made=$(slyb group get --workspace "$workspace" --json | jq -r --arg t "$name" '[.[] | select(.title == $t)] | last | .id // empty')
    [ -n "$made" ] && slyb group update "$made" --space "$space" >/dev/null
    group=$(group_of)
  fi
  printf 'created\tgroup\t%s\t%s\n' "$name" "${group:-planned}"
fi

for url in "${urls[@]}"; do
  if [ -n "$group" ] && slyb group get "$group" --detailed --json | jq -e --arg u "$url" '[.. | strings] | index($u) != null' >/dev/null; then
    printf 'reused\tpage\t%s\n' "$url"
  else
    run slyb group page create "${group:-<group>}" "$url"; printf 'added\tpage\t%s\n' "$url"
  fi
  tab=$(slyb tab get --json | jq -r --arg u "$url" '.[] | select(.url == $u) | .id' | head -1)
  if [ -n "$tab" ]; then
    run slyb tab update "$tab" --select; printf 'reused\ttab\t%s\t%s\n' "$tab" "$url"
  else
    run slyb tab create "$url" --group "${group:-<group>}"; printf 'opened\ttab\t%s\n' "$url"
  fi
done

if [ "$(slyb remote get --json | jq -r '.available')" = "true" ]; then
  printf 'reused\tremote\t%s\n' "$(slyb remote get --json | jq -r '.port')"
else
  run slyb remote create
  printf 'made\tremote\t%s\n' "$(slyb remote get --json | jq -r '.port // "planned"')"
fi
