#!/bin/bash

# @raycast.schemaVersion 1
# @raycast.title Open Group
# @raycast.mode silent
# @raycast.packageName Slyb
# @raycast.icon slyb.png
# @raycast.argument1 { "type": "text", "placeholder": "group", "optional": true }
# @raycast.description Open a new tab in a group, in the group's own workspace and login. A title that matches one group opens at once; otherwise pick it in the palette.

source "$(dirname "$0")/lib/slyb.sh"

groups=$(sb group get) || exit $?
workspaces=$(sb workspace get) || exit $?
chosen=$(jq -n --argjson groups "$groups" --argjson workspaces "$workspaces" "$JQ_DEFS"'{actions: open_actions, rows: ($groups | group_rows($workspaces | names))}' | palette "Open Group" "Pick a group" "$1")
act "$chosen"
