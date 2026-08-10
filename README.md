# boo

[![CI](https://github.com/cobyism/boo/actions/workflows/ci.yml/badge.svg)](https://github.com/cobyism/boo/actions/workflows/ci.yml)

A terminal UI for exploring and editing [Ghostty](https://ghostty.org) configuration options and themes, built with [Bubble Tea](https://github.com/charmbracelet/bubbletea).

![boo screenshot](./boo-screenshot.jpg)

`boo` shells out to your installed `ghostty` binary to read its full config reference (`ghostty +show-config --default --docs`) and theme list (`ghostty +list-themes`), so the option list, defaults, and docs you see are always in sync with the Ghostty version you have installed — nothing is hardcoded or scraped.

## Requirements

- Ghostty installed (the `ghostty` binary must be on `PATH`, or in `/Applications/Ghostty.app/Contents/MacOS/ghostty` on macOS)

## Installation

### Homebrew (macOS/Linux)

```sh
brew tap cobyism/tap
brew install boo
```

### Download a release

Download the appropriate binary for your platform from the [latest release](https://github.com/cobyism/boo/releases/tag/v0.1.0):

- **macOS (Apple Silicon)**: `boo_0.1.0_darwin_arm64.tar.gz`
- **macOS (Intel)**: `boo_0.1.0_darwin_amd64.tar.gz`
- **Linux (x86-64)**: `boo_0.1.0_linux_amd64.tar.gz`
- **Linux (ARM)**: `boo_0.1.0_linux_arm64.tar.gz`

Extract and install:

```sh
tar xzf boo_0.1.0_*.tar.gz
sudo mv boo /usr/local/bin/
```

Then run:

```sh
boo
```

### Build from source

Requirements: Go 1.26+

```sh
git clone https://github.com/cobyism/boo
cd boo
go build -o boo .
./boo
```

Or use the build script (requires [`gum`](https://github.com/charmbracelet/gum) for a fancy spinner, optional):

```sh
./run.sh
```

## Usage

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
