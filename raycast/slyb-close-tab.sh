#!/bin/bash

# @raycast.schemaVersion 1
# @raycast.title Close Tab
# @raycast.mode silent
# @raycast.packageName Slyb
# @raycast.icon slyb.png
# @raycast.description Close the selected tab

source "$(dirname "$0")/lib/slyb.sh"

tabs=$(sb tab get) || exit $?
tab=$(printf '%s' "$tabs" | jq -r 'map(select(.selected))[0] // empty | [.id, (.title | if . == "" then "the tab" else . end)] | @tsv')
[ -n "$tab" ] || fail "No tab is selected"
sb tab delete "${tab%%$'\t'*}" >/dev/null || exit $?
echo "Closed ${tab#*$'\t'}"
