package tui

// Colour palettes used for mood tinting.

// Rainbow colors — full spectrum left to right like the reference image.
var RainbowColors = []string{
	"#ff0066", "#ff0055", "#ff0044", "#ff0033", "#ff0022",
	"#ff1100", "#ff2200", "#ff3300", "#ff4400", "#ff5500",
	"#ff6600", "#ff7700", "#ff8800", "#ff9900", "#ffaa00",
	"#ffbb00", "#ffcc00", "#ffdd00", "#ffee00", "#ffff00",
	"#ddff00", "#bbff00", "#88ff00", "#55ff00", "#22ff00",
	"#00ff22", "#00ff55", "#00ff88", "#00ffaa", "#00ffcc",
	"#00ffee", "#00eeff", "#00ccff", "#00aaff", "#0088ff",
	"#0066ff", "#0044ff", "#0033ff", "#0022ff", "#0011ff",
	"#1100ff", "#2200ff", "#3300ff", "#4400ff", "#5500ff",
	"#6600ff", "#7700ff", "#8800ff", "#9900ff", "#aa00ff",
	"#bb00ff", "#cc00ff", "#dd00ff", "#ee00ff", "#ff00ff",
	"#ff00dd", "#ff00bb", "#ff0099", "#ff0077", "#ff0066",
}

// AuroraPalette — pink/magenta to cyan.
var AuroraPalette = []string{
	"#ff6b9d", "#ff4ecb", "#e040fb", "#d946ef",
	"#c026d3", "#a855f7", "#8b5cf6", "#7c3aed",
	"#6366f1", "#4f46e5", "#3b82f6", "#2563eb",
	"#0ea5e9", "#06b6d4", "#14b8a6", "#22d3ee",
	"#67e8f9", "#a5f3fc",
}

// OceanPalette — teal to purple.
var OceanPalette = []string{
	"#5eead4", "#2dd4bf", "#14b8a6", "#0d9488",
	"#0891b2", "#0284c7", "#0369a1", "#1d4ed8",
	"#2563eb", "#3b82f6", "#4f46e5", "#6366f1",
	"#7c3aed", "#8b5cf6", "#a855f7", "#c084fc",
}

// FirePalette — yellow to magenta.
var FirePalette = []string{
	"#fef08a", "#fde047", "#facc15", "#eab308",
	"#f59e0b", "#d97706", "#ea580c", "#f97316",
	"#ef4444", "#dc2626", "#be123c", "#e11d48",
	"#db2777", "#c026d3", "#9333ea", "#7c3aed",
}

// GetPaletteForMood returns the appropriate color palette for a mood.
func GetPaletteForMood(mood string) []string {
	switch mood {
	case "focused", "calm", "minimal":
		return OceanPalette
	case "intense", "sprint":
		return FirePalette
	case "experimental", "debugging", "late-night":
		return AuroraPalette
	default:
		return RainbowColors
	}
}
