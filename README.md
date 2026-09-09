# tasq

A rich-feature terminal todo app, built with Go and [Bubble Tea](https://github.com/charmbracelet/bubbletea).

Tasks live in a local JSON file — no server, no database, no account. tasq
supports priorities, due dates, projects, tags, subtasks/notes, fuzzy
search, sorting, filtering, and a handful of built-in color themes, all
from the terminal.

## Install / build

Requires Go 1.24.2+ (the minimum required by tasq's Bubble Tea dependencies).

```sh
git clone https://github.com/sorena-paydar/tasq.git
cd tasq
go build -o bin/tasq .
./bin/tasq
```

Or, with the included Makefile:

```sh
make build   # builds ./bin/tasq
make run     # go run . directly
make test    # go test ./...
```

## Usage

```sh
tasq                                # uses the default data file location
tasq --data-file ./my-tasks.json    # use a specific tasks.json
```

By default, tasq stores its data under (in order of precedence):

1. `$TASQ_DATA_DIR` if set
2. `$XDG_CONFIG_HOME/tasq` if set
3. your platform's standard config directory (e.g. `~/Library/Application
   Support/tasq` on macOS, `~/.config/tasq` on Linux) plus `/tasq`
4. `~/.tasq` as a last resort

`tasks.json` (your tasks), `config.json` (theme, default sort, show-done
preference), and `history.json` (command bar history) all live in that
same directory. Writes are atomic — a crash mid-save can't corrupt your
task list — and a corrupt data file is backed up next to itself (as
`tasks.json.bak-<timestamp>`) rather than silently discarded.

## Keybindings

| Key | Action |
|---|---|
| `pgup`/`pgdn`, `home`/`end` | move selection |
| `↑`/`↓` | recall previous/next command bar history (see below) |
| `ctrl+f` | fuzzy search (matches title, project, and tags) |
| `esc` | clear the command bar / cancel / close overlay / back |
| `n` | new task |
| `e` | edit selected task |
| `d` | delete selected task (asks to confirm) |
| `space` / `enter` | toggle done |
| `tab` | open subtasks & notes for the selected task |
| `s` | cycle sort mode (created → priority → due date) |
| `f` | cycle project filter |
| `F` | cycle tag filter |
| `t` | cycle color theme |
| `?` | toggle the full keybindings overlay |
| `q` | quit |
| `ctrl+c` | force quit (always works, even mid-command) |

The `n`/`e`/`d`/... shortcuts above (and `q`) only fire while the command
bar is empty — see below. Letter-key navigation (vim-style `j`/`k`/`g`/`G`)
isn't available for the same reason: those letters need to stay typable
into the bar. `↑`/`↓` are dedicated to command history instead of list
navigation, like a real shell's up-arrow recall — pgup/pgdn/home/end
still move the list regardless of what's in the bar.

## Command bar

A persistent command bar is pinned to the bottom of the list screen,
Claude Code-style — **just start typing**, no key needed to focus it
first. Type a command and `enter` to run it; `esc` clears the bar without
running anything:

| Command | Same as |
|---|---|
| `/create` (or `/new`) | `n` |
| `/edit` | `e` |
| `/delete` | `d` |
| `/toggle` (or `/done`) | `space`/`enter` |
| `/sort` | `s` |
| `/filter` | `f` |
| `/theme` | `t` |
| `/help` | `?` |
| `/quit` (or `/exit`) | `q` |

Every command you run is recorded to history — `↑` recalls the previous
command, `↓` moves back toward the newest (restoring whatever you were
mid-typing once you pass it), exactly like a shell's up-arrow. History is
saved to `history.json` alongside `tasks.json`/`config.json`, so it
survives restarting tasq, the same way `~/.bash_history` does for a real
shell.

The leading `/` is optional (`create` works the same as `/create`). The
rule that makes this coexist with the single-key shortcuts above: they
fire instantly *only* while the bar is empty; the moment it holds any
text, every further keystroke types into it instead, until `enter` runs
the command or `esc` clears it back to empty. Fuzzy search moved to
`ctrl+f` (from list.Model's default `/`) so `/` is free to start a
command like `/create`.

Inside the subtasks & notes screen (`tab`): `j`/`k` move the subtask
cursor, `space`/`enter` toggles a subtask done, `n` adds a new one, `d`
removes the selected one, `esc` goes back.

The add/edit form is split into three tabs, Claude-Code-style — `tab`/
`shift+tab` switch tabs, `↑`/`↓` move between fields within the active
tab:

- **Basic** — title, project, tags, priority (`←`/`→` cycles priority)
- **Schedule** — the due date field
- **Notes** — the notes textarea

`enter` saves from anywhere (except in Notes, where it inserts a newline —
use `ctrl+s` there), `esc` cancels. The due date field accepts `today`,
`tomorrow`, `+Nd` (N days from today), or an explicit `YYYY-MM-DD` date in
**either the Gregorian or Jalali (Persian/Shamsi) calendar** — tasq tells
them apart by the year (Jalali years are in the 1300s–1400s, Gregorian in
the 1900s–2100s) and shows a live preview of the date in both calendars as
you type. Due dates are always stored internally as a plain Gregorian
timestamp; the calendar you type in is purely input convenience. A task's
due date is also shown in both calendars on its subtasks & notes screen
(`tab`, from the list screen).

## Themes

Built in: `tokyonight` (default — a port of the popular Tokyo Night color
scheme), `claude` (Claude Code's own rust/orange palette), `dark`,
`light`, `dracula`. Cycle with `t`; your choice is remembered in
`config.json`.

## Look & feel

- **Titled border** — every screen renders inside a rounded border with
  the app name spliced directly into the top border line
  (`╭─ ✦ tasq ─...─╮`) rather than as a separate bar inside the content.
- **Section dividers** — the subtasks & notes screen labels its Notes and
  Subtasks sections with a full-width `── Label ──────` rule instead of
  plain dim text.
- **Priority pills** — a colored dot for every task; high/urgent tasks
  additionally get their priority spelled out (`● urgent`) so the ones
  that matter most stand out, while low/medium stay a plain dot.
- **Subtask progress bars** — a task with subtasks shows a block-character
  bar (`▓▓▓▓▓░░░ 66%`) instead of plain `[2/3]` text, both on its list row
  and its subtasks & notes screen.
- **Toasts** — creating, editing, deleting, or toggling a task, and
  cycling the theme, flashes a short confirmation ("✓ Task created",
  "✦ Theme: dracula") above the status line for a couple of seconds
  rather than changing the screen silently.

## Project layout

```
internal/model/   task domain types and pure logic (sort, filter)
internal/store/   JSON persistence (paths, atomic load/save)
internal/config/  user settings persistence
internal/history/ command bar history persistence
internal/ui/      the Bubble Tea TUI itself
```

## Testing

```sh
go test ./...
```

`internal/model`, `internal/store`, `internal/config`, and `internal/history`
are fully unit tested. `internal/ui` keeps as much logic as possible in plain, testable
functions (form validation, due-date parsing, sort/filter cycling, etc.)
separate from Bubble Tea's `Update`/`View`, which are exercised with
targeted `Model`-level tests rather than full terminal-rendering tests.
