# Moodwave CLI

**A terminal-native developer mood music companion.**

[![Version](https://img.shields.io/badge/version-2.1.0-white.svg)](../CHANGELOG.md)
[![License: MIT](https://img.shields.io/badge/License-MIT-white.svg)](LICENSE)
[![Platform: Windows | macOS | Linux](https://img.shields.io/badge/Platform-Windows%20%7C%20macOS%20%7C%20Linux-white.svg)]()
[![Runtime: Go](https://img.shields.io/badge/Runtime-Go-00ADD8.svg)](https://go.dev)

---

Moodwave scans your codebase, infers the current coding mood, and plays matching music directly in your terminal. Version 2.1.0 fills the whole terminal with the song's album art or one of 17 animated scenes, in six drawing styles, with full mouse support, seeking and live themes.

**The CLI is the product. The website is promotional only.**

---

## Screenshots

<p align="center">
  <img src="../docs/screenshots/player-photo.svg" width="860" alt="Moodwave now-playing screen with the album art across the terminal and a glass playback panel" />
</p>

<p align="center">
  <img src="../docs/screenshots/player-scene-dots.svg" width="860" alt="The Campfire Under Stars scene drawn as halftone dots behind the player" />
</p>

<p align="center">
  <img src="../docs/screenshots/home.svg" width="860" alt="Moodwave home screen with the gradient logo, menu and visual picker" />
</p>

---

## Install

### macOS / Linux

```sh
curl -sSL https://raw.githubusercontent.com/Boredooms/Moodwave-CLI/main/cli/scripts/install.sh | sh
```

### Windows (PowerShell)

```powershell
irm https://raw.githubusercontent.com/Boredooms/Moodwave-CLI/main/cli/scripts/install.ps1 | iex
```

### Build from source

```sh
git clone https://github.com/Boredooms/Moodwave-CLI.git
cd Moodwave-CLI/cli
go install ./cmd/moodwave
```

---

## Quick Start

```sh
# Check system health (terminal, audio backend, sources)
moodwave doctor

# Initialize config
moodwave init

# Launch the interactive TUI — scan, search, play, manage playlists
moodwave

# Or drive it non-interactively
moodwave scan        # scan repo and detect mood
moodwave play        # play music matched to detected mood
moodwave --help      # see all commands
```

---

## Commands

| Command            | Description                                 |
|--------------------|---------------------------------------------|
| `moodwave init`    | Initialize config and create directories    |
| `moodwave scan`    | Scan repo, extract signals, infer mood      |
| `moodwave mood`    | Show current mood profile and explanation   |
| `moodwave play`    | Start playback matched to detected mood     |
| `moodwave pause`   | Pause playback                              |
| `moodwave stop`    | Stop playback and release audio resources   |
| `moodwave next`    | Skip to next recommended track             |
| `moodwave queue`   | Show current track queue                    |
| `moodwave status`  | Show current CLI and playback status        |
| `moodwave config`  | View or edit configuration                  |
| `moodwave theme`   | Switch visual theme                         |
| `moodwave visual`  | Switch visual mode                          |
| `moodwave source`  | View or switch music source                 |
| `moodwave doctor`  | Run diagnostics on all subsystems           |
| `moodwave update`  | Update the CLI binary in-place to latest    |

Moodwave also checks for updates automatically every time the TUI launches — when
one is available, a banner appears on the home screen and `[U]` installs it in place.

---

## TUI Keyboard Shortcuts

| Key               | Context               | Action                                         |
|-------------------|-----------------------|------------------------------------------------|
| `↑` / `↓`         | Menus and lists       | Navigate                                       |
| `Enter`           | Menus and lists       | Select / play                                  |
| `Space`           | Now Playing           | Pause / resume                                 |
| `←` / `→`         | Now Playing           | Seek 10 s back / forward                       |
| `N`               | Now Playing           | Next track                                     |
| `L`               | Now Playing           | Cycle repeat: off → one → all                  |
| `V` / `Shift+S`   | Home, Now Playing     | Next / previous visual (album art, scenes)     |
| `A`               | Home, Now Playing     | Back to the song's album art                   |
| `M` / `Shift+M`   | Home, Now Playing     | Next / previous drawing style                  |
| `F`               | Now Playing           | Hide / show the playback panel                 |
| `P`               | Now Playing           | Open Live Queue                                |
| `O`               | Now Playing / Queue   | Open Personal Playlist                         |
| `Tab`             | Any screen            | Back to the player while a song is loaded      |
| `Esc`             | Now Playing           | Back to the menu (music keeps playing)         |
| `X`               | Now Playing           | Stop playback                                  |
| `A`               | Playlist views        | Search and add a track                         |
| `D`               | Playlist views        | Remove the selected track                      |
| `C`               | Personal Playlist     | Clear the whole personal playlist              |
| `T`               | Home, Now Playing     | Theme selector                                 |
| `U`               | Home                  | Install available update                       |
| `Q`               | Anywhere              | Quit                                           |

The mouse works too: hover highlights, click selects or presses, clicking the
progress bar seeks, the wheel switches visuals in the player, and clicking the
art pauses.

### Personal Playlist vs Live Queue

Moodwave keeps two separate lists, and the distinction matters:

- **Personal Playlist** — tracks you deliberately added. Strictly first-in,
  first-out, and it **always plays before** anything auto-generated. It has its
  own window (`[O]`), and clearing it never touches what's currently playing.
- **Live Queue** — search results, autonomous play, and endless-listening
  refills. Only takes over once the Personal Playlist is empty.

---

## Architecture

```
Moodwave-CLI/
├─ cli/                 Core Go implementation
│  ├─ cmd/moodwave/     CLI entry point and dispatcher
│  ├─ internal/         Subsystem layers
│  │  ├─ config/        Config priority chain loader
│  │  ├─ platform/      Terminal capabilities detection
│  │  ├─ scanner/       Language & git signal extraction
│  │  ├─ mood/          Heuristic mood inference
│  │  ├─ recommender/   Mood-to-track matching & ranking
│  │  ├─ sources/       YouTube/Jamendo/Radio Browser adapters
│  │  ├─ playback/      Audio controllers (mpv/ffplay/afplay) + auto-install
│  │  ├─ tui/           Bubble Tea TUI: views, queue, themes, animations
│  │  ├─ updater/       GitHub release check + in-place self-update
│  │  └─ visuals/       ANSI escape renderer & equalizer (non-TUI paths)
│  ├─ scripts/          Deployment/install script files
│  └─ tests/            Integration and tests
├─ website/             Promotional website (Next.js)
├─ docs/                Project design documents
└─ .github/workflows/   GitHub CI and release workflows
```

---

## Music Sources

Moodwave uses public, legal, documented APIs only. No API keys required for the default experience.

| Source         | Type                  | Auth Required |
|----------------|-----------------------|---------------|
| Radio Browser  | Internet radio        | No            |
| MusicBrainz    | Metadata              | No            |
| ListenBrainz   | History/recommendations | Optional (user token) |
| LRCLIB         | Synchronized lyrics   | No            |
| Jamendo        | CC music catalog      | Optional (client_id) |

---

## Mood System

Detected moods and their music mapping:

| Mood         | BPM Range | Energy | Genre Hint                  |
|--------------|-----------|--------|------------------------------|
| focused      | 70-90     | low    | Lo-fi, ambient instrumental  |
| calm         | 60-80     | low    | Acoustic, soft electronic    |
| intense      | 120-150   | high   | Electronic, driving          |
| chaotic      | 130-160   | high   | Fast, textured               |
| experimental | 80-120    | medium | Generative, avant-garde      |
| late-night   | 60-80     | low    | Dark ambient, soft            |
| debugging    | 70-90     | low    | Repetitive, stable            |
| sprint       | 120-140   | high   | Rhythmic, motivational        |
| minimal      | 60-70     | low    | Drone, minimal                |
| polished     | 90-110    | medium | Smooth jazz, clean electronic |

---

## Visuals

The player draws one visual across the whole terminal, resized to any window:

- **Album art** — the current track's cover, fetched in the background (a generated cover when there is none).
- **17 animated scenes** (from the MIT-licensed [ascii-magic-art](https://github.com/kailashsr38/ascii-magic-art)), each mood mapped to one by default:

| Mood | Scene | Mood | Scene |
|---|---|---|---|
| focused | Fuji Dawn Lake | calm | Aurora Cabin Snowfall |
| debugging | Campfire Under Stars | experimental | Floating Islands |
| minimal | Ganges Dawn | late-night | Moonlit Mausoleum |
| polished | Sea Torii Sunset | intense | Slot Canyon Light |
| sprint | Red Rock Outback Dusk | chaotic | Rainforest Falls Mist |

The other scenes (Autumn Pagoda Maples, Desert Buttes Road, Desert Camp Milky Way, Golden Gate Fog, Orbit Window Earth, Rainforest River Canoe, Redwood Forest Light) are a `V` press away.

**Drawing styles** (`M`): Auto (Photo for covers, Dots for scenes), Photo, Dots, Braille, CRT, ASCII, Duotone.

> `moodwave visual <mode>` still sets the visual mode used by the non-interactive `moodwave play` renderer.

## Themes

Switch live with `[T]` in the TUI (with a color preview), or `moodwave theme <name>`.

`midnight` · `dracula` · `nord` · `tokyo-night` · `gruvbox` · `catppuccin` · `solarized`

---

## Design Principles

1. **CLI first** — the website showcases the CLI, not the other way around
2. **Native binaries** — no runtime required beyond the executable
3. **Legal sources** — only public APIs with documented terms
4. **Graceful fallback** — works in any terminal, even without color or animation
5. **Low memory** — stream metadata, never cache full audio
6. **Modular adapters** — swap sources without touching core logic

---

## Development

Requires **Go 1.24+**.

```sh
# Run locally
go run ./cmd/moodwave

# Vet
go vet ./...

# Run tests (-short skips tests that hit live third-party APIs)
go test ./... -short

# Build for current platform
make build

# Build for all platforms
make build-all

# Cross-compile
make cross
```

---

## Documentation

- [Idea & Vision](../docs/idea.md)
- [Technical Design](../docs/technical.md)
- [Architecture](../docs/architecture.md)
- [CLI Reference](../docs/cli.md)
- [CLI Design System](../docs/cli_design.md)
- [Music Sources](../docs/sources.md)
- [Command Reference](../docs/commands.md)
- [Installation Guide](../docs/install.md)
- [Project Status](../docs/STATUS.md)
- [Website Design](../docs/website_design.md)

---

## License

MIT © Moodwave Contributors

---

*The terminal is the UI. The music is the atmosphere. The mood is the signal.*
