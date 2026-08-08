# boo

[![CI](https://github.com/cobyism/boo/actions/workflows/ci.yml/badge.svg)](https://github.com/cobyism/boo/actions/workflows/ci.yml)

A terminal UI for exploring and editing [Ghostty](https://ghostty.org) configuration options and themes, built with [Bubble Tea](https://github.com/charmbracelet/bubbletea).

`boo` shells out to your installed `ghostty` binary to read its full config reference (`ghostty +show-config --default --docs`) and theme list (`ghostty +list-themes`), so the option list, defaults, and docs you see are always in sync with the Ghostty version you have installed — nothing is hardcoded or scraped.

## Requirements

- Go 1.26+
- Ghostty installed (the `ghostty` binary must be on `PATH`, or in `/Applications/Ghostty.app/Contents/MacOS/ghostty` on macOS)

## Usage

```sh
./run.sh
```

Builds the binary and launches it, showing a [`gum`](https://github.com/charmbracelet/gum) spinner while it compiles (falls back to a plain message if `gum` isn't installed).

Or drive it yourself:

```sh
go run .
```

or build a binary:

```sh
go build -o boo .
./boo
```

A sidebar on the left lists everything you can jump to: a curated **Quick Access** section with the settings people tweak most often, **Themes**, a flattened **Search** across every option, and then every category grouped under Appearance, Window & Session, Input, Platform, and Other.

### Keys

**Sidebar**
- `↑`/`↓` or `j`/`k` — move between categories (the list on the right updates live)
- `→` / `enter` / `tab` — move focus into that category's list
- `q` — quit

**Any option/theme list**
- `↑`/`↓` or `j`/`k` — navigate
- `/` — filter
- `enter` — open an option's detail view, or apply the selected theme
- `esc` / `←` — back to the sidebar
- `q` — quit

**Option detail**
- `↑`/`↓` — scroll the documentation
- `e` / `enter` — edit the value
- `r` — reset to the built-in default (comments out any override)
- `esc` — cancel / back

While editing a value, `enter` saves it to your config file, `esc` cancels.

## How it edits your config

`boo` edits the same config file Ghostty itself would open via `ghostty +edit-config`: it checks `$XDG_CONFIG_HOME/ghostty` (or `~/.config/ghostty` if unset), and on macOS falls back to `~/Library/Application Support/com.mitchellh.ghostty`, preferring whichever one exists and is non-empty. If neither exists yet, it creates the file in Application Support on macOS, or the XDG directory everywhere else — matching Ghostty's own default. Edits are made line-by-line: existing comments, formatting, and unrelated directives are left untouched. New settings are appended under a `# Added by boo` marker.

## Project layout

- `internal/ghostty` — talks to the `ghostty` binary (option/theme discovery), categorizes options, and reads/writes the config file
- `internal/ui` — the Bubble Tea model, views, and styles

## License

[MIT](LICENSE)
