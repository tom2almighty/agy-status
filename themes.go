package main

import (
	"fmt"
	"math"
	"strings"
)

type rgbColor struct {
	R, G, B int
}

func (c rgbColor) fg() string {
	return fmt.Sprintf("\x1b[38;2;%d;%d;%dm", c.R, c.G, c.B)
}

func (c rgbColor) bg() string {
	return fmt.Sprintf("\x1b[48;2;%d;%d;%dm", c.R, c.G, c.B)
}

func rgb(r, g, b int) string {
	return fmt.Sprintf("\x1b[38;2;%d;%d;%dm", r, g, b)
}

func mixRGB(a, b rgbColor, ratio float64) rgbColor {
	ratio = clampFloat(ratio, 0, 1)
	blend := func(x, y int) int {
		return min(max(int(math.Round(float64(x)*ratio+float64(y)*(1-ratio))), 0), 255)
	}
	return rgbColor{
		R: blend(a.R, b.R),
		G: blend(a.G, b.G),
		B: blend(a.B, b.B),
	}
}

// Palette defines semantic color tokens for plain, pill, and powerline rendering.
// Color presets follow official dark theme specs and ncdeng/agy-zh-pack (MIT License).
type Palette struct {
	Reset       string
	Separator   string
	Muted       string
	Subtext     string
	Text        string
	ModelIcon   string
	ModelName   string
	ModePlan    string
	ModeAuto    string
	ModeAccept  string
	EffortLow   string
	EffortMed   string
	EffortHigh  string
	EffortMax   string
	ContextIcon string
	ContextText string
	TokenIcon   string
	TokenIn     string
	TokenOut    string
	CacheIcon   string
	CacheText   string
	CostIcon    string
	CostSession string
	CostToday   string
	CostAlert   string
	QuotaIcon   string
	Quota5h     string
	Quota7d     string
	Green       string
	Yellow      string
	Peach       string
	Red         string
	TrackEmpty  string

	// Structured RGB tokens for per-segment pill tinting and powerline ribbons.
	BaseBg        rgbColor
	PlInk         rgbColor
	AccentModel   rgbColor
	AccentContext rgbColor
	AccentTokens  rgbColor
	AccentCache   rgbColor
	AccentCost    rgbColor
	AccentQuota5h rgbColor
	AccentQuota7d rgbColor
	AccentOk      rgbColor
	AccentWarn    rgbColor
	AccentCrit    rgbColor
}

// Shape controls segment framing: plain, pill, or powerline.
type Shape string

const (
	ShapePlain     Shape = "plain"
	ShapePill      Shape = "pill"
	ShapePowerline Shape = "powerline"
)

// QuotaBarStyle controls how quota bars are drawn: cells, thin, ring, or none.
type QuotaBarStyle string

const (
	BarCells QuotaBarStyle = "cells"
	BarThin  QuotaBarStyle = "thin"
	BarRing  QuotaBarStyle = "ring"
	BarNone  QuotaBarStyle = "none"
)

// Layout controls single-line vs multi-line wrapping behavior.
type Layout string

const (
	LayoutAuto    Layout = "auto"
	LayoutSingle  Layout = "single"
	LayoutTwoLine Layout = "two-line"
)

// ThemeNames lists all supported true-color theme presets in display order.
var ThemeNames = []string{
	"cometix",
	"catppuccin",
	"tokyo-night",
	"rose-pine",
	"gruvbox",
	"nord",
	"dracula",
	"mono",
}

// ShapeNames lists all supported segment shapes.
var ShapeNames = []string{
	string(ShapePlain),
	string(ShapePill),
	string(ShapePowerline),
}

// QuotaBarStyleNames lists all supported quota bar styles.
var QuotaBarStyleNames = []string{
	string(BarCells),
	string(BarThin),
	string(BarRing),
	string(BarNone),
}

// LayoutNames lists all supported layout modes.
var LayoutNames = []string{
	string(LayoutAuto),
	string(LayoutSingle),
	string(LayoutTwoLine),
}

// Catppuccin Mocha (default, preserving exact colors verified by existing tests).
var catppuccinMocha = Palette{
	Reset:         "\x1b[0m",
	Separator:     rgb(88, 91, 112),   // Surface2 #585b70
	TrackEmpty:    rgb(88, 91, 112),   // Surface2 #585b70
	Muted:         rgb(108, 112, 134), // Overlay0 #6c7086
	Subtext:       rgb(166, 173, 200), // Subtext0 #a6adc8
	Text:          rgb(205, 214, 244), // Text #cdd6f4
	ModelIcon:     rgb(203, 166, 247), // Mauve #cba6f7
	ModelName:     rgb(180, 190, 254), // Lavender #b4befe
	ModePlan:      rgb(137, 180, 250), // Blue #89b4fa
	ModeAuto:      rgb(148, 226, 213), // Teal #94e2d5
	ModeAccept:    rgb(250, 179, 135), // Peach #fab387
	EffortLow:     rgb(148, 226, 213), // Teal #94e2d5
	EffortMed:     rgb(137, 220, 235), // Sky #89dceb
	EffortHigh:    rgb(250, 179, 135), // Peach #fab387
	EffortMax:     rgb(245, 194, 231), // Pink #f5c2e7
	ContextIcon:   rgb(203, 166, 247), // Mauve #cba6f7
	ContextText:   rgb(203, 166, 247), // Mauve #cba6f7
	TokenIcon:     rgb(148, 226, 213), // Teal #94e2d5
	TokenIn:       rgb(148, 226, 213), // Teal #94e2d5
	TokenOut:      rgb(137, 220, 235), // Sky #89dceb
	CacheIcon:     rgb(137, 220, 235), // Sky #89dceb
	CacheText:     rgb(137, 220, 235), // Sky #89dceb
	CostIcon:      rgb(245, 194, 231), // Pink #f5c2e7
	CostSession:   rgb(245, 194, 231), // Pink #f5c2e7
	CostToday:     rgb(249, 226, 175), // Yellow #f9e2af
	CostAlert:     rgb(243, 139, 168), // Red #f38ba8
	QuotaIcon:     rgb(250, 179, 135), // Peach #fab387
	Quota5h:       rgb(250, 179, 135), // Peach #fab387
	Quota7d:       rgb(249, 226, 175), // Yellow #f9e2af
	Green:         rgb(166, 227, 161), // Green #a6e3a1
	Yellow:        rgb(249, 226, 175), // Yellow #f9e2af
	Peach:         rgb(250, 179, 135), // Peach #fab387
	Red:           rgb(243, 139, 168), // Red #f38ba8
	BaseBg:        rgbColor{30, 30, 46},
	PlInk:         rgbColor{30, 30, 46},
	AccentModel:   rgbColor{180, 190, 254}, // #b4befe
	AccentContext: rgbColor{203, 166, 247}, // #cba6f7
	AccentTokens:  rgbColor{148, 226, 213}, // #94e2d5
	AccentCache:   rgbColor{137, 220, 235}, // #89dceb
	AccentCost:    rgbColor{245, 194, 231}, // #f5c2e7
	AccentQuota5h: rgbColor{250, 179, 135}, // #fab387
	AccentQuota7d: rgbColor{249, 226, 175}, // #f9e2af
	AccentOk:      rgbColor{166, 227, 161}, // #a6e3a1
	AccentWarn:    rgbColor{249, 226, 175}, // #f9e2af
	AccentCrit:    rgbColor{243, 139, 168}, // #f38ba8
}

// Cometix preset (modeled after ccline / agy-zh-pack cometix palette with vivid sky/pink/amber contrast).
var cometixPalette = Palette{
	Reset:         "\x1b[0m",
	Separator:     rgb(88, 91, 112),   // #585b70
	TrackEmpty:    rgb(69, 71, 90),    // #45475a
	Muted:         rgb(127, 132, 156), // #7f849c
	Subtext:       rgb(186, 194, 222), // #bac2de
	Text:          rgb(205, 214, 244), // #cdd6f4
	ModelIcon:     rgb(137, 180, 250), // #89b4fa
	ModelName:     rgb(137, 220, 235), // #89dceb
	ModePlan:      rgb(137, 180, 250), // #89b4fa
	ModeAuto:      rgb(166, 227, 161), // #a6e3a1
	ModeAccept:    rgb(250, 179, 135), // #fab387
	EffortLow:     rgb(148, 226, 213), // #94e2d5
	EffortMed:     rgb(137, 220, 235), // #89dceb
	EffortHigh:    rgb(249, 226, 175), // #f9e2af
	EffortMax:     rgb(203, 166, 247), // #cba6f7
	ContextIcon:   rgb(203, 166, 247), // #cba6f7
	ContextText:   rgb(203, 166, 247), // #cba6f7
	TokenIcon:     rgb(148, 226, 213), // #94e2d5
	TokenIn:       rgb(148, 226, 213), // #94e2d5
	TokenOut:      rgb(137, 220, 235), // #89dceb
	CacheIcon:     rgb(116, 199, 236), // #74c7ec
	CacheText:     rgb(116, 199, 236), // #74c7ec
	CostIcon:      rgb(245, 194, 231), // #f5c2e7
	CostSession:   rgb(245, 194, 231), // #f5c2e7
	CostToday:     rgb(242, 205, 205), // #f2cdcd
	CostAlert:     rgb(243, 139, 168), // #f38ba8
	QuotaIcon:     rgb(250, 179, 135), // #fab387
	Quota5h:       rgb(250, 179, 135), // #fab387
	Quota7d:       rgb(166, 227, 161), // #a6e3a1
	Green:         rgb(166, 227, 161), // #a6e3a1
	Yellow:        rgb(249, 226, 175), // #f9e2af
	Peach:         rgb(250, 179, 135), // #fab387
	Red:           rgb(243, 139, 168), // #f38ba8
	BaseBg:        rgbColor{24, 24, 37},
	PlInk:         rgbColor{24, 24, 37},
	AccentModel:   rgbColor{137, 180, 250}, // #89b4fa
	AccentContext: rgbColor{203, 166, 247}, // #cba6f7
	AccentTokens:  rgbColor{148, 226, 213}, // #94e2d5
	AccentCache:   rgbColor{116, 199, 236}, // #74c7ec
	AccentCost:    rgbColor{245, 194, 231}, // #f5c2e7
	AccentQuota5h: rgbColor{250, 179, 135}, // #fab387
	AccentQuota7d: rgbColor{249, 226, 175}, // #f9e2af
	AccentOk:      rgbColor{166, 227, 161}, // #a6e3a1
	AccentWarn:    rgbColor{249, 226, 175}, // #f9e2af
	AccentCrit:    rgbColor{243, 139, 168}, // #f38ba8
}

// Tokyo Night (folke/tokyonight.nvim dark Night palette).
var tokyoNightPalette = Palette{
	Reset:         "\x1b[0m",
	Separator:     rgb(59, 66, 97),    // #3b4261
	TrackEmpty:    rgb(41, 46, 66),    // #292e42
	Muted:         rgb(115, 122, 162), // #737aa2
	Subtext:       rgb(169, 177, 214), // #a9b1d6
	Text:          rgb(192, 202, 245), // #c0caf5
	ModelIcon:     rgb(122, 162, 247), // #7aa2f7
	ModelName:     rgb(122, 162, 247), // #7aa2f7
	ModePlan:      rgb(42, 195, 222),  // #2ac3de
	ModeAuto:      rgb(158, 206, 106), // #9ece6a
	ModeAccept:    rgb(255, 158, 100), // #ff9e64
	EffortLow:     rgb(115, 218, 202), // #73daca
	EffortMed:     rgb(125, 207, 255), // #7dcfff
	EffortHigh:    rgb(255, 158, 100), // #ff9e64
	EffortMax:     rgb(187, 154, 247), // #bb9af7
	ContextIcon:   rgb(187, 154, 247), // #bb9af7
	ContextText:   rgb(187, 154, 247), // #bb9af7
	TokenIcon:     rgb(26, 188, 156),  // #1abc9c
	TokenIn:       rgb(115, 218, 202), // #73daca
	TokenOut:      rgb(26, 188, 156),  // #1abc9c
	CacheIcon:     rgb(125, 207, 255), // #7dcfff
	CacheText:     rgb(125, 207, 255), // #7dcfff
	CostIcon:      rgb(247, 118, 142), // #f7768e
	CostSession:   rgb(247, 118, 142), // #f7768e
	CostToday:     rgb(224, 175, 104), // #e0af68
	CostAlert:     rgb(219, 75, 75),   // #db4b4b
	QuotaIcon:     rgb(255, 158, 100), // #ff9e64
	Quota5h:       rgb(255, 158, 100), // #ff9e64
	Quota7d:       rgb(158, 206, 106), // #9ece6a
	Green:         rgb(158, 206, 106), // #9ece6a
	Yellow:        rgb(224, 175, 104), // #e0af68
	Peach:         rgb(255, 158, 100), // #ff9e64
	Red:           rgb(219, 75, 75),   // #db4b4b
	BaseBg:        rgbColor{26, 27, 38},
	PlInk:         rgbColor{26, 27, 38},
	AccentModel:   rgbColor{122, 162, 247}, // #7aa2f7
	AccentContext: rgbColor{187, 154, 247}, // #bb9af7
	AccentTokens:  rgbColor{26, 188, 156},  // #1abc9c
	AccentCache:   rgbColor{125, 207, 255}, // #7dcfff
	AccentCost:    rgbColor{247, 118, 142}, // #f7768e
	AccentQuota5h: rgbColor{255, 158, 100}, // #ff9e64
	AccentQuota7d: rgbColor{224, 175, 104}, // #e0af68
	AccentOk:      rgbColor{158, 206, 106}, // #9ece6a
	AccentWarn:    rgbColor{224, 175, 104}, // #e0af68
	AccentCrit:    rgbColor{219, 75, 75},   // #db4b4b
}

// Rosé Pine (rosepinetheme.com Main palette).
var rosePinePalette = Palette{
	Reset:         "\x1b[0m",
	Separator:     rgb(82, 79, 103),   // #524f67
	TrackEmpty:    rgb(64, 61, 82),    // #403d52
	Muted:         rgb(144, 140, 170), // #908caa
	Subtext:       rgb(184, 180, 208), // soft iris
	Text:          rgb(224, 222, 244), // #e0def4
	ModelIcon:     rgb(196, 167, 231), // Iris #c4a7e7
	ModelName:     rgb(196, 167, 231), // Iris #c4a7e7
	ModePlan:      rgb(156, 207, 216), // Foam #9ccfd8
	ModeAuto:      rgb(49, 116, 143),  // Pine #31748f
	ModeAccept:    rgb(246, 193, 119), // Gold #f6c177
	EffortLow:     rgb(156, 207, 216), // Foam #9ccfd8
	EffortMed:     rgb(235, 188, 186), // Rose #ebbcba
	EffortHigh:    rgb(246, 193, 119), // Gold #f6c177
	EffortMax:     rgb(235, 111, 146), // Love #eb6f92
	ContextIcon:   rgb(235, 188, 186), // Rose #ebbcba
	ContextText:   rgb(235, 188, 186), // Rose #ebbcba
	TokenIcon:     rgb(156, 207, 216), // Foam #9ccfd8
	TokenIn:       rgb(156, 207, 216), // Foam #9ccfd8
	TokenOut:      rgb(235, 188, 186), // Rose #ebbcba
	CacheIcon:     rgb(156, 207, 216), // Foam #9ccfd8
	CacheText:     rgb(156, 207, 216), // Foam #9ccfd8
	CostIcon:      rgb(235, 111, 146), // Love #eb6f92
	CostSession:   rgb(235, 111, 146), // Love #eb6f92
	CostToday:     rgb(246, 193, 119), // Gold #f6c177
	CostAlert:     rgb(235, 111, 146), // Love #eb6f92
	QuotaIcon:     rgb(246, 193, 119), // Gold #f6c177
	Quota5h:       rgb(246, 193, 119), // Gold #f6c177
	Quota7d:       rgb(196, 167, 231), // Iris #c4a7e7
	Green:         rgb(156, 207, 216), // Foam #9ccfd8
	Yellow:        rgb(246, 193, 119), // Gold #f6c177
	Peach:         rgb(235, 188, 186), // Rose #ebbcba
	Red:           rgb(235, 111, 146), // Love #eb6f92
	BaseBg:        rgbColor{25, 23, 36},
	PlInk:         rgbColor{25, 23, 36},
	AccentModel:   rgbColor{196, 167, 231}, // #c4a7e7
	AccentContext: rgbColor{235, 188, 186}, // #ebbcba
	AccentTokens:  rgbColor{156, 207, 216}, // #9ccfd8
	AccentCache:   rgbColor{132, 189, 201}, // foam-deep
	AccentCost:    rgbColor{235, 111, 146}, // #eb6f92
	AccentQuota5h: rgbColor{246, 193, 119}, // #f6c177
	AccentQuota7d: rgbColor{235, 188, 186}, // #ebbcba
	AccentOk:      rgbColor{156, 207, 216}, // #9ccfd8
	AccentWarn:    rgbColor{246, 193, 119}, // #f6c177
	AccentCrit:    rgbColor{235, 111, 146}, // #eb6f92
}

// Gruvbox Dark (morhetz/gruvbox).
var gruvboxPalette = Palette{
	Reset:         "\x1b[0m",
	Separator:     rgb(80, 73, 69),    // #504945
	TrackEmpty:    rgb(60, 56, 54),    // #3c3836
	Muted:         rgb(168, 153, 132), // #a89984
	Subtext:       rgb(213, 196, 161), // #d5c4a1
	Text:          rgb(235, 219, 178), // #ebdbb2
	ModelIcon:     rgb(131, 165, 152), // #83a598
	ModelName:     rgb(131, 165, 152), // #83a598
	ModePlan:      rgb(131, 165, 152), // #83a598
	ModeAuto:      rgb(184, 187, 38),  // #b8bb26
	ModeAccept:    rgb(254, 128, 25),  // #fe8019
	EffortLow:     rgb(142, 192, 124), // #8ec07c
	EffortMed:     rgb(131, 165, 152), // #83a598
	EffortHigh:    rgb(254, 128, 25),  // #fe8019
	EffortMax:     rgb(211, 134, 155), // #d3869b
	ContextIcon:   rgb(211, 134, 155), // #d3869b
	ContextText:   rgb(211, 134, 155), // #d3869b
	TokenIcon:     rgb(142, 192, 124), // #8ec07c
	TokenIn:       rgb(142, 192, 124), // #8ec07c
	TokenOut:      rgb(250, 189, 47),  // #fabd2f
	CacheIcon:     rgb(184, 187, 38),  // #b8bb26
	CacheText:     rgb(184, 187, 38),  // #b8bb26
	CostIcon:      rgb(251, 73, 52),   // #fb4934
	CostSession:   rgb(250, 189, 47),  // #fabd2f
	CostToday:     rgb(254, 128, 25),  // #fe8019
	CostAlert:     rgb(251, 73, 52),   // #fb4934
	QuotaIcon:     rgb(254, 128, 25),  // #fe8019
	Quota5h:       rgb(254, 128, 25),  // #fe8019
	Quota7d:       rgb(250, 189, 47),  // #fabd2f
	Green:         rgb(184, 187, 38),  // #b8bb26
	Yellow:        rgb(250, 189, 47),  // #fabd2f
	Peach:         rgb(254, 128, 25),  // #fe8019
	Red:           rgb(251, 73, 52),   // #fb4934
	BaseBg:        rgbColor{40, 40, 40},
	PlInk:         rgbColor{40, 40, 40},
	AccentModel:   rgbColor{131, 165, 152}, // #83a598
	AccentContext: rgbColor{211, 134, 155}, // #d3869b
	AccentTokens:  rgbColor{142, 192, 124}, // #8ec07c
	AccentCache:   rgbColor{184, 187, 38},  // #b8bb26
	AccentCost:    rgbColor{251, 73, 52},   // #fb4934
	AccentQuota5h: rgbColor{254, 128, 25},  // #fe8019
	AccentQuota7d: rgbColor{250, 189, 47},  // #fabd2f
	AccentOk:      rgbColor{184, 187, 38},  // #b8bb26
	AccentWarn:    rgbColor{250, 189, 47},  // #fabd2f
	AccentCrit:    rgbColor{251, 73, 52},   // #fb4934
}

// Nord (nordtheme.com dark palette).
var nordPalette = Palette{
	Reset:         "\x1b[0m",
	Separator:     rgb(67, 76, 94),    // #434c5e
	TrackEmpty:    rgb(59, 66, 82),    // #3b4252
	Muted:         rgb(123, 136, 161), // #7b88a1
	Subtext:       rgb(216, 222, 233), // #d8dee9
	Text:          rgb(236, 239, 244), // #eceff4
	ModelIcon:     rgb(129, 161, 193), // #81a1c1
	ModelName:     rgb(129, 161, 193), // #81a1c1
	ModePlan:      rgb(136, 192, 208), // #88c0d0
	ModeAuto:      rgb(163, 190, 140), // #a3be8c
	ModeAccept:    rgb(208, 135, 112), // #d08770
	EffortLow:     rgb(143, 188, 187), // #8fbcbb
	EffortMed:     rgb(136, 192, 208), // #88c0d0
	EffortHigh:    rgb(208, 135, 112), // #d08770
	EffortMax:     rgb(180, 142, 173), // #b48ead
	ContextIcon:   rgb(180, 142, 173), // #b48ead
	ContextText:   rgb(180, 142, 173), // #b48ead
	TokenIcon:     rgb(143, 188, 187), // #8fbcbb
	TokenIn:       rgb(143, 188, 187), // #8fbcbb
	TokenOut:      rgb(136, 192, 208), // #88c0d0
	CacheIcon:     rgb(136, 192, 208), // #88c0d0
	CacheText:     rgb(136, 192, 208), // #88c0d0
	CostIcon:      rgb(191, 97, 106),  // #bf616a
	CostSession:   rgb(235, 203, 139), // #ebcb8b
	CostToday:     rgb(208, 135, 112), // #d08770
	CostAlert:     rgb(191, 97, 106),  // #bf616a
	QuotaIcon:     rgb(208, 135, 112), // #d08770
	Quota5h:       rgb(208, 135, 112), // #d08770
	Quota7d:       rgb(163, 190, 140), // #a3be8c
	Green:         rgb(163, 190, 140), // #a3be8c
	Yellow:        rgb(235, 203, 139), // #ebcb8b
	Peach:         rgb(208, 135, 112), // #d08770
	Red:           rgb(191, 97, 106),  // #bf616a
	BaseBg:        rgbColor{46, 52, 64},
	PlInk:         rgbColor{46, 52, 64},
	AccentModel:   rgbColor{129, 161, 193}, // #81a1c1
	AccentContext: rgbColor{180, 142, 173}, // #b48ead
	AccentTokens:  rgbColor{143, 188, 187}, // #8fbcbb
	AccentCache:   rgbColor{136, 192, 208}, // #88c0d0
	AccentCost:    rgbColor{191, 97, 106},  // #bf616a
	AccentQuota5h: rgbColor{208, 135, 112}, // #d08770
	AccentQuota7d: rgbColor{235, 203, 139}, // #ebcb8b
	AccentOk:      rgbColor{163, 190, 140}, // #a3be8c
	AccentWarn:    rgbColor{235, 203, 139}, // #ebcb8b
	AccentCrit:    rgbColor{191, 97, 106},  // #bf616a
}

// Dracula (draculatheme.com dark palette).
var draculaPalette = Palette{
	Reset:         "\x1b[0m",
	Separator:     rgb(68, 71, 90),    // #44475a
	TrackEmpty:    rgb(68, 71, 90),    // #44475a
	Muted:         rgb(98, 114, 164),  // #6272a4
	Subtext:       rgb(207, 210, 230), // #cfd2e6
	Text:          rgb(248, 248, 242), // #f8f8f2
	ModelIcon:     rgb(189, 147, 249), // #bd93f9
	ModelName:     rgb(189, 147, 249), // #bd93f9
	ModePlan:      rgb(139, 233, 253), // #8be9fd
	ModeAuto:      rgb(80, 250, 123),  // #50fa7b
	ModeAccept:    rgb(255, 184, 108), // #ffb86c
	EffortLow:     rgb(80, 250, 123),  // #50fa7b
	EffortMed:     rgb(139, 233, 253), // #8be9fd
	EffortHigh:    rgb(255, 184, 108), // #ffb86c
	EffortMax:     rgb(255, 121, 198), // #ff79c6
	ContextIcon:   rgb(255, 121, 198), // #ff79c6
	ContextText:   rgb(255, 121, 198), // #ff79c6
	TokenIcon:     rgb(80, 250, 123),  // #50fa7b
	TokenIn:       rgb(80, 250, 123),  // #50fa7b
	TokenOut:      rgb(139, 233, 253), // #8be9fd
	CacheIcon:     rgb(139, 233, 253), // #8be9fd
	CacheText:     rgb(139, 233, 253), // #8be9fd
	CostIcon:      rgb(241, 250, 140), // #f1fa8c
	CostSession:   rgb(241, 250, 140), // #f1fa8c
	CostToday:     rgb(255, 184, 108), // #ffb86c
	CostAlert:     rgb(255, 85, 85),   // #ff5555
	QuotaIcon:     rgb(255, 184, 108), // #ffb86c
	Quota5h:       rgb(255, 184, 108), // #ffb86c
	Quota7d:       rgb(189, 147, 249), // #bd93f9
	Green:         rgb(80, 250, 123),  // #50fa7b
	Yellow:        rgb(241, 250, 140), // #f1fa8c
	Peach:         rgb(255, 184, 108), // #ffb86c
	Red:           rgb(255, 85, 85),   // #ff5555
	BaseBg:        rgbColor{40, 42, 54},
	PlInk:         rgbColor{40, 42, 54},
	AccentModel:   rgbColor{189, 147, 249}, // #bd93f9
	AccentContext: rgbColor{255, 121, 198}, // #ff79c6
	AccentTokens:  rgbColor{80, 250, 123},  // #50fa7b
	AccentCache:   rgbColor{139, 233, 253}, // #8be9fd
	AccentCost:    rgbColor{241, 250, 140}, // #f1fa8c
	AccentQuota5h: rgbColor{255, 184, 108}, // #ffb86c
	AccentQuota7d: rgbColor{189, 147, 249}, // #bd93f9
	AccentOk:      rgbColor{80, 250, 123},  // #50fa7b
	AccentWarn:    rgbColor{241, 250, 140}, // #f1fa8c
	AccentCrit:    rgbColor{255, 85, 85},   // #ff5555
}

// Mono (monochrome grays for regular items; color reserved strictly for warnings and critical alerts).
var monoPalette = Palette{
	Reset:         "\x1b[0m",
	Separator:     rgb(74, 77, 83),    // #4a4d53
	TrackEmpty:    rgb(58, 61, 66),    // #3a3d42
	Muted:         rgb(125, 128, 134), // #7d8086
	Subtext:       rgb(168, 171, 177), // #a8abb1
	Text:          rgb(212, 214, 218), // #d4d6da
	ModelIcon:     rgb(212, 214, 218), // #d4d6da
	ModelName:     rgb(230, 232, 235), // #e6e8eb
	ModePlan:      rgb(191, 194, 199), // #bfc2c7
	ModeAuto:      rgb(212, 214, 218), // #d4d6da
	ModeAccept:    rgb(201, 204, 209), // #c9ccd1
	EffortLow:     rgb(168, 171, 177), // #a8abb1
	EffortMed:     rgb(191, 194, 199), // #bfc2c7
	EffortHigh:    rgb(212, 214, 218), // #d4d6da
	EffortMax:     rgb(230, 232, 235), // #e6e8eb
	ContextIcon:   rgb(191, 194, 199), // #bfc2c7
	ContextText:   rgb(191, 194, 199), // #bfc2c7
	TokenIcon:     rgb(168, 171, 177), // #a8abb1
	TokenIn:       rgb(191, 194, 199), // #bfc2c7
	TokenOut:      rgb(168, 171, 177), // #a8abb1
	CacheIcon:     rgb(168, 171, 177), // #a8abb1
	CacheText:     rgb(168, 171, 177), // #a8abb1
	CostIcon:      rgb(212, 214, 218), // #d4d6da
	CostSession:   rgb(212, 214, 218), // #d4d6da
	CostToday:     rgb(168, 171, 177), // #a8abb1
	CostAlert:     rgb(243, 139, 168), // #f38ba8
	QuotaIcon:     rgb(201, 204, 209), // #c9ccd1
	Quota5h:       rgb(201, 204, 209), // #c9ccd1
	Quota7d:       rgb(176, 179, 185),
	Green:         rgb(191, 194, 199), // #bfc2c7
	Yellow:        rgb(249, 226, 175), // #f9e2af
	Peach:         rgb(249, 226, 175), // #f9e2af
	Red:           rgb(243, 139, 168), // #f38ba8
	BaseBg:        rgbColor{31, 32, 35},
	PlInk:         rgbColor{31, 32, 35},
	AccentModel:   rgbColor{212, 214, 218}, // #d4d6da
	AccentContext: rgbColor{191, 194, 199}, // #bfc2c7
	AccentTokens:  rgbColor{168, 171, 177}, // #a8abb1
	AccentCache:   rgbColor{184, 187, 193},
	AccentCost:    rgbColor{212, 214, 218}, // #d4d6da
	AccentQuota5h: rgbColor{201, 204, 209}, // #c9ccd1
	AccentQuota7d: rgbColor{176, 179, 185},
	AccentOk:      rgbColor{191, 194, 199}, // #bfc2c7
	AccentWarn:    rgbColor{249, 226, 175}, // #f9e2af
	AccentCrit:    rgbColor{243, 139, 168}, // #f38ba8
}

var ansi16Palette = Palette{
	Reset:         "\x1b[0m",
	Separator:     "\x1b[90m",
	TrackEmpty:    "\x1b[90m",
	Muted:         "\x1b[90m",
	Subtext:       "\x1b[37m",
	Text:          "\x1b[97m",
	ModelIcon:     "\x1b[35m",
	ModelName:     "\x1b[97m",
	ModePlan:      "\x1b[34m",
	ModeAuto:      "\x1b[36m",
	ModeAccept:    "\x1b[33m",
	EffortLow:     "\x1b[36m",
	EffortMed:     "\x1b[96m",
	EffortHigh:    "\x1b[33m",
	EffortMax:     "\x1b[95m",
	ContextIcon:   "\x1b[34m",
	ContextText:   "\x1b[34m",
	TokenIcon:     "\x1b[33m",
	TokenIn:       "\x1b[36m",
	TokenOut:      "\x1b[33m",
	CacheIcon:     "\x1b[36m",
	CacheText:     "\x1b[36m",
	CostIcon:      "\x1b[33m",
	CostSession:   "\x1b[33m",
	CostToday:     "\x1b[93m",
	CostAlert:     "\x1b[31m",
	QuotaIcon:     "\x1b[35m",
	Quota5h:       "\x1b[32m",
	Quota7d:       "\x1b[32m",
	Green:         "\x1b[32m",
	Yellow:        "\x1b[33m",
	Peach:         "\x1b[93m",
	Red:           "\x1b[31m",
	BaseBg:        rgbColor{30, 30, 30},
	PlInk:         rgbColor{30, 30, 30},
	AccentModel:   rgbColor{180, 190, 254},
	AccentContext: rgbColor{203, 166, 247},
	AccentTokens:  rgbColor{148, 226, 213},
	AccentCache:   rgbColor{137, 220, 235},
	AccentCost:    rgbColor{245, 194, 231},
	AccentQuota5h: rgbColor{250, 179, 135},
	AccentQuota7d: rgbColor{249, 226, 175},
	AccentOk:      rgbColor{166, 227, 161},
	AccentWarn:    rgbColor{249, 226, 175},
	AccentCrit:    rgbColor{243, 139, 168},
}

var themePalettes = map[string]Palette{
	"cometix":     cometixPalette,
	"catppuccin":  catppuccinMocha,
	"tokyo-night": tokyoNightPalette,
	"rose-pine":   rosePinePalette,
	"gruvbox":     gruvboxPalette,
	"nord":        nordPalette,
	"dracula":     draculaPalette,
	"mono":        monoPalette,
}

// powerlineInkPalette returns a high-contrast dark-ink palette for rendering inside a vibrant powerline block.
func powerlineInkPalette(pal Palette, blockAccent rgbColor) Palette {
	ink := pal.PlInk.fg()
	boldInk := "\x1b[1m" + ink
	softInk := mixRGB(pal.PlInk, blockAccent, 0.52).fg()
	return Palette{
		Reset:       pal.Reset,
		Separator:   softInk,
		TrackEmpty:  softInk,
		Muted:       softInk,
		Subtext:     ink,
		Text:        ink,
		ModelIcon:   ink,
		ModelName:   boldInk,
		ModePlan:    ink,
		ModeAuto:    ink,
		ModeAccept:  ink,
		EffortLow:   ink,
		EffortMed:   ink,
		EffortHigh:  ink,
		EffortMax:   boldInk,
		ContextIcon: ink,
		ContextText: boldInk,
		TokenIcon:   ink,
		TokenIn:     ink,
		TokenOut:    ink,
		CacheIcon:   ink,
		CacheText:   boldInk,
		CostIcon:    ink,
		CostSession: boldInk,
		CostToday:   ink,
		CostAlert:   boldInk,
		QuotaIcon:   ink,
		Quota5h:     boldInk,
		Quota7d:     boldInk,
		Green:       ink,
		Yellow:      ink,
		Peach:       ink,
		Red:         boldInk,
	}
}

// NormalizeTheme canonicalizes a theme name (accepting common aliases like "tokyonight" or "rosepine").
func NormalizeTheme(raw string) (string, bool) {
	key := strings.ToLower(strings.TrimSpace(raw))
	key = strings.ReplaceAll(key, "_", "-")
	key = strings.ReplaceAll(key, " ", "-")
	switch key {
	case "", "default", "catppuccin", "catppuccin-mocha", "mocha":
		return "catppuccin", true
	case "cometix":
		return "cometix", true
	case "tokyo-night", "tokyonight", "tokyo":
		return "tokyo-night", true
	case "rose-pine", "rosepine", "rose":
		return "rose-pine", true
	case "gruvbox", "gruvbox-dark":
		return "gruvbox", true
	case "nord":
		return "nord", true
	case "dracula":
		return "dracula", true
	case "mono", "monochrome":
		return "mono", true
	default:
		return "", false
	}
}

// ResolvePalette returns the Palette for the given theme name (falling back to catppuccin).
func ResolvePalette(theme string, ascii bool) Palette {
	if ascii {
		return ansi16Palette
	}
	if canonical, ok := NormalizeTheme(theme); ok {
		if pal, exists := themePalettes[canonical]; exists {
			return pal
		}
	}
	return catppuccinMocha
}

// NormalizeShape canonicalizes a shape name.
func NormalizeShape(raw string) (Shape, bool) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "", "plain":
		return ShapePlain, true
	case "pill":
		return ShapePill, true
	case "powerline", "pl":
		return ShapePowerline, true
	default:
		return "", false
	}
}

// NormalizeBarStyle canonicalizes a quota bar style name.
func NormalizeBarStyle(raw string) (QuotaBarStyle, bool) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "", "cells", "cell":
		return BarCells, true
	case "thin", "line":
		return BarThin, true
	case "ring", "circle":
		return BarRing, true
	case "none", "off":
		return BarNone, true
	default:
		return "", false
	}
}

// NormalizeLayout canonicalizes a layout mode name.
func NormalizeLayout(raw string) (Layout, bool) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "", "auto":
		return LayoutAuto, true
	case "single", "1", "one", "1-line":
		return LayoutSingle, true
	case "two-line", "twoline", "two", "2", "2-line", "multi":
		return LayoutTwoLine, true
	default:
		return "", false
	}
}
