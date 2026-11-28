#!/bin/bash

# @raycast.schemaVersion 1
# @raycast.title Open Tab
# @raycast.mode silent
# @raycast.packageName Slyb
# @raycast.icon slyb.png
# @raycast.argument1 { "type": "text", "placeholder": "github.com/acme", "optional": true }
# @raycast.description Open an address in a new tab of the active workspace

source "$(dirname "$0")/lib/slyb.sh"

url=${1:-$(ask "Address to open")}
[ -n "$url" ] || exit 0
case $url in
  *://* | about:*) ;;
  *) url="https://$url" ;;
esac
sb tab create "$url" --select --claude=false >/dev/null || exit $?
front
echo "Opened $url"
