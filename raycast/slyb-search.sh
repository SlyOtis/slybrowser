#!/bin/bash

# @raycast.schemaVersion 1
# @raycast.title Search Slyb
# @raycast.mode silent
# @raycast.packageName Slyb
# @raycast.icon slyb.png
# @raycast.argument1 { "type": "text", "placeholder": "tab, group, space, workspace, command or address", "optional": true }
# @raycast.description The Slyb palette with everything in it: commands, workspaces, spaces, groups, open tabs and history. Type to filter, ↵ opens, ⌘⌫ closes a tab, ⌘1–9 picks a row, and any other text opens as an address or a search.

source "$(dirname "$0")/lib/slyb.sh"

tabs=$(sb tab get) || exit $?
workspaces=$(sb workspace get) || exit $?
spaces=$(sb space get) || exit $?
groups=$(sb group get) || exit $?
history=$(sb history get --limit 200) || exit $?
chosen=$(jq -n --argjson tabs "$tabs" --argjson workspaces "$workspaces" --argjson spaces "$spaces" --argjson groups "$groups" --argjson history "$history" "$JQ_DEFS"'
  ($workspaces | names) as $names
  | {actions: tab_actions, typed: typed_row, rows: (command_rows + ($workspaces | workspace_rows) + ($spaces | space_rows($names)) + ($groups | group_rows($names)) + ($tabs | tab_rows($names)) + ($history | history_rows($tabs)))}' | palette "Search" "Search Slyb, or type an address" "$1")
act "$chosen"
