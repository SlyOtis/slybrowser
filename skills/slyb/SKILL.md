---
name: slyb
description: Controls slybrowser, the user's own build of the Zen browser, through the slyb cli and its mcp server, and keeps its spaces, groups, projects and pages organized the way the user wants. Use when asked to list, open, close, switch or read tabs, organize tabs into groups or by a prompt, build a group, find similar pages, place pages opened from outside with rules, tie folders and projects to spaces, forget pages Claude taught the browser, delete history, change the welcome page and its journey, change spaces, the sidebar or the top apps, search history, when a session debugs, tests, scrapes or drives pages of the user's own Zen with a browser automation tool, or when the user says how they want the browser organized.
---

# slyb

Slyb is the user's own Zen browser at `/Applications/Slyb.app`, driven by the `slyb` cli and its mcp server over `~/.slyb/browser.sock`. Output is a table on a terminal and json in a pipe or with `--json`. `slyb skill get references/<file>` prints a reference.

## References

1. `references/interface.md`: what the sidebar, top bar, menus and welcome page show, and what a workspace, a space and a group are. Read before changing or explaining anything the user sees.
2. `references/commands.md`: the full command table with every flag. Read before a command not listed under Commands.
3. `references/actions.md`: rules for pages opened from outside, and actions: triggers, nodes, helpers, watching actions and attention. Read when writing or changing a rule or an action.
4. `references/raycast.md`: the Raycast script commands, the Spotlight launchers and the palette. Read when adding or changing one.
5. `references/welcome.md`: the welcome journey and its periods. Read when changing the welcome page.
6. `references/build.md`: what Slyb is built from, how it is signed and updated. Read when building, installing or updating Slyb.

## Commands

1. `slyb status`: Zen version, windows, tab count, active space.
2. `slyb tab get`, `slyb tab create <url> [--select]`, `slyb tab update <id> --select`, `slyb tab delete <id>...`: tabs. Ids reset when Zen restarts.
3. `slyb group get [id] [--detailed]`, `slyb group create --ask "<what it holds>"`: groups.
4. `slyb organize [--workspace <id>] [--prompt "<how>"] [--plan]`: sort loose tabs; `--plan` changes nothing.
5. `slyb space build "<what it should hold>" [--plan]`: build a space from a prompt.
6. `slyb search <words>... [--ask]`: search the most visited pages.
7. `slyb workspace get`: the workspaces and their ids.
8. `slyb remote create`, `slyb remote delete`: make Zen available to an automation tool, and end its session.

## Debugging, testing or driving pages for a project

One `Testing` space per workspace, one group per project in it, one tab per page. They are made once and reused on every run: nothing that exists is created or opened a second time.

```
bash <this skill's folder>/scripts/testing.sh [--plan] <url>...
```

Run it from the project's repo, with the pages in question. It prints one line per step, `reused`, `created`, `added`, `opened` or `made`, and `--plan` changes nothing.

1. It finds the workspace the project belongs to, and stops with exit 3 when slyb knows none.
2. It reuses the `Testing` space of that workspace and the group titled with the project's name, and makes either only when it is missing.
3. A page already in the group is not added again, and a tab already open on the url is selected instead of opened.
4. It makes the running Zen available on a loopback port, or reports the port when it already is. The automation tool attaches to that port and finds the tab by its url; it knows nothing of slyb.

Never open a test page with a bare `slyb tab create`, never make a second space or group for a project, and never quit, relaunch or start a second Zen to get a port. When the work is done and the user asks, `slyb remote delete` ends the session; the space, the group and its pages stay for the next run.

## Keeping the organization evolving

`~/.slyb/organization.md` is the rule set every Organize follows and this skill owns it; `~/.slyb/findings.md` holds facts about the user's sites. The browser appends every page the user keeps, dismisses or drags to `~/.slyb/learned.jsonl`.

1. When the user says how something should be organized, write the rule into `organization.md` in their words, then run `slyb organize --plan` and show the plan.
2. When the user states a fact about their sites, run `slyb finding create`.
3. When the user asks for a group of a kind, run `slyb group create --ask` with their words.
4. When the user wants pages placed when opened from another app, run `slyb rule create --ask` with their words and the scope they name.
5. Loose tabs are there to be drained: `slyb organize` sorts those of one workspace, the active one or `--workspace <id>`, so run it once per workspace of `slyb workspace get` to drain them all. A group that sits in the wrong space moves with `group update <id> --space <id or name>`, and a space that is no working area goes with `space delete <id> --into <space_id>` once its groups are placed.

## Rules

1. Tab ids reset when Zen restarts; read them with `tab get` first.
2. Run `organize --plan` first when the user has not asked for the change outright.
3. `history delete`, `forgotten create --history` and `--from sidebar|both` delete browsing history; run them only when the user asked for that deletion.
3.1. When the user asks to download a video, run `slyb download create <url>` with the address they gave; exit 3 with `brew install yt-dlp` as the hint means the address is a page and `yt-dlp` is missing.
4. `eval` runs an async function body with `gBrowser`, `gZenWorkspaces`, `Services`, `tabId(tab)`, `getTab(id)` and `folderTabs(folder)` in scope; reach for it only when no command covers the job.
5. Exit codes: 0 ok, 1 failure, 2 rejected input, 3 refused.
