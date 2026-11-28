#!/bin/bash

# @raycast.schemaVersion 1
# @raycast.title Open Space
# @raycast.mode silent
# @raycast.packageName Slyb
# @raycast.icon slyb.png
# @raycast.argument1 { "type": "text", "placeholder": "space", "optional": true }
# @raycast.description Pick a sidebar space, then one of its groups, and open a new tab in that group, in its workspace and login.

source "$(dirname "$0")/lib/slyb.sh"

spaces=$(sb space get) || exit $?
workspaces=$(sb workspace get) || exit $?
chosen=$(jq -n --argjson spaces "$spaces" --argjson workspaces "$workspaces" "$JQ_DEFS"'{actions: [{id: "open", label: "Show groups", key: "return"}], rows: ($spaces | space_rows($workspaces | names))}' | palette "Open Space" "Pick a space" "$1")
act "$chosen"
