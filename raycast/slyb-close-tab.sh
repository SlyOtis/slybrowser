#!/bin/bash

# @raycast.schemaVersion 1
# @raycast.title Close Tab
# @raycast.mode silent
# @raycast.packageName Slyb
# @raycast.icon slyb.png
# @raycast.description Close the tab in front in the Slyb window, at once and without a palette. To close another tab use Lookup Tab and ⌘⌫.

source "$(dirname "$0")/lib/slyb.sh"

act '{"id": "cmd:close", "action": "open", "query": ""}'
