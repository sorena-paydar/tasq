# tasq

[![Release](https://img.shields.io/github/v/release/sorena-paydar/tasq)](https://github.com/sorena-paydar/tasq/releases)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)
[![Go Report Card](https://goreportcard.com/badge/github.com/sorena-paydar/tasq)](https://goreportcard.com/report/github.com/sorena-paydar/tasq)

A rich-feature terminal todo app, built with Go and [Bubble Tea](https://github.com/charmbracelet/bubbletea).

![tasq demo](demo/demo.gif)

Tasks live in a local JSON file — no server, no database, no account. tasq
supports priorities, due dates, projects, tags, subtasks/notes, fuzzy
search, sorting, filtering, and a handful of built-in color themes, all
from the terminal.

## Install

### Homebrew (macOS / Linux)

```sh
brew tap sorena-paydar/tap
brew install tasq
```

(or in one line: `brew install sorena-paydar/tap/tasq`)

### Go

```sh
go install github.com/sorena-paydar/tasq@latest
```

### Build from source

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
tasq --version                      # print the version and exit
```

By default, tasq stores its data under (in order of precedence):

1. `$TASQ_DATA_DIR` if set
2. `$XDG_CONFIG_HOME/tasq` if set
3. your platform's standard config directory (e.g. `~/Library/Application
   Support/tasq` on macOS, `~/.config/tasq` on Linux) plus `/tasq`
4. `~/.tasq` as a last resort

`tasks.json` (your tasks) and `config.json` (theme, default sort,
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
| `?` | toggle the keybindings popup |
| `q` | quit (while not filtering) |
| `ctrl+c` | force quit |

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

Built in: `tokyonight` (default — a port of the popular Tokyo Night color
scheme), `claude` (Claude Code's own rust/orange palette), `dark`,
`light`, `dracula`. Cycle with `t`; your choice is remembered in
`config.json`.

## Look & feel

- **Titled border** — every screen renders inside a rounded border with
  the app name spliced directly into the top border line
  (`╭─ ✦ tasq ─...─╮`) rather than as a separate bar inside the content.
- **Keybindings popup** — `?` opens a small, centered dialog (not a
  full-screen mode) listing every shortcut in two columns, grouped by
  Tasks / Organize / Browse / App; any key closes it.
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

## License

[MIT](LICENSE)
