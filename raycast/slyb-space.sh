#!/bin/bash

# @raycast.schemaVersion 1
# @raycast.title Open Space
# @raycast.mode silent
# @raycast.packageName Slyb
# @raycast.icon slyb.png
# @raycast.argument1 { "type": "text", "placeholder": "space", "optional": true }
# @raycast.description Pick a sidebar space, then one of its groups, and open a new tab in it

source "$(dirname "$0")/lib/slyb.sh"

spaces=$(sb space get) || exit $?
space=$(printf '%s' "$spaces" | jq -r --arg q "$1" "$JQ_DEFS"'.[] | select(.name | named($q)) | [.id, .name + "  ·  \(.groups) groups"] | @tsv' | pick "Open space")
[ "$space" != cancel ] || exit 0
[ -n "$space" ] || fail "No space matches ${1:-the choice}"
groups=$(sb group get) || exit $?
group=$(printf '%s' "$groups" | jq -r --arg space "$space" "$JQ_DEFS"'.[] | select(.space_id == $space) | [.id, (.title | line) + "  ·  \(.pages) pages"] | @tsv' | pick "Open group")
[ "$group" != cancel ] || exit 0
[ -n "$group" ] || fail "The space holds no group to open"
sb tab create --group "$group" >/dev/null || exit $?
front
echo "Opened the group"
