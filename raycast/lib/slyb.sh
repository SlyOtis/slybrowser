PATH="/usr/bin:/bin:/usr/sbin:/sbin:$PATH"
SLYB_HOME="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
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

front() {
  open -b no.slytech.slyb
}

address() {
  sb eval "const fixup = Services.uriFixup; return fixup.getFixupURIInfo($(jq -n --arg text "$1" '$text'), fixup.FIXUP_FLAG_ALLOW_KEYWORD_LOOKUP | fixup.FIXUP_FLAG_FIX_SCHEME_TYPOS).preferredURI.spec" | jq -r .
}

JQ_DEFS='
def host: (capture("^[a-z-]+://(?<h>[^/]+)").h // .) | sub("^www\\."; "");
def named: if (.title // "") == "" then .url else .title end;
def names: map({key: .id, value: .name}) | from_entries;
def typed_row: {id: "typed", title: "Open or search %@", subtitle: "In a new tab of the active workspace, with the address or your search engine", symbol: "plus.circle.fill", tint: "green"};
def open_actions: [{id: "open", label: "Open", key: "return"}];
def tab_actions: [{id: "open", label: "Go to", key: "return"}, {id: "close", label: "Close tab", key: "cmd+delete"}];
def command_rows: [
  {id: "cmd:organize", title: "Organize tabs", subtitle: "Sort every unsorted page of the workspace into a space, a group and a section", symbol: "wand.and.stars", tint: "pink", section: "Commands"},
  {id: "cmd:close", title: "Close the selected tab", subtitle: "The tab in front in the Slyb window", symbol: "xmark.square.fill", tint: "red", section: "Commands"},
  {id: "cmd:sync", title: "Sync projects", subtitle: "Read the git repositories and Claude sessions again and place them in their workspaces", symbol: "arrow.triangle.2.circlepath", tint: "teal", section: "Commands"},
  {id: "cmd:update", title: "Check for a new Slyb", subtitle: "Build the next Slyb when Zen has released one; it moves in when Slyb is closed", symbol: "arrow.down.circle.fill", tint: "indigo", section: "Commands"},
  {id: "cmd:restart", title: "Restart Slyb", subtitle: "Quit and reopen the browser with every tab restored", symbol: "power", tint: "orange", section: "Commands"}
];
def workspace_rows: map({id: ("workspace:" + .id), title: .name, subtitle: (if .profile then "Workspace with the logins of " + .profile else "Workspace" end), badge: (if .active then "Active" else "" end), symbol: "person.crop.square.fill", tint: "orange", section: "Workspaces"});
def space_rows($names): map({id: ("space:" + .id), title: .name, subtitle: "Space with \(.groups) group\(if .groups == 1 then "" else "s" end), pick one of them next", badge: ($names[.workspace] // ""), symbol: "rectangle.3.group.fill", tint: "teal", section: "Spaces"});
def group_rows($names): map({id: ("group:" + .id), title: .title, subtitle: ("Group with \(.pages) page\(if .pages == 1 then "" else "s" end)" + (if .shelf != "" then " on the shelf " + .shelf else "" end)), badge: ($names[.space] // ""), symbol: "square.stack.3d.up.fill", tint: "purple", section: "Groups"});
def tab_rows($names): map({id: ("tab:" + .id), title: named, subtitle: (.url | host), badge: ($names[.space // ""] // ""), symbol: (if .pinned then "pin.fill" elif .loaded then "macwindow" else "moon.zzz.fill" end), tint: "blue", section: "Open tabs"});
def history_rows($tabs): ([$tabs[].url]) as $open | map(select(.url as $u | $open | index($u) | not) | {id: ("url:" + .url), title: named, subtitle: (.url | host), badge: "\(.visits) visit\(if .visits == 1 then "" else "s" end)", symbol: "clock.arrow.circlepath", tint: "gray", section: "History"});
'

palette() {
  local spec single
  spec=$(jq -c --arg title "$1" --arg placeholder "$2" --arg query "$3" --arg icon "$SLYB_HOME/slyb.png" '. + {title: $title, placeholder: $placeholder, query: $query, icon: $icon}')
  if [ -n "$3" ]; then
    single=$(printf '%s' "$spec" | jq -c '(.query | ascii_downcase) as $q | [.rows[] | select(.title | ascii_downcase | contains($q))] | if length == 1 then {id: .[0].id, action: "open", query: ""} else empty end')
    if [ -n "$single" ]; then
      printf '%s' "$single"
      return 0
    fi
  fi
  [ -x "$SLYB_HOME/bin/slyb-palette" ] || fail "the palette is not built, run just install in the slybrowser repo"
  printf '%s' "$spec" | "$SLYB_HOME/bin/slyb-palette"
  return 0
}

act() {
  local id action query groups workspaces chosen tab
  [ -n "$1" ] || exit 0
  id=$(printf '%s' "$1" | jq -r .id)
  action=$(printf '%s' "$1" | jq -r .action)
  query=$(printf '%s' "$1" | jq -r .query)
  case $id in
    typed)
      query=$(address "$query") || exit $?
      sb tab create "$query" --select --claude=false >/dev/null || exit $?
      front
      echo "Opened $query"
      ;;
    tab:*)
      if [ "$action" = close ]; then
        sb tab delete "${id#tab:}" >/dev/null || exit $?
        echo "Closed the tab"
      else
        sb tab update "${id#tab:}" --select >/dev/null || exit $?
        front
        echo "Went to the tab"
      fi
      ;;
    url:*)
      sb tab create "${id#url:}" --select --claude=false >/dev/null || exit $?
      front
      echo "Opened ${id#url:}"
      ;;
    group:*)
      sb tab create --group "${id#group:}" >/dev/null || exit $?
      front
      echo "Opened the group"
      ;;
    workspace:*)
      sb workspace update "${id#workspace:}" --select >/dev/null || exit $?
      front
      echo "Switched workspace"
      ;;
    space:*)
      groups=$(sb group get) || exit $?
      workspaces=$(sb workspace get) || exit $?
      chosen=$(jq -n --arg space "${id#space:}" --argjson groups "$groups" --argjson workspaces "$workspaces" "$JQ_DEFS"'{actions: open_actions, rows: ($groups | map(select(.space_id == $space)) | group_rows($workspaces | names))}' | palette "Open Group" "Pick a group of the space" "")
      act "$chosen"
      ;;
    cmd:organize)
      sb organize >/dev/null || exit $?
      echo "Organized"
      ;;
    cmd:close)
      tab=$(sb tab get) || exit $?
      tab=$(printf '%s' "$tab" | jq -r 'map(select(.selected))[0].id // empty')
      [ -n "$tab" ] || fail "No tab is selected"
      sb tab delete "$tab" >/dev/null || exit $?
      echo "Closed the tab"
      ;;
    cmd:sync)
      sb project sync >/dev/null || exit $?
      echo "Synced projects"
      ;;
    cmd:update)
      sb browser update >/dev/null || exit $?
      echo "Checked for a new Slyb"
      ;;
    cmd:restart)
      sb restart >/dev/null || exit $?
      echo "Restarting Slyb"
      ;;
  esac
}
