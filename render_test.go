package main

import (
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
)

var ansiPattern = regexp.MustCompile(`\x1b\[[0-9;]*m`)

func stripANSI(s string) string {
	return ansiPattern.ReplaceAllString(s, "")
}

func floatPtr(v float64) *float64 { return &v }
func int64Ptr(v int64) *int64     { return &v }

func TestRenderNerdAndASCII(t *testing.T) {
	now := time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC)
	base := Payload{
		Model: &ModelInfo{
			ID:          "Gemini 4 Argon (Medium)",
			DisplayName: "Gemini 4 Argon (Medium)",
			Effort:      "medium",
		},
		ContextWindow: &ContextWindow{
			TotalInputTokens:  88244,
			TotalOutputTokens: 61074,
			ContextWindowSize: 1048576,
			UsedPercentage:    14.24,
			CurrentUsage: &CurrentUsage{
				InputTokens:          11400,
				CacheReadInputTokens: 83600, // 88%
			},
		},
		Quota: map[string]QuotaBucket{
			"gemini-argon-wtu-5h": {
				RemainingFraction: floatPtr(0.94),
				ResetInSeconds:    int64Ptr(2*3600 + 30*60),
			},
			"gemini-argon-wtu-weekly": {
				RemainingFraction: floatPtr(0.87),
				ResetInSeconds:    int64Ptr(3*86400 + 12*3600),
			},
		},
		CycleMode:     "plan",
		TerminalWidth: 140,
	}

	gotNerd := stripANSI(Render(base, RenderOptions{Now: now}))
	for _, want := range []string{
		"\uf2db Gemini 4 Argon (medium) [plan]",
		"\uf0e4 14.2% █░░░░░░░ 149k/1.0M",
		"\uf0e7 ↑88.2k ↓61.1k \uf1c0 ━━━━ 88%",
		"\U000f0674 5h ████▏██░ 94%(2h30m) 7d ████▏██░ 87%(3d12h)",
	} {
		if !strings.Contains(gotNerd, want) {
			t.Fatalf("nerd output missing %q: %q", want, gotNerd)
		}
	}

	gotASCII := stripANSI(Render(base, RenderOptions{ASCII: true, Now: now}))
	for _, want := range []string{
		"Gemini 4 Argon (medium) [plan]",
		"CTX 14.2% [#.......] 149k/1.0M",
		"TOK in:88.2k out:61.1k cache [####] 88%",
		"Gemini 5h [####|##.] 94%(2h30m) 7d [####|##.] 87%(3d12h)",
	} {
		if !strings.Contains(gotASCII, want) {
			t.Fatalf("ascii output missing %q: %q", want, gotASCII)
		}
	}
}

func TestModelEffortDisplay(t *testing.T) {
	pNoSuffix := Payload{
		Model: &ModelInfo{
			ID:          "Gemini 4 Neon",
			DisplayName: "Gemini 4 Neon",
			Effort:      "high",
		},
		TerminalWidth: 140,
	}
	rawNoSuffix := Render(pNoSuffix, RenderOptions{})
	if !strings.Contains(rawNoSuffix, catppuccinMocha.EffortHigh+"(high)"+catppuccinMocha.Reset) {
		t.Fatalf("expected high effort in catppuccin color: %q", rawNoSuffix)
	}
	if got := stripANSI(rawNoSuffix); got != "\uf2db Gemini 4 Neon (high)" {
		t.Fatalf("unexpected model with effort: %q", got)
	}

	pDedup := Payload{
		Model: &ModelInfo{
			ID:          "Gemini 4 Argon (Medium)",
			DisplayName: "Gemini 4 Argon (Medium)",
			Effort:      "medium",
		},
		TerminalWidth: 140,
	}
	gotDedup := stripANSI(Render(pDedup, RenderOptions{}))
	if gotDedup != "\uf2db Gemini 4 Argon (medium)" {
		t.Fatalf("expected deduplicated effort suffix: %q", gotDedup)
	}

	pEmpty := Payload{
		Model: &ModelInfo{
			ID:          "Gemini 4 Flash",
			DisplayName: "Gemini 4 Flash",
		},
		TerminalWidth: 140,
	}
	gotEmpty := stripANSI(Render(pEmpty, RenderOptions{}))
	if gotEmpty != "\uf2db Gemini 4 Flash" {
		t.Fatalf("expected plain model name when effort is empty: %q", gotEmpty)
	}
}

func TestRenderWidthTiersAndHideModelCutoffs(t *testing.T) {
	now := time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC)
	base := Payload{
		Model: &ModelInfo{
			ID:          "Gemini 4 Argon (Medium)",
			DisplayName: "Gemini 4 Argon (Medium)",
			Effort:      "medium",
		},
		ContextWindow: &ContextWindow{
			TotalInputTokens:  88244,
			TotalOutputTokens: 61074,
			ContextWindowSize: 1048576,
			UsedPercentage:    25.0,
			CurrentUsage: &CurrentUsage{
				InputTokens:          5000,
				CacheReadInputTokens: 5000, // 50%
			},
		},
		Quota: map[string]QuotaBucket{
			"gemini-argon-wtu-5h": {
				RemainingFraction: floatPtr(0.80),
				ResetInSeconds:    int64Ptr(3600),
			},
			"gemini-argon-wtu-weekly": {
				RemainingFraction: floatPtr(0.60),
				ResetInSeconds:    int64Ptr(86400),
			},
		},
		CycleMode: "plan",
	}

	med := base
	med.TerminalWidth = 100
	gotMed := stripANSI(Render(med, RenderOptions{ASCII: true, Now: now}))
	for _, want := range []string{
		"Gemini 4 Argon (medium)",
		"CTX 25% [#....] 262k/1.0M",
		"TOK 88k/61k cache 50%",
		"Gemini 5h [#|##.] 80% 7d [|##..] 60%",
	} {
		if !strings.Contains(gotMed, want) {
			t.Fatalf("medium output missing %q: %q", want, gotMed)
		}
	}
	if strings.Contains(gotMed, "[plan]") {
		t.Fatalf("medium output should omit cycle mode: %q", gotMed)
	}

	narrow := base
	narrow.TerminalWidth = 68
	gotNarrow := stripANSI(Render(narrow, RenderOptions{ASCII: true, Now: now}))
	for _, want := range []string{
		"Gemini 4 Argon (medium)",
		"CTX 25%",
		"88k/61k c:50%",
		"Gemini 5h:80% 7d:60%",
	} {
		if !strings.Contains(gotNarrow, want) {
			t.Fatalf("narrow output missing %q: %q", want, gotNarrow)
		}
	}

	// When HideModel is true, width=104 qualifies for wide layout (cutoff 102).
	noModel := base
	noModel.TerminalWidth = 104
	gotNoModelWide := stripANSI(Render(noModel, RenderOptions{HideModel: true, ASCII: true, Now: now}))
	if strings.Contains(gotNoModelWide, "Gemini 4 Argon") {
		t.Fatalf("HideModel should omit model name: %q", gotNoModelWide)
	}
	if !strings.Contains(gotNoModelWide, "CTX 25.0% [##......]") {
		t.Fatalf("expected wide layout at width 104 with HideModel: %q", gotNoModelWide)
	}
}

func TestCacheHitRateAndVisual(t *testing.T) {
	if _, ok := calcCacheHitRate(nil); ok {
		t.Fatalf("expected false for nil CurrentUsage")
	}
	if _, ok := calcCacheHitRate(&CurrentUsage{}); ok {
		t.Fatalf("expected false for zero total tokens")
	}

	// 75% wide Nerd: thin bar ━━━─
	pWide := Payload{
		ContextWindow: &ContextWindow{
			UsedPercentage: 10,
			CurrentUsage:   &CurrentUsage{InputTokens: 2500, CacheReadInputTokens: 7500},
		},
		TerminalWidth: 140,
	}
	wideNerd := Render(pWide, RenderOptions{})
	if !strings.Contains(wideNerd, catppuccinMocha.Green+"━━━") {
		t.Fatalf("expected green thin cache bar in wide nerd output: %q", wideNerd)
	}
	if !strings.Contains(stripANSI(wideNerd), "\uf1c0 ━━━─ 75%") {
		t.Fatalf("expected wide nerd cache format: %q", stripANSI(wideNerd))
	}

	// 88% medium Nerd: vertical meter ▇
	pMed88 := Payload{
		ContextWindow: &ContextWindow{
			UsedPercentage: 10,
			CurrentUsage:   &CurrentUsage{InputTokens: 1200, CacheReadInputTokens: 8800},
		},
		TerminalWidth: 100,
	}
	medNerd88 := stripANSI(Render(pMed88, RenderOptions{}))
	if !strings.Contains(medNerd88, "\uf1c0 ▇ 88%") {
		t.Fatalf("expected medium nerd cache meter ▇ 88%%: %q", medNerd88)
	}

	// 45% medium Nerd: yellow vertical meter ▄
	pMed45 := Payload{
		ContextWindow: &ContextWindow{
			UsedPercentage: 10,
			CurrentUsage:   &CurrentUsage{InputTokens: 5500, CacheReadInputTokens: 4500},
		},
		TerminalWidth: 100,
	}
	rawMed45 := Render(pMed45, RenderOptions{})
	if !strings.Contains(rawMed45, catppuccinMocha.Yellow+"▄") {
		t.Fatalf("expected yellow medium cache meter ▄: %q", rawMed45)
	}

	// 0% medium Nerd: red vertical meter ▁
	pMed0 := Payload{
		ContextWindow: &ContextWindow{
			UsedPercentage: 10,
			CurrentUsage:   &CurrentUsage{InputTokens: 5000, CacheReadInputTokens: 0},
		},
		TerminalWidth: 100,
	}
	rawMed0 := Render(pMed0, RenderOptions{})
	if !strings.Contains(rawMed0, catppuccinMocha.Red+"▁") {
		t.Fatalf("expected red 0%% cache meter ▁: %q", rawMed0)
	}

	// 10% wide ASCII & narrow ASCII
	pLow := Payload{
		ContextWindow: &ContextWindow{
			UsedPercentage: 10,
			CurrentUsage:   &CurrentUsage{InputTokens: 9000, CacheReadInputTokens: 1000},
		},
		TerminalWidth: 140,
	}
	rawLowASCII := Render(pLow, RenderOptions{ASCII: true})
	if !strings.Contains(rawLowASCII, ansi16Palette.Red+"10%") {
		t.Fatalf("expected ansi16 red 10%% in ASCII mode: %q", rawLowASCII)
	}
	if !strings.Contains(stripANSI(rawLowASCII), "cache [....] 10%") {
		t.Fatalf("expected ASCII wide cache bar: %q", stripANSI(rawLowASCII))
	}

	pLowNarrow := pLow
	pLowNarrow.TerminalWidth = 68
	if got := stripANSI(Render(pLowNarrow, RenderOptions{ASCII: true})); !strings.Contains(got, "c:10%") {
		t.Fatalf("expected ASCII narrow cache c:10%%: %q", got)
	}

	if pct, ok := calcCacheHitRate(&CurrentUsage{InputTokens: 1200, CacheReadInputTokens: 8800}); !ok || math.Abs(pct-88) > 0.01 {
		t.Fatalf("unexpected cache rate: %.2f ok=%v", pct, ok)
	}
}

func TestQuotaPaceMarker(t *testing.T) {
	// Fixed cell width invariant: stripped bar rune length is always strictly width.
	for _, tc := range []struct {
		rem      float64
		width    int
		resetSec int64
		winSec   int64
	}{
		{96, 8, 6*86400 + 20*3600, window7dSeconds},
		{94, 8, 2*3600 + 30*60, window5hSeconds},
		{40, 8, 4*3600 + 20*60, window5hSeconds},
		{100, 8, window7dSeconds, window7dSeconds},
		{0, 8, 3600, window5hSeconds},
		{95, 5, 6*86400 + 16*3600, window7dSeconds},
	} {
		bar := renderQuotaBar(tc.rem, tc.width, catppuccinMocha.Green, catppuccinMocha.GreenBg, tc.resetSec, tc.winSec, nerdStyle, catppuccinMocha)
		if gotLen := len([]rune(stripANSI(bar))); gotLen != tc.width {
			t.Fatalf("bar rune length mismatch for rem=%.0f width=%d: got %d (%q)", tc.rem, tc.width, gotLen, stripANSI(bar))
		}
	}

	// Fresh window (96% remaining, 6d20h left, wide 8 cells): ███████▕ with TrackEmptyBg + PaceOnEmpty.
	fresh := renderQuotaBar(96, 8, catppuccinMocha.Green, catppuccinMocha.GreenBg, 6*86400+20*3600, window7dSeconds, nerdStyle, catppuccinMocha)
	if stripANSI(fresh) != "███████▕" {
		t.Fatalf("expected ███████▕ on fresh window, got %q", stripANSI(fresh))
	}
	if !strings.Contains(fresh, catppuccinMocha.TrackEmptyBg+catppuccinMocha.PaceOnEmpty+"▕") {
		t.Fatalf("expected TrackEmptyBg + PaceOnEmpty + ▕ on fresh window: %q", fresh)
	}

	// Halfway window (94% remaining, 2h30m left, wide 8 cells): ████▏██░ with GreenBg + PaceOnFill.
	halfway := renderQuotaBar(94, 8, catppuccinMocha.Green, catppuccinMocha.GreenBg, 2*3600+30*60, window5hSeconds, nerdStyle, catppuccinMocha)
	if stripANSI(halfway) != "████▏██░" {
		t.Fatalf("expected ████▏██░ on halfway window, got %q", stripANSI(halfway))
	}
	if !strings.Contains(halfway, catppuccinMocha.GreenBg+catppuccinMocha.PaceOnFill+"▏") {
		t.Fatalf("expected GreenBg + PaceOnFill + ▏ on halfway window: %q", halfway)
	}
	if !strings.Contains(halfway, catppuccinMocha.TrackEmptyBg+catppuccinMocha.TrackEmpty+"░") {
		t.Fatalf("expected TrackEmptyBg + TrackEmpty + ░ on cell 7: %q", halfway)
	}

	// Medium 5-cell bar (95% remaining, 6d16h left): ████▕ with TrackEmptyBg + PaceOnEmpty.
	med := renderQuotaBar(95, 5, catppuccinMocha.Green, catppuccinMocha.GreenBg, 6*86400+16*3600, window7dSeconds, nerdStyle, catppuccinMocha)
	if stripANSI(med) != "████▕" {
		t.Fatalf("expected ████▕ on medium 5-cell bar, got %q", stripANSI(med))
	}
	if !strings.Contains(med, catppuccinMocha.TrackEmptyBg+catppuccinMocha.PaceOnEmpty+"▕") {
		t.Fatalf("expected TrackEmptyBg + PaceOnEmpty + ▕ on medium bar: %q", med)
	}

	// Fast burn (40% remaining, 4h20m left, wide 8 cells): ███░░░▕░ with TrackEmptyBg + PaceOnEmpty.
	fast := renderQuotaBar(40, 8, catppuccinMocha.Yellow, catppuccinMocha.YellowBg, 4*3600+20*60, window5hSeconds, nerdStyle, catppuccinMocha)
	if stripANSI(fast) != "███░░░▕░" {
		t.Fatalf("expected ███░░░▕░ on fast burn, got %q", stripANSI(fast))
	}
	if !strings.Contains(fast, catppuccinMocha.TrackEmptyBg+catppuccinMocha.PaceOnEmpty+"▕") {
		t.Fatalf("expected TrackEmptyBg + PaceOnEmpty + ▕ on fast burn: %q", fast)
	}

	// 100% untouched at window start -> full bar, no marker.
	fullBar := renderQuotaBar(100, 8, catppuccinMocha.Green, catppuccinMocha.GreenBg, window7dSeconds, window7dSeconds, nerdStyle, catppuccinMocha)
	if stripANSI(fullBar) != "████████" {
		t.Fatalf("expected ████████ for 100%% bar, got %q", stripANSI(fullBar))
	}

	// 0% empty with 1h left of 5h -> all 8 empty cells with hairline marker.
	emptyBar := renderQuotaBar(0, 8, catppuccinMocha.Red, catppuccinMocha.RedBg, 3600, window5hSeconds, nerdStyle, catppuccinMocha)
	if stripANSI(emptyBar) != "░│░░░░░░" {
		t.Fatalf("expected ░│░░░░░░ for 0%% bar, got %q", stripANSI(emptyBar))
	}

	// Missing reset metadata -> omit pace marker.
	noReset := renderQuotaBar(50, 8, catppuccinMocha.Yellow, catppuccinMocha.YellowBg, 0, window5hSeconds, nerdStyle, catppuccinMocha)
	if strings.ContainsAny(stripANSI(noReset), "▏│▕") {
		t.Fatalf("expected no pace marker when resetSec is 0: %q", stripANSI(noReset))
	}

	// ASCII mode: | inside [...] with no background escape sequence.
	asciiBar := renderQuotaBar(94, 8, ansi16Palette.Green, "", 2*3600+30*60, window5hSeconds, asciiStyle, ansi16Palette)
	if stripANSI(asciiBar) != "[####|##.]" {
		t.Fatalf("expected [####|##.] in ASCII mode, got %q", stripANSI(asciiBar))
	}
	if strings.Contains(asciiBar, "\x1b[48;") {
		t.Fatalf("ASCII mode must not emit background escapes: %q", asciiBar)
	}
}

func TestContextAndQuotaColors(t *testing.T) {
	if c := contextColor(14, catppuccinMocha); c != catppuccinMocha.Green {
		t.Fatalf("expected green for 14%% context, got %q", c)
	}
	if c := contextColor(60, catppuccinMocha); c != catppuccinMocha.Yellow {
		t.Fatalf("expected yellow for 60%% context, got %q", c)
	}
	if c := contextColor(85, catppuccinMocha); c != catppuccinMocha.Red {
		t.Fatalf("expected red for 85%% context, got %q", c)
	}

	if c := quotaColor(80, ansi16Palette); c != ansi16Palette.Green {
		t.Fatalf("expected green for 80%% quota, got %q", c)
	}
	if c := quotaColor(50, ansi16Palette); c != ansi16Palette.Yellow {
		t.Fatalf("expected yellow for 50%% quota, got %q", c)
	}
	if c := quotaColor(20, ansi16Palette); c != ansi16Palette.Red {
		t.Fatalf("expected red for 20%% quota, got %q", c)
	}

	p := Payload{
		ContextWindow: &ContextWindow{UsedPercentage: 90},
		Quota: map[string]QuotaBucket{
			"gemini-5h":     {RemainingFraction: floatPtr(0.40)},
			"gemini-weekly": {RemainingFraction: floatPtr(0.10)},
		},
		TerminalWidth: 140,
	}

	nerdRendered := Render(p, RenderOptions{Now: time.Now()})
	if !strings.Contains(nerdRendered, catppuccinMocha.Red+"███████"+catppuccinMocha.Reset) {
		t.Fatalf("expected catppuccin red context bar: %q", nerdRendered)
	}
	if !strings.Contains(nerdRendered, catppuccinMocha.Yellow+"███"+catppuccinMocha.Reset) {
		t.Fatalf("expected catppuccin yellow 5h quota bar: %q", nerdRendered)
	}
	if !strings.Contains(nerdRendered, catppuccinMocha.Red+"█"+catppuccinMocha.Reset) {
		t.Fatalf("expected catppuccin red 7d quota bar: %q", nerdRendered)
	}

	asciiRendered := Render(p, RenderOptions{ASCII: true, Now: time.Now()})
	if !strings.Contains(asciiRendered, ansi16Palette.Red+"#######"+ansi16Palette.Reset) {
		t.Fatalf("expected ansi16 red context bar: %q", asciiRendered)
	}
	if !strings.Contains(asciiRendered, ansi16Palette.Yellow+"###"+ansi16Palette.Reset) {
		t.Fatalf("expected ansi16 yellow 5h quota bar: %q", asciiRendered)
	}
	if !strings.Contains(asciiRendered, ansi16Palette.Red+"#"+ansi16Palette.Reset) {
		t.Fatalf("expected ansi16 red 7d quota bar: %q", asciiRendered)
	}
}

func TestRenderEmptyAndNilSafety(t *testing.T) {
	got := stripANSI(Render(Payload{}, RenderOptions{}))
	if got != "agy-status ready" {
		t.Fatalf("unexpected empty payload output: %q", got)
	}

	partial := Payload{
		ContextWindow: &ContextWindow{
			UsedPercentage:    0,
			ContextWindowSize: 0,
		},
	}
	gotPartial := stripANSI(Render(partial, RenderOptions{ASCII: true, Now: time.Now()}))
	if gotPartial != "CTX 0.0% [........]" {
		t.Fatalf("unexpected partial payload output: %q", gotPartial)
	}
}

func TestSelectGeminiQuotas(t *testing.T) {
	quotas := map[string]QuotaBucket{
		"gemini-5h":               {RemainingFraction: floatPtr(0.80)},
		"gemini-weekly":           {RemainingFraction: floatPtr(0.75)},
		"gemini-argon-wtu-5h":     {RemainingFraction: floatPtr(0.95)},
		"gemini-argon-wtu-weekly": {RemainingFraction: floatPtr(0.90)},
		"other-5h":                {RemainingFraction: floatPtr(0.10)},
		"other-weekly":            {RemainingFraction: floatPtr(0.20)},
	}

	q5h, q7d := SelectGeminiQuotas(&ModelInfo{ID: "Gemini 3.8 Flash (High)"}, quotas)
	if q5h == nil || *q5h.RemainingFraction != 0.80 {
		t.Fatalf("expected standard gemini-5h bucket, got %+v", q5h)
	}
	if q7d == nil || *q7d.RemainingFraction != 0.75 {
		t.Fatalf("expected standard gemini-weekly bucket, got %+v", q7d)
	}

	q5hArgon, q7dArgon := SelectGeminiQuotas(&ModelInfo{ID: "Gemini 4 Argon (Medium)"}, quotas)
	if q5hArgon == nil || *q5hArgon.RemainingFraction != 0.95 {
		t.Fatalf("expected argon 5h bucket, got %+v", q5hArgon)
	}
	if q7dArgon == nil || *q7dArgon.RemainingFraction != 0.90 {
		t.Fatalf("expected argon weekly bucket, got %+v", q7dArgon)
	}

	// Fallback from argon to standard gemini when argon buckets are absent or disabled.
	fallbackQuotas := map[string]QuotaBucket{
		"gemini-5h":               {RemainingFraction: floatPtr(0.65)},
		"gemini-weekly":           {RemainingFraction: floatPtr(0.55)},
		"gemini-argon-wtu-5h":     {RemainingFraction: floatPtr(0.99), Disabled: true},
		"gemini-argon-wtu-weekly": {RemainingFraction: floatPtr(0.99), Disabled: true},
		"other-5h":                {RemainingFraction: floatPtr(0.10)},
	}
	q5hFb, q7dFb := SelectGeminiQuotas(&ModelInfo{ID: "Gemini 4 Argon (Medium)"}, fallbackQuotas)
	if q5hFb == nil || *q5hFb.RemainingFraction != 0.65 {
		t.Fatalf("expected fallback to gemini-5h, got %+v", q5hFb)
	}
	if q7dFb == nil || *q7dFb.RemainingFraction != 0.55 {
		t.Fatalf("expected fallback to gemini-weekly, got %+v", q7dFb)
	}

	// Non-gemini buckets must never be selected.
	onlyOther := map[string]QuotaBucket{
		"other-5h":     {RemainingFraction: floatPtr(0.50)},
		"other-weekly": {RemainingFraction: floatPtr(0.50)},
	}
	q5hNone, q7dNone := SelectGeminiQuotas(&ModelInfo{ID: "Gemini 4 Neon"}, onlyOther)
	if q5hNone != nil || q7dNone != nil {
		t.Fatalf("expected nil for non-gemini buckets, got %+v %+v", q5hNone, q7dNone)
	}
}

func TestResolveResetSeconds(t *testing.T) {
	now := time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC)

	if got := resolveResetSeconds(QuotaBucket{
		ResetInSeconds: int64Ptr(3660),
		ResetTime:      "2026-12-07T12:10:00Z",
	}, now); got != 3660 {
		t.Fatalf("expected ResetInSeconds priority 3660, got %d", got)
	}

	if got := resolveResetSeconds(QuotaBucket{
		ResetTime: "2026-12-07T14:30:00.500Z",
	}, now); got != 9000 {
		t.Fatalf("expected RFC3339Nano parsed 9000s, got %d", got)
	}

	if got := resolveResetSeconds(QuotaBucket{
		ResetTime: "2026-12-07T11:00:00Z",
	}, now); got != 0 {
		t.Fatalf("expected 0 for past reset_time, got %d", got)
	}
}

func TestInstallAndUninstall(t *testing.T) {
	tmp := t.TempDir()
	srcBin := filepath.Join(tmp, "build", "agy-status.exe")
	if err := os.MkdirAll(filepath.Dir(srcBin), 0o755); err != nil {
		t.Fatalf("mkdir build dir: %v", err)
	}
	if err := os.WriteFile(srcBin, []byte("binary-content"), 0o755); err != nil {
		t.Fatalf("write src binary: %v", err)
	}

	paths := Paths{
		SettingsPath:   filepath.Join(tmp, "cfg", "settings.json"),
		InstallBinPath: filepath.Join(tmp, "cfg", "bin with space", "agy-status.exe"),
	}
	if err := os.MkdirAll(filepath.Dir(paths.SettingsPath), 0o755); err != nil {
		t.Fatalf("mkdir cfg dir: %v", err)
	}
	initial := `{"colorScheme": "dark", "verbosity": "medium"}`
	if err := os.WriteFile(paths.SettingsPath, []byte(initial), 0o644); err != nil {
		t.Fatalf("write initial settings: %v", err)
	}

	if err := Install(paths, srcBin, true, true); err != nil {
		t.Fatalf("Install failed: %v", err)
	}

	copied, err := os.ReadFile(paths.InstallBinPath)
	if err != nil || string(copied) != "binary-content" {
		t.Fatalf("installed binary mismatch: err=%v data=%q", err, string(copied))
	}

	raw, err := os.ReadFile(paths.SettingsPath)
	if err != nil {
		t.Fatalf("read settings after install: %v", err)
	}
	var cfg map[string]any
	if err := json.Unmarshal(raw, &cfg); err != nil {
		t.Fatalf("unmarshal settings after install: %v", err)
	}
	if cfg["colorScheme"] != "dark" || cfg["verbosity"] != "medium" {
		t.Fatalf("unrelated settings lost: %+v", cfg)
	}
	sl, ok := cfg["statusLine"].(map[string]any)
	if !ok {
		t.Fatalf("missing statusLine object: %+v", cfg)
	}
	wantCmd := `"` + paths.InstallBinPath + `" --no-model --ascii`
	if sl["command"] != wantCmd {
		t.Fatalf("command mismatch: got %v want %s", sl["command"], wantCmd)
	}
	if sl["stack_with_default"] != true {
		t.Fatalf("expected stack_with_default true, got %v", sl["stack_with_default"])
	}

	binRemoved, err := Uninstall(paths)
	if err != nil {
		t.Fatalf("Uninstall failed: %v", err)
	}
	if !binRemoved {
		t.Fatalf("expected installed binary to be removed")
	}
	if _, err := os.Stat(paths.InstallBinPath); !os.IsNotExist(err) {
		t.Fatalf("installed binary still exists: err=%v", err)
	}

	rawAfter, err := os.ReadFile(paths.SettingsPath)
	if err != nil {
		t.Fatalf("read settings after uninstall: %v", err)
	}
	var cfgAfter map[string]any
	if err := json.Unmarshal(rawAfter, &cfgAfter); err != nil {
		t.Fatalf("unmarshal settings after uninstall: %v", err)
	}
	if _, exists := cfgAfter["statusLine"]; exists {
		t.Fatalf("statusLine should be removed after uninstall")
	}
	if cfgAfter["colorScheme"] != "dark" || cfgAfter["verbosity"] != "medium" {
		t.Fatalf("unrelated settings lost on uninstall: %+v", cfgAfter)
	}
}
