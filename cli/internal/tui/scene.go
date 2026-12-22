package tui

import (
	"bytes"
	"compress/gzip"
	"embed"
	"encoding/binary"
	"fmt"
	"image"
	"image/color"
	"io"
	"math"
	"sort"
	"strings"
	"sync"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

// ─────────────────────────────────────────────────────────────────────────────
// Animated scenes.
//
// The scenes under scenes/*.mws are frames pre-rendered from the MIT-licensed
// "ascii-magic-art" package (see scenes/NOTICE.md and scripts/scenes/export.mjs).
// Each file holds a 16 second loop of colour + coverage cells. At runtime a
// scene is turned into an image every tick and drawn through the same art
// styles as album covers (halftone dots by default), so it scales to any
// terminal size.
// ─────────────────────────────────────────────────────────────────────────────

//go:embed scenes/*.mws
var sceneFS embed.FS

// sceneFade is how many stored frames at the end of the loop are cross-faded
// into the start so the seam is not visible.
const sceneFade = 10

// Scene is one decoded animation.
type Scene struct {
	Slug       string
	cols, rows int
	fps        int
	frames     int
	pal        []rgb
	keys       []byte // frames × cols×rows palette indexes
	lvls       []byte // frames × cols×rows coverage 0..8
	loopLen    int
}

// SceneSlugs returns every embedded scene, sorted.
func SceneSlugs() []string {
	entries, err := sceneFS.ReadDir("scenes")
	if err != nil {
		return nil
	}
	var out []string
	for _, e := range entries {
		if n := e.Name(); strings.HasSuffix(n, ".mws") {
			out = append(out, strings.TrimSuffix(n, ".mws"))
		}
	}
	sort.Strings(out)
	return out
}

// SceneTitle turns "fuji-dawn-lake" into "Fuji Dawn Lake".
func SceneTitle(slug string) string {
	parts := strings.Split(slug, "-")
	for i, p := range parts {
		if p != "" {
			parts[i] = strings.ToUpper(p[:1]) + p[1:]
		}
	}
	return strings.Join(parts, " ")
}

// sceneForMood picks the scene that suits a detected mood.
func sceneForMood(mood string) string {
	switch mood {
	case "calm":
		return "aurora-cabin-snowfall"
	case "intense":
		return "slot-canyon-light"
	case "chaotic":
		return "rainforest-falls-mist"
	case "experimental":
		return "floating-islands"
	case "minimal":
		return "ganges-dawn"
	case "polished":
		return "sea-torii-sunset"
	case "late-night":
		return "moonlit-mausoleum"
	case "sprint":
		return "red-rock-outback-dusk"
	case "debugging":
		return "campfire-under-stars"
	}
	return "fuji-dawn-lake" // focused, or no mood yet
}

// LoadScene decodes an embedded scene.
func LoadScene(slug string) (*Scene, error) {
	data, err := sceneFS.ReadFile("scenes/" + slug + ".mws")
	if err != nil {
		return nil, fmt.Errorf("scene %q: %w", slug, err)
	}
	if len(data) < 14 || string(data[:4]) != "MWS1" {
		return nil, fmt.Errorf("scene %q: bad header", slug)
	}
	s := &Scene{Slug: slug}
	s.cols = int(binary.BigEndian.Uint16(data[4:]))
	s.rows = int(binary.BigEndian.Uint16(data[6:]))
	s.fps = int(data[8])
	s.frames = int(binary.BigEndian.Uint16(data[9:]))
	pl := int(data[11])
	off := 12
	if len(data) < off+pl*3 || s.cols < 1 || s.rows < 1 || s.frames <= sceneFade || s.fps < 1 {
		return nil, fmt.Errorf("scene %q: corrupt", slug)
	}
	for i := 0; i < pl; i++ {
		s.pal = append(s.pal, rgb{float32(data[off]), float32(data[off+1]), float32(data[off+2])})
		off += 3
	}
	s.pal = append(s.pal, rgb{230, 230, 230}) // default ink
	zr, err := gzip.NewReader(bytes.NewReader(data[off:]))
	if err != nil {
		return nil, err
	}
	raw, err := io.ReadAll(zr)
	if err != nil {
		return nil, err
	}
	planes := s.cols * s.rows
	if len(raw) != s.frames*planes*2 {
		return nil, fmt.Errorf("scene %q: size mismatch", slug)
	}
	s.keys = make([]byte, s.frames*planes)
	s.lvls = make([]byte, s.frames*planes)
	for f := 0; f < s.frames; f++ {
		base := f * planes * 2
		kd, ld := raw[base:base+planes], raw[base+planes:base+2*planes]
		k, l := s.keys[f*planes:(f+1)*planes], s.lvls[f*planes:(f+1)*planes]
		if f == 0 {
			copy(k, kd)
			copy(l, ld)
			continue
		}
		pk, pl := s.keys[(f-1)*planes:f*planes], s.lvls[(f-1)*planes:f*planes]
		for i := 0; i < planes; i++ {
			k[i] = pk[i] ^ kd[i]
			l[i] = pl[i] ^ ld[i]
		}
	}
	s.loopLen = s.frames - sceneFade
	return s, nil
}

// cellColor is the colour of one cell of stored frame f.
func (s *Scene) cellColor(f, i int) rgb {
	planes := s.cols * s.rows
	lv := s.lvls[f*planes+i]
	if lv == 0 {
		return rgb{}
	}
	k := int(s.keys[f*planes+i])
	if k >= len(s.pal) {
		k = len(s.pal) - 1
	}
	// The palette already carries the picture's brightness; coverage only
	// modulates it, so a solid cell is full colour and the faintest is 55%.
	return s.pal[k].scale(0.4 + 0.6*float32(lv)/8)
}

// loopCell is the colour of cell i at loop position k (0..loopLen), with the
// start of the loop cross-faded from the stored tail so the wrap is seamless.
func (s *Scene) loopCell(k, i int) rgb {
	if k >= s.loopLen {
		k = s.loopLen // equals tail frame 0 == blended frame 0
	}
	if k < sceneFade {
		a := float32(k) / sceneFade
		return mixRGB(s.cellColor(s.loopLen+k, i), s.cellColor(k, i), a)
	}
	return s.cellColor(k, i)
}

// Render draws the scene at time t (seconds) into img (resized if needed).
func (s *Scene) Render(t float64, img *image.RGBA) *image.RGBA {
	if img == nil || img.Bounds().Dx() != s.cols || img.Bounds().Dy() != s.rows {
		img = image.NewRGBA(image.Rect(0, 0, s.cols, s.rows))
	}
	pos := math.Mod(t*float64(s.fps), float64(s.loopLen))
	if pos < 0 {
		pos += float64(s.loopLen)
	}
	k0 := int(pos)
	frac := float32(pos - float64(k0))
	k1 := k0 + 1
	if k1 >= s.loopLen {
		k1 = 0
	}
	for i := 0; i < s.cols*s.rows; i++ {
		c := mixRGB(s.loopCell(k0, i), s.loopCell(k1, i), frac)
		o := i * 4
		img.Pix[o], img.Pix[o+1], img.Pix[o+2], img.Pix[o+3] = clamp8(c.r), clamp8(c.g), clamp8(c.b), 255
	}
	return img
}

// ─────────────────────────────────────────────────────────────────────────────
// Scene state shared between Model copies
// ─────────────────────────────────────────────────────────────────────────────

// SceneState caches decoded scenes (at most two) and owns the art state the
// current scene is drawn from.
type SceneState struct {
	mu      sync.Mutex
	scenes  map[string]*Scene
	loading map[string]bool
	failed  map[string]bool
	img     *image.RGBA
	Art     *ArtState // the current scene frame, resampled by the art styles
	artSlug string
}

// NewSceneState creates an empty cache.
func NewSceneState() *SceneState {
	return &SceneState{
		scenes:  map[string]*Scene{},
		loading: map[string]bool{},
		failed:  map[string]bool{},
		Art:     NewArtState(),
	}
}

// SceneLoadedMsg reports a finished scene decode.
type SceneLoadedMsg struct {
	Slug  string
	Scene *Scene
	Err   error
}

// LoadSceneCmd decodes a scene off the UI goroutine.
func LoadSceneCmd(slug string) tea.Cmd {
	return func() tea.Msg {
		s, err := LoadScene(slug)
		return SceneLoadedMsg{Slug: slug, Scene: s, Err: err}
	}
}

// Need returns a load command when slug is not loaded or loading yet.
func (st *SceneState) Need(slug string) tea.Cmd {
	if st == nil || slug == "" {
		return nil
	}
	st.mu.Lock()
	defer st.mu.Unlock()
	if st.scenes[slug] != nil || st.loading[slug] || st.failed[slug] {
		return nil
	}
	st.loading[slug] = true
	return LoadSceneCmd(slug)
}

// Store records a decode result, keeping at most two scenes in memory.
func (st *SceneState) Store(msg SceneLoadedMsg) {
	if st == nil {
		return
	}
	st.mu.Lock()
	defer st.mu.Unlock()
	delete(st.loading, msg.Slug)
	if msg.Err != nil || msg.Scene == nil {
		st.failed[msg.Slug] = true
		return
	}
	if len(st.scenes) >= 2 {
		for k := range st.scenes {
			delete(st.scenes, k)
			break
		}
	}
	st.scenes[msg.Slug] = msg.Scene
}

// Ready reports whether slug is decoded.
func (st *SceneState) Ready(slug string) bool {
	if st == nil {
		return false
	}
	st.mu.Lock()
	defer st.mu.Unlock()
	return st.scenes[slug] != nil
}

// Frame renders the scene at time t into the shared art state and returns it,
// or nil when the scene is not loaded yet.
func (st *SceneState) Frame(slug string, t float64, frame int) *ArtState {
	if st == nil {
		return nil
	}
	st.mu.Lock()
	sc := st.scenes[slug]
	if sc == nil {
		st.mu.Unlock()
		return nil
	}
	st.img = sc.Render(t, st.img)
	img := st.img
	changed := st.artSlug != slug
	st.artSlug = slug
	st.mu.Unlock()
	st.Art.SetFrame(slug, img, frame, changed)
	return st.Art
}

// SetFrame replaces the source image of the state with the next animation
// frame. startFrame (the dissolve-in clock) only restarts when the scene
// itself changed.
func (a *ArtState) SetFrame(id string, img *image.RGBA, frame int, restart bool) {
	if a == nil || img == nil {
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	a.trackID = id
	a.real = true
	a.src = img
	a.grids = nil
	if restart {
		a.startFrame = frame
	}
}

var _ = color.RGBA{}

// ─────────────────────────────────────────────────────────────────────────────
// Model helpers
// ─────────────────────────────────────────────────────────────────────────────

// activeScene returns the slug of the scene to draw behind the UI, or "" when
// the album art (or generated cover) should be shown instead.
func (m Model) activeScene() string {
	switch m.Scene {
	case "off":
		if !m.hasTrack() {
			// No album art to show without a track: use the mood scene.
			return sceneForMood(m.MoodLabel)
		}
		return ""
	case "auto":
		return sceneForMood(m.MoodLabel)
	case "":
		// A track with a real cover keeps its album art; everything else
		// (home screen, radio stations, tracks without a thumbnail) gets the
		// mood's scene.
		if m.hasTrack() {
			if _, thumb, _, _ := m.currentArt(); thumb != "" {
				return ""
			}
		}
		return sceneForMood(m.MoodLabel)
	}
	return m.Scene
}

// sceneArt returns the art state holding the current frame of the active
// scene, or nil when there is none (or it is still loading).
func (m Model) sceneArt() *ArtState {
	slug := m.activeScene()
	if slug == "" {
		return nil
	}
	return m.Scenes.Frame(slug, float64(m.Frame)*0.042, m.Frame)
}

// cycleScene steps album art -> mood scene -> each scene -> album art.
func (m *Model) cycleScene() { m.cycleSceneBy(1) }

// cycleSceneBy moves through the visuals by dir (+1 / -1), wrapping around.
func (m *Model) cycleSceneBy(dir int) {
	order := append([]string{"auto"}, SceneSlugs()...)
	if m.hasTrack() {
		order = append([]string{"off"}, order...) // album art only exists with a track
	}
	cur := m.Scene
	if cur == "" {
		if m.activeScene() != "" {
			cur = "auto"
		} else {
			cur = "off"
		}
	}
	if cur == "off" && !m.hasTrack() {
		cur = "auto"
	}
	idx := 0
	for i, s := range order {
		if s == cur {
			idx = i
			break
		}
	}
	next := order[((idx+dir)%len(order)+len(order))%len(order)]
	m.Scene = next
	switch next {
	case "off":
		m.StatusMsg = "Visual: album art"
	case "auto":
		m.StatusMsg = "Visual: " + SceneTitle(sceneForMood(m.MoodLabel)) + " (matches your mood)"
	default:
		m.StatusMsg = "Visual: " + SceneTitle(next)
	}
}

// seekTo restarts the current track at target. It reuses the already
// resolved stream link, so it is quick; the player skips ahead inside the
// stream. Live streams (unknown duration) cannot be seeked.
func (m *Model) seekTo(target time.Duration) tea.Cmd {
	cur := m.PQ.Current()
	if cur == nil || m.Controller == nil || m.Duration <= 0 || m.IsResolving {
		return nil
	}
	if target < 0 {
		target = 0
	}
	if limit := m.Duration - 2*time.Second; target > limit {
		target = limit
	}
	m.Controller.Stop()
	m.Controller = nil // its end signal is now stale and will be ignored
	m.IsPlaying = false
	m.IsResolving = true
	m.Elapsed = target
	m.PlayStarted = time.Time{}
	m.StatusMsg = "Seeking to " + formatDuration(target)
	return ResolveAndPlayAtCmd(cur, m.Backend, target)
}

// seekBy moves the playhead by delta.
func (m *Model) seekBy(delta time.Duration) tea.Cmd {
	return m.seekTo(m.Elapsed + delta)
}

// showAlbumArt switches the backdrop back to the current song's album art.
func (m *Model) showAlbumArt() {
	if !m.hasTrack() {
		m.StatusMsg = "No song loaded yet — play something to see its album art"
		return
	}
	m.Scene = "off"
	m.StatusMsg = "Visual: album art"
}

// albumArtShowing reports whether the song's album art (not a scene) is drawn.
func (m Model) albumArtShowing() bool { return m.hasTrack() && m.activeScene() == "" }

// ─────────────────────────────────────────────────────────────────────────────
// Drawing style (Photo, Dots, Braille, CRT, ...)
// ─────────────────────────────────────────────────────────────────────────────

// activeStyle is the art style the visual is drawn in. "Auto" picks the best
// one for what is showing: the clean Photo look for an album cover and
// halftone Dots for the animated scenes.
func (m Model) activeStyle() string {
	if m.Style != "" && IsArtMode(m.Style) {
		return m.Style
	}
	if m.activeScene() != "" {
		return "art-halftone"
	}
	return "art-photo"
}

// styleLabel is the name shown on the style button.
func (m Model) styleLabel() string {
	l := ArtModeLabel(m.activeStyle())
	if m.Style == "" {
		return "Auto · " + l
	}
	return l
}

// cycleStyleBy steps Auto -> each style -> Auto, by dir (+1 / -1).
func (m *Model) cycleStyleBy(dir int) {
	order := append([]string{""}, ArtModeKeys()...)
	idx := 0
	for i, s := range order {
		if s == m.Style {
			idx = i
			break
		}
	}
	m.Style = order[((idx+dir)%len(order)+len(order))%len(order)]
	m.StatusMsg = "Style: " + m.styleLabel()
}

// themePalette gives the art styles that tint (Duotone) the active theme's
// colours, so changing the theme restyles the picture too.
func themePalette() []string {
	return []string{string(ColorAccent), string(ColorHighlight), string(ColorWarm), string(ColorSuccess)}
}
