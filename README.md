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

Both `tasks.json` (your tasks) and `config.json` (theme, default sort,
show-done preference) live in that same directory. Writes are atomic — a
crash mid-save can't corrupt your task list — and a corrupt data file is
backed up next to itself (as `tasks.json.bak-<timestamp>`) rather than
silently discarded.

## Keybindings

| Key | Action |
|---|---|
| `↑`/`k`, `↓`/`j` | move selection |
| `g`/`G` | jump to top/bottom |
| `/` | fuzzy search (matches title, project, and tags) |
| `esc` | clear search / cancel / close overlay / back |
| `n` | new task |
| `e` | edit selected task |
| `d` | delete selected task (asks to confirm) |
| `space` / `enter` | toggle done |
| `tab` | open subtasks & notes for the selected task |
| `s` | cycle sort mode (created → priority → due date) |
| `f` | cycle project filter |
| `F` | cycle tag filter |
| `t` | cycle color theme |
| `:` | focus the command bar |
| `?` | toggle the full keybindings overlay |
| `q` | quit (while not filtering) |
| `ctrl+c` | force quit |

## Command bar

Press `:` to focus the persistent command bar pinned to the bottom of the
list screen (Claude Code-style), then type a command and `enter` to run
it — `esc` cancels without running anything:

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

The leading `/` is optional (`create` works the same as `/create`). Note
that while the bar is focused, every keystroke goes into it — the single-
key shortcuts above only fire when it's *not* focused, so typing "n" into
the bar types the letter rather than opening the form; that's why `:`
exists as a dedicated way to start typing a command. `/` itself still
opens list.Model's own separate fuzzy search, unchanged.

tasq follows list.Model's own default of a single `g`/`G` for
jump-to-start/end rather than vim's chorded `gg` — a deliberate v1
simplification.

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

Built in: `claude` (default — Claude Code's own rust/orange palette),
`dark`, `light`, `dracula`. Cycle with `t`; your choice is remembered in
`config.json`. Every screen renders inside a rounded, accent-colored
border that fills the terminal, echoing Claude Code's own boxed-panel
look.

## Project layout

```
internal/model/   task domain types and pure logic (sort, filter)
internal/store/   JSON persistence (paths, atomic load/save)
internal/config/  user settings persistence
internal/ui/      the Bubble Tea TUI itself
```

## Testing

```sh
go test ./...
```

`internal/model`, `internal/store`, and `internal/config` are fully unit
tested. `internal/ui` keeps as much logic as possible in plain, testable
functions (form validation, due-date parsing, sort/filter cycling, etc.)
separate from Bubble Tea's `Update`/`View`, which are exercised with
targeted `Model`-level tests rather than full terminal-rendering tests.
