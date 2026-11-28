# slybrowser

Slyb: a browser with a card sidebar, an assistant that sorts your tabs, a palette you reach from Raycast and Spotlight, and a cli that drives all of it.

slybrowser is not a source fork. `just install` downloads the official [Zen](https://zen-browser.app) release, checks it, and builds `/Applications/Slyb.app` from it on your machine: the same browser under its own name, logo and bundle id, plus one privileged extension in its profile and `slyb`, a command line tool and MCP server that talks to that extension. An installed Zen.app is never modified. Zen's own updater is turned off in Slyb; a background agent rebuilds Slyb when Zen publishes a new release and moves it in while Slyb is closed.

## What you get

1. **A card sidebar.** Zen's tab list is replaced by groups shown as cards, painted from their favicon colors, with sections nested inside. A second view shows the same space as one card per project.
2. **Spaces inside workspaces.** A Zen workspace can hold several named spaces, each with its own groups, icon and menu.
3. **Sorting by prompt.** `slyb organize` places every loose tab in a space, a group and a section. `slyb space build` builds a whole space from one sentence, out of your stored pages, history and local repositories.
4. **Rules for pages opened from outside.** A rule is a short [Tengo](https://github.com/d5/tengo) script that decides which group a link from another app lands in.
5. **Projects.** `slyb project sync` reads your git repositories and Claude Code sessions and shows each project with its open tabs and the pages used in it.
6. **Live items.** A page can carry a count on its row; a GitHub repository page lists its open pull requests and issues as subpages.
7. **A welcome page.** The new tab page greets you and draws the day's browsing as a tree, with the word of the day under it.
8. **Full control from the terminal.** Tabs, groups, spaces, history, the sidebar and the top apps are all readable and writable through `slyb`, as a table on a terminal and as json in a pipe.
9. **A palette outside the browser.** Search Slyb, Open Tab, Close Tab, Lookup Tab, Switch Workspace, Open Space, Open Group and Organize Tabs are Raycast script commands and Spotlight launchers. They open a native floating palette over whatever you are doing: type to filter commands, workspaces, spaces, groups, open tabs and history, ↵ to go, ⌘⌫ to close a tab, ⌘1 to ⌘9 to pick a row, and any other text opens as an address or a search.

## Requirements

1. macOS. Zen does not have to be installed; when it is, Slyb opens on its profile.
2. Go 1.26, [just](https://github.com/casey/just) and the Xcode command line tools, whose `swiftc` builds the palette.
3. [Claude Code](https://claude.com/claude-code) on the PATH for everything that asks the assistant: organize, build, summaries, rules written from a prompt.
4. `gh` for live GitHub pages and `slyb work get`. Optional.

## Install

```sh
git clone https://github.com/SlyOtis/slybrowser.git
cd slybrowser
just install
slyb restart
slyb plugin install
```

`just install` builds `slyb` and the palette, puts `slyb` in `$(go env GOPATH)/bin` and runs `slyb install`. That builds `/Applications/Slyb.app` from the latest Zen release, writes the extension to `~/.slyb/browser` and registers it in the default profile, writes the Raycast script commands to `~/.slyb/raycast` and one Spotlight launcher per command to `~/Applications/Slyb`, and installs the agent that keeps Slyb current. On a machine that has never run Zen or Slyb, start Slyb once so it has a profile, quit it, and run `just install` again. Pass `slyb install --profile <dir>` for another profile. A changed extension loads after `just install` and `slyb restart`.

Slyb is signed with a self-signed identity, "slyb code signing", made once in your login keychain. It is what lets a macOS permission you grant Slyb, such as screen recording for the theme colours, survive the next build. System passkeys do not work in Slyb, since they need an Apple Developer ID.

Raycast reads the commands after you add the folder once: Raycast Settings, Extensions, Script Commands, the plus beside Script Folders, `~/.slyb/raycast`. Hotkeys are bound in the same list. Spotlight needs nothing: type Slyb.

`slyb plugin install` adds the skill and the MCP server to the one host it finds on the machine and asks which when it finds several. A flag picks the host, and several flags can be combined: `--claude` for Claude Code, `--codex` for Codex CLI, `--chatgpt` for ChatGPT desktop, `--gemini` for Gemini CLI, `--opencode` for opencode, `--desktop` for Claude Desktop and `--antigravity` for Antigravity. Every other entry in the host's own config is kept, and `slyb plugin status` says whether each installed host matches the binary. `just install-cli-completion` adds shell completion.

Coming from Arc or Dia, `just import arc` and `just import dia` copy spaces, folders, pinned tabs, open tabs and history into Zen, once, with Zen running. Add `--plan` to see what would happen first.

## The cli

```sh
slyb status
slyb tab get
slyb tab create https://zen-browser.app --select
slyb group create Reading
slyb group create --ask "tst and prd pages, a section per environment"
slyb organize
slyb space build "a work space: one group per environment, one for github with all related repos"
slyb rule create --group 3f9a2c1b7d4e --ask "the tst hosts of the app"
slyb rule match https://git.example.com/platform/hooks
slyb project sync
slyb welcome refresh
```

`slyb --help` prints the whole command table, and every command has its own `--help` with an example. Add `--json` for json on a terminal.

## How it works

1. **The extension** lives in `browser/` and is embedded in the `slyb` binary. It is an unsigned experiment extension that runs in the browser's parent process, draws the sidebar, and serves a unix socket at `~/.slyb/browser.sock`.
2. **The cli** in `internal/slyb/` writes one `{"method","params"}` request per connection to that socket and reads the reply. Everything the sidebar's buttons do, they do by starting `slyb`.
3. **The assistant** is Claude Code run headless by the cli with a json schema for the answer. Code gathers the catalog and applies the result; the model only decides where things go.
4. **The MCP server** is `slyb mcp`, the same commands exposed as tools, so an agent can read and arrange the browser. `slyb plugin install` installs it together with the skill into Claude Code, Codex, ChatGPT desktop, Gemini CLI, opencode, Claude Desktop or Antigravity.
5. **State** is plain json under `~/.slyb`: groups, rules, spaces, projects, settings and the welcome page. Nothing is seeded; a fresh install starts empty.

6. **Slyb itself** is built by `slyb browser update`: it reads the latest Zen release, checks the download against its published sha256 and the copy against the Zen team's signature, renames it, replaces the logos and the product name in its texts, turns its updater off by policy and signs it. Nothing of Zen or Firefox is stored in this repository.
7. **The palette** is one Swift file, `app/palette.swift`. The scripts in `raycast/` build its rows with `jq`, pipe them in as json and act on the row it prints back.

`slyb install` turns off extension signature checks in the profile it installs into, which is what lets an unsigned extension load. Use a profile you are comfortable doing that in.

## Development

```sh
just build        # the palette, then dist/slyb
just test         # go vet and go test, with the palette's keys and typing
just dev status   # run without installing
just palette      # raycast/bin/slyb-palette from app/palette.swift
just icon         # the icns, the Raycast png and the in-browser logos from the svgs
```

## Build on it

Take it apart, lift the pieces, make it yours. The socket protocol, the rule engine and the sidebar are separate enough to reuse on their own. Issues and pull requests are welcome, and if you build something from it, a link back is appreciated.

slybrowser is never released. There are no versions, no tags and no downloads: it is in development for good, and `main` is what there is. Clone it, run `just install`, and when you want it to behave differently, fork it or open a pull request.

## License and credit

[MIT](LICENSE), copyright Martin Ottersland. Use it and copy it freely; keep the copyright notice.

The credit that matters goes to [Firefox](https://www.mozilla.org/firefox/) and its Gecko engine. Everything that renders a page, runs an extension in the parent process and keeps the web open underneath this project is the work of Mozilla and its contributors over more than two decades. That work is what makes it possible to take a browser into the AI era without it feeling like yet another wrapper app, and none of this would exist without it.

[Zen](https://zen-browser.app) builds on Firefox and gives this project its workspaces, its sidebar and its look. Slyb's About window says the same.

Firefox and Zen are their own projects under their own licenses, the Mozilla Public License 2.0, and neither is distributed here: `slyb install` downloads the official Zen release and builds on your machine.
