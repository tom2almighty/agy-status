package main

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// Style centralizes all icons, progress bar characters, and framing glyphs.
type Style struct {
	IconModel      string
	IconContext    string
	IconToken      string
	IconCache      string
	IconCost       string
	IconQuota      string
	IconQuota5h    string
	IconQuota7d    string
	IconIn         string
	IconOut        string
	BarFilled      string
	BarEmpty       string
	BarLeft        string
	BarRight       string
	QuotaFilled    string
	QuotaEmpty     string
	ThinFilled     string
	ThinEmpty      string
	RingGlyphs     []string
	PillLeft       string
	PillRight      string
	PowerlineArrow string
	MidDot         string
	Separator      string
}

var nerdStyle = Style{
	IconModel:   "\uf2db ",
	IconContext: "\uf0e4 ",
	IconToken:   "\uf0e7 ",
	IconCache:   "\uf1c0 ",
	IconCost:    "\uf155 ",
	IconQuota:   "\U000f0674 ",
	IconQuota5h: "\uf017 ",
	IconQuota7d: "\uf073 ",
	IconIn:      "↑",
	IconOut:     "↓",
	BarFilled:   "━",
	BarEmpty:    "─",
	QuotaFilled: "▮",
	QuotaEmpty:  "▮",
	ThinFilled:  "━",
	ThinEmpty:   "─",
	// Hollow Material Design donut/ring progression (Nerd Fonts v3):
	// circle_outline -> chart_arc -> chart_donut -> chart_donut_variant -> circle_double.
	RingGlyphs:     []string{"\U000f0766", "\U000f0126", "\U000f07af", "\U000f07b0", "\U000f0e95"},
	PillLeft:       "\ue0b6",
	PillRight:      "\ue0b4",
	PowerlineArrow: "\ue0b0",
	MidDot:         " · ",
	Separator:      " │ ",
}

var asciiStyle = Style{
	IconModel:      "",
	IconContext:    "CTX ",
	IconToken:      "TOK ",
	IconCache:      "cache ",
	IconCost:       "",
	IconQuota:      "Gemini ",
	IconQuota5h:    "",
	IconQuota7d:    "",
	IconIn:         "in:",
	IconOut:        "out:",
	BarFilled:      "#",
	BarEmpty:       ".",
	BarLeft:        "[",
	BarRight:       "]",
	QuotaFilled:    "#",
	QuotaEmpty:     ".",
	ThinFilled:     "=",
	ThinEmpty:      "-",
	RingGlyphs:     []string{"o", "c", "C", "O", "0"},
	PillLeft:       "[",
	PillRight:      "]",
	PowerlineArrow: ">",
	MidDot:         " / ",
	Separator:      " | ",
}

// Payload represents the JSON state piped to stdin by Antigravity CLI.
type Payload struct {
	ConversationID string                 `json:"conversation_id"`
	SessionID      string                 `json:"session_id"`
	Model          *ModelInfo             `json:"model"`
	ContextWindow  *ContextWindow         `json:"context_window"`
	Exceeds200k    *bool                  `json:"exceeds_200k_tokens"`
	Quota          map[string]QuotaBucket `json:"quota"`
	Cost           *CostInfo              `json:"cost"`
	CycleMode      string                 `json:"cycle_mode"`
	TerminalWidth  int                    `json:"terminal_width"`
}

// CostInfo holds the native estimated USD spend reported by Antigravity CLI.
type CostInfo struct {
	TotalUSD    float64 `json:"total_usd"`
	SubagentUSD float64 `json:"subagent_usd"`
	Estimated   bool    `json:"estimated"`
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
	HideModel   bool
	ASCII       bool
	Theme       string
	Shape       Shape
	BarStyle    QuotaBarStyle
	Layout      Layout
	HideCost    bool
	Now         time.Time
	CacheHitPct *float64
	Usage       *UsageSummary
}

type widthTier int

const (
	tierNarrow widthTier = iota
	tierMedium
	tierWide
)

type styledSegment struct {
	text   string
	plText string
	accent rgbColor
}

// Render formats a Payload into an ANSI-colored single-line or column-aligned two-line status line.
func Render(p Payload, opts RenderOptions) string {
	now := opts.Now
	if now.IsZero() {
		now = time.Now()
	}

	st := nerdStyle
	if opts.ASCII {
		st = asciiStyle
	}
	pal := ResolvePalette(opts.Theme, opts.ASCII)

	shape := opts.Shape
	if shape == "" {
		shape = ShapePlain
	}
	barStyle := opts.BarStyle
	if barStyle == "" {
		barStyle = BarCells
	}

	width := p.TerminalWidth
	if width <= 0 {
		width = 136
	}
	budget := max(width-2, 20)

	cacheHitPct := opts.CacheHitPct
	if cacheHitPct == nil && opts.Usage != nil && opts.Usage.CacheHitPct != nil {
		cacheHitPct = opts.Usage.CacheHitPct
	}

	// Preserve direct single-line tier rendering when callers pass empty Layout with no Usage and plain shape.
	if opts.Layout == "" && opts.Usage == nil && shape == ShapePlain {
		wideCutoff := 134
		medCutoff := 98
		if opts.HideModel {
			wideCutoff = 98
			medCutoff = 70
		}
		tier := tierNarrow
		if width >= wideCutoff {
			tier = tierWide
		} else if width >= medCutoff {
			tier = tierMedium
		}
		var segs []string
		if !opts.HideModel {
			if s := renderModel(p.Model, p.CycleMode, tier, st, pal); s != "" {
				segs = append(segs, s)
			}
		}
		if s := renderContext(p.ContextWindow, tier, barStyle, st, pal); s != "" {
			segs = append(segs, s)
		}
		if s := renderTokensAndCache(p.ContextWindow, cacheHitPct, tier, st, pal); s != "" {
			segs = append(segs, s)
		}
		if s := renderGeminiQuota(p.Model, p.Quota, tier, barStyle, st, pal, now); s != "" {
			segs = append(segs, s)
		}
		if len(segs) == 0 {
			return pal.Muted + "agy-status ready" + pal.Reset
		}
		sep := pal.Separator + st.Separator + pal.Reset
		return strings.Join(segs, sep)
	}

	layout := opts.Layout
	if layout == "" {
		layout = LayoutAuto
	}

	hasCost := !opts.HideCost && opts.Usage != nil && opts.Usage.HasCost && (opts.Usage.SessionCost > 0 || opts.Usage.TodayCost > 0)
	q5h, qWeekly := SelectGeminiQuotas(p.Model, p.Quota)

	buildSingle := func(tier widthTier) []styledSegment {
		var segs []styledSegment
		if !opts.HideModel {
			if seg, ok := makeModelSegment(p.Model, p.CycleMode, tier, st, pal); ok {
				segs = append(segs, seg)
			}
		}
		if seg, ok := makeContextSegment(p.ContextWindow, tier, barStyle, st, pal); ok {
			segs = append(segs, seg)
		}
		if seg, ok := makeTokensAndCacheSegment(p.ContextWindow, cacheHitPct, tier, st, pal); ok {
			segs = append(segs, seg)
		}
		if hasCost {
			if seg, ok := makeCostSegment(opts.Usage, tier, st, pal); ok {
				segs = append(segs, seg)
			}
		}
		if q5h != nil {
			segs = append(segs, makeQuotaSegment("5h", st.IconQuota5h, *q5h, 5, 0, false, false, tier, barStyle, st, pal, now))
		}
		if qWeekly != nil {
			icon7d := st.IconQuota7d
			if icon7d == "" && q5h == nil {
				icon7d = st.IconQuota
			}
			segs = append(segs, makeQuotaSegment("7d", icon7d, *qWeekly, 7, 0, false, true, tier, barStyle, st, pal, now))
		}
		return segs
	}

	if len(buildSingle(tierWide)) == 0 {
		return pal.Muted + "agy-status ready" + pal.Reset
	}

	if layout == LayoutSingle {
		for _, tier := range []widthTier{tierWide, tierMedium, tierNarrow} {
			line := frameStyledSegments(buildSingle(tier), shape, opts.ASCII, st, pal)
			if visibleWidth(line) <= budget || tier == tierNarrow {
				return line
			}
		}
	}

	if layout == LayoutAuto {
		single := frameStyledSegments(buildSingle(tierWide), shape, opts.ASCII, st, pal)
		if visibleWidth(single) <= budget {
			return single
		}
	}

	// Full column-aligned 2-row grid:
	//   Normal (3x2):
	//     Row 1: [Model]                  | [Context]           | [5h Quota]
	//     Row 2: [Cost]                   | [Tokens · Cache]    | [7d Quota]
	//   Without cost (3x2):
	//     Row 1: [Model]                  | [Context]           | [5h Quota]
	//     Row 2: [Tokens]                 | [Cache]             | [7d Quota]
	//   Stack / HideModel (2x2):
	//     Row 1: [Context]                | [5h Quota]
	//     Row 2: [Tokens · Cache · Cost]  | [7d Quota]
	alignBars := q5h != nil && qWeekly != nil && (barStyle == BarCells || barStyle == BarThin)
	alignPair := q5h != nil && qWeekly != nil

	buildAlignedGrid := func(leftTier, quotaTier widthTier) (string, string) {
		var r1, r2 []styledSegment

		if !opts.HideModel {
			c1r1, ok11 := makeModelSegment(p.Model, p.CycleMode, leftTier, st, pal)
			c2r1, ok21 := makeContextSegment(p.ContextWindow, leftTier, barStyle, st, pal)

			var c1r2, c2r2 styledSegment
			var ok12, ok22 bool
			if hasCost {
				c1r2, ok12 = makeCostSegment(opts.Usage, leftTier, st, pal)
				c2r2, ok22 = makeTokensAndCacheSegment(p.ContextWindow, cacheHitPct, leftTier, st, pal)
			} else {
				c1r2, ok12 = makeTokenCountSegment(p.ContextWindow, leftTier, st, pal)
				c2r2, ok22 = makeCacheOnlySegment(p.ContextWindow, cacheHitPct, leftTier, st, pal)
			}

			if ok11 || ok12 {
				r1 = append(r1, c1r1)
				r2 = append(r2, c1r2)
			}
			if ok21 || ok22 {
				r1 = append(r1, c2r1)
				r2 = append(r2, c2r2)
			}
		} else {
			c1r1, ok11 := makeContextSegment(p.ContextWindow, leftTier, barStyle, st, pal)
			c1r2, ok12 := makeTokensCacheCostSegment(p.ContextWindow, cacheHitPct, opts.Usage, hasCost, leftTier, st, pal)
			if ok11 || ok12 {
				r1 = append(r1, c1r1)
				r2 = append(r2, c1r2)
			}
		}

		if q5h != nil || qWeekly != nil {
			var q1, q2 styledSegment
			if q5h != nil {
				padBar := 0
				if alignBars && quotaTier != tierNarrow {
					padBar = 2 // 5 cells + 2 spaces aligns vertically with 7 cells
				}
				q1 = makeQuotaSegment("5h", st.IconQuota5h, *q5h, 5, padBar, alignPair, false, quotaTier, barStyle, st, pal, now)
			}
			if qWeekly != nil {
				icon7d := st.IconQuota7d
				if icon7d == "" && q5h == nil {
					icon7d = st.IconQuota
				}
				q2 = makeQuotaSegment("7d", icon7d, *qWeekly, 7, 0, alignPair, true, quotaTier, barStyle, st, pal, now)
			}
			r1 = append(r1, q1)
			r2 = append(r2, q2)
		}

		return formatAlignedRows(r1, r2, shape, opts.ASCII, st, pal)
	}

	tierPairs := [][2]widthTier{
		{tierWide, tierWide},
		{tierMedium, tierWide},
		{tierMedium, tierMedium},
		{tierNarrow, tierMedium},
		{tierNarrow, tierNarrow},
	}
	var bestR1, bestR2 string
	for _, pair := range tierPairs {
		r1, r2 := buildAlignedGrid(pair[0], pair[1])
		bestR1, bestR2 = r1, r2
		if visibleWidth(r1) <= budget && visibleWidth(r2) <= budget {
			break
		}
	}

	if bestR1 == "" {
		return bestR2
	}
	if bestR2 == "" {
		return bestR1
	}
	return bestR1 + "\n" + bestR2
}

// formatAlignedRows pads EVERY column across Row 1 and Row 2 to identical visible widths
// so vertical dividers (plain), pill edges (pill), and arrows (powerline) align column-by-column.
func formatAlignedRows(r1, r2 []styledSegment, shape Shape, ascii bool, st Style, pal Palette) (string, string) {
	n := max(len(r1), len(r2))
	if n == 0 {
		return "", ""
	}
	for len(r1) < n {
		r1 = append(r1, styledSegment{})
	}
	for len(r2) < n {
		r2 = append(r2, styledSegment{})
	}

	hasRow1 := false
	hasRow2 := false
	for i := range n {
		if r1[i].text != "" {
			hasRow1 = true
		}
		if r2[i].text != "" {
			hasRow2 = true
		}
	}
	if !hasRow1 {
		return "", frameStyledSegments(nonEmptySegments(r2), shape, ascii, st, pal)
	}
	if !hasRow2 {
		return frameStyledSegments(nonEmptySegments(r1), shape, ascii, st, pal), ""
	}

	// Pad each column i so both rows share identical column widths.
	colW := make([]int, n)
	for i := range n {
		colW[i] = max(visibleWidth(r1[i].text), visibleWidth(r2[i].text))
		if r1[i].text != "" {
			if diff := colW[i] - visibleWidth(r1[i].text); diff > 0 {
				pad := strings.Repeat(" ", diff)
				r1[i].text += pad
				r1[i].plText += pad
			}
		}
		if r2[i].text != "" {
			if diff := colW[i] - visibleWidth(r2[i].text); diff > 0 {
				pad := strings.Repeat(" ", diff)
				r2[i].text += pad
				r2[i].plText += pad
			}
		}
	}

	// If any row has an empty slot in a column (e.g., single quota bucket), fill with transparent spaces
	// matching the framed width of that column so subsequent columns remain aligned.
	line1 := frameAlignedRow(r1, colW, shape, ascii, st, pal)
	line2 := frameAlignedRow(r2, colW, shape, ascii, st, pal)
	return strings.TrimRight(line1, " "), strings.TrimRight(line2, " ")
}

func nonEmptySegments(segs []styledSegment) []styledSegment {
	var out []styledSegment
	for _, s := range segs {
		if s.text != "" {
			out = append(out, s)
		}
	}
	return out
}

func frameAlignedRow(segs []styledSegment, colW []int, shape Shape, ascii bool, st Style, pal Palette) string {
	// Fast path when every column in the row is populated.
	allPresent := true
	for _, s := range segs {
		if s.text == "" {
			allPresent = false
			break
		}
	}
	if allPresent {
		return frameStyledSegments(segs, shape, ascii, st, pal)
	}

	// When a column is empty on one row (e.g. only 5h or only 7d exists), emit aligned blank space.
	switch shape {
	case ShapePlain:
		parts := make([]string, len(segs))
		for i, s := range segs {
			if s.text != "" {
				parts[i] = s.text
			} else {
				parts[i] = strings.Repeat(" ", colW[i])
			}
		}
		// Trim trailing empty columns cleanly.
		last := len(segs) - 1
		for last >= 0 && segs[last].text == "" {
			last--
		}
		if last < 0 {
			return ""
		}
		sep := pal.Separator + st.Separator + pal.Reset
		return strings.Join(parts[:last+1], sep)

	case ShapePill:
		last := len(segs) - 1
		for last >= 0 && segs[last].text == "" {
			last--
		}
		if last < 0 {
			return ""
		}
		parts := make([]string, last+1)
		for i := 0; i <= last; i++ {
			if segs[i].text != "" {
				parts[i] = frameStyledSegments([]styledSegment{segs[i]}, ShapePill, ascii, st, pal)
			} else {
				extra := 4 // pill caps + inner spaces
				if ascii {
					extra = 2
				}
				parts[i] = strings.Repeat(" ", colW[i]+extra)
			}
		}
		return strings.Join(parts, " ")

	case ShapePowerline:
		return frameStyledSegments(nonEmptySegments(segs), ShapePowerline, ascii, st, pal)

	default:
		return frameStyledSegments(nonEmptySegments(segs), shape, ascii, st, pal)
	}
}

func frameStyledSegments(segments []styledSegment, shape Shape, ascii bool, st Style, pal Palette) string {
	if len(segments) == 0 {
		return ""
	}
	switch shape {
	case ShapePill:
		if ascii {
			wrapped := make([]string, len(segments))
			for i, seg := range segments {
				wrapped[i] = pal.Separator + st.PillLeft + pal.Reset + seg.text + pal.Separator + st.PillRight + pal.Reset
			}
			return strings.Join(wrapped, " ")
		}
		wrapped := make([]string, len(segments))
		for i, seg := range segments {
			pillBg := mixRGB(seg.accent, pal.BaseBg, 0.22)
			bgSeq := pillBg.bg()
			capFg := pillBg.fg()
			inner := injectSegmentBg(seg.text, bgSeq, pal.Reset)
			wrapped[i] = capFg + st.PillLeft + bgSeq + " " + inner + " " + pal.Reset + capFg + st.PillRight + pal.Reset
		}
		return strings.Join(wrapped, " ")

	case ShapePowerline:
		if ascii {
			texts := make([]string, len(segments))
			for i, seg := range segments {
				texts[i] = seg.text
			}
			sep := pal.Separator + " " + st.PowerlineArrow + " " + pal.Reset
			return strings.Join(texts, sep)
		}
		accents := make([]rgbColor, len(segments))
		for i, seg := range segments {
			acc := seg.accent
			if i > 0 && acc == accents[i-1] {
				acc = mixRGB(acc, pal.BaseBg, 0.82)
			}
			accents[i] = acc
		}
		var b strings.Builder
		for i, seg := range segments {
			cur := accents[i]
			curBg := cur.bg()
			body := seg.plText
			if body == "" {
				body = seg.text
			}
			inner := injectSegmentBg(body, curBg, pal.Reset)
			b.WriteString(curBg)
			b.WriteByte(' ')
			b.WriteString(inner)
			b.WriteByte(' ')
			b.WriteString(pal.Reset)
			if i+1 < len(segments) {
				next := accents[i+1]
				b.WriteString(cur.fg())
				b.WriteString(next.bg())
				b.WriteString(st.PowerlineArrow)
				b.WriteString(pal.Reset)
			} else {
				b.WriteString(cur.fg())
				b.WriteString(st.PowerlineArrow)
				b.WriteString(pal.Reset)
			}
		}
		return b.String()

	default:
		texts := make([]string, len(segments))
		for i, seg := range segments {
			texts[i] = seg.text
		}
		sep := pal.Separator + st.Separator + pal.Reset
		return strings.Join(texts, sep)
	}
}

func injectSegmentBg(seg, bg, reset string) string {
	if seg == "" || bg == "" {
		return seg
	}
	return strings.ReplaceAll(seg, reset, reset+bg)
}

func makeModelSegment(model *ModelInfo, cycleMode string, tier widthTier, st Style, pal Palette) (styledSegment, bool) {
	text := renderModel(model, cycleMode, tier, st, pal)
	if text == "" {
		return styledSegment{}, false
	}
	accent := pal.AccentModel
	plText := renderModel(model, cycleMode, tier, st, powerlineInkPalette(pal, accent))
	return styledSegment{text: text, plText: plText, accent: accent}, true
}

func makeContextSegment(cw *ContextWindow, tier widthTier, barStyle QuotaBarStyle, st Style, pal Palette) (styledSegment, bool) {
	text := renderContext(cw, tier, barStyle, st, pal)
	if text == "" {
		return styledSegment{}, false
	}
	pct := clampFloat(cw.UsedPercentage, 0, 100)
	accent := pal.AccentContext
	switch {
	case pct >= 90:
		accent = pal.AccentCrit
	case pct >= 70:
		accent = pal.AccentWarn
	}
	plText := renderContext(cw, tier, barStyle, st, powerlineInkPalette(pal, accent))
	return styledSegment{text: text, plText: plText, accent: accent}, true
}

func makeTokenCountSegment(cw *ContextWindow, tier widthTier, st Style, pal Palette) (styledSegment, bool) {
	text := renderTokenCounts(cw, tier, st, pal)
	if text == "" {
		return styledSegment{}, false
	}
	accent := pal.AccentTokens
	plText := renderTokenCounts(cw, tier, st, powerlineInkPalette(pal, accent))
	return styledSegment{text: text, plText: plText, accent: accent}, true
}

func makeCacheOnlySegment(cw *ContextWindow, cacheHitPct *float64, tier widthTier, st Style, pal Palette) (styledSegment, bool) {
	if cw == nil {
		return styledSegment{}, false
	}
	text := renderCache(cw.CurrentUsage, cacheHitPct, tier, st, pal)
	if text == "" {
		return styledSegment{}, false
	}
	pct := 100.0
	if cacheHitPct != nil {
		pct = clampFloat(*cacheHitPct, 0, 100)
	} else if p, ok := calcCacheHitRate(cw.CurrentUsage); ok {
		pct = p
	}
	accent := pal.AccentCache
	switch {
	case pct < 30:
		accent = pal.AccentCrit
	case pct < 70:
		accent = pal.AccentWarn
	}
	plText := renderCache(cw.CurrentUsage, cacheHitPct, tier, st, powerlineInkPalette(pal, accent))
	return styledSegment{text: text, plText: plText, accent: accent}, true
}

func makeTokensAndCacheSegment(cw *ContextWindow, cacheHitPct *float64, tier widthTier, st Style, pal Palette) (styledSegment, bool) {
	text := renderTokensAndCache(cw, cacheHitPct, tier, st, pal)
	if text == "" {
		return styledSegment{}, false
	}
	accent := pal.AccentTokens
	plText := renderTokensAndCache(cw, cacheHitPct, tier, st, powerlineInkPalette(pal, accent))
	return styledSegment{text: text, plText: plText, accent: accent}, true
}

func makeTokensCacheCostSegment(cw *ContextWindow, cacheHitPct *float64, u *UsageSummary, hasCost bool, tier widthTier, st Style, pal Palette) (styledSegment, bool) {
	buildWith := func(p Palette) string {
		var parts []string
		if tc := renderTokensAndCache(cw, cacheHitPct, tier, st, p); tc != "" {
			parts = append(parts, tc)
		}
		if hasCost {
			if cs := renderCost(u, tier, st, p); cs != "" {
				parts = append(parts, cs)
			}
		}
		if len(parts) == 0 {
			return ""
		}
		return strings.Join(parts, p.Muted+st.MidDot+p.Reset)
	}
	text := buildWith(pal)
	if text == "" {
		return styledSegment{}, false
	}
	accent := pal.AccentTokens
	if hasCost && u != nil && u.HighTurnCost {
		accent = pal.AccentCrit
	}
	plText := buildWith(powerlineInkPalette(pal, accent))
	return styledSegment{text: text, plText: plText, accent: accent}, true
}

func makeCostSegment(u *UsageSummary, tier widthTier, st Style, pal Palette) (styledSegment, bool) {
	text := renderCost(u, tier, st, pal)
	if text == "" {
		return styledSegment{}, false
	}
	accent := pal.AccentCost
	if u.HighTurnCost {
		accent = pal.AccentCrit
	}
	plText := renderCost(u, tier, st, powerlineInkPalette(pal, accent))
	return styledSegment{text: text, plText: plText, accent: accent}, true
}

func makeQuotaSegment(label, icon string, b QuotaBucket, barWidth, barPadSpaces int, alignPct, isWeekly bool, tier widthTier, barStyle QuotaBarStyle, st Style, pal Palette, now time.Time) styledSegment {
	normalAccent := pal.AccentQuota5h
	if isWeekly {
		normalAccent = pal.AccentQuota7d
	}
	accent := normalAccent
	if b.RemainingFraction != nil {
		remPct := clampFloat(*b.RemainingFraction*100.0, 0, 100)
		switch {
		case remPct <= 20:
			accent = pal.AccentCrit
		case remPct <= 50:
			accent = pal.AccentWarn
		}
	} else if b.RemainingAmount != nil && *b.RemainingAmount <= 0 {
		accent = pal.AccentCrit
	}

	iconColor := pal.Quota5h
	if isWeekly {
		iconColor = pal.Quota7d
	}
	if b.RemainingFraction != nil {
		iconColor = quotaColorFor(*b.RemainingFraction*100.0, isWeekly, pal)
	}

	prefix := ""
	if icon != "" {
		prefix = iconColor + icon + pal.Reset
	}
	text := prefix + formatQuotaPartAligned(label, b, barWidth, barPadSpaces, alignPct, isWeekly, tier, barStyle, st, pal, now)

	plPal := powerlineInkPalette(pal, accent)
	plPrefix := ""
	if icon != "" {
		plPrefix = plPal.QuotaIcon + icon + plPal.Reset
	}
	plText := plPrefix + formatQuotaPartAligned(label, b, barWidth, barPadSpaces, alignPct, isWeekly, tier, barStyle, st, plPal, now)
	return styledSegment{text: text, plText: plText, accent: accent}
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
		b.WriteString(pal.Muted)
		b.WriteString(st.MidDot)
		b.WriteString(pal.Reset)
		b.WriteString(effortColor(effort, pal))
		b.WriteString(effort)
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

func renderContext(cw *ContextWindow, tier widthTier, barStyle QuotaBarStyle, st Style, pal Palette) string {
	if cw == nil {
		return ""
	}

	pct := clampFloat(cw.UsedPercentage, 0, 100)
	color := contextColor(pct, pal)
	prefix := ""
	if barStyle == BarRing && len(st.RingGlyphs) > 0 {
		prefix = renderRingGlyph(pct, color, st, pal) + " "
	} else if st.IconContext != "" {
		prefix = pal.ContextIcon + st.IconContext + pal.Reset
	}

	tokenSpan := ""
	if cw.ContextWindowSize > 0 {
		usedTokens := int64(math.Round(pct / 100.0 * float64(cw.ContextWindowSize)))
		tokenSpan = formatTokensCompact(usedTokens) + "/" + formatTokensCompact(cw.ContextWindowSize)
	}

	renderCtxBar := func(width int) string {
		switch barStyle {
		case BarNone, BarRing:
			return ""
		case BarThin:
			return renderTrackBar(pct, width, color, st.BarLeft, st.BarRight, st.ThinFilled, st.ThinEmpty, pal)
		default:
			return renderTrackBar(pct, width, color, st.BarLeft, st.BarRight, st.QuotaFilled, st.QuotaEmpty, pal)
		}
	}

	switch tier {
	case tierWide:
		bar := renderCtxBar(8)
		if bar != "" {
			base := fmt.Sprintf("%s%s%.1f%%%s %s", prefix, color, pct, pal.Reset, bar)
			if tokenSpan != "" {
				base += " " + pal.Subtext + tokenSpan + pal.Reset
			}
			return base
		}
		base := fmt.Sprintf("%s%s%.1f%%%s", prefix, color, pct, pal.Reset)
		if tokenSpan != "" {
			base += pal.Muted + st.MidDot + pal.Reset + pal.Subtext + tokenSpan + pal.Reset
		}
		return base
	case tierMedium:
		bar := renderCtxBar(5)
		if bar != "" {
			base := fmt.Sprintf("%s%s%.0f%%%s %s", prefix, color, pct, pal.Reset, bar)
			if tokenSpan != "" {
				base += " " + pal.Subtext + tokenSpan + pal.Reset
			}
			return base
		}
		base := fmt.Sprintf("%s%s%.0f%%%s", prefix, color, pct, pal.Reset)
		if tokenSpan != "" {
			base += pal.Muted + st.MidDot + pal.Reset + pal.Subtext + tokenSpan + pal.Reset
		}
		return base
	default:
		return fmt.Sprintf("%s%s%.0f%%%s", prefix, color, pct, pal.Reset)
	}
}

func renderTokenCounts(cw *ContextWindow, tier widthTier, st Style, pal Palette) string {
	if cw == nil || (cw.TotalInputTokens <= 0 && cw.TotalOutputTokens <= 0) {
		return ""
	}
	switch tier {
	case tierWide:
		prefix := ""
		if st.IconToken != "" {
			prefix = pal.TokenIcon + st.IconToken + pal.Reset
		}
		return fmt.Sprintf("%s%s%s%s%s %s%s%s%s",
			prefix,
			pal.TokenIn, st.IconIn, formatTokens(cw.TotalInputTokens), pal.Reset,
			pal.TokenOut, st.IconOut, formatTokens(cw.TotalOutputTokens), pal.Reset,
		)
	case tierMedium:
		prefix := ""
		if st.IconToken != "" {
			prefix = pal.TokenIcon + st.IconToken + pal.Reset
		}
		return fmt.Sprintf("%s%s%s%s/%s%s%s",
			prefix,
			pal.TokenIn, formatTokensCompact(cw.TotalInputTokens),
			pal.Muted,
			pal.TokenOut, formatTokensCompact(cw.TotalOutputTokens), pal.Reset,
		)
	default:
		return fmt.Sprintf("%s%s%s/%s%s%s",
			pal.TokenIn, formatTokensCompact(cw.TotalInputTokens),
			pal.Muted,
			pal.TokenOut, formatTokensCompact(cw.TotalOutputTokens), pal.Reset,
		)
	}
}

func renderTokensAndCache(cw *ContextWindow, cacheHitPct *float64, tier widthTier, st Style, pal Palette) string {
	if cw == nil {
		return ""
	}

	var parts []string
	if tok := renderTokenCounts(cw, tier, st, pal); tok != "" {
		parts = append(parts, tok)
	}
	if cacheSeg := renderCache(cw.CurrentUsage, cacheHitPct, tier, st, pal); cacheSeg != "" {
		parts = append(parts, cacheSeg)
	}
	if len(parts) == 0 {
		return ""
	}
	return strings.Join(parts, pal.Muted+st.MidDot+pal.Reset)
}

func renderCost(u *UsageSummary, tier widthTier, st Style, pal Palette) string {
	if u == nil || !u.HasCost {
		return ""
	}
	sess := max(u.SessionCost, 0)
	today := max(u.TodayCost, 0)
	if sess <= 0 && today <= 0 {
		return ""
	}

	showToday := today > 0 && (sess <= 0 || today > sess+0.005)

	var b strings.Builder
	if st.IconCost != "" {
		b.WriteString(pal.CostIcon)
		b.WriteString(st.IconCost)
		b.WriteString(pal.Reset)
	}
	switch tier {
	case tierWide:
		if sess > 0 {
			b.WriteString(pal.CostSession)
			b.WriteString(formatUSD(sess))
			b.WriteString(pal.Reset)
		}
		if showToday {
			if sess > 0 {
				b.WriteString(pal.Muted)
				b.WriteString(st.MidDot)
				b.WriteString(pal.Reset)
			}
			b.WriteString(pal.CostToday)
			b.WriteString(formatUSD(today))
			b.WriteString(" today")
			b.WriteString(pal.Reset)
		}
		if u.HighTurnCost {
			b.WriteByte(' ')
			b.WriteString(pal.CostAlert)
			b.WriteByte('!')
			b.WriteString(formatUSD(u.LastTurnCost))
			b.WriteString(pal.Reset)
		}
	case tierMedium:
		if sess > 0 {
			b.WriteString(pal.CostSession)
			b.WriteString(formatUSD(sess))
			b.WriteString(pal.Reset)
		}
		if showToday {
			if sess > 0 {
				b.WriteString(pal.Muted)
				b.WriteByte('/')
				b.WriteString(pal.Reset)
			}
			b.WriteString(pal.CostToday)
			b.WriteString(formatUSDCompact(today))
			b.WriteByte('d')
			b.WriteString(pal.Reset)
		}
		if u.HighTurnCost {
			b.WriteString(pal.CostAlert)
			b.WriteByte('!')
			b.WriteString(pal.Reset)
		}
	default:
		if sess > 0 {
			b.WriteString(pal.CostSession)
			b.WriteString(formatUSDCompact(sess))
			b.WriteString(pal.Reset)
		} else {
			b.WriteString(pal.CostToday)
			b.WriteString(formatUSDCompact(today))
			b.WriteByte('d')
			b.WriteString(pal.Reset)
		}
		if u.HighTurnCost {
			b.WriteString(pal.CostAlert)
			b.WriteByte('!')
			b.WriteString(pal.Reset)
		}
	}
	return b.String()
}

// renderCache displays cache hit percentage directly as a crisp numeric indicator without progress bars.
func renderCache(cu *CurrentUsage, cacheHitPct *float64, tier widthTier, st Style, pal Palette) string {
	var pct float64
	var ok bool
	if cacheHitPct != nil {
		pct = clampFloat(*cacheHitPct, 0, 100)
		ok = true
	} else {
		pct, ok = calcCacheHitRate(cu)
	}
	if !ok {
		return ""
	}
	cc := cacheColor(pct, pal)
	icon := st.IconCache
	if tier == tierNarrow && st.BarLeft != "" {
		icon = "c:"
	}
	return fmt.Sprintf("%s%s%s%s%.0f%%%s",
		pal.CacheIcon, icon, pal.Reset,
		cc, pct, pal.Reset,
	)
}

func renderGeminiQuota(model *ModelInfo, quotas map[string]QuotaBucket, tier widthTier, barStyle QuotaBarStyle, st Style, pal Palette, now time.Time) string {
	q5h, qWeekly := SelectGeminiQuotas(model, quotas)
	if q5h == nil && qWeekly == nil {
		return ""
	}

	var parts []string
	if q5h != nil {
		parts = append(parts, formatQuotaPartAligned("5h", *q5h, 5, 0, false, false, tier, barStyle, st, pal, now))
	}
	if qWeekly != nil {
		parts = append(parts, formatQuotaPartAligned("7d", *qWeekly, 7, 0, false, true, tier, barStyle, st, pal, now))
	}

	prefix := ""
	if st.IconQuota != "" {
		prefix = pal.QuotaIcon + st.IconQuota + pal.Reset
	}
	return prefix + strings.Join(parts, " ")
}

func formatQuotaPartAligned(label string, b QuotaBucket, barWidth, barPadSpaces int, alignPct, isWeekly bool, tier widthTier, barStyle QuotaBarStyle, st Style, pal Palette, now time.Time) string {
	resetSec := resolveResetSeconds(b, now)

	if b.RemainingFraction != nil {
		pct := clampFloat(*b.RemainingFraction*100.0, 0, 100)
		color := quotaColorFor(pct, isWeekly, pal)

		if tier == tierNarrow {
			if alignPct {
				return fmt.Sprintf("%s%s:%s%3.0f%%%s", pal.Subtext, label, color, pct, pal.Reset)
			}
			return fmt.Sprintf("%s%s:%s%.0f%%%s", pal.Subtext, label, color, pct, pal.Reset)
		}

		bar := renderQuotaBarStyled(pct, barWidth, color, barStyle, st, pal)
		if bar != "" && barPadSpaces > 0 {
			bar += strings.Repeat(" ", barPadSpaces)
		}

		pctStr := fmt.Sprintf("%.0f%%", pct)
		if alignPct {
			pctStr = fmt.Sprintf("%3.0f%%", pct)
		}

		var part string
		if bar != "" {
			part = fmt.Sprintf("%s%s%s %s %s%s%s", pal.Subtext, label, pal.Reset, bar, color, pctStr, pal.Reset)
		} else {
			part = fmt.Sprintf("%s%s%s %s%s%s", pal.Subtext, label, pal.Reset, color, pctStr, pal.Reset)
		}

		if tier == tierWide && resetSec > 0 {
			if cd := formatCountdown(resetSec); cd != "" {
				part += pal.Muted + st.MidDot + cd + pal.Reset
			}
		}
		return part
	}

	amt := *b.RemainingAmount
	color := pal.Quota5h
	if isWeekly {
		color = pal.Quota7d
	}
	if amt <= 0 {
		color = pal.Red
	}
	part := fmt.Sprintf("%s%s:%s%s%s", pal.Subtext, label, color, formatAmount(amt), pal.Reset)
	if tier == tierWide && resetSec > 0 {
		if cd := formatCountdown(resetSec); cd != "" {
			part += pal.Muted + st.MidDot + cd + pal.Reset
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

func quotaFilledCount(remPct float64, width int) int {
	remPct = clampFloat(remPct, 0, 100)
	remFrac := remPct / 100.0
	switch {
	case remPct <= 0:
		return 0
	case remPct >= 99.5:
		return width
	case width > 1:
		return min(max(int(math.Round(remFrac*float64(width))), 1), width-1)
	default:
		return int(math.Round(remFrac))
	}
}

func renderRingGlyph(pct float64, color string, st Style, pal Palette) string {
	n := len(st.RingGlyphs)
	if n == 0 {
		return ""
	}
	pct = clampFloat(pct, 0, 100)
	var idx int
	switch {
	case pct <= 0.5:
		idx = 0
	case pct >= 96:
		idx = n - 1
	case n > 2:
		// Map (0.5, 96) across interior steps 1 .. n-2 so non-empty never shows 0% and non-full never shows 100%.
		inner := float64(n - 2)
		idx = 1 + min(max(int(math.Floor((pct/96.0)*inner)), 0), n-3)
	default:
		idx = min(max(int(math.Round(pct/100.0*float64(n-1))), 0), n-1)
	}
	return color + st.RingGlyphs[idx] + pal.Reset
}

func renderQuotaBarStyled(remPct float64, width int, color string, barStyle QuotaBarStyle, st Style, pal Palette) string {
	switch barStyle {
	case BarNone:
		return ""
	case BarRing:
		return renderRingGlyph(remPct, color, st, pal)
	case BarThin:
		return renderQuotaGlyphBar(remPct, width, color, st.ThinFilled, st.ThinEmpty, st, pal)
	default:
		return renderQuotaBar(remPct, width, color, st, pal)
	}
}

// renderQuotaBar draws segmented discrete cell blocks (5 for 5h, 7 for 7d).
func renderQuotaBar(remPct float64, width int, color string, st Style, pal Palette) string {
	return renderQuotaGlyphBar(remPct, width, color, st.QuotaFilled, st.QuotaEmpty, st, pal)
}

func renderQuotaGlyphBar(remPct float64, width int, color, filledChar, emptyChar string, st Style, pal Palette) string {
	if width <= 0 {
		return ""
	}
	filled := quotaFilledCount(remPct, width)

	var b strings.Builder
	if st.BarLeft != "" {
		b.WriteString(pal.Muted)
		b.WriteString(st.BarLeft)
		b.WriteString(pal.Reset)
	}

	prevStyle := ""
	for i := range width {
		cellStyle := pal.TrackEmpty
		cellChar := emptyChar
		if i < filled {
			cellStyle = color
			cellChar = filledChar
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

func formatUSD(v float64) string {
	v = max(v, 0)
	if v > 0 && v < 0.01 {
		return "<$0.01"
	}
	if v >= 100 {
		return fmt.Sprintf("$%.0f", v)
	}
	return fmt.Sprintf("$%.2f", v)
}

func formatUSDCompact(v float64) string {
	v = max(v, 0)
	if v > 0 && v < 0.01 {
		return "<$0.01"
	}
	if v >= 100 {
		return fmt.Sprintf("$%.0f", v)
	}
	if v >= 10 {
		return fmt.Sprintf("$%.1f", v)
	}
	return fmt.Sprintf("$%.2f", v)
}

func formatAmount(v float64) string {
	if math.Abs(v-math.Round(v)) < 0.05 {
		return fmt.Sprintf("%.0f", v)
	}
	return fmt.Sprintf("%.1f", v)
}

// visibleWidth returns the approximate terminal column width of s after ignoring ANSI SGR escapes.
func visibleWidth(s string) int {
	width := 0
	for i := 0; i < len(s); {
		if s[i] == '\x1b' && i+1 < len(s) && s[i+1] == '[' {
			j := i + 2
			for j < len(s) && s[j] != 'm' {
				j++
			}
			if j < len(s) {
				i = j + 1
				continue
			}
		}
		r, size := utf8.DecodeRuneInString(s[i:])
		i += size
		if r == utf8.RuneError && size == 1 {
			continue
		}
		if unicode.Is(unicode.Mn, r) || unicode.Is(unicode.Me, r) || unicode.Is(unicode.Cf, r) {
			continue
		}
		if isWideRune(r) {
			width += 2
		} else {
			width++
		}
	}
	return width
}

func isWideRune(r rune) bool {
	return (r >= 0x1100 && r <= 0x115F) ||
		(r >= 0x2E80 && r <= 0xA4CF) ||
		(r >= 0xAC00 && r <= 0xD7A3) ||
		(r >= 0xF900 && r <= 0xFAFF) ||
		(r >= 0xFE10 && r <= 0xFE6F) ||
		(r >= 0xFF00 && r <= 0xFF60) ||
		(r >= 0xFFE0 && r <= 0xFFE6) ||
		(r >= 0x20000 && r <= 0x3FFFF)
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
	case pct >= 90:
		return pal.Red
	case pct >= 70:
		return pal.Yellow
	default:
		if pal.ContextText != "" {
			return pal.ContextText
		}
		return pal.Green
	}
}

func quotaColor(pct float64, pal Palette) string {
	return quotaColorFor(pct, false, pal)
}

func quotaColorFor(pct float64, isWeekly bool, pal Palette) string {
	switch {
	case pct <= 20:
		return pal.Red
	case pct <= 50:
		return pal.Yellow
	default:
		if isWeekly && pal.Quota7d != "" {
			return pal.Quota7d
		}
		if !isWeekly && pal.Quota5h != "" {
			return pal.Quota5h
		}
		return pal.Green
	}
}

func cacheColor(pct float64, pal Palette) string {
	switch {
	case pct >= 70:
		if pal.CacheText != "" {
			return pal.CacheText
		}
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
