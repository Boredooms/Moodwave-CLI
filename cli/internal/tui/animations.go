package tui

// ─────────────────────────────────────────────────────────────────────────────
// Helper: HSL to RGB conversion
// ─────────────────────────────────────────────────────────────────────────────

func hslToRGB(h, s, l float64) (int, int, int) {
	if s == 0 {
		v := int(l * 255)
		return v, v, v
	}
	var q float64
	if l < 0.5 {
		q = l * (1 + s)
	} else {
		q = l + s - l*s
	}
	p := 2*l - q
	r := hueToRGB(p, q, h+1.0/3.0)
	g := hueToRGB(p, q, h)
	b := hueToRGB(p, q, h-1.0/3.0)
	return int(r * 255), int(g * 255), int(b * 255)
}

func hueToRGB(p, q, t float64) float64 {
	if t < 0 { t += 1 }
	if t > 1 { t -= 1 }
	if t < 1.0/6.0 { return p + (q-p)*6*t }
	if t < 1.0/2.0 { return q }
	if t < 2.0/3.0 { return p + (q-p)*(2.0/3.0-t)*6 }
	return p
}
