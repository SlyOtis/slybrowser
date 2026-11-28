#!/bin/bash

# @raycast.schemaVersion 1
# @raycast.title Organize Tabs
# @raycast.mode compact
# @raycast.packageName Slyb
# @raycast.icon slyb.png
# @raycast.description Sort every unsorted page of the workspace into a space, a group and a section. Duplicates, error pages and finished sign-ins are closed first. Runs the assistant, so it takes a while.

source "$(dirname "$0")/lib/slyb.sh"

act '{"id": "cmd:organize", "action": "open", "query": ""}'
