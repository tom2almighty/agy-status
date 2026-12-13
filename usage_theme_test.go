package main

import (
	"math"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

func runeColumns(line string, target rune) []int {
	plain := stripANSI(line)
	var cols []int
	col := 0
	for _, r := range plain {
		if r == target {
			cols = append(cols, col)
		}
		if isWideRune(r) {
			col += 2
		} else {
			col++
		}
	}
	return cols
}

func TestResolveUsageNativeCostAndCache(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "state")
	t0 := time.Date(2026, 12, 13, 12, 0, 0, 0, time.UTC)

	p1 := Payload{
		ConversationID: "conv-native",
		Model:          &ModelInfo{ID: "Gemini 4 Neon"},
		ContextWindow: &ContextWindow{
			TotalInputTokens:  50_000,
			TotalOutputTokens: 5_000,
			CurrentUsage:      &CurrentUsage{InputTokens: 10_000, CacheReadInputTokens: 40_000},
		},
		Cost: &CostInfo{TotalUSD: 0.42},
	}
	u1 := ResolveUsage(dir, p1, t0)
	if !u1.HasCost || math.Abs(u1.SessionCost-0.42) > 1e-6 || math.Abs(u1.TodayCost-0.42) > 1e-6 {
		t.Fatalf("expected native cost $0.42, got %+v", u1)
	}
	if u1.HighTurnCost {
		t.Fatalf("$0.42 should not trigger HighTurnCost")
	}
	if u1.CacheHitPct == nil || math.Abs(*u1.CacheHitPct-80.0) > 0.01 {
		t.Fatalf("expected 80%% cache hit, got %+v", u1.CacheHitPct)
	}

	// Duplicate refresh must not double-count native cost.
	u1Dup := ResolveUsage(dir, p1, t0.Add(3*time.Second))
	if math.Abs(u1Dup.TodayCost-0.42) > 1e-6 {
		t.Fatalf("duplicate tick double-counted cost: %+v", u1Dup)
	}

	// Next turn jumps native cost by $0.65 -> HighTurnCost triggered, TodayCost = $1.07.
	p2 := p1
	p2.Cost = &CostInfo{TotalUSD: 1.07}
	u2 := ResolveUsage(dir, p2, t0.Add(time.Minute))
	if math.Abs(u2.SessionCost-1.07) > 1e-6 || math.Abs(u2.TodayCost-1.07) > 1e-6 || !u2.HighTurnCost {
		t.Fatalf("expected $1.07 and HighTurnCost=true, got %+v", u2)
	}

	// Second conversation on the same day adds to TodayCost independently.
	pOther := Payload{
		ConversationID: "conv-other",
		Cost:           &CostInfo{TotalUSD: 0.30},
	}
	uOther := ResolveUsage(dir, pOther, t0.Add(2*time.Minute))
	if math.Abs(uOther.SessionCost-0.30) > 1e-6 || math.Abs(uOther.TodayCost-1.37) > 1e-6 {
		t.Fatalf("expected session $0.30 today $1.37, got %+v", uOther)
	}

	// Without Cost in payload, HasCost remains false for a fresh conversation.
	pNoCost := Payload{
		ConversationID: "conv-nocost",
		ContextWindow: &ContextWindow{
			TotalInputTokens: 1000,
			CurrentUsage:     &CurrentUsage{InputTokens: 1000},
		},
	}
	uNoCost := ResolveUsage(filepath.Join(t.TempDir(), "empty-state"), pNoCost, t0)
	if uNoCost.HasCost {
		t.Fatalf("expected HasCost=false without payload.Cost, got %+v", uNoCost)
	}
}

func TestThemesShapesBarsAndDonutRing(t *testing.T) {
	now := time.Date(2026, 12, 13, 12, 0, 0, 0, time.UTC)
	p := Payload{
		Model: &ModelInfo{ID: "Gemini 4 Neon", DisplayName: "Gemini 4 Neon", Effort: "high"},
		ContextWindow: &ContextWindow{
			TotalInputTokens:  120_000,
			TotalOutputTokens: 25_000,
			ContextWindowSize: 1_048_576,
			UsedPercentage:    18.0,
			CurrentUsage:      &CurrentUsage{InputTokens: 20_000, CacheReadInputTokens: 80_000},
		},
		Quota: map[string]QuotaBucket{
			"gemini-5h":     {RemainingFraction: floatPtr(0.90), ResetInSeconds: int64Ptr(3 * 3600)},
			"gemini-weekly": {RemainingFraction: floatPtr(0.80), ResetInSeconds: int64Ptr(5 * 86400)},
		},
		CycleMode:     "auto",
		TerminalWidth: 120,
	}
	u := UsageSummary{
		SessionCost:  1.25,
		TodayCost:    6.40,
		LastTurnCost: 0.62,
		HighTurnCost: true,
		HasCost:      true,
	}

	// All 8 themes render cleanly and produce distinct ANSI output.
	seen := make(map[string]bool)
	for _, theme := range ThemeNames {
		if canonical, ok := NormalizeTheme(theme); !ok || canonical != theme {
			t.Fatalf("theme %q failed normalization", theme)
		}
		out := Render(p, RenderOptions{Theme: theme, Layout: LayoutTwoLine, Now: now, Usage: &u})
		seen[out] = true
		plain := stripANSI(out)
		for _, want := range []string{"$1.25 · $6.40 today !$0.62", "\uf1c0 80%", "18.0% ▮▮▮▮▮▮▮▮", "5h ▮▮▮▮▮    90% · 3h0m", "7d ▮▮▮▮▮▮▮  80% · 5d0h"} {
			if !strings.Contains(plain, want) {
				t.Fatalf("theme %s missing %q: %q", theme, want, plain)
			}
		}
	}
	if len(seen) != len(ThemeNames) {
		t.Fatalf("expected %d distinct rendered theme outputs, got %d", len(ThemeNames), len(seen))
	}

	// Pill shape emits per-segment tinted backgrounds and Nerd pill caps.
	pillOut := Render(p, RenderOptions{Theme: "tokyo-night", Shape: ShapePill, Layout: LayoutTwoLine, Now: now, Usage: &u})
	wantModelPillBg := mixRGB(tokyoNightPalette.AccentModel, tokyoNightPalette.BaseBg, 0.22).bg()
	if !strings.Contains(pillOut, "\ue0b6") || !strings.Contains(pillOut, "\ue0b4") || !strings.Contains(pillOut, wantModelPillBg) {
		t.Fatalf("pill shape missing tinted bg or caps: %q", pillOut)
	}

	// Powerline shape fills each segment with its semantic accent background and dark ink text.
	plOut := Render(p, RenderOptions{Theme: "nord", Shape: ShapePowerline, Layout: LayoutTwoLine, Now: now, Usage: &u})
	if !strings.Contains(plOut, "\ue0b0") || !strings.Contains(plOut, nordPalette.AccentModel.bg()) || !strings.Contains(plOut, nordPalette.PlInk.fg()) {
		t.Fatalf("powerline shape missing colored accent bg or dark ink: %q", plOut)
	}

	// ASCII shapes degrade cleanly without background escapes.
	asciiPill := Render(p, RenderOptions{ASCII: true, Shape: ShapePill, Layout: LayoutTwoLine, Now: now, Usage: &u})
	if strings.Contains(asciiPill, "\x1b[48;") || !strings.Contains(stripANSI(asciiPill), "[Gemini 4 Neon / high [auto]") {
		t.Fatalf("unexpected ASCII pill output: %q", asciiPill)
	}

	// Ring bar controls BOTH context and quota using progressive hollow donut glyphs (never clock/pie wedges ◔◑◕●).
	ringOut := stripANSI(Render(p, RenderOptions{BarStyle: BarRing, Layout: LayoutTwoLine, Now: now, Usage: &u}))
	for _, unwanted := range []string{"◔", "◑", "◕", "●", "━", "▮"} {
		if strings.Contains(ringOut, unwanted) {
			t.Fatalf("ring mode must not render linear bar or pie glyph %q: %q", unwanted, ringOut)
		}
	}
	if !strings.Contains(ringOut, "\U000f0126 18.0% · 189k/1.0M") || !strings.Contains(ringOut, "5h \U000f07b0  90% ·") {
		t.Fatalf("expected progressive hollow donut glyphs for context (18%%) and 5h (90%%): %q", ringOut)
	}

	// Verify 5-step donut ring progression from 0% -> 100%.
	steps := []struct {
		pct  float64
		want string
	}{
		{0, "\U000f0766"},
		{15, "\U000f0126"},
		{50, "\U000f07af"},
		{85, "\U000f07b0"},
		{100, "\U000f0e95"},
	}
	for _, tc := range steps {
		got := stripANSI(renderRingGlyph(tc.pct, catppuccinMocha.Quota5h, nerdStyle, catppuccinMocha))
		if got != tc.want {
			t.Fatalf("ring at %.0f%% expected %q, got %q", tc.pct, tc.want, got)
		}
	}

	// Thin mode controls BOTH context and quota bars.
	thinOut := stripANSI(Render(p, RenderOptions{BarStyle: BarThin, Layout: LayoutTwoLine, Now: now, Usage: &u}))
	if !strings.Contains(thinOut, "18.0% ━───────") || !strings.Contains(thinOut, "5h ━━━━─    90%") {
		t.Fatalf("expected thin bar on both context and quota: %q", thinOut)
	}

	// None mode removes bars from BOTH context and quota.
	noneOut := stripANSI(Render(p, RenderOptions{BarStyle: BarNone, Layout: LayoutTwoLine, Now: now, Usage: &u}))
	if !strings.Contains(noneOut, "\uf0e4 18.0% · 189k/1.0M") || !strings.Contains(noneOut, "5h  90% ·") || strings.Contains(noneOut, "━") || strings.Contains(noneOut, "▮") {
		t.Fatalf("expected bar-free context and quota in none mode: %q", noneOut)
	}

	// HideCost suppresses cost segment.
	hiddenOut := stripANSI(Render(p, RenderOptions{HideCost: true, Layout: LayoutTwoLine, Now: now, Usage: &u}))
	if strings.Contains(hiddenOut, "$1.25") {
		t.Fatalf("expected cost to be hidden: %q", hiddenOut)
	}
}

func TestFullGridColumnAlignmentAcrossShapesAndWidths(t *testing.T) {
	now := time.Date(2026, 12, 13, 12, 0, 0, 0, time.UTC)
	base := Payload{
		Model: &ModelInfo{ID: "Gemini 4 Argon (Medium)", DisplayName: "Gemini 4 Argon (Medium)", Effort: "medium"},
		ContextWindow: &ContextWindow{
			TotalInputTokens:  88244,
			TotalOutputTokens: 61074,
			ContextWindowSize: 1048576,
			UsedPercentage:    14.24,
			CurrentUsage:      &CurrentUsage{InputTokens: 11400, CacheReadInputTokens: 83600},
		},
		Quota: map[string]QuotaBucket{
			"gemini-argon-wtu-5h":     {RemainingFraction: floatPtr(0.94), ResetInSeconds: int64Ptr(2*3600 + 30*60)},
			"gemini-argon-wtu-weekly": {RemainingFraction: floatPtr(0.87), ResetInSeconds: int64Ptr(3*86400 + 12*3600)},
		},
		CycleMode: "plan",
	}
	u := UsageSummary{
		SessionCost: 1.24,
		TodayCost:   6.80,
		HasCost:     true,
	}

	// Ultrawide (180 cols): LayoutAuto fits cleanly on 1 line.
	pWide := base
	pWide.TerminalWidth = 180
	outWide := Render(pWide, RenderOptions{Layout: LayoutAuto, Now: now, Usage: &u})
	if strings.Contains(outWide, "\n") {
		t.Fatalf("expected single line at 180 cols, got %q", stripANSI(outWide))
	}

	// Across 120, 96, 72 cols and all 3 shapes, EVERY column boundary aligns across Row 1 and Row 2.
	for _, width := range []int{120, 96, 72} {
		for _, shape := range []Shape{ShapePlain, ShapePill, ShapePowerline} {
			pw := base
			pw.TerminalWidth = width
			out := Render(pw, RenderOptions{Layout: LayoutAuto, Shape: shape, Now: now, Usage: &u})
			lines := strings.Split(out, "\n")
			if len(lines) != 2 {
				t.Fatalf("width=%d shape=%s expected 2 lines, got %d: %q", width, shape, len(lines), stripANSI(out))
			}
			for i, line := range lines {
				if w := visibleWidth(line); w > width {
					t.Fatalf("width=%d shape=%s line %d overflowed (%d > %d): %q", width, shape, i+1, w, width, stripANSI(line))
				}
			}
			// Check exact vertical column alignment of every delimiter / cap / arrow.
			switch shape {
			case ShapePlain:
				if c1, c2 := runeColumns(lines[0], '│'), runeColumns(lines[1], '│'); !reflect.DeepEqual(c1, c2) {
					t.Fatalf("width=%d plain dividers misaligned %v vs %v:\n%s\n%s", width, c1, c2, stripANSI(lines[0]), stripANSI(lines[1]))
				}
			case ShapePill:
				if c1, c2 := runeColumns(lines[0], '\ue0b6'), runeColumns(lines[1], '\ue0b6'); !reflect.DeepEqual(c1, c2) {
					t.Fatalf("width=%d pill left caps misaligned %v vs %v:\n%s\n%s", width, c1, c2, stripANSI(lines[0]), stripANSI(lines[1]))
				}
				if c1, c2 := runeColumns(lines[0], '\ue0b4'), runeColumns(lines[1], '\ue0b4'); !reflect.DeepEqual(c1, c2) {
					t.Fatalf("width=%d pill right caps misaligned %v vs %v:\n%s\n%s", width, c1, c2, stripANSI(lines[0]), stripANSI(lines[1]))
				}
			case ShapePowerline:
				if c1, c2 := runeColumns(lines[0], '\ue0b0'), runeColumns(lines[1], '\ue0b0'); !reflect.DeepEqual(c1, c2) {
					t.Fatalf("width=%d powerline arrows misaligned %v vs %v:\n%s\n%s", width, c1, c2, stripANSI(lines[0]), stripANSI(lines[1]))
				}
			}
		}
	}

	// Without cost, 3x2 grid rebalances to [Tokens] | [Cache] | [7d] on Row 2 and stays fully aligned.
	pNoCost := base
	pNoCost.TerminalWidth = 120
	noCostOut := Render(pNoCost, RenderOptions{Layout: LayoutTwoLine, Shape: ShapePlain, Now: now})
	noCostLines := strings.Split(noCostOut, "\n")
	if len(noCostLines) != 2 {
		t.Fatalf("expected 2 lines without cost, got %q", stripANSI(noCostOut))
	}
	if c1, c2 := runeColumns(noCostLines[0], '│'), runeColumns(noCostLines[1], '│'); !reflect.DeepEqual(c1, c2) {
		t.Fatalf("no-cost grid dividers misaligned %v vs %v:\n%s\n%s", c1, c2, stripANSI(noCostLines[0]), stripANSI(noCostLines[1]))
	}
}

func TestConfigSaveLoadAndOverrides(t *testing.T) {
	cfgPath := filepath.Join(t.TempDir(), "agy-status.json")
	cfg := Config{
		Theme:    "dracula",
		Shape:    "pill",
		Bar:      "ring",
		Layout:   "two-line",
		ShowCost: boolPtr(false),
	}
	if err := SaveConfig(cfgPath, cfg); err != nil {
		t.Fatalf("SaveConfig failed: %v", err)
	}
	loaded, err := LoadConfig(cfgPath)
	if err != nil {
		t.Fatalf("LoadConfig failed: %v", err)
	}

	eff := EffectiveRenderOptions(loaded, RenderOptions{Theme: "nord"}, RenderFlagsSet{Theme: true})
	if eff.Theme != "nord" || eff.Shape != ShapePill || eff.BarStyle != BarRing || eff.Layout != LayoutTwoLine || !eff.HideCost {
		t.Fatalf("unexpected effective options: %+v", eff)
	}
}
