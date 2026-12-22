package tui

import (

	"sync"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

// ─────────────────────────────────────────────────────────────────────────────
// Stage widgets — the small cell-level toolkit every Moodwave screen is built
// from. A screen is one artCanvas the size of the terminal: the album art (or
// a generated backdrop) is painted across all of it, then frosted-glass panels,
// text, sliders and buttons are drawn on top. Nothing is ever laid out beside
// the art; it is always behind everything.
// ─────────────────────────────────────────────────────────────────────────────

// uiRect is a rectangle of terminal cells.
type uiRect struct{ x, y, w, h int }

func (r uiRect) contains(x, y int) bool {
	return x >= r.x && x < r.x+r.w && y >= r.y && y < r.y+r.h
}

// uiHit is a clickable region recorded while a frame is drawn.
type uiHit struct {
	r    uiRect
	kind string // "menu", "result", "queue", "personal", "theme" or "key"
	idx  int    // list index for list kinds
	key  string // key to inject for kind "key"
}

// uiHits collects the hit regions of the most recent frame. It is shared by
// pointer between Model copies, like ArtState.
type uiHits struct {
	list   []uiHit
	mx, my int // last pointer position (cells); -1 when unknown
	seen   bool
}

// move records the pointer position.
func (h *uiHits) move(x, y int) {
	if h != nil {
		h.mx, h.my, h.seen = x, y, true
	}
}

// hovering reports whether the pointer is inside r.
func (h *uiHits) hovering(r uiRect) bool {
	return h != nil && h.seen && r.contains(h.mx, h.my)
}

func (h *uiHits) reset() {
	if h != nil {
		h.list = h.list[:0]
	}
}

func (h *uiHits) add(r uiRect, kind string, idx int, key string) {
	if h != nil {
		h.list = append(h.list, uiHit{r: r, kind: kind, idx: idx, key: key})
	}
}

// at returns the topmost region under (x, y).
func (h *uiHits) at(x, y int) *uiHit {
	if h == nil {
		return nil
	}
	for i := len(h.list) - 1; i >= 0; i-- {
		if h.list[i].r.contains(x, y) {
			return &h.list[i]
		}
	}
	return nil
}

// tc converts a lipgloss theme colour into an rgb value.
func tc(c lipgloss.Color) rgb { return parseHexColor(string(c)) }

// ─────────────────────────────────────────────────────────────────────────────
// Canvas drawing primitives
// ─────────────────────────────────────────────────────────────────────────────

func (c *artCanvas) cell(x, y int) *artCell {
	if x < 0 || y < 0 || x >= c.w || y >= c.h {
		return nil
	}
	return &c.cells[y*c.w+x]
}

func u8rgb(v [3]uint8) rgb { return rgb{float32(v[0]), float32(v[1]), float32(v[2])} }

// dim multiplies every cell's colours by k.
func (c *artCanvas) dim(k float32) {
	for i := range c.cells {
		cl := &c.cells[i]
		cl.fg = to8(u8rgb(cl.fg).scale(k))
		cl.bg = to8(u8rgb(cl.bg).scale(k))
	}
}

// avgColor is the colour a cell shows on average (used to ghost the art
// through a glass panel).
func (cl *artCell) avgColor() rgb {
	bg, fg := u8rgb(cl.bg), u8rgb(cl.fg)
	switch cl.ch {
	case ' ', 0:
		return bg
	case '▀', '▄':
		return mixRGB(bg, fg, 0.5)
	default:
		return mixRGB(bg, fg, 0.35)
	}
}

// glass turns r into a frosted panel: the art shows through faintly, tinted
// toward tint, and any glyphs underneath are cleared so text stays crisp.
func (c *artCanvas) glass(r uiRect, tint rgb, opacity float32) {
	for y := r.y; y < r.y+r.h; y++ {
		for x := r.x; x < r.x+r.w; x++ {
			cl := c.cell(x, y)
			if cl == nil {
				continue
			}
			bg := mixRGB(cl.avgColor().scale(0.55), tint, opacity)
			*cl = artCell{ch: ' ', attr: attrPanel, fg: to8(bg), bg: to8(bg)}
		}
	}
}

// fillBG sets the background of every cell in r, keeping glyphs.
func (c *artCanvas) fillBG(r uiRect, col rgb) {
	for y := r.y; y < r.y+r.h; y++ {
		for x := r.x; x < r.x+r.w; x++ {
			if cl := c.cell(x, y); cl != nil {
				cl.bg = to8(col)
			}
		}
	}
}

// text writes s at (x, y) keeping each cell's background, and returns the
// column after the last cell written. Double-width runes occupy two cells.
func (c *artCanvas) text(x, y int, s string, fg rgb, bold bool) int {
	var attr uint8
	if bold {
		attr = attrBold
	}
	for _, r := range s {
		w := runeCells(r)
		if w == 0 {
			continue
		}
		if cl := c.cell(x, y); cl != nil && (w == 1 || c.cell(x+1, y) != nil) {
			cl.ch, cl.fg = r, to8(fg)
			cl.attr = cl.attr&attrPanel | attr
			if w == 2 {
				nx := c.cell(x+1, y)
				nx.ch, nx.bg = 0, cl.bg
			}
		}
		x += w
	}
	return x
}

// runeCells is how many cells r occupies. It deliberately uses the same width
// tables as Bubble Tea's renderer (charmbracelet/x/ansi): if the two ever
// disagree, the renderer believes a row is wider than the terminal and cuts
// off its last cell (that was the "chip" missing from the right edge on rows
// containing ☰).
func runeCells(r rune) int {
	if r < 0x7f {
		if r < 0x20 {
			return 0
		}
		return 1
	}
	if v, ok := runeCellCache.Load(r); ok {
		return v.(int)
	}
	w := ansi.StringWidth(string(r))
	runeCellCache.Store(r, w)
	return w
}

var runeCellCache sync.Map

// textWidth is the display width of s in terminal columns.
func textWidth(s string) int { return ansi.StringWidth(s) }

// clipText shortens s to at most w columns, ending with an ellipsis.
func clipText(s string, w int) string {
	if w <= 0 {
		return ""
	}
	if ansi.StringWidth(s) <= w {
		return s
	}
	if w == 1 {
		return "…"
	}
	return ansi.Truncate(s, w, "…")
}

// textCentered writes s centred in [x, x+w).
func (c *artCanvas) textCentered(x, y, w int, s string, fg rgb, bold bool) {
	s = clipText(s, w)
	c.text(x+(w-textWidth(s))/2, y, s, fg, bold)
}

// textRight writes s so that it ends at column x+w.
func (c *artCanvas) textRight(x, y, w int, s string, fg rgb, bold bool) {
	s = clipText(s, w)
	c.text(x+w-textWidth(s), y, s, fg, bold)
}

// frame draws a rounded border around r with an optional title chip in the
// top edge.
func (c *artCanvas) frame(r uiRect, col rgb, title string, titleCol rgb) {
	if r.w < 2 || r.h < 2 {
		return
	}
	put := func(x, y int, ch rune) {
		if cl := c.cell(x, y); cl != nil {
			cl.ch, cl.fg = ch, to8(col)
			cl.attr &^= attrBold
		}
	}
	for x := r.x + 1; x < r.x+r.w-1; x++ {
		put(x, r.y, '─')
		put(x, r.y+r.h-1, '─')
	}
	for y := r.y + 1; y < r.y+r.h-1; y++ {
		put(r.x, y, '│')
		put(r.x+r.w-1, y, '│')
	}
	put(r.x, r.y, '╭')
	put(r.x+r.w-1, r.y, '╮')
	put(r.x, r.y+r.h-1, '╰')
	put(r.x+r.w-1, r.y+r.h-1, '╯')
	if title != "" && r.w > 8 {
		t := " " + clipText(title, r.w-8) + " "
		c.text(r.x+2, r.y, t, titleCol, true)
	}
}

// panel draws a glass panel with a border and title and returns its inner
// rectangle (one cell of padding on every side).
func (c *artCanvas) panel(r uiRect, title string, accent rgb) uiRect {
	c.glass(r, colPanel, 0.84)
	c.frame(r, accent.scale(0.75), title, accent)
	return uiRect{r.x + 2, r.y + 1, r.w - 4, r.h - 2}
}

// slider draws a horizontal progress bar with a knob; p is 0..1.
func (c *artCanvas) slider(x, y, w int, p float32, done, rest, knob rgb) {
	if w < 3 {
		return
	}
	p = clamp01f(p)
	pos := int(p * float32(w-1))
	for i := 0; i < w; i++ {
		cl := c.cell(x+i, y)
		if cl == nil {
			continue
		}
		switch {
		case i < pos:
			cl.ch, cl.fg = '━', to8(done)
		case i == pos:
			cl.ch, cl.fg = '●', to8(knob)
		default:
			cl.ch, cl.fg = '─', to8(rest)
		}
		cl.attr &^= attrBold
	}
}

// chip draws " label " on a solid pill and returns its width.
func (c *artCanvas) chip(x, y int, label string, fg, bg rgb) int {
	s := " " + label + " "
	w := textWidth(s)
	for i := 0; i < w; i++ {
		if cl := c.cell(x+i, y); cl != nil {
			cl.ch, cl.bg, cl.attr = ' ', to8(bg), attrPanel
		}
	}
	c.text(x, y, s, fg, true)
	return w
}

// button draws a bracketed control; active buttons are filled.
func (c *artCanvas) button(x, y int, label string, active, hover bool, accent rgb) uiRect {
	s := " " + label + " "
	w := textWidth(s)
	r := uiRect{x, y, w, 1}
	switch {
	case active && hover:
		c.fillBG(r, mixRGB(accent, rgb{255, 255, 255}, 0.25))
		c.text(x, y, s, colInk, true)
	case active:
		c.fillBG(r, accent.scale(0.85))
		c.text(x, y, s, colInk, true)
	case hover:
		c.fillBG(r, accent.scale(0.45))
		c.text(x, y, s, colSelect, true)
	default:
		c.fillBG(r, colButton)
		c.text(x, y, s, colText, false)
	}
	return r
}
