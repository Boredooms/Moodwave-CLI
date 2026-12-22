package tui

import (
	"math"
	"strconv"
	"strings"
	"sync"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
)

// ─────────────────────────────────────────────────────────────────────────────
// Art styles — twelve ASCII-Magic style renderers for the Now Playing canvas.
//
// Every style paints the current album art (see art.go) onto an artCanvas
// that covers the entire free canvas edge to edge, and every style animates:
// a dissolve-in when a track starts, a travelling highlight, and a
// style-specific motion (rotating halftone screen, undulating voxel relief,
// CRT roll bar, matrix rain, ...).
//
// Cells are written as raw 24-bit ANSI with run coalescing instead of one
// lipgloss Render per cell, because these canvases redraw ~24 times a second
// across the whole terminal.
// ─────────────────────────────────────────────────────────────────────────────

// artStyle is one selectable art renderer.
type artStyle struct {
	Key   string // VisualMode value, e.g. "art-lego"
	Label string // shown in the header
	draw  func(c *artCanvas, art *ArtState, fx *artFX)
}

var artStyles = []artStyle{
	// The styles the player can draw its visual in (key M cycles them).
	{"art-photo", "Photo", drawArtPhoto},
	{"art-halftone", "Dots", drawArtHalftone},
	{"art-braille", "Braille", drawArtBraille},
	{"art-crt", "CRT", drawArtCRT},
	{"art-ascii", "ASCII", drawArtASCII},
	{"art-duotone", "Duotone", drawArtDuotone},
}

// ArtModeKeys returns the VisualMode keys of all art styles, in cycle order.
func ArtModeKeys() []string {
	keys := make([]string, len(artStyles))
	for i, s := range artStyles {
		keys[i] = s.Key
	}
	return keys
}

// IsArtMode reports whether mode is one of the art styles.
func IsArtMode(mode string) bool { return findArtStyle(mode) != nil }

// ArtModeLabel returns the display label for an art mode ("" if not art).
func ArtModeLabel(mode string) string {
	if s := findArtStyle(mode); s != nil {
		return s.Label
	}
	return ""
}

func findArtStyle(mode string) *artStyle {
	for i := range artStyles {
		if artStyles[i].Key == mode {
			return &artStyles[i]
		}
	}
	return nil
}

// PaintArt draws the album art in the given style over the whole canvas.
// It returns false (leaving the canvas untouched) when mode is not an art
// style.
func PaintArt(c *artCanvas, mode string, art *ArtState, frame int, palette []string) bool {
	style := findArtStyle(mode)
	if style == nil {
		return false
	}
	fx := &artFX{
		frame: frame,
		t:     float64(frame) * 0.042,
		cols:  c.w,
		rows:  c.h,
	}
	fx.reveal = clamp01f(float32(frame-art.StartFrame()) / 30)
	for _, h := range palette {
		fx.palette = append(fx.palette, parseHexColor(h))
	}
	if len(fx.palette) < 3 {
		fx.palette = []rgb{{20, 30, 60}, {0, 212, 170}, {250, 250, 250}}
	}
	style.draw(c, art, fx)
	return true
}

// ─────────────────────────────────────────────────────────────────────────────
// Colour + math helpers
// ─────────────────────────────────────────────────────────────────────────────

func (a rgb) scale(k float32) rgb { return rgb{a.r * k, a.g * k, a.b * k} }
func (a rgb) lum() float32        { return (0.299*a.r + 0.587*a.g + 0.114*a.b) / 255 }

func mixRGB(a, b rgb, t float32) rgb {
	return rgb{a.r + (b.r-a.r)*t, a.g + (b.g-a.g)*t, a.b + (b.b-a.b)*t}
}

func clamp01f(v float32) float32 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

func max3(a, b, c float32) float32 {
	return float32(math.Max(float64(a), math.Max(float64(b), float64(c))))
}

// vivid scales p so its brightest channel is at least minB (0..1) of full
// scale, keeping hue. Pixels that are already bright are left alone.
func vivid(p rgb, minB float32) rgb {
	m := max3(p.r, p.g, p.b)
	if m < 8 {
		g := minB * 255 * 0.6
		return rgb{g, g, g}
	}
	k := minB * 255 / m
	if k < 1 {
		k = 1
	}
	if k > 4 {
		k = 4
	}
	return p.scale(k)
}

func hash2(x, y, s int) float32 {
	h := uint32(x)*374761393 + uint32(y)*668265263 + uint32(s)*2147483647
	h = (h ^ (h >> 13)) * 1274126177
	h ^= h >> 16
	return float32(h&0xffff) / 65535
}

func ceilDiv(a, b int) int { return (a + b - 1) / b }

func parseHexColor(s string) rgb {
	s = strings.TrimPrefix(strings.TrimSpace(s), "#")
	if len(s) == 3 {
		s = string([]byte{s[0], s[0], s[1], s[1], s[2], s[2]})
	}
	if len(s) != 6 {
		return rgb{200, 200, 200}
	}
	v, err := strconv.ParseUint(s, 16, 32)
	if err != nil {
		return rgb{200, 200, 200}
	}
	return rgb{float32(v >> 16 & 0xff), float32(v >> 8 & 0xff), float32(v & 0xff)}
}

// ─────────────────────────────────────────────────────────────────────────────
// Per-frame effect state
// ─────────────────────────────────────────────────────────────────────────────

type artFX struct {
	frame      int
	t          float64 // seconds-ish animation clock
	cols, rows int
	reveal     float32 // 0..1 progress of the track-start dissolve
	palette    []rgb
}

// shown implements the track-start dissolve: cells appear in a hashed order.
func (fx *artFX) shown(x, y int) bool {
	return fx.reveal >= 1 || hash2(x, y, 7) < fx.reveal
}

// shine is a diagonal highlight band that sweeps across the canvas.
func (fx *artFX) shine(x, y float64) float32 {
	span := float64(fx.cols) + float64(fx.rows)*1.6 + 80
	pos := math.Mod(fx.t*26, span) - 40
	d := (x + y*1.6) - pos
	return float32(math.Exp(-d * d / 220))
}

// pulse is a gentle global brightness breathing factor.
func (fx *artFX) pulse() float32 { return 1 + 0.05*float32(math.Sin(fx.t*3)) }

// ─────────────────────────────────────────────────────────────────────────────
// Canvas
// ─────────────────────────────────────────────────────────────────────────────

// Cell attribute bits.
const (
	attrBold  uint8 = 1 << iota // bold text
	attrPanel                   // blank cell inside a UI panel (never turned into a luminance glyph)
)

type artCell struct {
	ch     rune // 0 marks the right half of a double-width rune
	attr   uint8
	fg, bg [3]uint8
}

type artCanvas struct {
	w, h  int
	cells []artCell
}

var artDark = [3]uint8{8, 9, 13}

func newArtCanvas(w, h int) *artCanvas {
	c := &artCanvas{w: w, h: h, cells: make([]artCell, w*h)}
	for i := range c.cells {
		c.cells[i] = artCell{ch: ' ', fg: artDark, bg: artDark}
	}
	return c
}

func to8(p rgb) [3]uint8 { return [3]uint8{clamp8(p.r), clamp8(p.g), clamp8(p.b)} }

// put writes one cell; out-of-range coordinates are ignored.
func (c *artCanvas) put(x, y int, ch rune, fg, bg rgb) {
	if x < 0 || y < 0 || x >= c.w || y >= c.h {
		return
	}
	c.cells[y*c.w+x] = artCell{ch: ch, fg: to8(fg), bg: to8(bg)}
}

type artColorMode int

const (
	artTrueColor artColorMode = iota
	art256Color
	artNoColor
)

var (
	artModeOnce  sync.Once
	artModeValue artColorMode
)

func artColor() artColorMode {
	artModeOnce.Do(func() {
		switch lipgloss.ColorProfile() {
		case termenv.TrueColor:
			artModeValue = artTrueColor
		case termenv.ANSI256, termenv.ANSI:
			artModeValue = art256Color
		default:
			artModeValue = artNoColor
		}
	})
	return artModeValue
}

func to256(c [3]uint8) int {
	r, g, b := int(c[0]), int(c[1]), int(c[2])
	if r == g && g == b {
		if r < 8 {
			return 16
		}
		if r > 248 {
			return 231
		}
		return 232 + (r-8)*24/240
	}
	q := func(v int) int { return (v*5 + 127) / 255 }
	return 16 + 36*q(r) + 6*q(g) + q(b)
}

func appendColor(buf []byte, mode artColorMode, bg bool, c [3]uint8) []byte {
	base := byte('3')
	if bg {
		base = '4'
	}
	buf = append(buf, 0x1b, '[', base, '8', ';')
	if mode == artTrueColor {
		buf = append(buf, '2', ';')
		buf = strconv.AppendInt(buf, int64(c[0]), 10)
		buf = append(buf, ';')
		buf = strconv.AppendInt(buf, int64(c[1]), 10)
		buf = append(buf, ';')
		buf = strconv.AppendInt(buf, int64(c[2]), 10)
	} else {
		buf = append(buf, '5', ';')
		buf = strconv.AppendInt(buf, int64(to256(c)), 10)
	}
	return append(buf, 'm')
}

// riskyWidth reports whether terminals may disagree about the width of r.
// ASCII, box drawing, block elements and braille are reliably one cell.
func riskyWidth(r rune) bool {
	switch {
	case r <= 0x7e, r == 0xb7:
		return false
	case r >= 0x2500 && r <= 0x259f: // box drawing + block elements
		return false
	case r >= 0x2800 && r <= 0x28ff: // braille
		return false
	}
	return true
}

// cellWidth is the number of cells r should occupy (1 or 2).
func cellWidth(r rune) int {
	if w := runeCells(r); w == 2 {
		return 2
	}
	return 1
}

const plainRamp = " .:-=+*#%@"

// plainChar picks a luminance glyph when the terminal has no colour support.
func plainChar(cl *artCell) rune {
	if cl.attr&attrPanel != 0 && cl.ch == ' ' {
		return ' '
	}
	switch cl.ch {
	case ' ', '▀', '▄', '█':
		a := rgb{float32(cl.bg[0]), float32(cl.bg[1]), float32(cl.bg[2])}.lum()
		b := rgb{float32(cl.fg[0]), float32(cl.fg[1]), float32(cl.fg[2])}.lum()
		v := a
		switch cl.ch {
		case '▀', '▄':
			v = (a + b) / 2
		case '█':
			v = b
		}
		return rune(plainRamp[int(clamp01f(v)*float32(len(plainRamp)-1))])
	}
	return cl.ch
}

// String serialises the canvas into h lines of w columns, coalescing runs of
// identical colours so a frame is a few KB instead of tens of KB.
func (c *artCanvas) String() string {
	mode := artColor()
	buf := make([]byte, 0, c.w*c.h*5+c.h*8)
	for y := 0; y < c.h; y++ {
		if y > 0 {
			buf = append(buf, '\n')
		}
		var pfg, pbg [3]uint8
		haveFG, haveBG := false, false
		pbold := false
		for x := 0; x < c.w; x++ {
			cl := &c.cells[y*c.w+x]
			if cl.ch == 0 {
				if x > 0 && runeCells(c.cells[y*c.w+x-1].ch) == 2 {
					continue // right half of a double-width rune
				}
				blank := *cl
				blank.ch = ' '
				cl = &blank
			} else if runeCells(cl.ch) == 2 && (x+1 >= c.w || c.cells[y*c.w+x+1].ch != 0) {
				// A double-width rune whose right half was overwritten or
				// clipped would shift the whole row; draw a blank instead.
				blank := *cl
				blank.ch = ' '
				cl = &blank
			}
			if mode == artNoColor {
				buf = append(buf, string(plainChar(cl))...)
				continue
			}
			if bold := cl.attr&attrBold != 0 && cl.ch != ' '; bold != pbold {
				if bold {
					buf = append(buf, "\x1b[1m"...)
				} else {
					buf = append(buf, "\x1b[22m"...)
				}
				pbold = bold
			}
			if !haveBG || cl.bg != pbg {
				buf = appendColor(buf, mode, true, cl.bg)
				pbg, haveBG = cl.bg, true
			}
			if cl.ch != ' ' && (!haveFG || cl.fg != pfg) {
				buf = appendColor(buf, mode, false, cl.fg)
				pfg, haveFG = cl.fg, true
			}
			buf = append(buf, string(cl.ch)...)
			// Terminals disagree on the width of many symbols (⬆ ▶ ● ◉ and
			// emoji can be drawn one or two cells wide). Re-anchor the cursor
			// to the exact column after such a glyph so a mismatch can never
			// push the rest of the row (the panel border!) sideways.
			if rw := cellWidth(cl.ch); x+rw < c.w && riskyWidth(cl.ch) {
				buf = append(buf, 0x1b, '[')
				buf = strconv.AppendInt(buf, int64(x+rw+1), 10)
				buf = append(buf, 'G')
			}
		}
		if mode != artNoColor {
			buf = append(buf, "\x1b[0m"...)
		}
	}
	return string(buf)
}

// ─────────────────────────────────────────────────────────────────────────────
// 2. Halftone — rotating dot screen, dot size follows brightness
// ─────────────────────────────────────────────────────────────────────────────

func drawArtHalftone(c *artCanvas, art *ArtState, fx *artFX) {
	px := art.Pixels(c.w, c.h*2)
	ang := 0.78 + 0.14*math.Sin(fx.t*0.35)
	ca, sa := math.Cos(ang), math.Sin(ang)
	const spacing = 2.7
	for y := 0; y < c.h; y++ {
		for x := 0; x < c.w; x++ {
			if !fx.shown(x, y) {
				continue
			}
			p := mixRGB(px[2*y*c.w+x], px[(2*y+1)*c.w+x], 0.5)
			// Faint colour wash under the dots keeps the picture readable.
			c.put(x, y, ' ', p, p.scale(0.17))
			X, Y := float64(x)+0.5, (float64(y)+0.5)*2
			u := (X*ca + Y*sa) / spacing
			v := (-X*sa + Y*ca) / spacing
			fu, fv := u-math.Round(u), v-math.Round(v)
			dist := math.Hypot(fu, fv)
			// Gamma < 0.5 lifts dark areas so night scenes still read as dots.
			r := math.Pow(float64(p.lum()), 0.42) * 0.64 * (1 + 0.08*math.Sin(fx.t*2+u*0.6))
			if r < 0.07 {
				continue
			}
			d := dist / r
			var ch rune
			switch {
			case d < 0.5:
				ch = '●'
			case d < 0.82:
				ch = '•'
			case d < 1.05:
				ch = '·'
			default:
				continue
			}
			sh := fx.shine(float64(x), float64(y))
			c.put(x, y, ch, vivid(p, 0.7).scale(1+0.5*sh), p.scale(0.17))
		}
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// 7. Braille — Atkinson-dithered 2×4 dot matrix, tinted by the cover
// ─────────────────────────────────────────────────────────────────────────────

var brailleBits = [4][2]uint8{{0x01, 0x08}, {0x02, 0x10}, {0x04, 0x20}, {0x40, 0x80}}

func drawArtBraille(c *artCanvas, art *ArtState, fx *artFX) {
	w2, h4 := c.w*2, c.h*4
	px := art.Pixels(w2, h4)
	buf := art.Scratch(w2 * h4)
	var sum float32
	for i := range px {
		l := px[i].lum()
		buf[i] = l
		sum += l
	}
	mean := sum / float32(len(px))
	// Auto-level so dark covers still produce dots and bright ones don't clog.
	gain := math.Max(0.7, math.Min(2.6, 0.42/float64(mean+0.02))) * (1 + 0.06*math.Sin(fx.t*1.7))
	for y := 0; y < h4; y++ {
		for x := 0; x < w2; x++ {
			v := float64(buf[y*w2+x])*gain + 0.08*math.Sin(float64(x)*0.07-fx.t*2.4+float64(y)*0.02)
			buf[y*w2+x] = float32(math.Max(0, math.Min(1, v)))
		}
	}
	masks := make([]uint8, c.w*c.h)
	spread := func(x, y int, e float32) {
		if x >= 0 && x < w2 && y >= 0 && y < h4 {
			buf[y*w2+x] += e
		}
	}
	for y := 0; y < h4; y++ {
		for x := 0; x < w2; x++ {
			old := buf[y*w2+x]
			var nv float32
			if old > 0.5 {
				nv = 1
				masks[(y/4)*c.w+x/2] |= brailleBits[y%4][x%2]
			}
			e := (old - nv) / 8
			spread(x+1, y, e)
			spread(x+2, y, e)
			spread(x-1, y+1, e)
			spread(x, y+1, e)
			spread(x+1, y+1, e)
			spread(x, y+2, e)
		}
	}
	for y := 0; y < c.h; y++ {
		for x := 0; x < c.w; x++ {
			m := masks[y*c.w+x]
			if m == 0 || !fx.shown(x, y) {
				continue
			}
			var avg rgb
			for sy := 0; sy < 4; sy++ {
				for sx := 0; sx < 2; sx++ {
					q := px[(y*4+sy)*w2+x*2+sx]
					avg = rgb{avg.r + q.r/8, avg.g + q.g/8, avg.b + q.b/8}
				}
			}
			sh := fx.shine(float64(x), float64(y))
			c.put(x, y, rune(0x2800)+rune(m), vivid(avg, 0.62).scale(1+0.5*sh), avg.scale(0.07))
		}
	}
}


// ─────────────────────────────────────────────────────────────────────────────
// Selectable styles: Photo, ASCII, CRT and Duotone
// ─────────────────────────────────────────────────────────────────────────────

// saturate pushes p away from its own grey level by k.
func saturate(p rgb, k float32) rgb {
	g := rgb{p.lum() * 255, p.lum() * 255, p.lum() * 255}
	return mixRGB(g, p, k)
}

// Photo: clean full-colour half-block render, the closest to the original.
func drawArtPhoto(c *artCanvas, art *ArtState, fx *artFX) {
	px := art.Pixels(c.w, c.h*2)
	fade := fx.reveal * fx.reveal * (3 - 2*fx.reveal)
	for y := 0; y < c.h; y++ {
		yn := (float64(y)/float64(c.h) - 0.5) * 2
		for x := 0; x < c.w; x++ {
			xn := (float64(x)/float64(c.w) - 0.5) * 2
			vig := float32(1 - 0.22*(xn*xn+yn*yn))
			k := vig * fx.pulse() * (1 + 0.2*fx.shine(float64(x), float64(y))) * fade
			top := saturate(px[2*y*c.w+x], 1.08).scale(k)
			bot := saturate(px[(2*y+1)*c.w+x], 1.08).scale(k)
			c.put(x, y, '▀', top, bot)
		}
	}
}

var artRamp = []rune(" .:-=+*#%@")

// ASCII: a 10-glyph density ramp over a dimmed colour fill.
func drawArtASCII(c *artCanvas, art *ArtState, fx *artFX) {
	px := art.Pixels(c.w, c.h*2)
	for y := 0; y < c.h; y++ {
		for x := 0; x < c.w; x++ {
			if !fx.shown(x, y) {
				continue
			}
			p := mixRGB(px[2*y*c.w+x], px[(2*y+1)*c.w+x], 0.5)
			l := p.lum()
			wave := 0.06 * float32(math.Sin(float64(x)*0.2+float64(y)*0.4+fx.t*2.6))
			idx := int(clamp01f(l*fx.pulse()+wave) * 9.99)
			sh := fx.shine(float64(x), float64(y))
			fill := p.scale((0.5 + 0.3*l) * (1 + 0.5*sh))
			glyph := mixRGB(p, rgb{255, 255, 255}, 0.42+0.3*l).scale(1 + 0.3*sh)
			c.put(x, y, artRamp[idx], glyph, fill)
		}
	}
}

// CRT: scanlines, RGB fringing, vignette, a roll bar and a power-on line.
func drawArtCRT(c *artCanvas, art *ArtState, fx *artFX) {
	px := art.Pixels(c.w, c.h*2)
	bar := math.Mod(fx.t*9, float64(c.h)+8) - 4
	flicker := float32(1 + 0.025*math.Sin(fx.t*60))
	open := math.Pow(float64(fx.reveal), 0.6)
	at := func(x, y int) rgb {
		return px[clampInt(y, 0, c.h*2-1)*c.w+clampInt(x, 0, c.w-1)]
	}
	for y := 0; y < c.h; y++ {
		yn := (float64(y)/float64(c.h) - 0.5) * 2
		if math.Abs(yn) > open+0.02 {
			continue
		}
		bright := float32(1 + 0.25*math.Exp(-math.Pow(float64(y)-bar, 2)/5))
		for x := 0; x < c.w; x++ {
			xn := (float64(x)/float64(c.w) - 0.5) * 2
			vig := float32(1 - 0.34*(xn*xn+yn*yn))
			k := vig * flicker * bright
			sample := func(row int, scan float32) rgb {
				return rgb{at(x+1, row).r, at(x, row).g, at(x-1, row).b}.scale(k * scan)
			}
			top := sample(2*y, 1.0)
			bot := sample(2*y+1, 0.7)
			if hash2(x, y, fx.frame) < 0.004 {
				top, bot = top.scale(1.6), bot.scale(1.6)
			}
			if open < 1 && math.Abs(yn) > open-0.06 {
				top, bot = rgb{235, 245, 255}, rgb{235, 245, 255}
			}
			c.put(x, y, '▀', top, bot)
		}
	}
}

// Duotone: the picture remapped onto the theme colours, with a liquid warp.
func drawArtDuotone(c *artCanvas, art *ArtState, fx *artFX) {
	px := art.Pixels(c.w, c.h*2)
	n := len(fx.palette)
	k := int(fx.t/5) % n
	c0 := fx.palette[k%n].scale(0.2)
	c1 := fx.palette[(k+n/3)%n]
	c2 := mixRGB(fx.palette[(k+2*n/3)%n], rgb{255, 255, 255}, 0.35)
	grad := func(l float32) rgb {
		l = clamp01f((l - 0.06) / 0.86)
		if l < 0.5 {
			return mixRGB(c0, c1, l*2)
		}
		return mixRGB(c1, c2, (l-0.5)*2)
	}
	for y := 0; y < c.h; y++ {
		shift := int(math.Round(2.4 * math.Sin(float64(y)*0.17+fx.t*2)))
		for x := 0; x < c.w; x++ {
			if !fx.shown(x, y) {
				continue
			}
			sx := clampInt(x+shift, 0, c.w-1)
			sh := fx.shine(float64(x), float64(y))
			top := grad(px[2*y*c.w+sx].lum() * fx.pulse()).scale(1 + 0.4*sh)
			bot := grad(px[(2*y+1)*c.w+sx].lum() * fx.pulse()).scale(1 + 0.4*sh)
			c.put(x, y, '▀', top, bot)
		}
	}
}
