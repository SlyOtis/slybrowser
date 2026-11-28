#!/bin/bash

# @raycast.schemaVersion 1
# @raycast.title Open Tab
# @raycast.mode silent
# @raycast.packageName Slyb
# @raycast.icon slyb.png
# @raycast.argument1 { "type": "text", "placeholder": "address or search words", "optional": true }
# @raycast.description Open an address or a search in a new tab of the active workspace. With no text the palette opens on your most visited pages; ↵ opens the row, any other text opens as typed.

source "$(dirname "$0")/lib/slyb.sh"

if [ -n "$1" ]; then
  act "$(jq -n --arg query "$1" '{id: "typed", action: "open", query: $query}')"
  exit 0
fi
history=$(sb history get --limit 200) || exit $?
chosen=$(jq -n --argjson history "$history" "$JQ_DEFS"'{actions: open_actions, typed: typed_row, rows: ($history | history_rows([]))}' | palette "Open Tab" "Address, search words or a visited page" "")
act "$chosen"
