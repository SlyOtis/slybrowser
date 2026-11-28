---
name: slyb
description: Controls slybrowser, the user's own build of the Zen browser, through the slyb cli and its mcp server, and keeps its spaces, groups, projects and pages organized the way the user wants. Use when asked to list, open, close, switch or read tabs, organize tabs into groups or by a prompt, build a group, find similar pages, place pages opened from outside with rules, tie folders and projects to spaces, forget pages Claude taught the browser, delete history, change the welcome page and its journey, change spaces, the sidebar or the top apps, search history, when a page of the user's own Zen is to be driven, scraped or tested with a browser automation tool, or when the user says how they want the browser organized.
---

# slyb

slybrowser is Slyb, `/Applications/Slyb.app` (`no.slytech.slyb`): the official Zen release copied under its own name, owl icon and bundle id, with an unsigned privileged experiment extension, `slybrowser@slytech.no`, in its profile. The extension runs in the parent process, serves a unix socket at `~/.slyb/browser.sock`, and replaces Zen's tab list with cards. Its menus, pages and logos say Slyb; the browser underneath is Firefox and its Gecko engine, by way of Zen, and its About window says so. slybrowser has no releases: clone it, run `just install`, and fork it or open a pull request. It is signed with the self-signed identity `slyb code signing`, made once in the login keychain, so a macOS permission granted to Slyb, such as screen recording for `slyb theme sample`, survives the next build. Zen's own updater is turned off in Slyb by policy; `slyb browser update` builds the next one from the latest Zen release, and the launch agent `no.slytech.slyb.update` runs it every six hours. An installed Zen.app is never modified. Output is a table on a terminal and json in a pipe or with `--json`.

## What the user sees

1. Top bar: the sidebar button, then home (the welcome page), the Groups / Projects view toggle, New space, Sync projects and Reload. When the sidebar is narrow they move into the "…" menu under headings, Reload first; back and forward stay.
2. Top apps: a grid of the most used sites above the address area.
3. The address area shows the current page in the colors of its group, with a copy button and a clear site data button that warns first.
4. Ungrouped: open pages no group holds, at the top of the space.
5. A space: its header, with its icon, expand all, the settings menu and the chevron. The space scrolls as one unit; groups and sections never scroll on their own.
6. Groups view: groups are cards on shelves, painted from their favicon colors, with text in whatever color reads best on them. A card's header sticks while its pages scroll. Inside, sections nest. Unverified pages sit in their own section.
7. Projects view: one card per project of this space, by shelf, with its open tabs, the pages Claude used in it and the pages you visited. No space header. The first assistant action on a project makes it a group linked to it.
8. Every link has a "…" button and a right-click menu: sort it into a group, remove it from history, from Claude or both, isolate it in a new group with a login of its own, either with the site's current cookies copied in (Isolate with this session…) or signed out (Isolate in its own group…), or clear the history of its whole domain. Removals are instant and finish in the background.
9. A group's "…" menu holds Remove group… (it and its pages leave the sidebar, its open tabs stay as loose tabs) and Delete group… (its open tabs close too), both behind a warning.
9.1. The menus of a workspace, a space and a group each hold Actions…, which opens the actions view for it in a tab: the catalogue of triggers and nodes on the left, the node graph of the chosen action in the middle, its test result and recorded runs on the right. A node is added from the catalogue, linked by dragging from its handle, configured with a double click, and removed with delete.
10. cmd or ctrl plus w unloads a tab that belongs to a group and keeps it in the group's list; it closes a pinned tab that belongs to no group.
11. Every AI action animates the element it started from; nothing pops up for it.
12. The welcome page: the greeting and tagline, then the journey since the day's start as a tree grown from the roots, with times on the trunk, each point on a branch with icon actions, its subpages and followed links as leaves, and all-at-once actions at the roots.

The interface never names Claude in its labels for the assistant; Claude only appears where the user's data is about Claude.

## Workspaces and spaces

A workspace is Zen's workspace: it has exactly one profile (its container, named after it, which keeps its logins), a domain, and the icon and theme that come from the domain's favicon. Its information sits in the bottom bar: the workspace icons, its name and its theme. A space is something else entirely: a named part of the sidebar that holds groups. A workspace can hold several spaces, each with its own header, name, icon and menu (Rename…, Icon…, New space…, Remove space…, which moves its groups to another space of the workspace and shows only when there is one, and Delete space…, which deletes it with its groups and their pages and closes their open tabs), never the workspace's. The hierarchy is workspace > space > group: deleting a workspace deletes its spaces and their groups. Each space keeps a history of what was sorted into it and what was discarded. Folders and domains are tied to workspaces (`space folder`, `space domain`), and each project lands in the workspace of the deepest tied folder holding it, then by its domain, then by the rules, then by the hosts its Claude sessions used.

## Commands

| Command | Does |
|---|---|
| `slyb status` | Zen version, windows, tab count, active space |
| `slyb tab get` / `tab create <url>` / `tab update <id>` / `tab delete <id>...` / `tab content get <id>` | tabs |
| `slyb group get [id] [--detailed]` / `group create <title>` or `--ask "<what it holds>"` / `group update <id> [--space <id or name>]` / `group delete <id>` | groups |
| `slyb group page create\|update\|delete <group_id> <url>` | add, verify or remove a page |
| `slyb group similar <id>` | pages like the group's, added unverified |
| `slyb space build "<what it should hold>" [--workspace] [--plan]` | build a space from a prompt: code catalogs stored pages, history, Claude pages and local repos; the assistant returns groups and sections as address prefixes and repo names; code fills them and adds a rule per group |
| `slyb page get [--query] [--host]` | the metadata stored for every page loaded: title, description, site, type, heading, when and in which workspace |
| `slyb live get [url]` / `live create <url> [--every <min>]` / `live update <url> --every <min>` / `live delete <url>` / `live sync [url]` | live items: a page that listens for what changes on it and shows a count on its row; a GitHub repository page lists its open pull requests and issues as subpages, read with gh every `--every` minutes (5 by default, 0 for only when opened) and when it gets focus; any other page counts from its tab title, such as "(3) Inbox"; stored in `~/.slyb/live.json` |
| `slyb organize` | sort every unsorted page of the workspace into a space, a group and a section; duplicates, error pages, steps on the way and finished sign-ins are discarded, recorded and closed first |
| `slyb organize [--space] [--group [--section]] [--project] [--page <url>] [--prompt "<how>"] [--history] [--plan]` | place loose tabs, rearrange a group, sort one page, or arrange by a prompt |
| `slyb summary create [--space\|--group [--section]\|--project]` / `summary get` / `summary delete <id>` | summaries in the space's AI area |
| `slyb suggestion apply <welcome\|summary_id> <group\|space\|rule> <index> [--page <url>]` | make what a summary suggested |
| `slyb rule create --space\|--group [--section] (--script\|--file\|--ask "<what to catch>")` / `rule update <id> (--name\|--script\|--file\|--ask "<how it should change>")` / `rule get` / `rule delete <id>` / `rule match <url>` | Tengo rules for pages opened from outside the browser |
| `slyb action get [id] [--workspace\|--space\|--group] [--runs]` / `action create <name> [--workspace\|--space\|--group <id>] [--trigger <event>]` / `action update <id> [--name] [--status active\|paused]` / `action delete <id>` | actions: node graphs that run on a browser event, for a workspace, a space, a group or the whole browser |
| `slyb action node get [action_id]` / `action node create <action_id> (--node <key> \| --kind <kind> --code\|--file) [--name] [--input <json>]` / `action node update <action_id> <node_id>` / `action node delete <action_id> <node_id>` | the catalogue of nodes, and the nodes placed in an action |
| `slyb action link create <action_id> <from> <to> [--type] [--path]` / `action link delete <action_id> <link_id>` | the links between the nodes |
| `slyb action run <trigger> [--action <id>] [--data <json>] [--dry]` | run the actions an event starts, or one action, and print each node's result and the effects |
| `slyb space get` / `space create <name> [--color]` / `space update <id>` | spaces, each with its own profile |
| `slyb space folder get\|create\|delete <space_id> <path>` | folders whose projects belong to a space |
| `slyb space domain get\|create\|delete <space_id> <domain>` | a space's domain: its icon and theme, and the pages opened from outside that belong to it |
| `slyb space route get\|create\|delete` | Zen's own routing rules |
| `slyb project get` / `project sync` | projects from git repositories and Claude sessions |
| `slyb forgotten create [url...] [--search] [--space\|--group\|--project] [--from claude\|sidebar\|both] [--history]` / `forgotten get` / `forgotten delete <url>` | forget pages Claude taught, hide a project, delete its history |
| `slyb history get [--since]` / `history delete [url...] [--host] [--prefix]` | read and delete browsing history |
| `slyb work get [--since]` | per repository: commits with diff stats from git, pull requests from gh, Claude sessions and their searches linked to the change they led to |
| `slyb welcome get` / `welcome refresh [--since <time>] [--cached]` | the welcome page and its journey |
| `slyb profile get` / `profile update [--name] [--clock 24h\|12h] [--journey-start HH:MM]` | who it greets and when the day starts |
| `slyb finding get` / `finding create "<text>"` | facts about the user's sites that every organize reads |
| `slyb organization get` / `organization update` | the organization rules and the pages kept or dismissed |
| `slyb remote get` / `remote create` / `remote delete` | remote control: get says whether Zen is available, on which loopback port, and whether an automation session is held; create makes the running Zen available on 127.0.0.1 without a restart and reports the port when it already is; delete ends the held session and stops the agent create started |
| `slyb browser get` / `browser update [--force]` | the Slyb app: get shows the Zen version it was built from, a staged build and whether it runs; update downloads the latest Zen release when it is newer, checks its sha256 and the Zen team's signature, builds Slyb from it in `~/.slyb/app` and moves it to `/Applications/Slyb.app` only while Slyb is not running |
| `slyb install` | Slyb itself, the extension in its profile, the Raycast script commands, the Spotlight launchers and the update agent |
| `slyb apps get\|update`, `slyb sidebar get\|update`, `slyb search`, `slyb eval`, `slyb restart` | top apps, sidebar, search, privileged JavaScript, restart |

The one time Arc and Dia import is a repo recipe, not a command: `just import dia|arc [--plan]`.

## Raycast and Spotlight

`slyb install` writes one set of commands twice: as Raycast script commands in `~/.slyb/raycast`, and as one launcher app per command in `~/Applications/Slyb`, which Spotlight finds by typing Slyb. The commands are Search Slyb, Open Tab, Close Tab, Lookup Tab, Switch Workspace, Open Space, Open Group and Organize Tabs. In Raycast each but Search Slyb, Close Tab and Organize Tabs takes its text inline, and text that matches one row acts at once; without text, and always from Spotlight, the Slyb palette opens. Search Slyb takes no text, so a hotkey bound to it in Raycast opens the palette at once.

The palette is a native floating panel, `app/palette.swift`, built by `just palette` into `raycast/bin/slyb-palette`: a search field, rows in sections with an icon, a description and a badge, and the keys in its footer. Typing filters; ↵ runs the row, ⌘⌫ closes a tab, ⌘1 to ⌘9 pick a row, ↑↓ or ⌃N ⌃P move, esc or a click outside closes it. Text that matches nothing opens as an address or as a search with the browser's own search engine. Search Slyb holds everything: the commands, workspaces, spaces, groups, open tabs and history. The palette reads a json spec on stdin (`title`, `rows` with `id`, `title`, `subtitle`, `badge`, `symbol`, `tint`, `section`, `actions`, `typed`) and prints the chosen `id`, `action` and `query`.

1. Raycast reads the folder only after it is added once by hand: Raycast Settings, Extensions, Script Commands, Add Directories, `~/.slyb/raycast`. A hotkey is bound to a command in the same list. Raycast has no command for either.
2. A new command is a script in the repo's `raycast/` with its `@raycast.title`: it builds rows with the jq definitions in `lib/slyb.sh`, pipes them to `palette` and hands the answer to `act`. Its Spotlight launcher is made from that title on the next `just install`.

## Driving a page of Zen with an automation tool

Zen takes one automation session at a time. slyb finds the page and makes Zen available; the automation tool does the driving and knows nothing of slyb.

1. Find the tab with `slyb tab get`, and bring it forward with `slyb tab update <id> --select` when the user asks.
2. Run `slyb remote create`. It reports the port; already available is a success.
3. Attach the tool to the tab by its url, with nimon `nimon attach <url>`.
4. Never quit, relaunch or start a second Zen to get a port: a second Zen is not the user's Zen. When `remote create` is refused, say why and stop.
5. When the work is done and the user asks, run `slyb remote delete`; it leaves a Zen that was started with a remote port running and only ends its session.

## Rules for pages opened from outside

A rule belongs to a space, a group or a section. Its script reads `url`, `host`, `path` and `title`, and for a project `folder`, `remote` and `email`, and sets `result = true` when the page or project belongs; `text`, `fmt`, `math` and `times` are there without an import. Section rules run first, then group rules, then space rules. A matched page opens in that space, lands among the group's unverified pages in the rule's section, and the sidebar scrolls to it. Space rules also place projects.

## Actions

An action is a graph of nodes that starts at a trigger. The browser sends `tab.opened`, `tab.closed`, `tab.selected`, `page.loaded`, `page.outside` (a page opened from another app) and `interval`; organize sends `organize.done` with the pages it could not place as `unplaced`; any other name is an event an action emits. A trigger node takes `every`, minutes between interval runs, and `url`, to start for one page only. An action of a workspace, a space or a group runs only for events from it.

A node is one from the catalogue, set with `--input`, or one of its own with Tengo code that reads `input` and `data` and returns what the next node receives; a condition returns true or false and leaves by a `true` or `false` link, and the node after it receives what the condition received. The helpers are `tabs()`, `page(url)`, `content(tab)`, `github(repo, kind)`, and the effects `place(url, group, section)`, `group(title, space, urls)`, `order(group, urls)`, `live(url, count, children)` and `emit(name, data)`. `action get <id>` lists `problems` while the graph cannot run.

1. Run `action run <trigger> --action <id> --dry --data '<event>'` before leaving an action active: a dry run returns what every node returned and carries out no effect.
2. A rule and a live item are actions made by `rule create` and `live create`; change them through those commands and they stay readable there.
3. The action Loose pages runs after organize and groups what organize could not place by site in the space named Loose.

## The welcome journey

The journey also gets one point for each of the six most active repositories, built in code from `slyb work get`, and one for the rest. Points from browsing carry figures counted by the browser: visits, pages, minutes in front of you and with developer tools, from the focus record in `~/.slyb/focus/`.

A journey covers one period, from the day's start (`--journey-start`, 00:00 by default) or a time the user picks. Each period's journey is stored under `~/.slyb/journeys/`; the browser and the period picker reuse a stored one (`--cached`) and only "Grow a new journey" or a plain `welcome refresh` writes a new summary. Every point carries one group suggestion, and every link in it adds itself to that group.

## Keeping the organization evolving

`~/.slyb/organization.md` is the rule set every Organize follows and this skill owns it; `~/.slyb/findings.md` holds facts about the user's sites. The browser appends every page the user keeps, dismisses or drags to `~/.slyb/learned.jsonl`.

1. When the user says how something should be organized, write the rule into `organization.md` in their words, then run `slyb organize --plan` and show the plan.
2. When the user states a fact about their sites, run `slyb finding create`.
3. When the user asks for a group of a kind, run `slyb group create --ask` with their words.
4. When the user wants pages placed when opened from another app, run `slyb rule create --ask` with their words and the scope they name.

## Rules

1. Tab ids reset when Zen restarts; read them with `tab get` first.
2. Run `organize --plan` first when the user has not asked for the change outright.
3. `history delete`, `forgotten create --history` and `--from sidebar|both` delete browsing history; run them only when the user asked for that deletion.
4. `eval` runs an async function body with `gBrowser`, `gZenWorkspaces`, `Services`, `tabId(tab)`, `getTab(id)` and `folderTabs(folder)` in scope; reach for it only when no command covers the job.
5. Exit codes: 0 ok, 1 failure, 2 rejected input, 3 refused.
