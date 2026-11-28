#!/bin/bash

# @raycast.schemaVersion 1
# @raycast.title Switch Workspace
# @raycast.mode silent
# @raycast.packageName Slyb
# @raycast.icon slyb.png
# @raycast.argument1 { "type": "text", "placeholder": "workspace", "optional": true }
# @raycast.description Switch Slyb to a workspace, each with its own logins. A name that matches one workspace switches at once; otherwise pick it in the palette.

source "$(dirname "$0")/lib/slyb.sh"

workspaces=$(sb workspace get) || exit $?
chosen=$(jq -n --argjson workspaces "$workspaces" "$JQ_DEFS"'{actions: [{id: "open", label: "Switch", key: "return"}], rows: ($workspaces | workspace_rows)}' | palette "Switch Workspace" "Pick a workspace" "$1")
act "$chosen"
