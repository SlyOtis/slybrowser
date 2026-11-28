#!/bin/bash

# @raycast.schemaVersion 1
# @raycast.title Switch Workspace
# @raycast.mode silent
# @raycast.packageName Slyb
# @raycast.icon slyb.png
# @raycast.argument1 { "type": "text", "placeholder": "workspace", "optional": true }
# @raycast.description Switch to a workspace by name, or pick one

source "$(dirname "$0")/lib/slyb.sh"

workspaces=$(sb workspace get) || exit $?
chosen=$(printf '%s' "$workspaces" | jq -r --arg q "$1" "$JQ_DEFS"'.[] | select(.name | named($q)) | [.id, .name] | @tsv' | pick "Switch to workspace")
[ "$chosen" != cancel ] || exit 0
[ -n "$chosen" ] || fail "No workspace matches ${1:-the choice}"
sb workspace update "$chosen" --select >/dev/null || exit $?
front
echo "Switched workspace"
