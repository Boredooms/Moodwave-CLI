package tui

import (
	"context"
	"fmt"
	"hash/fnv"
	"image"
	"image/color"
	"image/draw"
	_ "image/gif"  // register GIF decoder for album art
	_ "image/jpeg" // register JPEG decoder for album art
	_ "image/png"  // register PNG decoder for album art
	"io"
	"math"
	"net/http"
	"sync"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/moodwave/moodwave/internal/recommender"
)

// ─────────────────────────────────────────────────────────────────────────────
// Album art — fetch, cache and resample.
//
// The Now Playing canvas renders album art through a set of ASCII-Magic style
// renderers (see artstyles.go). This file owns the image side of that:
//
//   - fetching the cover/thumbnail for the current track (async, cached)
//   - generating a deterministic "generative cover" when there is no image
//     (radio stations, failed downloads, non-YouTube sources), so every
//     track always has something to draw
//   - resampling the source into whatever pixel grid a style asks for
//
// ArtState is shared by pointer between Model copies (Bubble Tea passes the
// model by value), and every method is nil-safe and mutex-guarded.
// ─────────────────────────────────────────────────────────────────────────────

// rgb is a linear-ish 0..255 float colour used by the art renderers.
type rgb struct{ r, g, b float32 }

// ArtState holds the current track's cover image plus resampled caches.
type ArtState struct {
	mu          sync.Mutex
	trackID     string // track the current source belongs to
	requestedID string // track a network fetch was already started for
	real        bool   // true when src is a downloaded cover, false when generated
	src         *image.RGBA
	startFrame  int // frame at which src was set; drives the reveal animation
	grids       map[[2]int][]rgb
	scratch     []float32 // reusable float buffer for dithering styles
}

// NewArtState creates an empty art state.
func NewArtState() *ArtState { return &ArtState{} }

// ArtLoadedMsg is delivered when a cover image finished downloading.
type ArtLoadedMsg struct {
	TrackID string
	Img     image.Image
	Err     error
}

// artIdentity extracts the stable id, thumbnail URL and labels used for art.
func artIdentity(c *recommender.Candidate) (id, thumb, title, artist string) {
	if c == nil {
		return "", "", "", ""
	}
	if c.Track != nil {
		id = c.Track.Source + ":" + c.Track.ID
		if c.Track.ID == "" {
			id = "title:" + c.Track.Title
		}
		return id, c.Track.ThumbnailURL, c.Track.Title, c.Track.Artist
	}
	if c.Station != nil {
		return "station:" + c.Station.ID + c.Station.Name, "", c.Station.Name, c.Station.Country
	}
	return "", "", c.DisplayName(), ""
}

// Ensure makes sure the state holds art for the given track, generating a
// placeholder cover immediately if the track changed. It is cheap when the
// track did not change.
func (a *ArtState) Ensure(id, title, artist string, frame int) {
	if a == nil {
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.src != nil && a.trackID == id {
		return
	}
	a.trackID = id
	a.startFrame = frame
	a.grids = nil
	// Already downloaded earlier (e.g. coming back from the menu)? Reuse it.
	if img := artCacheGet(id); img != nil {
		b := img.Bounds()
		rgba := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
		draw.Draw(rgba, rgba.Bounds(), img, b.Min, draw.Src)
		a.src, a.real = rgba, true
		return
	}
	a.real = false
	a.src = generateCover(title + "|" + artist + "|" + id)
}

// SetReal replaces the placeholder with a downloaded cover for the track.
// It is ignored when the track has since changed.
func (a *ArtState) SetReal(id string, img image.Image, frame int) bool {
	if a == nil || img == nil {
		return false
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.trackID != id {
		return false
	}
	b := img.Bounds()
	if b.Dx() < 2 || b.Dy() < 2 {
		return false
	}
	rgba := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	draw.Draw(rgba, rgba.Bounds(), img, b.Min, draw.Src)
	a.src = rgba
	a.real = true
	a.startFrame = frame
	a.grids = nil
	return true
}

// NeedsFetch reports whether a download should be started for id, and marks
// it as requested so each track is fetched at most once per play.
func (a *ArtState) NeedsFetch(id string) bool {
	if a == nil || id == "" {
		return false
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.requestedID == id {
		return false
	}
	a.requestedID = id
	return true
}

// HasRealArt reports whether a downloaded cover is currently shown.
func (a *ArtState) HasRealArt() bool {
	if a == nil {
		return false
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.real
}

// StartFrame returns the frame the current art appeared on.
func (a *ArtState) StartFrame() int {
	if a == nil {
		return 0
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.startFrame
}

// Pixels returns the cover resampled ("object-fit: cover") to a w×h grid of
// square pixels. Results are cached per size until the art changes.
func (a *ArtState) Pixels(w, h int) []rgb {
	if w < 1 {
		w = 1
	}
	if h < 1 {
		h = 1
	}
	if a == nil {
		return make([]rgb, w*h)
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.src == nil {
		return make([]rgb, w*h)
	}
	key := [2]int{w, h}
	if g, ok := a.grids[key]; ok {
		return g
	}
	if a.grids == nil || len(a.grids) > 8 {
		a.grids = make(map[[2]int][]rgb)
	}
	g := resampleCover(a.src, w, h)
	a.grids[key] = g
	return g
}

// Scratch returns a reusable float32 buffer of at least n elements.
func (a *ArtState) Scratch(n int) []float32 {
	if a == nil {
		return make([]float32, n)
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if cap(a.scratch) < n {
		a.scratch = make([]float32, n)
	}
	return a.scratch[:n]
}

// resampleCover area-averages src into a w×h grid, centre-cropping the source
// so the grid is completely filled (like CSS object-fit: cover).
func resampleCover(src *image.RGBA, w, h int) []rgb {
	sb := src.Bounds()
	sw, sh := float64(sb.Dx()), float64(sb.Dy())
	cx0, cy0, cw, ch := 0.0, 0.0, sw, sh
	if sw/sh > float64(w)/float64(h) {
		cw = sh * float64(w) / float64(h)
		cx0 = (sw - cw) / 2
	} else {
		ch = sw * float64(h) / float64(w)
		cy0 = (sh - ch) / 2
	}

	out := make([]rgb, w*h)
	for y := 0; y < h; y++ {
		y0 := cy0 + float64(y)*ch/float64(h)
		y1 := cy0 + float64(y+1)*ch/float64(h)
		for x := 0; x < w; x++ {
			x0 := cx0 + float64(x)*cw/float64(w)
			x1 := cx0 + float64(x+1)*cw/float64(w)
			// Upscaling: bilinear, so a small thumbnail is smooth instead of blocky.
			if x1-x0 < 1 && y1-y0 < 1 {
				out[y*w+x] = bilinearAt(src, (x0+x1)/2-0.5, (y0+y1)/2-0.5)
				continue
			}
			// Up to 4×4 evenly spaced taps per destination pixel.
			nx := int(math.Min(4, math.Max(1, math.Ceil(x1-x0))))
			ny := int(math.Min(4, math.Max(1, math.Ceil(y1-y0))))
			var sr, sg, sb2 float32
			for j := 0; j < ny; j++ {
				sy := int(y0 + (float64(j)+0.5)*(y1-y0)/float64(ny))
				for i := 0; i < nx; i++ {
					sx := int(x0 + (float64(i)+0.5)*(x1-x0)/float64(nx))
					c := src.RGBAAt(sb.Min.X+clampInt(sx, 0, sb.Dx()-1), sb.Min.Y+clampInt(sy, 0, sb.Dy()-1))
					sr += float32(c.R)
					sg += float32(c.G)
					sb2 += float32(c.B)
				}
			}
			n := float32(nx * ny)
			out[y*w+x] = rgb{sr / n, sg / n, sb2 / n}
		}
	}
	return out
}

// bilinearAt samples src at fractional pixel coordinates (relative to its
// bounds' origin) with edge clamping.
func bilinearAt(src *image.RGBA, fx, fy float64) rgb {
	b := src.Bounds()
	x0, y0 := int(math.Floor(fx)), int(math.Floor(fy))
	tx, ty := float32(fx-float64(x0)), float32(fy-float64(y0))
	get := func(x, y int) rgb {
		c := src.RGBAAt(b.Min.X+clampInt(x, 0, b.Dx()-1), b.Min.Y+clampInt(y, 0, b.Dy()-1))
		return rgb{float32(c.R), float32(c.G), float32(c.B)}
	}
	top := mixRGB(get(x0, y0), get(x0+1, y0), tx)
	bot := mixRGB(get(x0, y0+1), get(x0+1, y0+1), tx)
	return mixRGB(top, bot, ty)
}

func clampInt(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// ─────────────────────────────────────────────────────────────────────────────
// Download
// ─────────────────────────────────────────────────────────────────────────────

const (
	artMaxBytes     = 4 << 20
	artFetchTimeout = 8 * time.Second
	artCacheMax     = 12
)

var artHTTP = &http.Client{Timeout: artFetchTimeout}

var artImageCache = struct {
	sync.Mutex
	m     map[string]image.Image
	order []string
}{m: map[string]image.Image{}}

func artCacheGet(id string) image.Image {
	artImageCache.Lock()
	defer artImageCache.Unlock()
	return artImageCache.m[id]
}

func artCachePut(id string, img image.Image) {
	artImageCache.Lock()
	defer artImageCache.Unlock()
	if _, ok := artImageCache.m[id]; !ok {
		artImageCache.order = append(artImageCache.order, id)
		if len(artImageCache.order) > artCacheMax {
			delete(artImageCache.m, artImageCache.order[0])
			artImageCache.order = artImageCache.order[1:]
		}
	}
	artImageCache.m[id] = img
}

// FetchArtCmd downloads the cover for a track in the background. A failed
// download is reported with Err set and simply leaves the generated cover in
// place; it never interrupts playback.
func FetchArtCmd(id, url string) tea.Cmd {
	return func() tea.Msg {
		if img := artCacheGet(id); img != nil {
			return ArtLoadedMsg{TrackID: id, Img: img}
		}
		if url == "" {
			return ArtLoadedMsg{TrackID: id, Err: fmt.Errorf("no thumbnail")}
		}
		ctx, cancel := context.WithTimeout(context.Background(), artFetchTimeout)
		defer cancel()
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
		if err != nil {
			return ArtLoadedMsg{TrackID: id, Err: err}
		}
		req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/115.0.0.0 Safari/537.36")
		resp, err := artHTTP.Do(req)
		if err != nil {
			return ArtLoadedMsg{TrackID: id, Err: err}
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			return ArtLoadedMsg{TrackID: id, Err: fmt.Errorf("thumbnail status %d", resp.StatusCode)}
		}
		img, _, err := image.Decode(io.LimitReader(resp.Body, artMaxBytes))
		if err != nil {
			return ArtLoadedMsg{TrackID: id, Err: err}
		}
		artCachePut(id, img)
		return ArtLoadedMsg{TrackID: id, Img: img}
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// Generative cover — deterministic fallback artwork
// ─────────────────────────────────────────────────────────────────────────────

type xorshift uint64

func (x *xorshift) next() uint64 {
	v := uint64(*x)
	v ^= v << 13
	v ^= v >> 7
	v ^= v << 17
	*x = xorshift(v)
	return v
}

func (x *xorshift) float() float64 { return float64(x.next()%100000) / 100000.0 }

func rgbFromHSL(h, s, l float64) rgb {
	r, g, b := hslToRGB(math.Mod(h+1, 1), s, l)
	return rgb{float32(r), float32(g), float32(b)}
}

// generateCover builds a 192×108 abstract cover from a seed string: a diagonal
// gradient, soft colour blobs and a vinyl record. The same track always gets
// the same artwork.
func generateCover(seed string) *image.RGBA {
	const w, h = 192, 108
	hs := fnv.New64a()
	_, _ = hs.Write([]byte(seed))
	rng := xorshift(hs.Sum64() | 1)
	for i := 0; i < 4; i++ {
		rng.next()
	}

	hue := rng.float()
	c1 := rgbFromHSL(hue, 0.65, 0.22)
	c2 := rgbFromHSL(hue+0.12+rng.float()*0.2, 0.7, 0.45)

	type blob struct {
		x, y, r float64
		c       rgb
	}
	blobs := make([]blob, 5)
	for i := range blobs {
		blobs[i] = blob{
			x: rng.float() * w,
			y: rng.float() * h,
			r: 18 + rng.float()*34,
			c: rgbFromHSL(hue+rng.float()*0.55, 0.75, 0.35+rng.float()*0.3),
		}
	}
	vx, vy := w*(0.3+rng.float()*0.4), h*0.5
	vr := h * 0.42
	label := rgbFromHSL(hue+0.5, 0.8, 0.5)

	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			t := float32(float64(x)/w*0.55 + float64(y)/h*0.45)
			p := rgb{c1.r + (c2.r-c1.r)*t, c1.g + (c2.g-c1.g)*t, c1.b + (c2.b-c1.b)*t}
			for _, b := range blobs {
				d := math.Hypot(float64(x)-b.x, float64(y)-b.y) / b.r
				if d < 1 {
					a := float32((1 - d) * (1 - d) * 0.8)
					p = rgb{p.r + (b.c.r-p.r)*a, p.g + (b.c.g-p.g)*a, p.b + (b.c.b-p.b)*a}
				}
			}
			d := math.Hypot(float64(x)-vx, float64(y)-vy)
			if d < vr {
				groove := float32(0.55 + 0.12*math.Sin(d*2.6))
				p = rgb{p.r * groove * 0.55, p.g * groove * 0.55, p.b * groove * 0.55}
				if d < vr*0.34 {
					p = label
				}
				if d < vr*0.05 {
					p = rgb{12, 12, 14}
				}
			}
			// vignette
			dx, dy := float64(x)/w-0.5, float64(y)/h-0.5
			v := float32(1 - 0.5*(dx*dx+dy*dy)*2)
			img.SetRGBA(x, y, color.RGBA{clamp8(p.r * v), clamp8(p.g * v), clamp8(p.b * v), 255})
		}
	}
	return img
}

func clamp8(v float32) uint8 {
	if v < 0 {
		return 0
	}
	if v > 255 {
		return 255
	}
	return uint8(v)
}
