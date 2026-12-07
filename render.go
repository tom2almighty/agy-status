package main

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"time"
)

const (
	ansiReset       = "\x1b[0m"
	ansiDim         = "\x1b[90m"
	ansiRed         = "\x1b[31m"
	ansiGreen       = "\x1b[32m"
	ansiYellow      = "\x1b[33m"
	ansiWhite       = "\x1b[37m"
	ansiBrightRed   = "\x1b[91m"
	ansiBrightWhite = "\x1b[97m"

	window5hSeconds int64 = 5 * 3600
	window7dSeconds int64 = 7 * 86400
)

// Style centralizes all icons, progress bar characters, and ring glyphs.
type Style struct {
	IconModel   string
	IconContext string
	IconToken   string
	IconQuota   string
	IconIn      string
	IconOut     string
	BarFilled   string
	BarEmpty    string
	BarLeft     string
	BarRight    string
	PaceMarker  string
	RingGlyphs  []string
	Separator   string
}

var nerdStyle = Style{
	IconModel:   "\uf2db ",     // nf-fa-microchip
	IconContext: "\uf0e4 ",     // nf-fa-tachometer
	IconToken:   "\uf0e7 ",     // nf-fa-bolt
	IconQuota:   "\U000f0674 ", // nf-md-creation
	IconIn:      "↑",
	IconOut:     "↓",
	BarFilled:   "█",
	BarEmpty:    "░",
	BarLeft:     "",
	BarRight:    "",
	PaceMarker:  "┃",
	RingGlyphs: []string{
		"\U000f0766", // nf-md-circle_outline (0%)
		"\U000f0a9e", // nf-md-circle_slice_1
		"\U000f0a9f", // nf-md-circle_slice_2
		"\U000f0aa0", // nf-md-circle_slice_3
		"\U000f0aa1", // nf-md-circle_slice_4
		"\U000f0aa2", // nf-md-circle_slice_5
		"\U000f0aa3", // nf-md-circle_slice_6
		"\U000f0aa4", // nf-md-circle_slice_7
		"\U000f0aa5", // nf-md-circle_slice_8 (100%)
	},
	Separator: " | ",
}

var asciiStyle = Style{
	IconModel:   "",
	IconContext: "CTX ",
	IconToken:   "TOK ",
	IconQuota:   "Gemini ",
	IconIn:      "in:",
	IconOut:     "out:",
	BarFilled:   "#",
	BarEmpty:    ".",
	BarLeft:     "[",
	BarRight:    "]",
	PaceMarker:  "|",
	RingGlyphs:  []string{"○", "◔", "◑", "◕", "●"},
	Separator:   " | ",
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
	if opts.ASCII {
		st = asciiStyle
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
		if seg := renderModel(p.Model, p.CycleMode, tier, st); seg != "" {
			segments = append(segments, seg)
		}
	}

	if seg := renderContext(p.ContextWindow, tier, st); seg != "" {
		segments = append(segments, seg)
	}

	if seg := renderTokens(p.ContextWindow, tier, st); seg != "" {
		segments = append(segments, seg)
	}

	if seg := renderGeminiQuota(p.Model, p.Quota, tier, st, now); seg != "" {
		segments = append(segments, seg)
	}

	if len(segments) == 0 {
		return ansiDim + "agy-status ready" + ansiReset
	}

	sep := ansiDim + st.Separator + ansiReset
	return strings.Join(segments, sep)
}

func renderModel(model *ModelInfo, cycleMode string, tier widthTier, st Style) string {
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

	out := ansiWhite + st.IconModel + name + ansiReset
	if tier == tierWide && cycleMode != "" {
		out += " " + ansiDim + "[" + cycleMode + "]" + ansiReset
	}
	return out
}

func renderContext(cw *ContextWindow, tier widthTier, st Style) string {
	if cw == nil {
		return ""
	}

	pct := clampFloat(cw.UsedPercentage, 0, 100)
	color := contextColor(pct)
	prefix := ""
	if st.IconContext != "" {
		prefix = ansiDim + st.IconContext + ansiReset
	}

	switch tier {
	case tierWide:
		bar := renderColoredBar(pct, 8, color, st)
		base := fmt.Sprintf("%s%s%.1f%%%s %s", prefix, color, pct, ansiReset, bar)
		if cw.ContextWindowSize > 0 {
			usedTokens := int64(math.Round(pct / 100.0 * float64(cw.ContextWindowSize)))
			base += " " + ansiDim + formatTokensCompact(usedTokens) + "/" + formatTokensCompact(cw.ContextWindowSize) + ansiReset
		}
		return base
	case tierMedium:
		bar := renderColoredBar(pct, 5, color, st)
		base := fmt.Sprintf("%s%s%.0f%%%s %s", prefix, color, pct, ansiReset, bar)
		if cw.ContextWindowSize > 0 {
			usedTokens := int64(math.Round(pct / 100.0 * float64(cw.ContextWindowSize)))
			base += " " + ansiDim + formatTokensCompact(usedTokens) + "/" + formatTokensCompact(cw.ContextWindowSize) + ansiReset
		}
		return base
	default:
		return fmt.Sprintf("%s%s%.0f%%%s", prefix, color, pct, ansiReset)
	}
}

func renderTokens(cw *ContextWindow, tier widthTier, st Style) string {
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
				prefix = ansiDim + st.IconToken + ansiReset
			}
			parts = append(parts, fmt.Sprintf("%s%s%s%s%s %s%s%s%s",
				prefix,
				ansiDim, st.IconIn, ansiReset, formatTokens(cw.TotalInputTokens),
				ansiDim, st.IconOut, ansiReset, formatTokens(cw.TotalOutputTokens),
			))
		case tierMedium:
			prefix := ""
			if st.IconToken != "" {
				prefix = ansiDim + st.IconToken + ansiReset
			}
			parts = append(parts, fmt.Sprintf("%s%s/%s",
				prefix,
				formatTokensCompact(cw.TotalInputTokens),
				formatTokensCompact(cw.TotalOutputTokens),
			))
		default:
			parts = append(parts, fmt.Sprintf("%s/%s",
				formatTokensCompact(cw.TotalInputTokens),
				formatTokensCompact(cw.TotalOutputTokens),
			))
		}
	}

	if cachePct, ok := calcCacheHitRate(cw.CurrentUsage); ok {
		cc := cacheColor(cachePct)
		ring := renderRing(cachePct, cc, st)
		parts = append(parts, fmt.Sprintf("%s %s%.0f%%%s", ring, cc, cachePct, ansiReset))
	}

	return strings.Join(parts, " ")
}

func renderGeminiQuota(model *ModelInfo, quotas map[string]QuotaBucket, tier widthTier, st Style, now time.Time) string {
	q5h, qWeekly := SelectGeminiQuotas(model, quotas)
	if q5h == nil && qWeekly == nil {
		return ""
	}

	var parts []string
	if q5h != nil {
		parts = append(parts, formatQuotaPart("5h", *q5h, window5hSeconds, tier, st, now))
	}
	if qWeekly != nil {
		parts = append(parts, formatQuotaPart("7d", *qWeekly, window7dSeconds, tier, st, now))
	}

	prefix := ""
	if st.IconQuota != "" {
		prefix = ansiDim + st.IconQuota + ansiReset
	}
	return prefix + strings.Join(parts, " ")
}

func formatQuotaPart(label string, b QuotaBucket, windowSec int64, tier widthTier, st Style, now time.Time) string {
	resetSec := resolveResetSeconds(b, now)

	if b.RemainingFraction != nil {
		pct := clampFloat(*b.RemainingFraction*100.0, 0, 100)
		color := quotaColor(pct)

		if tier == tierNarrow {
			return fmt.Sprintf("%s%s:%.0f%%%s", color, label, pct, ansiReset)
		}

		barWidth := 5
		if tier == tierWide {
			barWidth = 8
		}
		bar := renderQuotaBar(pct, barWidth, color, resetSec, windowSec, st)
		part := fmt.Sprintf("%s%s%s %s %s%.0f%%%s", ansiDim, label, ansiReset, bar, color, pct, ansiReset)
		if tier == tierWide && resetSec > 0 {
			if cd := formatCountdown(resetSec); cd != "" {
				part += ansiDim + "(" + cd + ")" + ansiReset
			}
		}
		return part
	}

	amt := *b.RemainingAmount
	color := ansiGreen
	if amt <= 0 {
		color = ansiRed
	}
	part := fmt.Sprintf("%s%s:%s%s", color, label, formatAmount(amt), ansiReset)
	if tier == tierWide && resetSec > 0 {
		if cd := formatCountdown(resetSec); cd != "" {
			part += ansiDim + "(" + cd + ")" + ansiReset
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

// renderColoredBar draws a colored filled/dim empty progress bar.
func renderColoredBar(pct float64, width int, color string, st Style) string {
	return renderQuotaBar(pct, width, color, 0, 0, st)
}

// renderQuotaBar draws a colored progress bar with an optional vertical time-pace marker.
func renderQuotaBar(remPct float64, width int, color string, resetSec int64, windowSec int64, st Style) string {
	if width <= 0 {
		return ""
	}
	remFrac := clampFloat(remPct, 0, 100) / 100.0
	filled := int(math.Round(remFrac * float64(width)))
	if filled < 0 {
		filled = 0
	}
	if filled > width {
		filled = width
	}

	showPace := false
	paceIdx := 0
	paceColor := ansiBrightWhite
	if resetSec > 0 && windowSec > 0 && resetSec <= windowSec {
		timeLeftFrac := clampFloat(float64(resetSec)/float64(windowSec), 0, 1)
		if !(remFrac >= 0.995 && timeLeftFrac >= 0.98) {
			showPace = true
			paceIdx = int(math.Round(timeLeftFrac * float64(width-1)))
			if paceIdx < 0 {
				paceIdx = 0
			}
			if paceIdx >= width {
				paceIdx = width - 1
			}
			if remFrac < timeLeftFrac {
				paceColor = ansiBrightRed
			}
		}
	}

	var b strings.Builder
	if st.BarLeft != "" {
		b.WriteString(ansiDim)
		b.WriteString(st.BarLeft)
		b.WriteString(ansiReset)
	}

	prevColor := ""
	for i := 0; i < width; i++ {
		var cellColor, cellChar string
		if showPace && i == paceIdx {
			cellColor = paceColor
			cellChar = st.PaceMarker
		} else if i < filled {
			cellColor = color
			cellChar = st.BarFilled
		} else {
			cellColor = ansiDim
			cellChar = st.BarEmpty
		}
		if cellColor != prevColor {
			if prevColor != "" {
				b.WriteString(ansiReset)
			}
			b.WriteString(cellColor)
			prevColor = cellColor
		}
		b.WriteString(cellChar)
	}
	if prevColor != "" {
		b.WriteString(ansiReset)
	}

	if st.BarRight != "" {
		b.WriteString(ansiDim)
		b.WriteString(st.BarRight)
		b.WriteString(ansiReset)
	}
	return b.String()
}

// renderRing maps a percentage [0, 100] onto radial chart glyphs without snapping non-100% values to solid full.
func renderRing(pct float64, color string, st Style) string {
	if len(st.RingGlyphs) == 0 {
		return ""
	}
	pct = clampFloat(pct, 0, 100)
	if pct <= 0 || len(st.RingGlyphs) == 1 {
		return color + st.RingGlyphs[0] + ansiReset
	}
	if pct >= 97 || len(st.RingGlyphs) == 2 {
		return color + st.RingGlyphs[len(st.RingGlyphs)-1] + ansiReset
	}
	inner := len(st.RingGlyphs) - 2
	idx := int(math.Ceil(pct / 97.0 * float64(inner)))
	if idx < 1 {
		idx = 1
	}
	if idx > inner {
		idx = inner
	}
	return color + st.RingGlyphs[idx] + ansiReset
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
	if sec <= 0 {
		return 0
	}
	return sec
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
	if n < 0 {
		n = 0
	}
	if n < 1000 {
		return fmt.Sprintf("%d", n)
	}
	if n < 1_000_000 {
		return fmt.Sprintf("%.1fk", float64(n)/1000.0)
	}
	return fmt.Sprintf("%.1fM", float64(n)/1_000_000.0)
}

func formatTokensCompact(n int64) string {
	if n < 0 {
		n = 0
	}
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

func contextColor(pct float64) string {
	switch {
	case pct >= 85:
		return ansiRed
	case pct >= 60:
		return ansiYellow
	default:
		return ansiGreen
	}
}

func quotaColor(pct float64) string {
	switch {
	case pct <= 20:
		return ansiRed
	case pct <= 50:
		return ansiYellow
	default:
		return ansiGreen
	}
}

func cacheColor(pct float64) string {
	switch {
	case pct >= 70:
		return ansiGreen
	case pct >= 30:
		return ansiYellow
	default:
		return ansiRed
	}
}

func clampFloat(v, minVal, maxVal float64) float64 {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return minVal
	}
	if v < minVal {
		return minVal
	}
	if v > maxVal {
		return maxVal
	}
	return v
}
