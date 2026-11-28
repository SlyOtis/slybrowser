#!/bin/bash

# @raycast.schemaVersion 1
# @raycast.title Lookup Tab
# @raycast.mode silent
# @raycast.packageName Slyb
# @raycast.icon slyb.png
# @raycast.argument1 { "type": "text", "placeholder": "words in the title or address", "optional": true }
# @raycast.description Find an open tab or a visited page by words and go to it

source "$(dirname "$0")/lib/slyb.sh"

words=${1:-$(ask "Words in the title or address")}
[ -n "$words" ] || exit 0
found=$(sb search $words --limit 40) || exit $?
chosen=$(printf '%s' "$found" | jq -r "$JQ_DEFS"'
  ([.tabs[].url]) as $open
  | (.tabs[] | ["tab:" + .id, "● " + ((if .title == "" then .url else .title end) | line) + "  ·  " + (.url | host)]),
    ((.history // [])[] | select(.url as $u | $open | index($u) | not) | ["url:" + .url, ((if .title == "" then .url else .title end) | line) + "  ·  " + (.url | host)])
  | @tsv' | pick "Go to")
[ "$chosen" != cancel ] || exit 0
[ -n "$chosen" ] || fail "Nothing matches $words"
case $chosen in
  tab:*) sb tab update "${chosen#tab:}" --select >/dev/null || exit $? ;;
  url:*) sb tab create "${chosen#url:}" --select --claude=false >/dev/null || exit $? ;;
esac
front
echo "Found $words"
