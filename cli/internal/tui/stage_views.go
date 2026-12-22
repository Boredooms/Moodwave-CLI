package tui

import (
	"fmt"
	"math"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/moodwave/moodwave/internal/config"
)

// ─────────────────────────────────────────────────────────────────────────────
// Screens. Every view paints the album art (or a generated backdrop) over the
// whole terminal first and then lays frosted-glass panels on top of it.
// ─────────────────────────────────────────────────────────────────────────────

// UI colours. They are derived from the active theme (see syncStageColors,
// called by ApplyTheme), so switching theme restyles every screen.
var (
	colText   rgb
	colMuted  rgb
	colFaint  rgb
	colInk    rgb
	colScrim  rgb
	colSelect rgb
	colPanel  rgb // glass panel tint
	colToast  rgb // status toast background
	colField  rgb // text input background
	colButton rgb // idle button background
)

func init() { syncStageColors() }

// syncStageColors recomputes the UI colours from the theme colours.
func syncStageColors() {
	bg, fg, dim := tc(ColorBg), tc(ColorFg), tc(ColorDim)
	colText = fg
	colSelect = mixRGB(fg, rgb{255, 255, 255}, 0.7)
	colMuted = mixRGB(fg, dim, 0.55)
	colFaint = mixRGB(dim, bg, 0.15)
	colInk = bg.scale(0.55)
	colScrim = bg.scale(0.45)
	colPanel = bg.scale(0.75)
	colToast = mixRGB(bg, tc(ColorHighlight), 0.18)
	colField = mixRGB(bg, fg, 0.07)
	colButton = mixRGB(bg, fg, 0.12)
}

// View renders the current screen as one full-terminal canvas.
func (m Model) View() string {
	if m.Quitting {
		return ""
	}
	if m.Width == 0 {
		return "Loading..."
	}
	m.Hits.reset()
	c := newArtCanvas(m.Width, m.Height)

	if m.CurrentView == ViewPlaying {
		m.drawPlaying(c)
		return c.String()
	}

	m.drawBackdrop(c)
	switch m.CurrentView {
	case ViewSearchInput:
		m.drawSearchInput(c)
	case ViewSearchResults:
		m.drawSearchResults(c)
	case ViewScanning:
		m.drawScanning(c)
	case ViewPlaylist:
		m.drawQueue(c)
	case ViewPersonalPlaylist:
		m.drawPersonal(c)
	case ViewThemeSelect:
		m.drawThemes(c)
	default:
		m.drawHome(c)
	}
	return c.String()
}

// accent is the UI accent colour: always the active theme's highlight, so a
// theme change recolours every screen. The mood keeps its own colour only on
// the mood chips (see moodAccent).
func (m Model) accent() rgb { return tc(ColorHighlight) }

// moodAccent is the colour of the detected mood.
func (m Model) moodAccent() rgb {
	if m.MoodLabel != "" {
		return tc(MoodColor(m.MoodLabel))
	}
	return m.accent()
}

// hasTrack reports whether a track is loaded (playing, paused or resolving).
func (m Model) hasTrack() bool { return m.Controller != nil || m.IsResolving }

// drawBackdrop paints the art behind every non-player screen: the current
// track's cover in the chosen style when music is loaded, otherwise a
// generated cover seeded by the detected mood.
func (m Model) drawBackdrop(c *artCanvas) {
	id, title, artist := "backdrop:"+m.MoodLabel, "moodwave", m.MoodLabel
	if cid, _, t, a := m.currentArt(); cid != "" && m.hasTrack() {
		id, title, artist = cid, t, a
	}
	m.Art.Ensure(id, title, artist, m.Frame)
	m.paintVisual(c)
	c.dim(0.5)
}

// paintVisual draws the active visual (the current scene, or the song's album
// art) across the whole canvas in the chosen style.
func (m Model) paintVisual(c *artCanvas) {
	art := m.sceneArt()
	if art == nil {
		art = m.Art
	}
	PaintArt(c, m.activeStyle(), art, m.Frame, themePalette())
}

// topBar draws the brand on the left and mood + version on the right.
func (m Model) topBar(c *artCanvas) {
	acc := m.accent()
	x := 2
	x = c.text(x, 0, "◈ ", acc, true)
	x = c.text(x, 0, "moodwave", colText, true)
	right := "v" + strings.TrimPrefix(config.Version, "v")
	rx := c.w - 2 - textWidth(right)
	c.text(rx, 0, right, colMuted, false)
	if m.MoodLabel != "" {
		chip := fmt.Sprintf("%s %s · %.0f%%", m.MoodEmoji, m.MoodLabel, m.MoodConfidence*100)
		cw := textWidth(chip) + 2
		c.chip(rx-cw-2, 0, chip, m.moodAccent(), colScrim)
	}
}

// hintBar draws a centred one-line key legend on the bottom row.
func (m Model) hintBar(c *artCanvas, items ...string) {
	// items alternate key, label.
	var parts []string
	for i := 0; i+1 < len(items); i += 2 {
		parts = append(parts, items[i]+" "+items[i+1])
	}
	line := strings.Join(parts, "  ·  ")
	line = clipText(line, c.w-4)
	w := textWidth(line)
	x := (c.w - w) / 2
	c.fillBG(uiRect{x - 2, c.h - 1, w + 4, 1}, colScrim)
	// Draw key tokens bright, labels muted.
	cx := x
	for i := 0; i+1 < len(items); i += 2 {
		if i > 0 {
			cx = c.text(cx, c.h-1, "  ·  ", colFaint, false)
		}
		cx = c.text(cx, c.h-1, items[i], m.accent(), true)
		cx = c.text(cx, c.h-1, " "+items[i+1], colMuted, false)
	}
}

func (m Model) statusToast(c *artCanvas, y int) {
	if m.StatusMsg == "" {
		return
	}
	msg := clipText(m.StatusMsg, c.w-8)
	w := textWidth(msg) + 2
	c.chip((c.w-w)/2, y, msg, colText, colToast)
}

// updateStatusText describes the update check state for the home screen.
func (m Model) updateStatusText() (string, rgb) {
	version := config.Version
	if m.UpdateCurrentVersion != "" {
		version = m.UpdateCurrentVersion
	}
	base := "v" + strings.TrimPrefix(version, "v")
	ok := tc(ColorSuccess)
	switch {
	case m.UpdateApplied != "":
		return fmt.Sprintf("%s  ·  ✓ updated to %s — restart moodwave to use it", base, m.UpdateApplied), ok
	case m.UpdateInProgress:
		return fmt.Sprintf("%s  ·  ⬆ installing v%s…", base, m.UpdateLatestVersion), ok
	case m.UpdateAvailable:
		return fmt.Sprintf("%s  ·  ⬆ v%s available  ·  press U to install", base, m.UpdateLatestVersion), ok
	case !m.UpdateChecked:
		return base + "  ·  checking for updates…", colMuted
	case m.UpdateErr != "":
		return base + "  ·  update check unavailable", colMuted
	default:
		return base + "  ·  up to date", colMuted
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// Home / landing
// ─────────────────────────────────────────────────────────────────────────────

func bannerLines(w, h int) []string {
	switch {
	case w >= 90 && h >= 30:
		return strings.Split(strings.Trim(Banner, "\n"), "\n")
	case w >= 40 && h >= 22:
		return strings.Split(strings.Trim(CompactBanner, "\n"), "\n")
	}
	return nil
}

func (m Model) drawHome(c *artCanvas) {
	acc := m.accent()
	acc2 := tc(ColorAccent)
	intro := clamp01f(float32(m.Frame) / 48)

	banner := bannerLines(c.w, c.h)
	bannerW := 0
	for _, l := range banner {
		if w := textWidth(l); w > bannerW {
			bannerW = w
		}
	}
	menuN := len(m.MenuItems)
	rows := menuN + 5 // tagline, blank, menu..., blank, now-playing, update line
	if len(banner) > 0 {
		rows += len(banner) + 1
	} else {
		rows += 1
	}
	pw := 78
	if bannerW+8 > pw {
		pw = bannerW + 8
	}
	if pw > c.w-4 {
		pw = c.w - 4
	}
	ph := rows + 2
	if ph > c.h-5 {
		ph = c.h - 5 // leave room for the visual picker and hint bar
	}
	if ph < 4 {
		ph = 4
	}
	px, py := (c.w-pw)/2, (c.h-ph)/2
	if py < 1 {
		py = 1
	}
	inner := c.panel(uiRect{px, py, pw, ph}, "", acc)

	y := inner.y
	if len(banner) > 0 {
		visible := int(float32(inner.w+8) * intro * 1.1)
		for _, l := range banner {
			x := inner.x + (inner.w-bannerW)/2
			for i, r := range []rune(l) {
				if i > visible {
					break
				}
				t := float32(i)/float32(bannerW) + float32(math.Sin(float64(m.Frame)*0.05-float64(i)*0.08))*0.08
				col := mixRGB(acc, acc2, clamp01f(t))
				c.text(x+i, y, string(r), col, true)
			}
			y++
		}
		y++
	} else {
		c.textCentered(inner.x, y, inner.w, "◈ M O O D W A V E", acc, true)
		y += 2
	}
	tag := "terminal mood music companion"
	c.textCentered(inner.x, y, inner.w, tag, colMuted, false)
	y += 2

	// Menu.
	labelW := 0
	for _, it := range m.MenuItems {
		if w := textWidth(it.Label); w > labelW {
			labelW = w
		}
	}
	for i, it := range m.MenuItems {
		if y >= inner.y+inner.h-2 {
			break
		}
		if intro*float32(menuN+2) < float32(i) {
			y++
			continue
		}
		row := uiRect{inner.x, y, inner.w, 1}
		m.Hits.add(row, "menu", i, "")
		selected := i == m.MenuCursor
		x := inner.x + 1
		if selected {
			c.fillBG(row, acc.scale(0.26))
			c.text(x, y, "❯ ", acc, true)
			c.text(x+2, y, it.Icon, acc, true)
			// Fixed icon column: some icons are two cells wide (☰), and
			// labels must still line up.
			c.text(x+5, y, it.Label, colSelect, true)
		} else {
			c.text(x+2, y, it.Icon, colMuted, false)
			c.text(x+5, y, it.Label, colText, false)
		}
		descX := inner.x + 6 + labelW + 3
		if inner.w > 50 && descX < inner.x+inner.w-8 {
			desc := clipText(it.Desc, inner.x+inner.w-descX-1)
			col := colFaint
			if selected {
				col = colMuted
			}
			c.text(descX, y, desc, col, false)
		}
		y++
	}

	// Footer lines inside the panel.
	fy := inner.y + inner.h - 2
	if m.hasTrack() && m.TrackTitle != "" {
		line := fmt.Sprintf("♪  %s", m.TrackTitle)
		if m.TrackArtist != "" && m.TrackArtist != "Resolving..." {
			line += " — " + m.TrackArtist
		}
		const openHint = "   [Tab] open player"
		line = clipText(line, inner.w-textWidth(openHint)-2) + openHint
		c.textCentered(inner.x, fy, inner.w, line, tc(ColorSuccess), false)
		m.Hits.add(uiRect{inner.x, fy, inner.w, 1}, "key", 0, "tab")
	}
	txt, col := m.updateStatusText()
	c.textCentered(inner.x, fy+1, inner.w, txt, col, false)
	if m.UpdateAvailable && !m.UpdateInProgress {
		m.Hits.add(uiRect{inner.x, fy + 1, inner.w, 1}, "key", 0, "u")
	}

	m.topBar(c)
	m.visualPicker(c, c.h-2)
	m.statusToast(c, c.h-4)
	if m.hasTrack() {
		m.hintBar(c, "↑↓", "navigate", "enter", "select", "v", "visual", "m", "style", "a", "album art", "t", "theme", "q", "quit")
	} else {
		m.hintBar(c, "↑↓", "navigate", "enter", "select", "v", "visual", "m", "style", "t", "theme", "q", "quit")
	}
}

// visualPicker draws "‹ Scene name ›" plus an album-art button on row y so
// the picture behind any screen can be changed with the mouse as well as the
// keyboard: ‹ and › step through the visuals, the name jumps to the next one.
func (m Model) visualPicker(c *artCanvas, y int) {
	if y < 1 || y >= c.h-0 {
		return
	}
	acc := m.accent()
	type item struct {
		label, key string
		active     bool
	}
	items := []item{
		{"‹", "S", false},
		{"✦ " + clipText(m.visualLabel(), 26), "v", false},
		{"›", "v", false},
		{"◐ " + m.styleLabel(), "m", false},
	}
	if m.hasTrack() {
		items = append(items, item{"◉ Album art", "a", m.albumArtShowing()})
	}
	width := func() int {
		total := -1
		for _, it := range items {
			total += textWidth(it.label) + 3
		}
		return total
	}
	for len(items) > 3 && width() > c.w-2 {
		items = items[:len(items)-1]
	}
	if width() > c.w-2 {
		return
	}
	x := (c.w - width()) / 2
	for _, it := range items {
		bw := textWidth(it.label) + 2
		r := c.button(x, y, it.label, it.active, m.Hits.hovering(uiRect{x, y, bw, 1}), acc)
		m.Hits.add(r, "key", 0, it.key)
		x += r.w + 1
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// Now playing
// ─────────────────────────────────────────────────────────────────────────────

// visualLabel is the display name of the active visual.
func (m Model) visualLabel() string {
	if slug := m.activeScene(); slug != "" {
		return SceneTitle(slug)
	}
	return "Album art"
}

// scrim darkens rows [y0, y1) with a vertical gradient so overlaid text stays
// readable on bright art. dir=+1 fades from y0 down, -1 fades from y1 up.
func (c *artCanvas) scrim(y0, y1 int, strength float32, up bool) {
	n := y1 - y0
	if n <= 0 {
		return
	}
	for y := y0; y < y1; y++ {
		t := float32(y-y0) / float32(n)
		if up {
			t = 1 - t
		}
		k := 1 - strength*(1-t)*(1-t)
		for x := 0; x < c.w; x++ {
			if cl := c.cell(x, y); cl != nil {
				cl.fg = to8(u8rgb(cl.fg).scale(k))
				cl.bg = to8(u8rgb(cl.bg).scale(k))
			}
		}
	}
}

func (m Model) drawPlaying(c *artCanvas) {
	m.paintVisual(c)
	acc := m.accent()
	hide := m.immersive()

	// Top chips.
	c.scrim(0, minInt(4, c.h), 0.55, false)
	state := "▶ PLAYING"
	if !m.IsPlaying {
		state = "▮▮ PAUSED"
	}
	if m.IsResolving {
		state = "◌ LOADING"
	}
	x := 2
	x += c.chip(x, 0, state, colInk, acc) + 1
	if m.MoodLabel != "" {
		c.chip(x, 0, fmt.Sprintf("%s %s", m.MoodEmoji, m.MoodLabel), m.moodAccent(), colScrim)
	}
	vis := "◈ " + m.visualLabel()
	vw := textWidth(vis) + 2
	vx := c.w - vw - 2
	c.chip(vx, 0, vis, colText, colScrim)
	m.Hits.add(uiRect{vx, 0, vw, 1}, "key", 0, "v")
	// While a scene is showing, a chip next to it jumps back to the cover.
	if m.hasTrack() && !m.albumArtShowing() {
		back := "◉ Album art"
		bw := textWidth(back) + 2
		bx := vx - bw - 1
		if bx > 2 {
			c.chip(bx, 0, back, acc, colScrim)
			m.Hits.add(uiRect{bx, 0, bw, 1}, "key", 0, "a")
		}
	}

	title := m.TrackTitle
	if title == "" {
		title = "Waiting for track…"
	}
	artist := m.TrackArtist

	// Slim overlay: just one line along the bottom.
	if hide {
		c.scrim(maxInt(0, c.h-4), c.h, 0.7, true)
		y := c.h - 1
		tl := clipText(title, c.w/3)
		x := c.text(2, y, tl, colText, true)
		if artist != "" {
			x = c.text(x, y, " — "+clipText(artist, c.w/5), colMuted, false)
		}
		el, tot := formatDuration(m.Elapsed), m.totalLabel()
		sx := x + 3
		ex := c.w - 3 - textWidth(tot) - 1
		x = c.text(sx, y, el, colMuted, false) + 1
		m.seekBar(c, x, y, ex-x-1, acc)
		c.text(ex, y, tot, colMuted, false)
		m.statusToast(c, c.h-3)
		return
	}

	// Glass playback panel.
	ph := 8
	if c.h < 24 {
		ph = 6
	}
	if c.h < 15 {
		ph = 4
	}
	pw := 124 // wide enough for every control with its full label
	if pw > c.w-4 {
		pw = c.w - 4
	}
	px, py := (c.w-pw)/2, c.h-ph-1
	if py < 1 {
		py = 1
	}
	inner := c.panel(uiRect{px, py, pw, ph}, "NOW PLAYING", acc)

	row := inner.y
	switch ph {
	case 8:
		c.textCentered(inner.x, row, inner.w, title, colSelect, true)
		sub := artist
		if sub == "" {
			sub = " "
		}
		c.textCentered(inner.x, row+1, inner.w, sub, colMuted, false)
		m.drawSlider(c, inner.x, row+3, inner.w, acc)
		m.drawControls(c, inner, row+4, acc)
		m.drawHints(c, inner, row+5)
	case 6:
		line := title
		if artist != "" {
			line += "  —  " + artist
		}
		c.textCentered(inner.x, row, inner.w, line, colSelect, true)
		m.drawSlider(c, inner.x, row+1, inner.w, acc)
		m.drawControls(c, inner, row+2, acc)
		m.drawHints(c, inner, row+3)
	default:
		line := title
		if artist != "" {
			line += " — " + artist
		}
		c.textCentered(inner.x, row, inner.w, line, colSelect, true)
		m.drawSlider(c, inner.x, row+1, inner.w, acc)
	}
	m.statusToast(c, py-2)
}

func (m Model) progress() float32 {
	if m.Duration > 0 {
		return clamp01f(float32(m.Elapsed) / float32(m.Duration))
	}
	// Live stream: a gentle sweeping indicator.
	return 0.5 + 0.4*float32(math.Sin(float64(m.Frame)*0.03))
}

func (m Model) totalLabel() string {
	if m.Duration == 0 {
		return "LIVE"
	}
	return formatDuration(m.Duration)
}

func (m Model) drawSlider(c *artCanvas, x, y, w int, acc rgb) {
	el, tot := formatDuration(m.Elapsed), m.totalLabel()
	c.text(x, y, el, colMuted, false)
	c.textRight(x, y, w, tot, colMuted, false)
	bx := x + textWidth(el) + 2
	bw := w - textWidth(el) - textWidth(tot) - 4
	m.seekBar(c, bx, y, bw, acc)
}

// seekBar draws the progress slider and makes it clickable: a click seeks to
// that point and hovering previews the time under the pointer.
func (m Model) seekBar(c *artCanvas, x, y, w int, acc rgb) {
	if w < 3 {
		return
	}
	hit := uiRect{x, y, w, 1}
	hover := m.Hits.hovering(hit) && m.Duration > 0
	m.Hits.add(hit, "seek", 0, "")
	prog := m.progress()
	c.slider(x, y, w, prog, acc, colFaint, colSelect)
	if hover {
		frac := float32(m.Hits.mx-x) / float32(w-1)
		at := time.Duration(clamp01f(frac) * float32(m.Duration))
		if cl := c.cell(m.Hits.mx, y); cl != nil {
			cl.ch, cl.fg = '◆', to8(acc)
		}
		tip := formatDuration(at)
		tx := m.Hits.mx - textWidth(tip)/2 - 1
		if tx < 0 {
			tx = 0
		}
		c.chip(tx, y-1, tip, colInk, acc)
	}
}

func (m Model) loopLabel() string {
	switch m.RepeatMode {
	case "one":
		return "One"
	case "all":
		return "All"
	}
	return "Off"
}

// controlButton is one button in the player's control row.
type controlButton struct {
	full, short string // labels; short is used when the row is too narrow
	key         string // key the button sends
	active      bool   // drawn filled (on / current)
}

// sceneButtonLabel names the scene button: the scene showing, or "Scenes"
// while the album art is up (pressing it switches to a scene).
func (m Model) sceneButtonLabel() string {
	if slug := m.activeScene(); slug != "" {
		return clipText(SceneTitle(slug), 20)
	}
	return "Scenes"
}

func (m Model) controlButtons() []controlButton {
	// Short labels stay words (never a bare icon), so every button is
	// readable on a narrow terminal too.
	play := controlButton{"▶ Play", "Play", " ", true}
	if m.IsPlaying {
		play = controlButton{"▮▮ Pause", "Pause", " ", true}
	}
	loop := controlButton{"↻ Loop: " + m.loopLabel(), "Loop " + m.loopLabel(), "l", m.RepeatMode == "one" || m.RepeatMode == "all"}
	return []controlButton{
		play,
		{"▸▸ Next", "Next", "n", false},
		loop,
		{"☰ Queue", "Queue", "p", false},
		{"♪ Playlist", "List", "o", false},
		{"✦ " + m.sceneButtonLabel(), "Scene", "v", !m.albumArtShowing()},
		{"◐ " + m.styleLabel(), "Style", "m", false},
		{"◉ Album art", "Art", "a", m.albumArtShowing()},
		{"▢ Hide", "Hide", "f", false},
	}
}

func (m Model) drawControls(c *artCanvas, inner uiRect, y int, acc rgb) {
	ctls := m.controlButtons()
	rowWidth := func(useFull bool) int {
		total := -1
		for _, k := range ctls {
			l := k.short
			if useFull {
				l = k.full
			}
			total += textWidth(l) + 3
		}
		return total
	}
	// Full labels when they fit, short labels next, and as a last resort
	// drop buttons from the right (they stay reachable by key).
	useFull := rowWidth(true) <= inner.w
	for !useFull && len(ctls) > 3 && rowWidth(false) > inner.w {
		ctls = ctls[:len(ctls)-1]
	}
	x := inner.x + (inner.w-rowWidth(useFull))/2
	for _, k := range ctls {
		l := k.short
		if useFull {
			l = k.full
		}
		bw := textWidth(l) + 2
		r := c.button(x, y, l, k.active, m.Hits.hovering(uiRect{x, y, bw, 1}), acc)
		m.Hits.add(r, "key", 0, k.key)
		x += r.w + 1
	}
}
func (m Model) drawHints(c *artCanvas, inner uiRect, y int) {
	line := "space pause · ←/→ seek · n next · l loop · p queue · o playlist · v visual · m style · a album art · f hide · esc menu · x stop"
	if textWidth(line) > inner.w {
		line = "space · ←→ · n · l · p · o · v · m · a · f · esc · x"
	}
	c.textCentered(inner.x, y, inner.w, line, colFaint, false)
}

// ─────────────────────────────────────────────────────────────────────────────
// Search
// ─────────────────────────────────────────────────────────────────────────────

func (m Model) centeredPanel(c *artCanvas, wMax, h int, title string, acc rgb) uiRect {
	w := wMax
	if w > c.w-4 {
		w = c.w - 4
	}
	if h > c.h-2 {
		h = c.h - 2
	}
	r := uiRect{(c.w - w) / 2, (c.h - h) / 2, w, h}
	if r.y < 1 {
		r.y = 1
	}
	return c.panel(r, title, acc)
}

func (m Model) drawSearchInput(c *artCanvas) {
	acc := m.accent()
	in := m.centeredPanel(c, 76, 11, "YOUTUBE SEARCH", acc)
	c.textCentered(in.x, in.y, in.w, "Type a song, an artist or a vibe", colMuted, false)

	box := uiRect{in.x, in.y + 2, in.w, 3}
	c.fillBG(box, colField)
	c.frame(box, acc, "", acc)
	cursor := " "
	if (m.Frame/12)%2 == 0 {
		cursor = "█"
	}
	text := m.SearchInput
	maxW := box.w - 6
	for tr := []rune(text); len(tr) > 0 && textWidth(text) > maxW; {
		tr = tr[1:]
		text = string(tr)
	}
	x := c.text(box.x+2, box.y+1, "›", acc, true)
	x = c.text(x+1, box.y+1, text, colSelect, false)
	c.text(x, box.y+1, cursor, acc, true)

	c.textCentered(in.x, in.y+6, in.w, "Enter plays the results list  ·  Esc goes back", colFaint, false)
	m.topBar(c)
	m.hintBar(c, "enter", "search", "esc", "back")
}

func (m Model) drawSearchResults(c *artCanvas) {
	items := make([]listItem, len(m.SearchResults))
	for i, r := range m.SearchResults {
		items[i] = listItem{label: r}
	}
	m.drawList(c, listSpec{
		title:    fmt.Sprintf("SEARCH RESULTS · %d", len(items)),
		subtitle: "Pick a track to play it, or add it to your personal playlist",
		accent:   m.accent(),
		kind:     "result",
		items:    items,
		cursor:   m.SearchResultCursor,
		empty:    []string{"No results"},
		hints:    []string{"↑↓", "select", "enter", "play", "p", "add to playlist", "esc", "back"},
	})
}

func (m Model) drawScanning(c *artCanvas) {
	acc := m.accent()
	in := m.centeredPanel(c, 64, 9, "WORKING", acc)
	spin := []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}[(m.Frame/2)%10]
	label := m.StatusMsg
	if label == "" {
		label = "Scanning repository…"
	}
	c.textCentered(in.x, in.y+1, in.w, spin+"  "+clipText(label, in.w-6), colSelect, true)
	// Animated equaliser strip.
	bars := []rune("▁▂▃▄▅▆▇█")
	palette := GetPaletteForMood(m.MoodLabel)
	for i := 0; i < in.w; i++ {
		v := 0.5 + 0.5*math.Sin(float64(i)*0.45-float64(m.Frame)*0.22)
		v *= 0.55 + 0.45*math.Sin(float64(i)*0.13+float64(m.Frame)*0.07)
		col := parseHexColor(palette[(i*len(palette)/maxInt(1, in.w))%len(palette)])
		c.text(in.x+i, in.y+4, string(bars[int(v*7.99)]), col, false)
	}
	c.textCentered(in.x, in.y+6, in.w, "q  cancel", colFaint, false)
	m.topBar(c)
}

// ─────────────────────────────────────────────────────────────────────────────
// Lists: queue, personal playlist, themes, search results
// ─────────────────────────────────────────────────────────────────────────────

type listItem struct {
	label string
	tag   string // right-aligned marker, e.g. "♪ playing"
	tagC  rgb
	extra string // drawn before the label (swatches, etc.)
	swat  []rgb
}

type listSpec struct {
	title    string
	subtitle string
	accent   rgb
	kind     string // hit kind
	items    []listItem
	cursor   int
	empty    []string
	hints    []string
	footer   string
}

func (m Model) drawList(c *artCanvas, s listSpec) {
	rowsWanted := len(s.items)
	if rowsWanted < len(s.empty) {
		rowsWanted = len(s.empty)
	}
	h := rowsWanted + 7
	if h < 13 {
		h = 13
	}
	if h > c.h-4 {
		h = c.h - 4
	}
	in := m.centeredPanel(c, 92, h, s.title, s.accent)
	c.text(in.x, in.y, clipText(s.subtitle, in.w), colMuted, false)

	listTop := in.y + 2
	visible := in.h - 4
	if visible < 1 {
		visible = 1
	}

	if len(s.items) == 0 {
		for i, l := range s.empty {
			c.textCentered(in.x, listTop+1+i, in.w, l, colFaint, false)
		}
	} else {
		off := 0
		if s.cursor >= visible {
			off = s.cursor - visible + 1
		}
		for i := 0; i < visible && off+i < len(s.items); i++ {
			idx := off + i
			it := s.items[idx]
			y := listTop + i
			row := uiRect{in.x, y, in.w, 1}
			m.Hits.add(row, s.kind, idx, "")
			selected := idx == s.cursor
			x := in.x + 1
			if selected {
				c.fillBG(row, s.accent.scale(0.26))
				x = c.text(x, y, "❯ ", s.accent, true)
			} else {
				x += 2
			}
			num := fmt.Sprintf("%2d  ", idx+1)
			x = c.text(x, y, num, colFaint, false)
			for _, sw := range it.swat {
				x = c.text(x, y, "██", sw, false)
			}
			if len(it.swat) > 0 {
				x += 2
			}
			tagW := 0
			if it.tag != "" {
				tagW = textWidth(it.tag) + 2
			}
			label := clipText(it.label, in.x+in.w-x-tagW-1)
			if selected {
				c.text(x, y, label, colSelect, true)
			} else {
				c.text(x, y, label, colText, false)
			}
			if it.tag != "" {
				c.textRight(in.x, y, in.w-1, it.tag, it.tagC, false)
			}
		}
		if len(s.items) > visible {
			info := fmt.Sprintf("%d–%d of %d", off+1, minInt(off+visible, len(s.items)), len(s.items))
			c.textRight(in.x, in.y+in.h-3, in.w, info, colFaint, false)
		}
	}
	if s.footer != "" {
		c.text(in.x, in.y+in.h-3, clipText(s.footer, in.w/2), s.accent, false)
	}
	m.topBar(c)
	m.statusToast(c, c.h-3)
	m.hintBar(c, s.hints...)
}

func (m Model) drawQueue(c *artCanvas) {
	items := make([]listItem, m.PQ.Len())
	for i := range items {
		items[i] = listItem{label: m.PQ.At(i).DisplayName()}
		if i == m.PQ.CurrentIndex() && m.hasTrack() {
			items[i].tag, items[i].tagC = "♪ playing", tc(ColorSuccess)
		}
	}
	m.drawList(c, listSpec{
		title:    "LIVE QUEUE",
		subtitle: fmt.Sprintf("%d tracks · %d in your personal playlist (press O)", m.PQ.Len(), m.Personal.Len()),
		accent:   m.accent(),
		kind:     "queue",
		items:    items,
		cursor:   m.PlaylistCursor,
		empty:    []string{"No tracks yet", "", "a  search & add to your personal playlist", "o  open your personal playlist"},
		hints:    []string{"enter", "play from here", "a", "add", "d", "remove", "o", "personal", "esc", "back"},
	})
}

func (m Model) drawPersonal(c *artCanvas) {
	items := make([]listItem, m.Personal.Len())
	for i := range items {
		items[i] = listItem{label: m.Personal.At(i).DisplayName()}
		if i == 0 {
			items[i].tag, items[i].tagC = "♪ plays next", tc(ColorSuccess)
		}
	}
	m.drawList(c, listSpec{
		title:    "PERSONAL PLAYLIST",
		subtitle: fmt.Sprintf("%d tracks · plays first, in order, before the live queue", m.Personal.Len()),
		accent:   tc(ColorSuccess),
		kind:     "personal",
		items:    items,
		cursor:   m.PersonalCursor,
		empty:    []string{"Nothing here yet", "", "Search and add tracks one at a time —", "they show up here once loaded.", "", "a  search & add a track"},
		hints:    []string{"a", "search & add", "d", "remove", "c", "clear all", "esc", "back"},
	})
}

func (m Model) drawThemes(c *artCanvas) {
	items := make([]listItem, len(AllThemes))
	for i, t := range AllThemes {
		items[i] = listItem{
			label: t.Name,
			swat:  []rgb{tc(t.Highlight), tc(t.Accent), tc(t.Warm), tc(t.Success), tc(t.Error)},
		}
	}
	m.drawList(c, listSpec{
		title:    "THEME",
		subtitle: "Move to preview a theme live — Enter applies it",
		accent:   tc(ColorHighlight),
		kind:     "theme",
		items:    items,
		cursor:   m.ThemeCursor,
		hints:    []string{"↑↓", "preview", "enter", "apply", "esc", "back"},
	})
}

// ─────────────────────────────────────────────────────────────────────────────
// Mouse
// ─────────────────────────────────────────────────────────────────────────────

// keyMsgFor builds the key message a hit region injects.
func keyMsgFor(k string) tea.KeyMsg {
	switch k {
	case "enter":
		return tea.KeyMsg{Type: tea.KeyEnter}
	case "esc":
		return tea.KeyMsg{Type: tea.KeyEsc}
	case "tab":
		return tea.KeyMsg{Type: tea.KeyTab}
	case "up":
		return tea.KeyMsg{Type: tea.KeyUp}
	case "down":
		return tea.KeyMsg{Type: tea.KeyDown}
	case " ":
		return tea.KeyMsg{Type: tea.KeySpace, Runes: []rune{' '}}
	}
	return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(k)}
}

func (m Model) handleMouse(msg tea.MouseMsg) (tea.Model, tea.Cmd) {
	clearStatus := tea.Tick(2*time.Second, func(t time.Time) tea.Msg { return statusClearMsg{} })
	m.Hits.move(msg.X, msg.Y)

	// Hover: lists follow the pointer, so rows highlight as you move over them.
	if msg.Action == tea.MouseActionMotion {
		if h := m.Hits.at(msg.X, msg.Y); h != nil {
			switch h.kind {
			case "menu":
				m.MenuCursor = h.idx
			case "result":
				m.SearchResultCursor = h.idx
			case "queue":
				m.PlaylistCursor = h.idx
			case "personal":
				m.PersonalCursor = h.idx
			case "theme":
				if m.ThemeCursor != h.idx {
					m.ThemeCursor = h.idx
					ApplyTheme(AllThemes[h.idx])
				}
			}
		}
		return m, nil
	}

	switch msg.Button {
	case tea.MouseButtonWheelUp, tea.MouseButtonWheelDown:
		if m.CurrentView == ViewPlaying {
			// Over the player the wheel flips through the visuals.
			if msg.Button == tea.MouseButtonWheelUp {
				m.cycleSceneBy(-1)
			} else {
				m.cycleSceneBy(1)
			}
			return m, clearStatus
		}
		if msg.Button == tea.MouseButtonWheelUp {
			return m.handleKey(keyMsgFor("up"))
		}
		return m.handleKey(keyMsgFor("down"))
	case tea.MouseButtonRight:
		if msg.Action == tea.MouseActionPress && m.CurrentView == ViewPlaying {
			m.cycleSceneBy(-1)
			return m, clearStatus
		}
		return m, nil
	}
	if msg.Button != tea.MouseButtonLeft || msg.Action != tea.MouseActionPress {
		return m, nil
	}

	hit := m.Hits.at(msg.X, msg.Y)
	if hit == nil {
		// A click on the bare art pauses or resumes, like most players.
		if m.CurrentView == ViewPlaying {
			return m.handleKey(keyMsgFor(" "))
		}
		return m, nil
	}
	h := *hit // the slice is reused on the next frame
	switch h.kind {
	case "menu":
		m.MenuCursor = h.idx
		return m.handleKey(keyMsgFor("enter"))
	case "result":
		m.SearchResultCursor = h.idx
		return m.handleKey(keyMsgFor("enter"))
	case "queue":
		m.PlaylistCursor = h.idx
		return m.handleKey(keyMsgFor("enter"))
	case "personal":
		m.PersonalCursor = h.idx
		return m, nil
	case "theme":
		m.ThemeCursor = h.idx
		ApplyTheme(AllThemes[h.idx])
		return m.handleKey(keyMsgFor("enter"))
	case "seek":
		if m.Duration <= 0 || h.r.w < 2 {
			return m, nil
		}
		frac := float64(msg.X-h.r.x) / float64(h.r.w-1)
		if frac < 0 {
			frac = 0
		}
		if frac > 1 {
			frac = 1
		}
		return m, m.seekTo(time.Duration(frac * float64(m.Duration)))
	case "key":
		model, cmd := m.handleKey(keyMsgFor(h.key))
		if h.key == "v" {
			cmd = tea.Batch(cmd, clearStatus)
		}
		return model, cmd
	}
	return m, nil
}

// immersive reports whether the player's text overlay is hidden: either the
// user asked for it ([F]) or the terminal is too short for the panel.
func (m Model) immersive() bool { return m.Immersive || m.Height < 14 }

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
