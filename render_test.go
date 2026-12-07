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
		"\uf2db Gemini 4 Argon (Medium) [plan]",
		"\uf0e4 14.2% █░░░░░░░ 149k/1.0M",
		"\uf0e7 ↑88.2k ↓61.1k \U000f0aa4 88%",
		"\U000f0674 5h ████┃███ 94%(2h30m) 7d ████┃██░ 87%(3d12h)",
	} {
		if !strings.Contains(gotNerd, want) {
			t.Fatalf("nerd output missing %q: %q", want, gotNerd)
		}
	}

	gotASCII := stripANSI(Render(base, RenderOptions{ASCII: true, Now: now}))
	for _, want := range []string{
		"Gemini 4 Argon (Medium) [plan]",
		"CTX 14.2% [#.......] 149k/1.0M",
		"TOK in:88.2k out:61.1k ◕ 88%",
		"Gemini 5h [####|###] 94%(2h30m) 7d [####|##.] 87%(3d12h)",
	} {
		if !strings.Contains(gotASCII, want) {
			t.Fatalf("ascii output missing %q: %q", want, gotASCII)
		}
	}
}

func TestRenderWidthTiersAndHideModelCutoffs(t *testing.T) {
	now := time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC)
	base := Payload{
		Model: &ModelInfo{
			ID:          "Gemini 4 Argon (Medium)",
			DisplayName: "Gemini 4 Argon (Medium)",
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
		"Gemini 4 Argon (Medium)",
		"CTX 25% [#....] 262k/1.0M",
		"TOK 88k/61k ◑ 50%",
		"Gemini 5h [#|##.] 80% 7d [#|#..] 60%",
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
		"Gemini 4 Argon (Medium)",
		"CTX 25%",
		"88k/61k ◑ 50%",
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

func TestCacheHitRateAndRing(t *testing.T) {
	if _, ok := calcCacheHitRate(nil); ok {
		t.Fatalf("expected false for nil CurrentUsage")
	}
	if _, ok := calcCacheHitRate(&CurrentUsage{}); ok {
		t.Fatalf("expected false for zero total tokens")
	}

	cases := []struct {
		name      string
		cu        CurrentUsage
		wantPct   float64
		wantColor string
		wantGlyph string
	}{
		{
			name:      "full 99%",
			cu:        CurrentUsage{InputTokens: 100, CacheReadInputTokens: 9900},
			wantPct:   99,
			wantColor: ansiGreen,
			wantGlyph: "\U000f0aa5", // slice_8
		},
		{
			name:      "high green 88%",
			cu:        CurrentUsage{InputTokens: 1200, CacheReadInputTokens: 8800},
			wantPct:   88,
			wantColor: ansiGreen,
			wantGlyph: "\U000f0aa4", // slice_7
		},
		{
			name:      "medium yellow 45%",
			cu:        CurrentUsage{InputTokens: 5500, CacheReadInputTokens: 4500},
			wantPct:   45,
			wantColor: ansiYellow,
			wantGlyph: "\U000f0aa1", // slice_4
		},
		{
			name:      "low red 10%",
			cu:        CurrentUsage{InputTokens: 9000, CacheReadInputTokens: 1000},
			wantPct:   10,
			wantColor: ansiRed,
			wantGlyph: "\U000f0a9e", // slice_1
		},
		{
			name:      "zero outline",
			cu:        CurrentUsage{InputTokens: 5000, CacheReadInputTokens: 0},
			wantPct:   0,
			wantColor: ansiRed,
			wantGlyph: "\U000f0766", // circle_outline
		},
	}

	for _, tc := range cases {
		pct, ok := calcCacheHitRate(&tc.cu)
		if !ok || math.Abs(pct-tc.wantPct) > 0.01 {
			t.Fatalf("%s: got pct=%.2f ok=%v, want %.2f", tc.name, pct, ok, tc.wantPct)
		}
		if gotColor := cacheColor(pct); gotColor != tc.wantColor {
			t.Fatalf("%s: got color=%q, want %q", tc.name, gotColor, tc.wantColor)
		}
		gotRing := renderRing(pct, cacheColor(pct), nerdStyle)
		wantRing := tc.wantColor + tc.wantGlyph + ansiReset
		if gotRing != wantRing {
			t.Fatalf("%s: got ring=%q, want %q", tc.name, gotRing, wantRing)
		}
	}
}

func TestQuotaPaceMarker(t *testing.T) {
	// Slower than pace: 80% remaining with 50% time remaining -> bright white marker.
	slowNerd := renderQuotaBar(80, 8, ansiGreen, 9000, window5hSeconds, nerdStyle)
	if !strings.Contains(slowNerd, ansiBrightWhite+"┃") {
		t.Fatalf("expected bright white pace marker for slower pace: %q", slowNerd)
	}
	slowASCII := renderQuotaBar(80, 8, ansiGreen, 9000, window5hSeconds, asciiStyle)
	if !strings.Contains(slowASCII, ansiBrightWhite+"|") {
		t.Fatalf("expected bright white ascii pace marker for slower pace: %q", slowASCII)
	}

	// Faster than pace: 30% remaining with 80% time remaining -> bright red marker.
	fastNerd := renderQuotaBar(30, 8, ansiYellow, 14400, window5hSeconds, nerdStyle)
	if !strings.Contains(fastNerd, ansiBrightRed+"┃") {
		t.Fatalf("expected bright red pace marker for faster burn: %q", fastNerd)
	}

	// Untouched full bucket at start of window -> omit pace marker.
	untouched := renderQuotaBar(100, 8, ansiGreen, window5hSeconds, window5hSeconds, nerdStyle)
	if strings.Contains(untouched, "┃") {
		t.Fatalf("expected no pace marker for untouched full bucket: %q", untouched)
	}

	// Missing reset metadata -> omit pace marker.
	noReset := renderQuotaBar(50, 8, ansiYellow, 0, window5hSeconds, nerdStyle)
	if strings.Contains(noReset, "┃") {
		t.Fatalf("expected no pace marker when resetSec is 0: %q", noReset)
	}
}

func TestContextAndQuotaColors(t *testing.T) {
	if c := contextColor(14); c != ansiGreen {
		t.Fatalf("expected green for 14%% context, got %q", c)
	}
	if c := contextColor(60); c != ansiYellow {
		t.Fatalf("expected yellow for 60%% context, got %q", c)
	}
	if c := contextColor(85); c != ansiRed {
		t.Fatalf("expected red for 85%% context, got %q", c)
	}

	if c := quotaColor(80); c != ansiGreen {
		t.Fatalf("expected green for 80%% quota, got %q", c)
	}
	if c := quotaColor(50); c != ansiYellow {
		t.Fatalf("expected yellow for 50%% quota, got %q", c)
	}
	if c := quotaColor(20); c != ansiRed {
		t.Fatalf("expected red for 20%% quota, got %q", c)
	}

	// Verify ANSI colors appear directly in rendered bars.
	p := Payload{
		ContextWindow: &ContextWindow{UsedPercentage: 90},
		Quota: map[string]QuotaBucket{
			"gemini-5h":     {RemainingFraction: floatPtr(0.40)},
			"gemini-weekly": {RemainingFraction: floatPtr(0.10)},
		},
		TerminalWidth: 140,
	}
	rendered := Render(p, RenderOptions{ASCII: true, Now: time.Now()})
	if !strings.Contains(rendered, ansiRed+"#######"+ansiReset) {
		t.Fatalf("expected red context bar in output: %q", rendered)
	}
	if !strings.Contains(rendered, ansiYellow+"###"+ansiReset) {
		t.Fatalf("expected yellow 5h quota bar in output: %q", rendered)
	}
	if !strings.Contains(rendered, ansiRed+"#"+ansiReset) {
		t.Fatalf("expected red 7d quota bar in output: %q", rendered)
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
