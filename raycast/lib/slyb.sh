PATH="/usr/bin:/bin:/usr/sbin:/sbin:$PATH"
SLYB_BIN=$(jq -r '.slyb // empty' "$HOME/.slyb/settings.json" 2>/dev/null)

fail() {
  echo "$1" >&2
  if [ -n "$SLYB_LAUNCHER" ]; then
    osascript -e 'on run argv' -e 'display notification (item 1 of argv) with title "Slyb"' -e 'end run' "$1" >/dev/null 2>&1
  fi
  exit "${2:-1}"
}

[ -x "$SLYB_BIN" ] || fail "slyb is not installed, run just install in the slybrowser repo"

sb() {
  local out code errors
  errors=$(mktemp)
  out=$("$SLYB_BIN" "$@" --json 2>"$errors")
  code=$?
  if [ $code -ne 0 ]; then
    out=$(grep -v '^step ' "$errors" | head -1)
    rm -f "$errors"
    fail "${out:-slyb $1 $2 failed with exit $code}" "$code"
  fi
  rm -f "$errors"
  printf '%s' "$out"
}

ask() {
  osascript -e 'on run argv' -e 'return text returned of (display dialog (item 1 of argv) default answer "" with title "Slyb")' -e 'end run' "$1" 2>/dev/null
}

pick() {
  local rows labels chosen
  rows=$(cat)
  [ -n "$rows" ] || return 0
  if [ "$(printf '%s\n' "$rows" | wc -l)" -eq 1 ]; then
    printf '%s\n' "$rows" | cut -f1
    return 0
  fi
  labels=$(printf '%s\n' "$rows" | head -200 | cut -f2- | awk '{ print NR "  " $0 }')
  chosen=$(osascript -e 'on run argv' -e 'set chosen to choose from list (paragraphs of (item 2 of argv)) with prompt (item 1 of argv) with title "Slyb"' -e 'if chosen is false then return ""' -e 'return item 1 of chosen' -e 'end run' "$1" "$labels" 2>/dev/null)
  [ -n "$chosen" ] || { echo cancel; return 0; }
  printf '%s\n' "$rows" | sed -n "${chosen%%  *}p" | cut -f1
}

front() {
  open -b no.slytech.slyb
}

JQ_DEFS='
def line: gsub("\\s+"; " ") | if length > 70 then .[0:69] + "…" else . end;
def host: capture("^[a-z]+://(?<h>[^/]+)").h // .;
def named($q): ascii_downcase | contains($q | ascii_downcase);
'
