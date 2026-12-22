package tui

// Screenshot generator for the README and website.
//
//	cd cli
//	MOODWAVE_SCREENSHOTS=../docs/screenshots go test ./internal/tui -run TestScreenshots
//
// Every screenshot is rendered by the real TUI code into a cell canvas and then
// written as an SVG (backgrounds, half blocks, halftone dots and box lines are
// drawn as shapes so they look identical in every browser). Album covers use
// Moodwave's own generated artwork, so no third-party cover art is involved.

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/moodwave/moodwave/internal/playback"
	"github.com/moodwave/moodwave/internal/recommender"
	"github.com/moodwave/moodwave/internal/sources"
)

const (
	shotCW    = 9.0  // cell width in px
	shotCH    = 18.0 // cell height in px
	shotTitle = 30.0 // window title bar height
	shotPad   = 10.0
)

func shotHex(c [3]uint8) string {
	q := func(v uint8) uint8 { // light quantisation keeps files small
		n := (int(v) + 3) / 6 * 6
		if n > 255 {
			n = 255
		}
		return uint8(n)
	}
	return fmt.Sprintf("#%02x%02x%02x", q(c[0]), q(c[1]), q(c[2]))
}

func xmlEscape(s string) string {
	r := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;")
	return r.Replace(s)
}

// canvasSVG renders the canvas inside a terminal-window frame.
func canvasSVG(c *artCanvas, title string) []byte {
	var b bytes.Buffer
	W := float64(c.w)*shotCW + shotPad*2
	H := float64(c.h)*shotCH + shotTitle + shotPad
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %.0f %.0f" width="%.0f" height="%.0f">`, W, H, W, H)
	fmt.Fprintf(&b, `<rect width="%.0f" height="%.0f" rx="12" fill="#0b0c10"/>`, W, H)
	fmt.Fprintf(&b, `<rect x="0.5" y="0.5" width="%.0f" height="%.0f" rx="12" fill="none" stroke="#2a2d36"/>`, W-1, H-1)
	for i, col := range []string{"#ff5f57", "#febc2e", "#28c840"} {
		fmt.Fprintf(&b, `<circle cx="%.0f" cy="15" r="5.5" fill="%s"/>`, 22+float64(i)*18, col)
	}
	fmt.Fprintf(&b, `<text x="%.0f" y="19.5" fill="#8a8f9c" font-family="JetBrains Mono,Menlo,Consolas,monospace" font-size="12" text-anchor="middle">%s</text>`, W/2, xmlEscape(title))
	ox, oy := shotPad, shotTitle

	fmt.Fprintf(&b, `<g transform="translate(%.0f %.0f)">`, ox, oy)
	// Backgrounds (runs per row).
	for y := 0; y < c.h; y++ {
		x := 0
		for x < c.w {
			col := shotHex(c.cells[y*c.w+x].bg)
			x0 := x
			for x < c.w && shotHex(c.cells[y*c.w+x].bg) == col {
				x++
			}
			fmt.Fprintf(&b, `<rect x="%.1f" y="%.0f" width="%.1f" height="%.0f" fill="%s"/>`, float64(x0)*shotCW, float64(y)*shotCH, float64(x-x0)*shotCW+0.3, shotCH+0.3, col)
		}
	}
	// Half / full blocks (runs per row and kind).
	for y := 0; y < c.h; y++ {
		x := 0
		for x < c.w {
			cl := c.cells[y*c.w+x]
			if cl.ch != '▀' && cl.ch != '▄' && cl.ch != '█' {
				x++
				continue
			}
			kind, col := cl.ch, shotHex(cl.fg)
			x0 := x
			for x < c.w && c.cells[y*c.w+x].ch == kind && shotHex(c.cells[y*c.w+x].fg) == col {
				x++
			}
			yy, hh := float64(y)*shotCH, shotCH/2
			switch kind {
			case '▄':
				yy += shotCH / 2
			case '█':
				hh = shotCH
			}
			fmt.Fprintf(&b, `<rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" fill="%s"/>`, float64(x0)*shotCW, yy, float64(x-x0)*shotCW+0.3, hh+0.3, col)
		}
	}
	// Dots, braille and box lines as shapes; everything else as text runs.
	type run struct {
		xs    []string
		text  []rune
		fill  string
		bold  bool
		row   int
		lastX int
	}
	var runs []run
	cur := -1
	for y := 0; y < c.h; y++ {
		cur = -1
		for x := 0; x < c.w; x++ {
			cl := c.cells[y*c.w+x]
			cx, cy := (float64(x)+0.5)*shotCW, (float64(y)+0.5)*shotCH
			fg := shotHex(cl.fg)
			shape := true
			switch r := cl.ch; {
			case r == 0 || r == ' ' || r == '▀' || r == '▄' || r == '█':
			case r == '●':
				fmt.Fprintf(&b, `<circle cx="%.1f" cy="%.1f" r="3.4" fill="%s"/>`, cx, cy, fg)
			case r == '•':
				fmt.Fprintf(&b, `<circle cx="%.1f" cy="%.1f" r="2.3" fill="%s"/>`, cx, cy, fg)
			case r == '·':
				fmt.Fprintf(&b, `<circle cx="%.1f" cy="%.1f" r="1.2" fill="%s"/>`, cx, cy, fg)
			case r >= 0x2800 && r <= 0x28ff:
				bits := int(r - 0x2800)
				pos := [8][2]int{{0, 0}, {0, 1}, {0, 2}, {1, 0}, {1, 1}, {1, 2}, {0, 3}, {1, 3}}
				for i := 0; i < 8; i++ {
					if bits&(1<<i) != 0 {
						px := float64(x)*shotCW + 2.6 + float64(pos[i][0])*3.8
						py := float64(y)*shotCH + 2.6 + float64(pos[i][1])*4.2
						fmt.Fprintf(&b, `<circle cx="%.1f" cy="%.1f" r="1.25" fill="%s"/>`, px, py, fg)
					}
				}
			case r == '─' || r == '━':
				h := 1.2
				if r == '━' {
					h = 2.6
				}
				fmt.Fprintf(&b, `<rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" fill="%s"/>`, float64(x)*shotCW, cy-h/2, shotCW+0.3, h, fg)
			case r == '│':
				fmt.Fprintf(&b, `<rect x="%.1f" y="%.1f" width="1.2" height="%.1f" fill="%s"/>`, cx-0.6, float64(y)*shotCH, shotCH+0.3, fg)
			case r == '╭' || r == '╮' || r == '╰' || r == '╯':
				l, rr := float64(x)*shotCW, float64(x+1)*shotCW
				t, bt := float64(y)*shotCH, float64(y+1)*shotCH
				var d string
				switch r {
				case '╭':
					d = fmt.Sprintf("M%.1f %.1f Q%.1f %.1f %.1f %.1f L%.1f %.1f", rr, cy, cx, cy, cx, cy+4, cx, bt)
				case '╮':
					d = fmt.Sprintf("M%.1f %.1f Q%.1f %.1f %.1f %.1f L%.1f %.1f", l, cy, cx, cy, cx, cy+4, cx, bt)
				case '╰':
					d = fmt.Sprintf("M%.1f %.1f Q%.1f %.1f %.1f %.1f L%.1f %.1f", rr, cy, cx, cy, cx, cy-4, cx, t)
				default:
					d = fmt.Sprintf("M%.1f %.1f Q%.1f %.1f %.1f %.1f L%.1f %.1f", l, cy, cx, cy, cx, cy-4, cx, t)
				}
				fmt.Fprintf(&b, `<path d="%s" fill="none" stroke="%s" stroke-width="1.2"/>`, d, fg)
			default:
				shape = false
			}
			if shape {
				cur = -1
				continue
			}
			bold := cl.attr&attrBold != 0
			if cur >= 0 && runs[cur].fill == fg && runs[cur].bold == bold && runs[cur].row == y {
				runs[cur].xs = append(runs[cur].xs, fmt.Sprintf("%.1f", float64(x)*shotCW))
				runs[cur].text = append(runs[cur].text, cl.ch)
				continue
			}
			runs = append(runs, run{xs: []string{fmt.Sprintf("%.1f", float64(x)*shotCW)}, text: []rune{cl.ch}, fill: fg, bold: bold, row: y})
			cur = len(runs) - 1
		}
	}
	b.WriteString(`<g font-family="JetBrains Mono,Menlo,Consolas,DejaVu Sans Mono,monospace" font-size="14.5">`)
	for _, r := range runs {
		weight := ""
		if r.bold {
			weight = ` font-weight="700"`
		}
		fmt.Fprintf(&b, `<text x="%s" y="%.1f" fill="%s"%s>%s</text>`, strings.Join(r.xs, " "), float64(r.row)*shotCH+13.6, r.fill, weight, xmlEscape(string(r.text)))
	}
	b.WriteString(`</g></g></svg>`)
	return b.Bytes()
}

func shotModel(w, h int) Model {
	m := NewModel()
	m.Width, m.Height = w, h
	m.Frame = 420
	m.MoodLabel, m.MoodEmoji, m.MoodConfidence = "focused", "🎯", 0.86
	m.UpdateChecked = true
	return m
}

func withTrack(m Model) Model {
	tracks := []sources.Track{
		{ID: "shot1", Source: "youtube", Title: "Midnight Signals — Deep Focus Coding Mix", Artist: "Moodwave Radio", ThumbnailURL: "x"},
		{ID: "shot2", Source: "youtube", Title: "Low Tide — Ambient Study Session", Artist: "Harbor Lights"},
		{ID: "shot3", Source: "youtube", Title: "Neon Rain — Synthwave for Late Nights", Artist: "Grid Runner"},
		{ID: "shot4", Source: "youtube", Title: "Slow Mornings — Lofi Beats", Artist: "Paper Planes"},
		{ID: "shot5", Source: "youtube", Title: "Static Bloom — Minimal Piano", Artist: "Quiet Rooms"},
		{ID: "shot6", Source: "youtube", Title: "Orbit — Space Ambient", Artist: "Low Earth"},
	}
	var cands []recommender.Candidate
	for i := range tracks {
		cands = append(cands, recommender.Candidate{Track: &tracks[i]})
	}
	m.PQ.Replace(cands, 0)
	m.SearchCandidates = cands
	for _, c := range cands {
		m.SearchResults = append(m.SearchResults, c.DisplayName())
	}
	m.Personal.Add(cands[2])
	m.Personal.Add(cands[4])
	m.TrackTitle, m.TrackArtist = tracks[0].Title, tracks[0].Artist
	m.IsResolving = false
	m.IsPlaying = true
	m.Controller = nil
	m.Duration, m.Elapsed = 3*time.Minute+42*time.Second, 1*time.Minute+8*time.Second
	return m
}

func TestScreenshots(t *testing.T) {
	dir := os.Getenv("MOODWAVE_SCREENSHOTS")
	if dir == "" {
		t.Skip("set MOODWAVE_SCREENSHOTS=<dir> to write screenshots")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	defer ApplyTheme(AllThemes[0])
	const W, H = 112, 34

	type shot struct {
		file, title string
		theme       string
		prep        func(Model) Model
	}
	// hasTrack() needs a controller or a resolving track; screenshots use
	// IsResolving with IsPlaying so the player reads "PLAYING".
	playing := func(m Model) Model {
		m = withTrack(m)
		m.Controller = &playback.Controller{} // idle controller: "track loaded", no audio
		m.IsResolving = false
		return m
	}
	scene := func(slug string) func(Model) Model {
		return func(m Model) Model { m.Scene = slug; return m }
	}
	shots := []shot{
		{"home.svg", "moodwave — home", "Midnight", func(m Model) Model { m.MoodLabel = "focused"; return m }},
		{"player-photo.svg", "moodwave — now playing · album art", "Midnight", func(m Model) Model {
			m = playing(m)
			m.Scene = "off"
			return m
		}},
		{"player-scene-dots.svg", "moodwave — now playing · scene", "Midnight", func(m Model) Model {
			m = playing(m)
			return scene("campfire-under-stars")(m)
		}},
		{"player-crt.svg", "moodwave — style: CRT", "Midnight", func(m Model) Model {
			m = playing(m)
			m.Scene, m.Style = "off", "art-crt"
			return m
		}},
		{"player-braille.svg", "moodwave — style: Braille", "Tokyo Night", func(m Model) Model {
			m = playing(m)
			m.Scene, m.Style = "sea-torii-sunset", "art-braille"
			return m
		}},
		{"player-duotone.svg", "moodwave — style: Duotone", "Dracula", func(m Model) Model {
			m = playing(m)
			m.Scene, m.Style = "fuji-dawn-lake", "art-duotone"
			return m
		}},
		{"player-ascii.svg", "moodwave — style: ASCII", "Solarized", func(m Model) Model {
			m = playing(m)
			m.Scene, m.Style = "redwood-forest-light", "art-ascii"
			return m
		}},
		{"search-results.svg", "moodwave — search results", "Nord", func(m Model) Model {
			m = playing(m)
			m.Scene = "golden-gate-fog"
			m.CurrentView = ViewSearchResults
			m.SearchResultCursor = 1
			return m
		}},
		{"queue.svg", "moodwave — live queue", "Catppuccin", func(m Model) Model {
			m = playing(m)
			m.Scene = "aurora-cabin-snowfall"
			m.CurrentView = ViewPlaylist
			m.PlaylistCursor = 2
			return m
		}},
		{"themes.svg", "moodwave — themes", "Gruvbox", func(m Model) Model {
			m.Scene = "autumn-pagoda-maples"
			m.CurrentView = ViewThemeSelect
			for i, th := range AllThemes {
				if th.Name == "Gruvbox" {
					m.ThemeCursor = i
				}
			}
			return m
		}},
	}
	for _, s := range shots {
		for _, th := range AllThemes {
			if th.Name == s.theme {
				ApplyTheme(th)
			}
		}
		m := shotModel(W, H)
		if m.CurrentView == ViewHome {
			m.Frame = 420
		}
		m = s.prep(m)
		if m.CurrentView == ViewHome && s.file != "home.svg" {
			m.CurrentView = ViewPlaying
		}
		if s.file != "home.svg" && m.CurrentView == ViewHome {
			m.CurrentView = ViewPlaying
		}
		if strings.HasPrefix(s.file, "player") {
			m.CurrentView = ViewPlaying
		}
		// Generated cover for the album-art shots; scenes for the rest.
		if id, _, title, artist := m.currentArt(); id != "" {
			m.Art.Ensure(id, title, artist, 0)
		}
		if slug := m.activeScene(); slug != "" {
			sc, err := LoadScene(slug)
			if err != nil {
				t.Fatal(err)
			}
			m.Scenes.Store(SceneLoadedMsg{Slug: slug, Scene: sc})
		}
		// Let the scene's fade-in finish, as it would after a second of play.
		if m.activeScene() != "" {
			f := m.Frame
			m.Frame = f - 90
			_ = m.sceneArt()
			m.Frame = f
		}
		m.Hits.reset()
		c := newArtCanvas(W, H)
		switch m.CurrentView {
		case ViewPlaying:
			m.drawPlaying(c)
		default:
			m.drawBackdrop(c)
			switch m.CurrentView {
			case ViewSearchResults:
				m.drawSearchResults(c)
			case ViewPlaylist:
				m.drawQueue(c)
			case ViewThemeSelect:
				m.drawThemes(c)
			default:
				m.drawHome(c)
			}
		}
		data := canvasSVG(c, s.title)
		if err := os.WriteFile(filepath.Join(dir, s.file), data, 0o644); err != nil {
			t.Fatal(err)
		}
		t.Logf("%-24s %4d KB", s.file, len(data)/1024)
	}
}
