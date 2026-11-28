#!/bin/bash

# @raycast.schemaVersion 1
# @raycast.title Open Group
# @raycast.mode silent
# @raycast.packageName Slyb
# @raycast.icon slyb.png
# @raycast.argument1 { "type": "text", "placeholder": "group", "optional": true }
# @raycast.description Open a new tab in a group by its title, in the group's workspace and login

source "$(dirname "$0")/lib/slyb.sh"

groups=$(sb group get) || exit $?
group=$(printf '%s' "$groups" | jq -r --arg q "$1" "$JQ_DEFS"'.[] | select(.title | named($q)) | [.id, (.title | line) + "  ·  " + .shelf + "  ·  \(.pages) pages"] | @tsv' | pick "Open group")
[ "$group" != cancel ] || exit 0
[ -n "$group" ] || fail "No group matches ${1:-the choice}"
sb tab create --group "$group" >/dev/null || exit $?
front
echo "Opened the group"
