package main

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"time"
)

const (
	window5hSeconds int64 = 5 * 3600
	window7dSeconds int64 = 7 * 86400
)

// Palette defines semantic color escape sequences for all status line elements.
type Palette struct {
	Reset        string
	Separator    string
	Muted        string
	Subtext      string
	Text         string
	ModelIcon    string
	ModelName    string
	ModePlan     string
	ModeAuto     string
	ModeAccept   string
	EffortLow    string
	EffortMed    string
	EffortHigh   string
	EffortMax    string
	ContextIcon  string
	TokenIcon    string
	TokenIn      string
	TokenOut     string
	CacheIcon    string
	QuotaIcon    string
	Green        string
	GreenBg      string
	Yellow       string
	YellowBg     string
	Peach        string
	Red          string
	RedBg        string
	TrackEmpty   string
	TrackEmptyBg string
	PaceOnFill   string
	PaceOnEmpty  string
}

func rgb(r, g, b int) string {
	return fmt.Sprintf("\x1b[38;2;%d;%d;%dm", r, g, b)
}

func bgRGB(r, g, b int) string {
	return fmt.Sprintf("\x1b[48;2;%d;%d;%dm", r, g, b)
}

var catppuccinMocha = Palette{
	Reset:        "\x1b[0m",
	Separator:    rgb(88, 91, 112),     // Surface2 #585b70
	TrackEmpty:   rgb(88, 91, 112),     // Surface2 #585b70
	TrackEmptyBg: bgRGB(49, 50, 68),    // Surface0 #313244
	Muted:        rgb(108, 112, 134),   // Overlay0 #6c7086
	Subtext:      rgb(166, 173, 200),   // Subtext0 #a6adc8
	Text:         rgb(205, 214, 244),   // Text #cdd6f4
	ModelIcon:    rgb(203, 166, 247),   // Mauve #cba6f7
	ModelName:    rgb(180, 190, 254),   // Lavender #b4befe
	ModePlan:     rgb(137, 180, 250),   // Blue #89b4fa
	ModeAuto:     rgb(148, 226, 213),   // Teal #94e2d5
	ModeAccept:   rgb(250, 179, 135),   // Peach #fab387
	EffortLow:    rgb(148, 226, 213),   // Teal #94e2d5
	EffortMed:    rgb(137, 220, 235),   // Sky #89dceb
	EffortHigh:   rgb(250, 179, 135),   // Peach #fab387
	EffortMax:    rgb(245, 194, 231),   // Pink #f5c2e7
	ContextIcon:  rgb(137, 180, 250),   // Blue #89b4fa
	TokenIcon:    rgb(249, 226, 175),   // Yellow #f9e2af
	TokenIn:      rgb(137, 220, 235),   // Sky #89dceb
	TokenOut:     rgb(250, 179, 135),   // Peach #fab387
	CacheIcon:    rgb(148, 226, 213),   // Teal #94e2d5
	QuotaIcon:    rgb(242, 205, 205),   // Flamingo #f2cdcd
	Green:        rgb(166, 227, 161),   // Green #a6e3a1
	GreenBg:      bgRGB(166, 227, 161), // Green #a6e3a1
	Yellow:       rgb(249, 226, 175),   // Yellow #f9e2af
	YellowBg:     bgRGB(249, 226, 175), // Yellow #f9e2af
	Peach:        rgb(250, 179, 135),   // Peach #fab387
	Red:          rgb(243, 139, 168),   // Red #f38ba8
	RedBg:        bgRGB(243, 139, 168), // Red #f38ba8
	PaceOnFill:   rgb(30, 30, 46),      // Base #1e1e2e
	PaceOnEmpty:  rgb(205, 214, 244),   // Text #cdd6f4
}

var ansi16Palette = Palette{
	Reset:       "\x1b[0m",
	Separator:   "\x1b[90m",
	TrackEmpty:  "\x1b[90m",
	Muted:       "\x1b[90m",
	Subtext:     "\x1b[37m",
	Text:        "\x1b[97m",
	ModelIcon:   "\x1b[35m",
	ModelName:   "\x1b[97m",
	ModePlan:    "\x1b[34m",
	ModeAuto:    "\x1b[36m",
	ModeAccept:  "\x1b[33m",
	EffortLow:   "\x1b[36m",
	EffortMed:   "\x1b[96m",
	EffortHigh:  "\x1b[33m",
	EffortMax:   "\x1b[95m",
	ContextIcon: "\x1b[34m",
	TokenIcon:   "\x1b[33m",
	TokenIn:     "\x1b[36m",
	TokenOut:    "\x1b[33m",
	CacheIcon:   "\x1b[36m",
	QuotaIcon:   "\x1b[35m",
	Green:       "\x1b[32m",
	Yellow:      "\x1b[33m",
	Peach:       "\x1b[93m",
	Red:         "\x1b[31m",
	PaceOnFill:  "\x1b[97m",
	PaceOnEmpty: "\x1b[97m",
}

// Style centralizes all icons, progress bar characters, and cache meter glyphs.
type Style struct {
	IconModel        string
	IconContext      string
	IconToken        string
	IconCache        string
	IconCacheNarrow  string
	IconQuota        string
	IconIn           string
	IconOut          string
	BarFilled        string
	BarEmpty         string
	BarLeft          string
	BarRight         string
	PaceLeft         string
	PaceMid          string
	PaceRight        string
	CacheBarFilled   string
	CacheBarEmpty    string
	CacheMeterGlyphs []string
	Separator        string
}

var nerdStyle = Style{
	IconModel:        "\uf2db ",     // nf-fa-microchip
	IconContext:      "\uf0e4 ",     // nf-fa-tachometer
	IconToken:        "\uf0e7 ",     // nf-fa-bolt
	IconCache:        "\uf1c0 ",     // nf-fa-database
	IconCacheNarrow:  "\uf1c0 ",     // nf-fa-database
	IconQuota:        "\U000f0674 ", // nf-md-creation
	IconIn:           "↑",
	IconOut:          "↓",
	BarFilled:        "█",
	BarEmpty:         "░",
	BarLeft:          "",
	BarRight:         "",
	PaceLeft:         "▏",
	PaceMid:          "│",
	PaceRight:        "▕",
	CacheBarFilled:   "━",
	CacheBarEmpty:    "─",
	CacheMeterGlyphs: []string{"▁", "▂", "▃", "▄", "▅", "▆", "▇", "█"},
	Separator:        " │ ",
}

var asciiStyle = Style{
	IconModel:       "",
	IconContext:     "CTX ",
	IconToken:       "TOK ",
	IconCache:       "cache ",
	IconCacheNarrow: "c:",
	IconQuota:       "Gemini ",
	IconIn:          "in:",
	IconOut:         "out:",
	BarFilled:       "#",
	BarEmpty:        ".",
	BarLeft:         "[",
	BarRight:        "]",
	PaceLeft:        "|",
	PaceMid:         "|",
	PaceRight:       "|",
	CacheBarFilled:  "#",
	CacheBarEmpty:   ".",
	Separator:       " | ",
}

// Payload represents the JSON state piped to stdin by Antigravity CLI.
type Payload struct {
	Model         *ModelInfo             `json:"model"`
	ContextWindow *ContextWindow         `json:"context_window"`
	Exceeds200k   *bool                  `json:"exceeds_200k_tokens"`
	Quota         map[string]QuotaBucket `json:"quota"`
	CycleMode     string                 `json:"cycle_mode"`
	TerminalWidth int                    `json:"terminal_width"`
}

// ModelInfo holds the active model metadata.
type ModelInfo struct {
	ID          string `json:"id"`
	DisplayName string `json:"display_name"`
	Effort      string `json:"effort"`
}

// ContextWindow holds token usage and context limit metrics.
type ContextWindow struct {
	TotalInputTokens    int64         `json:"total_input_tokens"`
	TotalOutputTokens   int64         `json:"total_output_tokens"`
	ContextWindowSize   int64         `json:"context_window_size"`
	UsedPercentage      float64       `json:"used_percentage"`
	RemainingPercentage float64       `json:"remaining_percentage"`
	CurrentUsage        *CurrentUsage `json:"current_usage"`
}

// CurrentUsage holds token counts for the latest turn.
type CurrentUsage struct {
	InputTokens              int64 `json:"input_tokens"`
	OutputTokens             int64 `json:"output_tokens"`
	CacheCreationInputTokens int64 `json:"cache_creation_input_tokens"`
	CacheReadInputTokens     int64 `json:"cache_read_input_tokens"`
}

// QuotaBucket holds remaining quota and reset metadata for a single bucket.
type QuotaBucket struct {
	RemainingFraction *float64 `json:"remaining_fraction"`
	RemainingAmount   *float64 `json:"remaining_amount"`
	ResetTime         string   `json:"reset_time"`
	ResetInSeconds    *int64   `json:"reset_in_seconds"`
	Disabled          bool     `json:"disabled"`
}

// RenderOptions configures status line formatting.
type RenderOptions struct {
	HideModel bool
	ASCII     bool
	Now       time.Time
}

type widthTier int

const (
	tierNarrow widthTier = iota
	tierMedium
	tierWide
)

// Render formats a Payload into a single ANSI-colored status line.
func Render(p Payload, opts RenderOptions) string {
	now := opts.Now
	if now.IsZero() {
		now = time.Now()
	}

	st := nerdStyle
	pal := catppuccinMocha
	if opts.ASCII {
		st = asciiStyle
		pal = ansi16Palette
	}

	width := p.TerminalWidth
	if width <= 0 {
		width = 140
	}

	wideCutoff := 138
	medCutoff := 96
	if opts.HideModel {
		wideCutoff = 102
		medCutoff = 68
	}

	tier := tierNarrow
	if width >= wideCutoff {
		tier = tierWide
	} else if width >= medCutoff {
		tier = tierMedium
	}

	var segments []string

	if !opts.HideModel {
		if seg := renderModel(p.Model, p.CycleMode, tier, st, pal); seg != "" {
			segments = append(segments, seg)
		}
	}

	if seg := renderContext(p.ContextWindow, tier, st, pal); seg != "" {
		segments = append(segments, seg)
	}

	if seg := renderTokens(p.ContextWindow, tier, st, pal); seg != "" {
		segments = append(segments, seg)
	}

	if seg := renderGeminiQuota(p.Model, p.Quota, tier, st, pal, now); seg != "" {
		segments = append(segments, seg)
	}

	if len(segments) == 0 {
		return pal.Muted + "agy-status ready" + pal.Reset
	}

	sep := pal.Separator + st.Separator + pal.Reset
	return strings.Join(segments, sep)
}

func renderModel(model *ModelInfo, cycleMode string, tier widthTier, st Style, pal Palette) string {
	if model == nil {
		return ""
	}
	name := strings.TrimSpace(model.DisplayName)
	if name == "" {
		name = strings.TrimSpace(model.ID)
	}
	if name == "" {
		return ""
	}

	effort := strings.ToLower(strings.TrimSpace(model.Effort))
	if effort != "" {
		suffix := "(" + effort + ")"
		if strings.HasSuffix(strings.ToLower(name), suffix) {
			name = strings.TrimSpace(name[:len(name)-len(suffix)])
		}
	}

	var b strings.Builder
	if st.IconModel != "" {
		b.WriteString(pal.ModelIcon)
		b.WriteString(st.IconModel)
		b.WriteString(pal.Reset)
	}
	b.WriteString(pal.ModelName)
	b.WriteString(name)
	b.WriteString(pal.Reset)

	if effort != "" {
		b.WriteByte(' ')
		b.WriteString(effortColor(effort, pal))
		b.WriteByte('(')
		b.WriteString(effort)
		b.WriteByte(')')
		b.WriteString(pal.Reset)
	}

	if tier == tierWide && cycleMode != "" {
		b.WriteByte(' ')
		b.WriteString(modeColor(cycleMode, pal))
		b.WriteByte('[')
		b.WriteString(cycleMode)
		b.WriteByte(']')
		b.WriteString(pal.Reset)
	}
	return b.String()
}

func renderContext(cw *ContextWindow, tier widthTier, st Style, pal Palette) string {
	if cw == nil {
		return ""
	}

	pct := clampFloat(cw.UsedPercentage, 0, 100)
	color := contextColor(pct, pal)
	prefix := ""
	if st.IconContext != "" {
		prefix = pal.ContextIcon + st.IconContext + pal.Reset
	}

	switch tier {
	case tierWide:
		bar := renderTrackBar(pct, 8, color, st.BarLeft, st.BarRight, st.BarFilled, st.BarEmpty, pal)
		base := fmt.Sprintf("%s%s%.1f%%%s %s", prefix, color, pct, pal.Reset, bar)
		if cw.ContextWindowSize > 0 {
			usedTokens := int64(math.Round(pct / 100.0 * float64(cw.ContextWindowSize)))
			base += " " + pal.Subtext + formatTokensCompact(usedTokens) + "/" + formatTokensCompact(cw.ContextWindowSize) + pal.Reset
		}
		return base
	case tierMedium:
		bar := renderTrackBar(pct, 5, color, st.BarLeft, st.BarRight, st.BarFilled, st.BarEmpty, pal)
		base := fmt.Sprintf("%s%s%.0f%%%s %s", prefix, color, pct, pal.Reset, bar)
		if cw.ContextWindowSize > 0 {
			usedTokens := int64(math.Round(pct / 100.0 * float64(cw.ContextWindowSize)))
			base += " " + pal.Subtext + formatTokensCompact(usedTokens) + "/" + formatTokensCompact(cw.ContextWindowSize) + pal.Reset
		}
		return base
	default:
		return fmt.Sprintf("%s%s%.0f%%%s", prefix, color, pct, pal.Reset)
	}
}

func renderTokens(cw *ContextWindow, tier widthTier, st Style, pal Palette) string {
	if cw == nil {
		return ""
	}

	var parts []string
	hasTokens := cw.TotalInputTokens > 0 || cw.TotalOutputTokens > 0
	if hasTokens {
		switch tier {
		case tierWide:
			prefix := ""
			if st.IconToken != "" {
				prefix = pal.TokenIcon + st.IconToken + pal.Reset
			}
			parts = append(parts, fmt.Sprintf("%s%s%s%s%s %s%s%s%s",
				prefix,
				pal.TokenIn, st.IconIn, formatTokens(cw.TotalInputTokens), pal.Reset,
				pal.TokenOut, st.IconOut, formatTokens(cw.TotalOutputTokens), pal.Reset,
			))
		case tierMedium:
			prefix := ""
			if st.IconToken != "" {
				prefix = pal.TokenIcon + st.IconToken + pal.Reset
			}
			parts = append(parts, fmt.Sprintf("%s%s%s%s/%s%s%s",
				prefix,
				pal.TokenIn, formatTokensCompact(cw.TotalInputTokens),
				pal.Muted,
				pal.TokenOut, formatTokensCompact(cw.TotalOutputTokens), pal.Reset,
			))
		default:
			parts = append(parts, fmt.Sprintf("%s%s%s/%s%s%s",
				pal.TokenIn, formatTokensCompact(cw.TotalInputTokens),
				pal.Muted,
				pal.TokenOut, formatTokensCompact(cw.TotalOutputTokens), pal.Reset,
			))
		}
	}

	if cacheSeg := renderCache(cw.CurrentUsage, tier, st, pal); cacheSeg != "" {
		parts = append(parts, cacheSeg)
	}

	return strings.Join(parts, " ")
}

func renderCache(cu *CurrentUsage, tier widthTier, st Style, pal Palette) string {
	pct, ok := calcCacheHitRate(cu)
	if !ok {
		return ""
	}
	cc := cacheColor(pct, pal)

	switch tier {
	case tierWide:
		bar := renderTrackBar(pct, 4, cc, st.BarLeft, st.BarRight, st.CacheBarFilled, st.CacheBarEmpty, pal)
		return fmt.Sprintf("%s%s%s%s %s%.0f%%%s",
			pal.CacheIcon, st.IconCache, pal.Reset,
			bar,
			cc, pct, pal.Reset,
		)
	case tierMedium:
		meter := renderCacheMeter(pct, cc, st, pal)
		if meter != "" {
			return fmt.Sprintf("%s%s%s%s %s%.0f%%%s",
				pal.CacheIcon, st.IconCache, pal.Reset,
				meter,
				cc, pct, pal.Reset,
			)
		}
		return fmt.Sprintf("%s%s%s%s%.0f%%%s",
			pal.CacheIcon, st.IconCache, pal.Reset,
			cc, pct, pal.Reset,
		)
	default:
		return fmt.Sprintf("%s%s%s%s%.0f%%%s",
			pal.CacheIcon, st.IconCacheNarrow, pal.Reset,
			cc, pct, pal.Reset,
		)
	}
}

func renderGeminiQuota(model *ModelInfo, quotas map[string]QuotaBucket, tier widthTier, st Style, pal Palette, now time.Time) string {
	q5h, qWeekly := SelectGeminiQuotas(model, quotas)
	if q5h == nil && qWeekly == nil {
		return ""
	}

	var parts []string
	if q5h != nil {
		parts = append(parts, formatQuotaPart("5h", *q5h, window5hSeconds, tier, st, pal, now))
	}
	if qWeekly != nil {
		parts = append(parts, formatQuotaPart("7d", *qWeekly, window7dSeconds, tier, st, pal, now))
	}

	prefix := ""
	if st.IconQuota != "" {
		prefix = pal.QuotaIcon + st.IconQuota + pal.Reset
	}
	return prefix + strings.Join(parts, " ")
}

func formatQuotaPart(label string, b QuotaBucket, windowSec int64, tier widthTier, st Style, pal Palette, now time.Time) string {
	resetSec := resolveResetSeconds(b, now)

	if b.RemainingFraction != nil {
		pct := clampFloat(*b.RemainingFraction*100.0, 0, 100)
		color := quotaColor(pct, pal)

		if tier == tierNarrow {
			return fmt.Sprintf("%s%s:%s%.0f%%%s", pal.Subtext, label, color, pct, pal.Reset)
		}

		barWidth := 5
		if tier == tierWide {
			barWidth = 8
		}
		fillBg := quotaBgColor(pct, pal)
		bar := renderQuotaBar(pct, barWidth, color, fillBg, resetSec, windowSec, st, pal)
		part := fmt.Sprintf("%s%s%s %s %s%.0f%%%s", pal.Subtext, label, pal.Reset, bar, color, pct, pal.Reset)
		if tier == tierWide && resetSec > 0 {
			if cd := formatCountdown(resetSec); cd != "" {
				part += pal.Muted + "(" + cd + ")" + pal.Reset
			}
		}
		return part
	}

	amt := *b.RemainingAmount
	color := pal.Green
	if amt <= 0 {
		color = pal.Red
	}
	part := fmt.Sprintf("%s%s:%s%s%s", pal.Subtext, label, color, formatAmount(amt), pal.Reset)
	if tier == tierWide && resetSec > 0 {
		if cd := formatCountdown(resetSec); cd != "" {
			part += pal.Muted + "(" + cd + ")" + pal.Reset
		}
	}
	return part
}

// calcCacheHitRate returns cache read percentage over total input tokens in the latest turn.
func calcCacheHitRate(cu *CurrentUsage) (float64, bool) {
	if cu == nil {
		return 0, false
	}
	total := cu.InputTokens + cu.CacheReadInputTokens + cu.CacheCreationInputTokens
	if total <= 0 {
		return 0, false
	}
	return clampFloat(float64(cu.CacheReadInputTokens)/float64(total)*100.0, 0, 100), true
}

func renderTrackBar(pct float64, width int, color, left, right, filledChar, emptyChar string, pal Palette) string {
	if width <= 0 {
		return ""
	}
	pct = clampFloat(pct, 0, 100)
	filled := min(max(int(math.Round(pct/100.0*float64(width))), 0), width)

	var b strings.Builder
	if left != "" {
		b.WriteString(pal.Muted)
		b.WriteString(left)
		b.WriteString(pal.Reset)
	}
	prevColor := ""
	for i := range width {
		cellColor := pal.TrackEmpty
		cellChar := emptyChar
		if i < filled {
			cellColor = color
			cellChar = filledChar
		}
		if cellColor != prevColor {
			if prevColor != "" {
				b.WriteString(pal.Reset)
			}
			b.WriteString(cellColor)
			prevColor = cellColor
		}
		b.WriteString(cellChar)
	}
	if prevColor != "" {
		b.WriteString(pal.Reset)
	}
	if right != "" {
		b.WriteString(pal.Muted)
		b.WriteString(right)
		b.WriteString(pal.Reset)
	}
	return b.String()
}

// renderQuotaBar draws a fixed-width colored progress bar with a sub-cell hairline time-pace marker.
func renderQuotaBar(remPct float64, width int, color, fillBg string, resetSec, windowSec int64, st Style, pal Palette) string {
	if width <= 0 {
		return ""
	}
	remPct = clampFloat(remPct, 0, 100)
	remFrac := remPct / 100.0

	var filled int
	switch {
	case remPct <= 0:
		filled = 0
	case remPct >= 99.5:
		filled = width
	case width > 1:
		filled = min(max(int(math.Round(remFrac*float64(width))), 1), width-1)
	default:
		filled = int(math.Round(remFrac))
	}

	showPace := false
	paceIdx := 0
	paceGlyph := st.PaceMid
	if resetSec > 0 && windowSec > 0 && resetSec <= windowSec {
		timeLeftFrac := clampFloat(float64(resetSec)/float64(windowSec), 0, 1)
		if !(remPct >= 99.5 && timeLeftFrac >= 0.97) {
			showPace = true
			pos := timeLeftFrac * float64(width)
			paceIdx = min(max(int(math.Floor(pos)), 0), width-1)
			sub := clampFloat(pos-float64(paceIdx), 0, 1)
			switch {
			case sub < 1.0/3.0:
				paceGlyph = st.PaceLeft
			case sub <= 2.0/3.0:
				paceGlyph = st.PaceMid
			default:
				paceGlyph = st.PaceRight
			}
		}
	}

	var b strings.Builder
	if st.BarLeft != "" {
		b.WriteString(pal.Muted)
		b.WriteString(st.BarLeft)
		b.WriteString(pal.Reset)
	}

	prevStyle := ""
	for i := range width {
		var cellStyle, cellChar string
		if showPace && i == paceIdx {
			if i < filled {
				cellStyle = fillBg + pal.PaceOnFill
			} else {
				cellStyle = pal.TrackEmptyBg + pal.PaceOnEmpty
			}
			cellChar = paceGlyph
		} else if i < filled {
			cellStyle = color
			cellChar = st.BarFilled
		} else {
			cellStyle = pal.TrackEmptyBg + pal.TrackEmpty
			cellChar = st.BarEmpty
		}
		if cellStyle != prevStyle {
			if prevStyle != "" {
				b.WriteString(pal.Reset)
			}
			b.WriteString(cellStyle)
			prevStyle = cellStyle
		}
		b.WriteString(cellChar)
	}
	if prevStyle != "" {
		b.WriteString(pal.Reset)
	}

	if st.BarRight != "" {
		b.WriteString(pal.Muted)
		b.WriteString(st.BarRight)
		b.WriteString(pal.Reset)
	}
	return b.String()
}

func renderCacheMeter(pct float64, color string, st Style, pal Palette) string {
	if len(st.CacheMeterGlyphs) == 0 {
		return ""
	}
	pct = clampFloat(pct, 0, 100)
	idx := min(max(int(math.Round(pct/100.0*float64(len(st.CacheMeterGlyphs)-1))), 0), len(st.CacheMeterGlyphs)-1)
	return color + st.CacheMeterGlyphs[idx] + pal.Reset
}

// SelectGeminiQuotas picks the active 5h and weekly Gemini quota buckets.
func SelectGeminiQuotas(model *ModelInfo, quotas map[string]QuotaBucket) (q5h *QuotaBucket, qWeekly *QuotaBucket) {
	if len(quotas) == 0 {
		return nil, nil
	}

	valid := make(map[string]QuotaBucket)
	var keys []string
	for k, b := range quotas {
		if !strings.HasPrefix(strings.ToLower(k), "gemini-") {
			continue
		}
		if b.Disabled || (b.RemainingFraction == nil && b.RemainingAmount == nil) {
			continue
		}
		valid[k] = b
		keys = append(keys, k)
	}
	if len(keys) == 0 {
		return nil, nil
	}
	sort.Strings(keys)

	isArgon := false
	if model != nil {
		combined := strings.ToLower(model.ID + " " + model.DisplayName)
		isArgon = strings.Contains(combined, "argon")
	}

	pick := func(exact []string, preferArgon bool, suffix string) *QuotaBucket {
		for _, k := range exact {
			if b, ok := valid[k]; ok {
				cp := b
				return &cp
			}
		}
		if preferArgon {
			for _, k := range keys {
				lk := strings.ToLower(k)
				if strings.Contains(lk, "argon") && strings.HasSuffix(lk, suffix) {
					cp := valid[k]
					return &cp
				}
			}
		} else {
			for _, k := range keys {
				lk := strings.ToLower(k)
				if !strings.Contains(lk, "argon") && strings.HasSuffix(lk, suffix) {
					cp := valid[k]
					return &cp
				}
			}
		}
		for _, k := range keys {
			if strings.HasSuffix(strings.ToLower(k), suffix) {
				cp := valid[k]
				return &cp
			}
		}
		return nil
	}

	if isArgon {
		q5h = pick([]string{"gemini-argon-wtu-5h", "gemini-argon-5h"}, true, "-5h")
		if q5h == nil {
			q5h = pick([]string{"gemini-5h"}, false, "-5h")
		}
		qWeekly = pick([]string{"gemini-argon-wtu-weekly", "gemini-argon-weekly"}, true, "-weekly")
		if qWeekly == nil {
			qWeekly = pick([]string{"gemini-weekly"}, false, "-weekly")
		}
	} else {
		q5h = pick([]string{"gemini-5h"}, false, "-5h")
		qWeekly = pick([]string{"gemini-weekly"}, false, "-weekly")
	}

	return q5h, qWeekly
}

func resolveResetSeconds(b QuotaBucket, now time.Time) int64 {
	if b.ResetInSeconds != nil && *b.ResetInSeconds > 0 {
		return *b.ResetInSeconds
	}
	if b.ResetTime == "" {
		return 0
	}
	t, err := time.Parse(time.RFC3339Nano, b.ResetTime)
	if err != nil {
		t, err = time.Parse(time.RFC3339, b.ResetTime)
		if err != nil {
			return 0
		}
	}
	sec := int64(t.Sub(now).Seconds())
	return max(sec, 0)
}

func formatCountdown(sec int64) string {
	if sec <= 0 {
		return ""
	}
	if sec >= 86400 {
		days := sec / 86400
		hours := (sec % 86400) / 3600
		return fmt.Sprintf("%dd%dh", days, hours)
	}
	if sec >= 3600 {
		hours := sec / 3600
		mins := (sec % 3600) / 60
		return fmt.Sprintf("%dh%dm", hours, mins)
	}
	if sec >= 60 {
		return fmt.Sprintf("%dm", sec/60)
	}
	return "<1m"
}

func formatTokens(n int64) string {
	n = max(n, 0)
	if n < 1000 {
		return fmt.Sprintf("%d", n)
	}
	if n < 1_000_000 {
		return fmt.Sprintf("%.1fk", float64(n)/1000.0)
	}
	return fmt.Sprintf("%.1fM", float64(n)/1_000_000.0)
}

func formatTokensCompact(n int64) string {
	n = max(n, 0)
	if n < 1000 {
		return fmt.Sprintf("%d", n)
	}
	if n < 1_000_000 {
		return fmt.Sprintf("%.0fk", float64(n)/1000.0)
	}
	return fmt.Sprintf("%.1fM", float64(n)/1_000_000.0)
}

func formatAmount(v float64) string {
	if math.Abs(v-math.Round(v)) < 0.05 {
		return fmt.Sprintf("%.0f", v)
	}
	return fmt.Sprintf("%.1f", v)
}

func effortColor(effort string, pal Palette) string {
	switch effort {
	case "low":
		return pal.EffortLow
	case "medium":
		return pal.EffortMed
	case "high":
		return pal.EffortHigh
	case "xhigh", "max":
		return pal.EffortMax
	default:
		return pal.Subtext
	}
}

func modeColor(mode string, pal Palette) string {
	switch mode {
	case "plan":
		return pal.ModePlan
	case "auto":
		return pal.ModeAuto
	case "accept-edits":
		return pal.ModeAccept
	default:
		return pal.Subtext
	}
}

func contextColor(pct float64, pal Palette) string {
	switch {
	case pct >= 85:
		return pal.Red
	case pct >= 60:
		return pal.Yellow
	default:
		return pal.Green
	}
}

func quotaColor(pct float64, pal Palette) string {
	switch {
	case pct <= 20:
		return pal.Red
	case pct <= 50:
		return pal.Yellow
	default:
		return pal.Green
	}
}

func quotaBgColor(pct float64, pal Palette) string {
	switch {
	case pct <= 20:
		return pal.RedBg
	case pct <= 50:
		return pal.YellowBg
	default:
		return pal.GreenBg
	}
}

func cacheColor(pct float64, pal Palette) string {
	switch {
	case pct >= 70:
		return pal.Green
	case pct >= 30:
		return pal.Yellow
	default:
		return pal.Red
	}
}

func clampFloat(v, minVal, maxVal float64) float64 {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return minVal
	}
	return min(max(v, minVal), maxVal)
}
