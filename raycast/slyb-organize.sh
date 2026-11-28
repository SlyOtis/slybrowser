#!/bin/bash

# @raycast.schemaVersion 1
# @raycast.title Organize Tabs
# @raycast.mode compact
# @raycast.packageName Slyb
# @raycast.icon slyb.png
# @raycast.description Sort every unsorted page of the workspace into a space, a group and a section

source "$(dirname "$0")/lib/slyb.sh"

sb organize >/dev/null || exit $?
echo "Organized"
