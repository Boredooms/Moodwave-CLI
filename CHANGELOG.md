# Changelog

All notable changes to Moodwave CLI. Versions follow [Semantic Versioning](https://semver.org/).
The full illustrated history is at [moodwave-cli.xyz/changelog](https://www.moodwave-cli.xyz/changelog).

## [2.1.0] - 2026-12-22

The art update: a full-terminal, album-art-first player with animated scenes, mouse control and seeking.

### Added
- **Full-screen player.** The album art (or an animated scene) now fills the whole terminal, with a frosted-glass playback panel on top: title, artist, a clickable progress slider and labelled buttons for Play/Pause, Next, Loop, Queue, Playlist, Scene, Style, Album art and Hide.
- **Album art.** Each YouTube track's cover is downloaded in the background and drawn across the terminal. Tracks without a cover (radio, failed downloads) get a generated cover, so there is always something to see.
- **17 animated scenes** from the MIT-licensed [ascii-magic-art](https://github.com/kailashsr38/ascii-magic-art) library, including Fuji Dawn Lake, Campfire Under Stars, Moonlit Mausoleum and Sea Torii Sunset. Each mood gets a matching scene automatically. Loops are cross-faded and frames are interpolated for smooth motion.
- **Drawing styles:** Photo, Dots (halftone), Braille, CRT, ASCII and Duotone. The default (Auto) uses Photo for covers and Dots for scenes. Press `M` or click *Style*.
- **Mouse support everywhere:** hover highlights rows and buttons, click to select or play, click the progress bar to seek (with a time tooltip), scroll the wheel to switch visuals, right-click for the previous visual, and click the art to pause.
- **Seeking:** `←` / `→` jump 10 seconds, or click anywhere on the progress bar.
- **New landing screen** with an animated gradient logo, a visual picker (`‹ scene ›`, style, album art) and a "now playing" line with `Tab` to jump back to the player.
- **Automatic updates:** on launch the TUI installs a newer Moodwave release in the background (it runs from the next launch). Downloads go to a temporary file and are only swapped in after the size and the published SHA-256 checksum check out, with rollback if the swap fails. Moodwave's own `yt-dlp` copy is refreshed in the background when it is more than 14 days old. Turn both off with `"auto_update": false` or `MOODWAVE_NO_AUTO_UPDATE=1`; source/dev builds never replace themselves.
- **Self-repairing `moodwave doctor`:** shows the `yt-dlp` version, its age and whether Moodwave manages it, checks GitHub for a newer Moodwave, and automatically installs missing `ffplay`/`yt-dlp`, updates a stale `yt-dlp` and installs the new Moodwave release. `moodwave doctor --no-fix` only reports. Piped (non-interactive) runs apply the same fixes and print the results.
- **Keys:** `V` / `Shift+S` next/previous visual, `A` back to the album art, `M` / `Shift+M` next/previous style, `F` hide the panel, `Tab` open the player, `Esc` back to the menu while the music keeps playing, `X` stop.
- **Release hardening:** binaries are built with `-trimpath`, Windows builds carry full version information, every binary is smoke-tested on real macOS, Windows and Linux runners, a combined `checksums.txt` is published, and each release carries signed SLSA build provenance (`gh attestation verify`). Authenticode and Apple Developer ID signing plus notarization run automatically once the signing secrets are configured.

### Changed
- Themes now restyle the whole interface end to end: panels, buttons, chips, sliders, text, toasts and the Duotone style all follow the active theme.
- Every screen (search, results, queue, personal playlist, themes, scanning) is a glass panel over the art instead of boxes stacked on a black background.
- Removed the old procedural animations (rain, snow, lava, DNA, matrix, spectrum and others) and the pixel pet in favour of album art and scenes.

### Fixed
- **Songs that would not play:** the bundled `yt-dlp` is now refreshed automatically when it is older than 14 days or when extraction fails (stale `yt-dlp` was the main cause of `403` stream errors).
- A failed stream download is now reported as an error and retried once with a freshly resolved link, instead of looking like a finished track and silently skipping.
- YouTube audio is downloaded in ~9 MB ranges, the way `yt-dlp` does, which avoids throttled or rejected requests.
- Rows containing two-cell symbols such as `☰` no longer lose their last cell at the right edge, and panel borders no longer shift on terminals that draw some symbols at a different width.

## [2.0.0] - 2026-08-03

A ground-up rewrite of the terminal UI on Bubble Tea: dedicated personal playlist, redesigned playback state machine, 20+ terminal visualizers, 7 themes, an in-app self-updater and an auto-installing audio backend.

## Earlier releases

See the [website changelog](https://www.moodwave-cli.xyz/changelog) and the [GitHub releases](https://github.com/Boredooms/Moodwave-CLI/releases).

[2.1.0]: https://github.com/Boredooms/Moodwave-CLI/releases/tag/v2.1.0
[2.0.0]: https://github.com/Boredooms/Moodwave-CLI/releases/tag/v2.0.0
