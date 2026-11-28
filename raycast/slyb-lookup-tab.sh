#!/bin/bash

# @raycast.schemaVersion 1
# @raycast.title Lookup Tab
# @raycast.mode silent
# @raycast.packageName Slyb
# @raycast.icon slyb.png
# @raycast.argument1 { "type": "text", "placeholder": "words in the title or address", "optional": true }
# @raycast.description Find an open tab or a visited page. ↵ goes to it in its workspace, ⌘⌫ closes the tab, ⌘1–9 picks a row; text that matches one tab goes straight to it.

source "$(dirname "$0")/lib/slyb.sh"

tabs=$(sb tab get) || exit $?
workspaces=$(sb workspace get) || exit $?
history=$(sb history get --limit 200) || exit $?
chosen=$(jq -n --argjson tabs "$tabs" --argjson workspaces "$workspaces" --argjson history "$history" "$JQ_DEFS"'{actions: tab_actions, typed: typed_row, rows: (($tabs | tab_rows($workspaces | names)) + ($history | history_rows($tabs)))}' | palette "Lookup Tab" "Search open tabs and history" "$1")
act "$chosen"
