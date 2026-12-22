package tui

import (
	"fmt"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
	"github.com/moodwave/moodwave/internal/recommender"
	"github.com/moodwave/moodwave/internal/sources"
)

// layoutModel returns a model with a loaded (resolving) track so every
// screen, button and chip is drawn.
func layoutModel(w, h int) Model {
	m := NewModel()
	m.Width, m.Height = w, h
	m.Frame = 240
	m.MoodLabel, m.MoodEmoji, m.MoodConfidence = "debugging", "🐞", 0.8
	var cands []recommender.Candidate
	for i := 0; i < 12; i++ {
		cands = append(cands, recommender.Candidate{Track: &sources.Track{
			ID: "id" + string(rune('a'+i)), Source: "youtube",
			Title: "A fairly long track title that should be clipped ☰ ♪", Artist: "Artist",
			ThumbnailURL: "https://example.invalid/t.jpg",
		}})
	}
	m.PQ.Replace(cands, 0)
	m.SearchCandidates = cands
	for _, c := range cands {
		m.SearchResults = append(m.SearchResults, c.DisplayName())
	}
	m.Personal.Add(cands[2])
	m.TrackTitle, m.TrackArtist = cands[0].Track.Title, "Artist"
	m.IsResolving = true
	m.Duration, m.Elapsed = 200*time.Second, 30*time.Second
	m.RepeatMode = "one"
	return m
}

var allViews = []View{ViewHome, ViewPlaying, ViewSearchInput, ViewSearchResults, ViewPlaylist, ViewPersonalPlaylist, ViewThemeSelect, ViewScanning}

// TestEveryLineFillsTheTerminal checks that every rendered line is exactly
// the terminal width as measured by Bubble Tea's own renderer. A wider line
// gets its last cell cut off; a narrower one leaves a gap at the edge.
func TestEveryLineFillsTheTerminal(t *testing.T) {
	sizes := [][2]int{{200, 60}, {120, 36}, {80, 24}, {60, 18}, {40, 12}, {20, 6}}
	scenes := []string{"off", "auto", "campfire-under-stars"}
	for _, sz := range sizes {
		m := layoutModel(sz[0], sz[1])
		for _, scene := range scenes {
			m.Scene = scene
			if slug := m.activeScene(); slug != "" {
				sc, err := LoadScene(slug)
				if err != nil {
					t.Fatal(err)
				}
				m.Scenes.Store(SceneLoadedMsg{Slug: slug, Scene: sc})
			}
			for _, style := range append([]string{""}, ArtModeKeys()...) {
				m.Style = style
				for _, v := range allViews {
					if v != ViewPlaying && style != "" {
						continue
					}
					for _, imm := range []bool{false, true} {
						m.CurrentView, m.Immersive = v, imm
						lines := strings.Split(m.View(), "\n")
						if len(lines) != sz[1] {
							t.Fatalf("%dx%d view=%v scene=%s style=%s: %d lines", sz[0], sz[1], v, scene, style, len(lines))
						}
						for i, l := range lines {
							if w := ansi.StringWidth(l); w != sz[0] {
								t.Fatalf("%dx%d view=%v scene=%s style=%s imm=%v line %d: width %d", sz[0], sz[1], v, scene, style, imm, i, w)
							}
						}
					}
				}
			}
		}
	}
}

func TestThemeChangesPlayerColours(t *testing.T) {
	defer ApplyTheme(AllThemes[0])
	seen := map[rgb]bool{}
	for _, th := range AllThemes {
		ApplyTheme(th)
		m := layoutModel(120, 36)
		if got := m.accent(); got != tc(th.Highlight) {
			t.Errorf("%s: accent %v, want theme highlight %v", th.Name, got, tc(th.Highlight))
		}
		seen[colPanel] = true
	}
	if len(seen) < 2 {
		t.Errorf("panel colour does not follow the theme")
	}
}

func TestControlButtonsKeepLabels(t *testing.T) {
	for _, w := range []int{200, 120, 100, 80, 60} {
		m := layoutModel(w, 30)
		m.CurrentView = ViewPlaying
		m.Hits.reset()
		c := newArtCanvas(m.Width, m.Height)
		m.drawPlaying(c)
		for _, h := range m.Hits.list {
			if h.kind != "key" || h.r.y < c.h/2 {
				continue
			}
			var label []rune
			for x := h.r.x; x < h.r.x+h.r.w; x++ {
				if r := c.cells[h.r.y*c.w+x].ch; r != 0 {
					label = append(label, r)
				}
			}
			s := strings.TrimSpace(string(label))
			letters := 0
			for _, r := range s {
				if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') {
					letters++
				}
			}
			if letters < 3 {
				t.Errorf("w=%d: button %q (key %q) has no readable label", w, s, h.key)
			}
		}
	}
}

func TestMouseControls(t *testing.T) {
	m := layoutModel(140, 40)
	m.CurrentView = ViewPlaying
	_ = m.View()
	var seek, art *uiHit
	for i := range m.Hits.list {
		h := &m.Hits.list[i]
		if h.kind == "seek" {
			seek = h
		}
		if h.kind == "key" && h.key == "a" {
			art = h
		}
	}
	if seek == nil || art == nil {
		t.Fatalf("missing seek bar or album-art button")
	}
	// Wheel flips the visual.
	before := m.Scene
	nm, _ := m.Update(tea.MouseMsg{X: 5, Y: 5, Button: tea.MouseButtonWheelDown, Action: tea.MouseActionPress})
	m = nm.(Model)
	if m.Scene == before {
		t.Errorf("wheel did not change the visual")
	}
	// The album-art button returns to the cover.
	_ = m.View()
	for i := range m.Hits.list {
		if h := m.Hits.list[i]; h.kind == "key" && h.key == "a" {
			nm, _ = m.Update(tea.MouseMsg{X: h.r.x + 1, Y: h.r.y, Button: tea.MouseButtonLeft, Action: tea.MouseActionPress})
			m = nm.(Model)
			break
		}
	}
	if !m.albumArtShowing() {
		t.Errorf("album-art button did not show the cover (scene=%q)", m.Scene)
	}
	// M cycles the drawing style.
	nm, _ = m.handleKey(keyMsgFor("m"))
	m = nm.(Model)
	if m.Style == "" {
		t.Errorf("m did not change the style")
	}
	// Hover moves the menu cursor on the home screen.
	m.CurrentView = ViewHome
	_ = m.View()
	for i := range m.Hits.list {
		if h := m.Hits.list[i]; h.kind == "menu" && h.idx == 3 {
			nm, _ = m.Update(tea.MouseMsg{X: h.r.x + 2, Y: h.r.y, Action: tea.MouseActionMotion})
			m = nm.(Model)
		}
	}
	if m.MenuCursor != 3 {
		t.Errorf("hover did not move the menu cursor (got %d)", m.MenuCursor)
	}
}

func TestScenesDecodeAndLoop(t *testing.T) {
	slugs := SceneSlugs()
	if len(slugs) != 17 {
		t.Fatalf("expected 17 embedded scenes, got %d", len(slugs))
	}
	for _, slug := range slugs {
		sc, err := LoadScene(slug)
		if err != nil {
			t.Fatal(slug, err)
		}
		end := sc.Render(float64(sc.loopLen)/float64(sc.fps)-0.001, nil)
		start := sc.Render(0, nil)
		var diff int
		for i := range end.Pix {
			d := int(end.Pix[i]) - int(start.Pix[i])
			if d < 0 {
				d = -d
			}
			diff += d
		}
		if avg := float64(diff) / float64(len(end.Pix)); avg > 12 {
			t.Errorf("%s: visible jump at the loop seam (avg diff %.1f)", slug, avg)
		}
	}
}

func TestDoctorAppliesAutoFixesInOrder(t *testing.T) {
	var order []string
	fix := func(name string) func() (string, error) {
		return func() (string, error) { order = append(order, name); return "done " + name, nil }
	}
	checks := []DoctorCheck{
		{Label: "ok", Status: CheckPass},
		{Label: "ytdlp", Status: CheckWarn, CanFix: true, AutoFix: true, Fix: fix("ytdlp")},
		{Label: "manual", Status: CheckFail, CanFix: true, AutoFix: false, Fix: fix("manual")},
		{Label: "moodwave", Status: CheckWarn, CanFix: true, AutoFix: true, Fix: fix("moodwave")},
	}

	// Interactive model: fixes chain after the checks arrive.
	m := NewDoctorModel()
	m.AutoFix = true
	var model tea.Model = m
	model, cmd := model.Update(DoctorChecksCompleteMsg{Checks: append([]DoctorCheck(nil), checks...)})
	for cmd != nil {
		model, cmd = model.Update(cmd())
	}
	dm := model.(DoctorModel)
	if fmt.Sprint(order) != "[ytdlp moodwave]" {
		t.Fatalf("auto-fix order = %v", order)
	}
	if dm.Checks[1].Status != CheckFixed || dm.Checks[3].Status != CheckFixed {
		t.Errorf("auto-fixed checks not marked fixed: %+v", dm.Checks)
	}
	if dm.Checks[2].Status != CheckFail {
		t.Errorf("manual fix must not run automatically")
	}

	// Piped (non-TTY) doctor applies the same repairs.
	order = nil
	out := RunAutoFixes(append([]DoctorCheck(nil), checks...))
	if fmt.Sprint(order) != "[ytdlp moodwave]" || out[1].Detail != "done ytdlp" {
		t.Fatalf("RunAutoFixes order=%v detail=%q", order, out[1].Detail)
	}
}
