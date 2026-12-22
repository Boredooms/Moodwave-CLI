# Moodwave-CLI 🌊

> **A terminal-native developer mood music companion.**

<p align="left">
  <img src="./website/public/logo.svg" width="80" height="80" alt="Moodwavee Logo" />
</p>

[![CI](https://github.com/Boredooms/Moodwave-CLI/actions/workflows/ci.yml/badge.svg)](https://github.com/Boredooms/Moodwave-CLI/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/Boredooms/Moodwave-CLI?label=release&color=white)](https://github.com/Boredooms/Moodwave-CLI/releases/latest)
[![Version](https://img.shields.io/badge/version-2.1.0-white.svg)](CHANGELOG.md)
[![License: MIT](https://img.shields.io/badge/License-MIT-white.svg)](LICENSE)
[![Platform](https://img.shields.io/badge/Platform-Windows%20%7C%20macOS%20%7C%20Linux-white.svg)]()
[![Runtime: Go](https://img.shields.io/badge/Runtime-Go-00ADD8.svg)](https://go.dev)

Moodwave scans your codebase, extracts cognitive and workspace signals, infers your current coding mood profile, and streams perfectly matched audio directly inside your shell. The player fills the whole terminal with the song's album art or one of 17 animated scenes, under a glass playback panel you can drive with the keyboard or the mouse.

---

## 📸 Screenshots

All screenshots are rendered by Moodwave itself (see [Regenerating screenshots](#regenerating-screenshots)). Album covers in these images are Moodwave's generated artwork.

### Now Playing — album art across the whole terminal

<p align="center">
  <img src="./docs/screenshots/player-photo.svg" width="900" alt="Moodwave now-playing screen: an album cover fills the terminal, with a glass panel showing the title, a progress slider and labelled playback buttons" />
</p>

### Animated scenes — 17 of them, matched to your mood

<p align="center">
  <img src="./docs/screenshots/player-scene-dots.svg" width="900" alt="The Campfire Under Stars scene drawn as halftone dots behind the player" />
</p>

### Landing screen — gradient logo, menu and visual picker

<p align="center">
  <img src="./docs/screenshots/home.svg" width="900" alt="Moodwave home screen with the MOODWAVE logo, main menu and a scene picker over the Fuji Dawn Lake scene" />
</p>

<details>
<summary><b>More: drawing styles, search, queue and themes</b></summary>

| | |
|---|---|
| <img src="./docs/screenshots/player-crt.svg" alt="CRT style: scanlines and RGB fringing over the album art" /> | <img src="./docs/screenshots/player-braille.svg" alt="Braille style: the Sea Torii Sunset scene drawn in braille dots, Tokyo Night theme" /> |
| **CRT** style | **Braille** style · Tokyo Night theme |
| <img src="./docs/screenshots/player-duotone.svg" alt="Duotone style: Fuji Dawn Lake remapped onto the Dracula theme colours" /> | <img src="./docs/screenshots/search-results.svg" alt="Search results panel over the Golden Gate Fog scene, Nord theme" /> |
| **Duotone** style · Dracula theme | Search results · Nord theme |
| <img src="./docs/screenshots/queue.svg" alt="Live queue panel over the Aurora Cabin Snowfall scene, Catppuccin theme" /> | <img src="./docs/screenshots/themes.svg" alt="Theme picker with colour swatches, Gruvbox theme" /> |
| Live queue · Catppuccin theme | Theme picker · Gruvbox theme |

</details>

---

## ⚡ Quick Install (Zero Dependencies)

No Go runtime, Python, or external languages required. Runs natively out of the box.

### macOS & Linux
```bash
curl -fsSL https://raw.githubusercontent.com/Boredooms/Moodwave-CLI/main/cli/scripts/install.sh | bash
```

### Windows (PowerShell)
```powershell
irm https://raw.githubusercontent.com/Boredooms/Moodwave-CLI/main/cli/scripts/install.ps1 | iex
```

*The installer automatically fetches the optimized binary matching your CPU (amd64, arm64, or arm) and OS, placing it in your system PATH.*

Then:

```bash
moodwave doctor   # verify terminal, audio backend, and source connectivity
moodwave init     # create config + cache directories
moodwave          # launch the interactive TUI
```

---

## ✨ What's New in v2.1.0

The art update:

- **Full-screen player** — the song's album art (or a scene) fills the terminal, with a frosted-glass panel holding the title, a clickable progress slider and labelled buttons.
- **Album art** — every YouTube track's cover is fetched in the background; tracks without one get a generated cover.
- **17 animated scenes** from the MIT-licensed [ascii-magic-art](https://github.com/kailashsr38/ascii-magic-art) library — Fuji Dawn Lake, Campfire Under Stars, Moonlit Mausoleum, Sea Torii Sunset and more — picked automatically for your mood, with cross-faded loops and interpolated frames.
- **6 drawing styles** — Photo, Dots (halftone), Braille, CRT, ASCII, Duotone. Auto uses Photo for covers and Dots for scenes.
- **Mouse everywhere** — hover, click, click-to-seek with a time tooltip, wheel to switch visuals, click the art to pause.
- **Seeking** with `←` / `→` (10 s) or the progress bar.
- **Themes restyle everything** — panels, buttons, text, sliders and the Duotone style follow the active theme.
- **Playback fixes** — automatic `yt-dlp` refresh, failed streams retried with a fresh link instead of silently skipping, chunked YouTube downloads.
- **Automatic updates** — new releases install in the background on launch, only after the SHA-256 checksum matches the published one; `yt-dlp` refreshes itself when it is over 14 days old. Opt out with `"auto_update": false` or `MOODWAVE_NO_AUTO_UPDATE=1`.
- **Self-repairing `moodwave doctor`** — checks `yt-dlp`'s version and age and whether a new Moodwave is out, and fixes what it finds (missing `ffplay`/`yt-dlp`, stale `yt-dlp`, new release). `--no-fix` only reports.
- **Hardened releases** — `-trimpath` builds, Windows version info, smoke tests on real macOS/Windows/Linux machines, `checksums.txt` and signed build provenance.

Full details in [CHANGELOG.md](CHANGELOG.md) and on the [website changelog](https://www.moodwave-cli.xyz/changelog).

---

## 🏗️ Technical Architecture

Moodwave is designed as a decoupled, multi-layered streaming client:

```
                  ┌─────────────────────────────────────┐
                  │          Codebase Workspace         │
                  └──────────────────┬──────────────────┘
                                     │ (Files, Git, TODOs)
                                     ▼
                  ┌─────────────────────────────────────┐
                  │ 01. Workspace Scanner               │
                  └──────────────────┬──────────────────┘
                                     │ (Language metrics, git tree depth)
                                     ▼
                  ┌─────────────────────────────────────┐
                  │ 02. Weighted Heuristics Mood Engine │
                  └──────────────────┬──────────────────┘
                                     │ (10 Developer Mood Profiles)
                                     ▼
                  ┌─────────────────────────────────────┐
                  │ 03. Tag-Based Recommender           │
                  └──────────────────┬──────────────────┘
                                     │ (BPM range, Tag overlap, History)
                                     ▼
         ┌───────────────────────────┼───────────────────────────┐
         ▼                           ▼                           ▼
┌──────────────────┐       ┌──────────────────┐        ┌──────────────────┐
│ YouTube (yt-dlp) │       │ Radio Browser API│        │   Jamendo API    │
└────────┬─────────┘       └────────┬─────────┘        └────────┬─────────┘
         │                          │                           │
         └──────────────────────────┼───────────────────────────┘
                                    ▼
                  ┌─────────────────────────────────────┐
                  │ 04. Playback Controller (mpv/ffplay)│
                  └──────────────────┬──────────────────┘
                                     │ (HTTP Range Resume & Stream)
                                     ▼
                  ┌─────────────────────────────────────┐
                  │ 05. Bubble Tea TUI + Visualizers    │
                  └──────────────────┬──────────────────┘
                                     │ (Album art, 17 scenes, 6 drawing styles)
                                     ▼
                  ┌─────────────────────────────────────┐
                  │          Developer Terminal         │
                  └─────────────────────────────────────┘
```

1. **Workspace Scanner** — crawls the workspace to analyze language composition, TODO/FIXME density, git tree activity, and file count variance to build a codebase signature profile.
2. **Mood Inference Engine** — uses a weighted heuristics rule chain to map workspace signals to one of 10 developer moods (`focused`, `calm`, `intense`, `chaotic`, `sprint`, `debugging`, and more).
3. **Recommender** — selects and ranks candidate audio tracks matching the inferred mood parameters (BPM bounds, genre tags, energy levels, and playback history).
4. **Playback Controller** — dispatches streaming audio through system players (`mpv`, `ffplay`, `afplay`, or the native Windows backend) with automatic network re-establishment.
5. **Bubble Tea TUI** — every screen is one full-terminal canvas: the album art or an animated scene is painted edge to edge, then glass panels, text, sliders and buttons are drawn on top. An async message-driven architecture keeps audio from blocking the UI and the UI from blocking audio.

---

## 🛠️ CLI Command Reference

| Command | Description |
|---|---|
| `moodwave` | Launch the interactive TUI (scan, search, play, manage playlists) |
| `moodwave init` | Initialize configuration and directories |
| `moodwave scan` | Force-scan the repository and show inferred mood metrics |
| `moodwave mood` | Show the last detected mood profile without re-scanning |
| `moodwave play` | Play streams matching your current coding mood |
| `moodwave search <query>` | Query YouTube manually and play the selected stream |
| `moodwave queue` | Show the current recommendation queue |
| `moodwave next` | Skip the current track and fetch the next recommendation |
| `moodwave status` | Print current CLI and playback progress information |
| `moodwave config` | View or edit the resolved configuration |
| `moodwave theme` | Toggle active TUI display themes |
| `moodwave visual` | Switch visualizer modes |
| `moodwave source` | List music sources and their live health status |
| `moodwave update` | Download and replace the binary with the latest release |
| `moodwave doctor` | Check terminal, audio helpers, sources and updates, and automatically install missing helpers and update `yt-dlp` and Moodwave (`--no-fix` to only report) |

### TUI keyboard shortcuts

| Key | Context | Action |
|---|---|---|
| `↑` / `↓` | Menus and lists | Navigate |
| `Enter` | Menus and lists | Select / play |
| `Space` | Now Playing | Pause / resume |
| `←` / `→` | Now Playing | Seek 10 seconds back / forward |
| `N` | Now Playing | Next track |
| `L` | Now Playing | Cycle repeat: off → one → all |
| `V` / `Shift+S` | Home, Now Playing | Next / previous visual (album art → mood scene → every scene) |
| `A` | Home, Now Playing | Back to the song's album art |
| `M` / `Shift+M` | Home, Now Playing | Next / previous drawing style (Auto, Photo, Dots, Braille, CRT, ASCII, Duotone) |
| `F` | Now Playing | Hide / show the playback panel |
| `P` | Now Playing | Open Live Queue |
| `O` | Now Playing / Queue | Open Personal Playlist |
| `Tab` | Any screen | Back to the player while a song is loaded |
| `Esc` | Now Playing | Back to the menu (music keeps playing) |
| `X` | Now Playing | Stop playback |
| `A` | Playlist views | Search and add a track |
| `D` | Playlist views | Remove the selected track |
| `C` | Personal Playlist | Clear the whole personal playlist |
| `T` | Home, Now Playing | Theme selector |
| `U` | Home | Install available update |
| `Q` | Anywhere | Quit |

### Mouse

| Action | Where | Effect |
|---|---|---|
| Hover | Menus, lists, buttons | Highlights the row or button (theme rows preview live) |
| Click | Menu rows, results, queue, themes, buttons | Select / play / press |
| Click | Progress bar | Seek to that point (hover shows the time) |
| Click | Bare art in the player | Pause / resume |
| Wheel | Player | Next / previous visual |
| Wheel | Menus and lists | Move the selection |
| Right-click | Player | Previous visual |

---

## 💻 Local Compilation & Development

Ensure you have **Go 1.24+** installed on your development machine.

1. Clone the repository:
   ```bash
   git clone https://github.com/Boredooms/Moodwave-CLI.git
   cd Moodwave-CLI/cli
   ```
2. Run unit tests (`-short` skips tests that hit live third-party APIs):
   ```bash
   go test ./... -short
   ```
3. Vet and compile the local binary:
   ```bash
   go vet ./...
   go build -o moodwave ./cmd/moodwave
   ```
4. Verify the executable:
   ```bash
   ./moodwave doctor
   ```

The website lives in `website/` (Next.js):

```bash
cd website
npm ci
npm run dev
```

### Regenerating screenshots

The screenshots in `docs/screenshots/` (also used by the website) are rendered by the real TUI code:

```bash
cd cli
MOODWAVE_SCREENSHOTS=../docs/screenshots go test ./internal/tui -run TestScreenshots
cp ../docs/screenshots/*.svg ../website/public/screenshots/
```

### Regenerating scenes

The 17 scenes are pre-rendered from the `ascii-magic-art` npm package into `cli/internal/tui/scenes/` (attribution in `scenes/NOTICE.md`):

```bash
cd cli/scripts/scenes
npm install ascii-magic-art@1.1.0 --no-save
node export.mjs
```

---

## 🔐 Verifying a download

Every release binary is built by GitHub Actions straight from the tagged commit (`-trimpath`, no local builds), then smoke-tested on real macOS, Windows and Linux runners before it is published.

```bash
# 1. Checksum (checksums.txt is attached to every release)
sha256sum -c checksums.txt --ignore-missing

# 2. Provenance: proves the file was built by this repository's release workflow
gh attestation verify moodwave-linux-amd64 -R Boredooms/Moodwave-CLI
```

Windows builds carry full file version information (Properties → Details). The release workflow signs Windows binaries with Authenticode and signs plus notarizes macOS binaries with an Apple Developer ID automatically once these repository secrets are set:

| Secret | Used for |
|---|---|
| `WINDOWS_CERT_PFX_BASE64`, `WINDOWS_CERT_PASSWORD` | Authenticode code-signing certificate (base64 PFX) |
| `APPLE_CERT_P12_BASE64`, `APPLE_CERT_PASSWORD`, `APPLE_SIGN_IDENTITY` | Developer ID Application certificate |
| `APPLE_ID`, `APPLE_TEAM_ID`, `APPLE_APP_PASSWORD` | Notarization (`notarytool`) |

Without those secrets, macOS binaries are ad-hoc signed and Windows binaries are unsigned. Unsigned downloads can show a SmartScreen or Gatekeeper prompt the first time; the install scripts download with `curl`/`Invoke-WebRequest`, which avoids the browser quarantine prompt.

---

## 📚 Documentation

- [Installation Guide](docs/install.md)
- [Command Reference](docs/commands.md)
- [Architecture](docs/architecture.md)
- [Technical Design](docs/technical.md)
- [CLI Design](docs/cli.md)
- [CLI Design System](docs/cli_design.md)
- [Music Sources](docs/sources.md)
- [Project Status](docs/STATUS.md)
- [Idea & Vision](docs/idea.md)

Web docs, including per-platform setup for Windows / macOS / Linux, are at [/docs on the website](https://www.moodwave-cli.xyz/docs).

---

## 📄 License

Distributed under the MIT License. See `LICENSE` for details.

---

*The terminal is the UI. The music is the atmosphere. The mood is the signal.*
