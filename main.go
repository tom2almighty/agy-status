package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
	"time"
)

var version = "0.4.0"

const maxStdinSize = 4 << 20 // 4 MiB

func main() {
	args := os.Args[1:]

	if len(args) == 0 || (strings.HasPrefix(args[0], "-") && args[0] != "-v" && args[0] != "--version" && args[0] != "-h" && args[0] != "--help") {
		overrides, set, err := parseRenderFlags(args)
		if err != nil {
			fmt.Fprintf(os.Stderr, "%v\n", err)
			os.Exit(1)
		}
		runStatusLine(overrides, set)
		return
	}

	switch args[0] {
	case "install":
		runInstallCmd(args[1:])
	case "uninstall":
		if len(args) > 1 {
			if args[1] == "-h" || args[1] == "--help" {
				printUsage()
				return
			}
			fmt.Fprintf(os.Stderr, "unknown argument for uninstall: %s\n", args[1])
			os.Exit(1)
		}
		if err := runUninstall(); err != nil {
			fmt.Fprintf(os.Stderr, "uninstall failed: %v\n", err)
			os.Exit(1)
		}
	case "config":
		runConfigCmd(args[1:])
	case "preview":
		runPreviewCmd(args[1:])
	case "version", "-v", "--version":
		fmt.Printf("agy-status %s\n", version)
	case "help", "-h", "--help":
		printUsage()
	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s\n", args[0])
		printUsage()
		os.Exit(1)
	}
}

func parseFlagValue(args []string, i int) (string, int, error) {
	a := args[i]
	if idx := strings.IndexByte(a, '='); idx >= 0 {
		return a[idx+1:], i, nil
	}
	if i+1 >= len(args) {
		return "", i, fmt.Errorf("missing value for %s", a)
	}
	return args[i+1], i + 1, nil
}

func parseRenderFlags(args []string) (RenderOptions, RenderFlagsSet, error) {
	var opts RenderOptions
	var set RenderFlagsSet

	for i := 0; i < len(args); i++ {
		a := args[i]
		name := a
		if idx := strings.IndexByte(a, '='); idx >= 0 {
			name = a[:idx]
		}
		switch name {
		case "--no-model":
			opts.HideModel = true
		case "--ascii":
			opts.ASCII = true
			set.ASCII = true
		case "--nerd":
			opts.ASCII = false
			set.ASCII = true
		case "--no-cost":
			opts.HideCost = true
			set.HideCost = true
		case "--cost":
			opts.HideCost = false
			set.HideCost = true
		case "--theme":
			val, next, err := parseFlagValue(args, i)
			if err != nil {
				return opts, set, err
			}
			i = next
			canonical, ok := NormalizeTheme(val)
			if !ok {
				return opts, set, fmt.Errorf("unknown theme %q (valid: %s)", val, strings.Join(ThemeNames, ", "))
			}
			opts.Theme = canonical
			set.Theme = true
		case "--shape":
			val, next, err := parseFlagValue(args, i)
			if err != nil {
				return opts, set, err
			}
			i = next
			shape, ok := NormalizeShape(val)
			if !ok {
				return opts, set, fmt.Errorf("unknown shape %q (valid: %s)", val, strings.Join(ShapeNames, ", "))
			}
			opts.Shape = shape
			set.Shape = true
		case "--bar":
			val, next, err := parseFlagValue(args, i)
			if err != nil {
				return opts, set, err
			}
			i = next
			bar, ok := NormalizeBarStyle(val)
			if !ok {
				return opts, set, fmt.Errorf("unknown bar style %q (valid: %s)", val, strings.Join(QuotaBarStyleNames, ", "))
			}
			opts.BarStyle = bar
			set.BarStyle = true
		case "--layout":
			val, next, err := parseFlagValue(args, i)
			if err != nil {
				return opts, set, err
			}
			i = next
			layout, ok := NormalizeLayout(val)
			if !ok {
				return opts, set, fmt.Errorf("unknown layout %q (valid: %s)", val, strings.Join(LayoutNames, ", "))
			}
			opts.Layout = layout
			set.Layout = true
		case "-h", "--help":
			printUsage()
			os.Exit(0)
		default:
			return opts, set, fmt.Errorf("unknown flag: %s", a)
		}
	}
	return opts, set, nil
}

func runStatusLine(overrides RenderOptions, set RenderFlagsSet) {
	data, err := io.ReadAll(io.LimitReader(os.Stdin, maxStdinSize))
	if err != nil {
		return
	}
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 {
		return
	}

	var payload Payload
	if err := json.Unmarshal(trimmed, &payload); err != nil {
		return
	}

	cfg, _ := LoadConfig(defaultConfigPath())
	now := time.Now()
	usage := ResolveUsage(defaultUsageDir(), payload, now)

	overrides.Now = now
	overrides.Usage = &usage
	opts := EffectiveRenderOptions(cfg, overrides, set)

	line := Render(payload, opts)
	if line != "" {
		fmt.Println(line)
	}
}

func runInstallCmd(args []string) {
	stack := false
	ascii := false
	var theme string
	var shape Shape
	var bar QuotaBarStyle
	var layout Layout
	hasStyleCfg := false

	for i := 0; i < len(args); i++ {
		a := args[i]
		name := a
		if idx := strings.IndexByte(a, '='); idx >= 0 {
			name = a[:idx]
		}
		switch name {
		case "--stack":
			stack = true
		case "--ascii":
			ascii = true
		case "--theme":
			val, next, err := parseFlagValue(args, i)
			if err != nil {
				fmt.Fprintf(os.Stderr, "%v\n", err)
				os.Exit(1)
			}
			i = next
			canonical, ok := NormalizeTheme(val)
			if !ok {
				fmt.Fprintf(os.Stderr, "unknown theme %q (valid: %s)\n", val, strings.Join(ThemeNames, ", "))
				os.Exit(1)
			}
			theme = canonical
			hasStyleCfg = true
		case "--shape":
			val, next, err := parseFlagValue(args, i)
			if err != nil {
				fmt.Fprintf(os.Stderr, "%v\n", err)
				os.Exit(1)
			}
			i = next
			s, ok := NormalizeShape(val)
			if !ok {
				fmt.Fprintf(os.Stderr, "unknown shape %q (valid: %s)\n", val, strings.Join(ShapeNames, ", "))
				os.Exit(1)
			}
			shape = s
			hasStyleCfg = true
		case "--bar":
			val, next, err := parseFlagValue(args, i)
			if err != nil {
				fmt.Fprintf(os.Stderr, "%v\n", err)
				os.Exit(1)
			}
			i = next
			b, ok := NormalizeBarStyle(val)
			if !ok {
				fmt.Fprintf(os.Stderr, "unknown bar style %q (valid: %s)\n", val, strings.Join(QuotaBarStyleNames, ", "))
				os.Exit(1)
			}
			bar = b
			hasStyleCfg = true
		case "--layout":
			val, next, err := parseFlagValue(args, i)
			if err != nil {
				fmt.Fprintf(os.Stderr, "%v\n", err)
				os.Exit(1)
			}
			i = next
			l, ok := NormalizeLayout(val)
			if !ok {
				fmt.Fprintf(os.Stderr, "unknown layout %q (valid: %s)\n", val, strings.Join(LayoutNames, ", "))
				os.Exit(1)
			}
			layout = l
			hasStyleCfg = true
		case "-h", "--help":
			printUsage()
			return
		default:
			fmt.Fprintf(os.Stderr, "unknown flag for install: %s\n", a)
			os.Exit(1)
		}
	}

	if err := runInstall(stack, ascii); err != nil {
		fmt.Fprintf(os.Stderr, "install failed: %v\n", err)
		os.Exit(1)
	}

	if hasStyleCfg {
		cfgPath := defaultConfigPath()
		cfg, _ := LoadConfig(cfgPath)
		if theme != "" {
			cfg.Theme = theme
		}
		if shape != "" {
			cfg.Shape = string(shape)
		}
		if bar != "" {
			cfg.Bar = string(bar)
		}
		if layout != "" {
			cfg.Layout = string(layout)
		}
		if err := SaveConfig(cfgPath, cfg); err != nil {
			fmt.Fprintf(os.Stderr, "warning: save config failed: %v\n", err)
		} else {
			fmt.Printf("Updated config: %s\n", cfgPath)
		}
	}
}

func runInstall(stack bool, ascii bool) error {
	paths, err := DefaultPaths()
	if err != nil {
		return err
	}
	exe, err := os.Executable()
	if err != nil {
		return fmt.Errorf("resolve current executable: %w", err)
	}
	if err := Install(paths, exe, stack, ascii); err != nil {
		return err
	}
	fmt.Printf("Installed binary: %s\n", paths.InstallBinPath)
	fmt.Printf("Updated settings: %s\n", paths.SettingsPath)
	if stack {
		fmt.Println("Mode: stacked below default status line (stack_with_default: true)")
	} else {
		fmt.Println("Mode: replace default status line (stack_with_default: false)")
	}
	if ascii {
		fmt.Println("Icons: ASCII fallback (--ascii)")
	} else {
		fmt.Println("Icons: Nerd Fonts (default)")
	}
	fmt.Println("Run /statusline in agy to toggle it without restarting.")
	return nil
}

func runUninstall() error {
	paths, err := DefaultPaths()
	if err != nil {
		return err
	}
	binRemoved, err := Uninstall(paths)
	if err != nil {
		return err
	}
	fmt.Printf("Removed statusLine from: %s\n", paths.SettingsPath)
	if binRemoved {
		fmt.Printf("Removed binary: %s\n", paths.InstallBinPath)
	} else {
		fmt.Printf("Binary is currently in use; delete manually after exiting: %s\n", paths.InstallBinPath)
	}
	return nil
}

func runConfigCmd(args []string) {
	cfgPath := defaultConfigPath()
	cfg, err := LoadConfig(cfgPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "load config failed: %v\n", err)
		os.Exit(1)
	}

	if len(args) == 0 {
		printCurrentConfig(cfgPath, cfg)
		return
	}

	reset := false
	modified := false
	for i := 0; i < len(args); i++ {
		a := args[i]
		name := a
		if idx := strings.IndexByte(a, '='); idx >= 0 {
			name = a[:idx]
		}
		switch name {
		case "--reset":
			reset = true
			modified = true
		case "--theme":
			val, next, err := parseFlagValue(args, i)
			if err != nil {
				fmt.Fprintf(os.Stderr, "%v\n", err)
				os.Exit(1)
			}
			i = next
			canonical, ok := NormalizeTheme(val)
			if !ok {
				fmt.Fprintf(os.Stderr, "unknown theme %q (valid: %s)\n", val, strings.Join(ThemeNames, ", "))
				os.Exit(1)
			}
			cfg.Theme = canonical
			modified = true
		case "--shape":
			val, next, err := parseFlagValue(args, i)
			if err != nil {
				fmt.Fprintf(os.Stderr, "%v\n", err)
				os.Exit(1)
			}
			i = next
			s, ok := NormalizeShape(val)
			if !ok {
				fmt.Fprintf(os.Stderr, "unknown shape %q (valid: %s)\n", val, strings.Join(ShapeNames, ", "))
				os.Exit(1)
			}
			cfg.Shape = string(s)
			modified = true
		case "--bar":
			val, next, err := parseFlagValue(args, i)
			if err != nil {
				fmt.Fprintf(os.Stderr, "%v\n", err)
				os.Exit(1)
			}
			i = next
			b, ok := NormalizeBarStyle(val)
			if !ok {
				fmt.Fprintf(os.Stderr, "unknown bar style %q (valid: %s)\n", val, strings.Join(QuotaBarStyleNames, ", "))
				os.Exit(1)
			}
			cfg.Bar = string(b)
			modified = true
		case "--layout":
			val, next, err := parseFlagValue(args, i)
			if err != nil {
				fmt.Fprintf(os.Stderr, "%v\n", err)
				os.Exit(1)
			}
			i = next
			l, ok := NormalizeLayout(val)
			if !ok {
				fmt.Fprintf(os.Stderr, "unknown layout %q (valid: %s)\n", val, strings.Join(LayoutNames, ", "))
				os.Exit(1)
			}
			cfg.Layout = string(l)
			modified = true
		case "--ascii":
			cfg.ASCII = boolPtr(true)
			modified = true
		case "--nerd":
			cfg.ASCII = boolPtr(false)
			modified = true
		case "--cost":
			cfg.ShowCost = boolPtr(true)
			modified = true
		case "--no-cost":
			cfg.ShowCost = boolPtr(false)
			modified = true
		case "-h", "--help":
			printUsage()
			return
		default:
			fmt.Fprintf(os.Stderr, "unknown flag for config: %s\n", a)
			os.Exit(1)
		}
	}

	if reset {
		cfg = Config{}
	}
	if modified {
		if err := SaveConfig(cfgPath, cfg); err != nil {
			fmt.Fprintf(os.Stderr, "save config failed: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("Saved config: %s\n", cfgPath)
	}
	printCurrentConfig(cfgPath, cfg)
}

func printCurrentConfig(cfgPath string, cfg Config) {
	eff := EffectiveRenderOptions(cfg, RenderOptions{}, RenderFlagsSet{})
	fmt.Printf("Config file : %s\n", cfgPath)
	fmt.Printf("theme       : %s  (options: %s)\n", eff.Theme, strings.Join(ThemeNames, ", "))
	fmt.Printf("shape       : %s  (options: %s)\n", eff.Shape, strings.Join(ShapeNames, ", "))
	fmt.Printf("bar         : %s  (options: %s)\n", eff.BarStyle, strings.Join(QuotaBarStyleNames, ", "))
	fmt.Printf("layout      : %s  (options: %s)\n", eff.Layout, strings.Join(LayoutNames, ", "))
	fmt.Printf("ascii       : %v\n", eff.ASCII)
	fmt.Printf("show_cost   : %v\n", !eff.HideCost)
}

func printPreviewBlock(label string, rendered string) {
	lines := strings.Split(rendered, "\n")
	fmt.Printf("%-16s %s\n", label, lines[0])
	for _, extra := range lines[1:] {
		fmt.Printf("%-16s %s\n", "", extra)
	}
}

func runPreviewCmd(args []string) {
	themeArg := ""
	shapeArg := ""
	barArg := ""
	layoutArg := ""
	ascii := false

	for i := 0; i < len(args); i++ {
		a := args[i]
		name := a
		if idx := strings.IndexByte(a, '='); idx >= 0 {
			name = a[:idx]
		}
		switch name {
		case "--theme":
			val, next, err := parseFlagValue(args, i)
			if err != nil {
				fmt.Fprintf(os.Stderr, "%v\n", err)
				os.Exit(1)
			}
			i = next
			themeArg = strings.ToLower(strings.TrimSpace(val))
		case "--shape":
			val, next, err := parseFlagValue(args, i)
			if err != nil {
				fmt.Fprintf(os.Stderr, "%v\n", err)
				os.Exit(1)
			}
			i = next
			shapeArg = strings.ToLower(strings.TrimSpace(val))
		case "--bar":
			val, next, err := parseFlagValue(args, i)
			if err != nil {
				fmt.Fprintf(os.Stderr, "%v\n", err)
				os.Exit(1)
			}
			i = next
			barArg = strings.ToLower(strings.TrimSpace(val))
		case "--layout":
			val, next, err := parseFlagValue(args, i)
			if err != nil {
				fmt.Fprintf(os.Stderr, "%v\n", err)
				os.Exit(1)
			}
			i = next
			layoutArg = strings.ToLower(strings.TrimSpace(val))
		case "--ascii":
			ascii = true
		case "-h", "--help":
			printUsage()
			return
		default:
			fmt.Fprintf(os.Stderr, "unknown flag for preview: %s\n", a)
			os.Exit(1)
		}
	}

	now := time.Date(2026, 12, 7, 16, 30, 0, 0, time.UTC)

	healthyRem5h := 0.94
	healthyRem7d := 0.87
	healthySec5h := int64(2*3600 + 30*60)
	healthySec7d := int64(3*86400 + 12*3600)
	healthy := Payload{
		Model: &ModelInfo{
			ID:          "Gemini 4 Argon (Medium)",
			DisplayName: "Gemini 4 Argon (Medium)",
			Effort:      "medium",
		},
		ContextWindow: &ContextWindow{
			TotalInputTokens:    88244,
			TotalOutputTokens:   61074,
			ContextWindowSize:   1048576,
			UsedPercentage:      14.24,
			RemainingPercentage: 85.76,
			CurrentUsage: &CurrentUsage{
				InputTokens:          11400,
				OutputTokens:         346,
				CacheReadInputTokens: 83600,
			},
		},
		Quota: map[string]QuotaBucket{
			"gemini-argon-wtu-5h":     {RemainingFraction: &healthyRem5h, ResetInSeconds: &healthySec5h},
			"gemini-argon-wtu-weekly": {RemainingFraction: &healthyRem7d, ResetInSeconds: &healthySec7d},
		},
		Cost:          &CostInfo{TotalUSD: 1.24},
		CycleMode:     "plan",
		TerminalWidth: 120,
	}
	healthyUsage := UsageSummary{
		SessionCost: 1.24,
		TodayCost:   6.80,
		HasCost:     true,
	}

	fastRem5h := 0.40
	fastRem7d := 0.12
	fastSec5h := int64(4*3600 + 20*60)
	fastSec7d := int64(6 * 86400)
	burnFast := Payload{
		Model: &ModelInfo{
			ID:          "Gemini 4 Neon",
			DisplayName: "Gemini 4 Neon",
			Effort:      "max",
		},
		ContextWindow: &ContextWindow{
			TotalInputTokens:  720400,
			TotalOutputTokens: 112000,
			ContextWindowSize: 1048576,
			UsedPercentage:    88.5,
			CurrentUsage: &CurrentUsage{
				InputTokens:          55000,
				OutputTokens:         800,
				CacheReadInputTokens: 45000,
			},
		},
		Quota: map[string]QuotaBucket{
			"gemini-5h":     {RemainingFraction: &fastRem5h, ResetInSeconds: &fastSec5h},
			"gemini-weekly": {RemainingFraction: &fastRem7d, ResetInSeconds: &fastSec7d},
		},
		Cost:          &CostInfo{TotalUSD: 4.49},
		CycleMode:     "auto",
		TerminalWidth: 120,
	}
	burnUsage := UsageSummary{
		SessionCost:  4.49,
		TodayCost:    12.80,
		LastTurnCost: 0.68,
		HighTurnCost: true,
		HasCost:      true,
	}

	baseShape := ShapePlain
	if shapeArg != "" && shapeArg != "all" {
		s, ok := NormalizeShape(shapeArg)
		if !ok {
			fmt.Fprintf(os.Stderr, "unknown shape %q (valid: %s, all)\n", shapeArg, strings.Join(ShapeNames, ", "))
			os.Exit(1)
		}
		baseShape = s
	}
	baseBar := BarCells
	if barArg != "" && barArg != "all" {
		b, ok := NormalizeBarStyle(barArg)
		if !ok {
			fmt.Fprintf(os.Stderr, "unknown bar style %q (valid: %s, all)\n", barArg, strings.Join(QuotaBarStyleNames, ", "))
			os.Exit(1)
		}
		baseBar = b
	}
	baseTheme := "cometix"
	if themeArg != "" && themeArg != "all" {
		t, ok := NormalizeTheme(themeArg)
		if !ok {
			fmt.Fprintf(os.Stderr, "unknown theme %q (valid: %s, all)\n", themeArg, strings.Join(ThemeNames, ", "))
			os.Exit(1)
		}
		baseTheme = t
	}
	baseLayout := LayoutAuto
	if layoutArg != "" && layoutArg != "all" {
		l, ok := NormalizeLayout(layoutArg)
		if !ok {
			fmt.Fprintf(os.Stderr, "unknown layout %q (valid: %s, all)\n", layoutArg, strings.Join(LayoutNames, ", "))
			os.Exit(1)
		}
		baseLayout = l
	}

	if themeArg == "all" {
		for _, t := range ThemeNames {
			printPreviewBlock(t+":", Render(healthy, RenderOptions{
				Theme: t, Shape: baseShape, BarStyle: baseBar, Layout: baseLayout, ASCII: ascii, Now: now, Usage: &healthyUsage,
			}))
		}
		return
	}
	if shapeArg == "all" {
		for _, s := range ShapeNames {
			printPreviewBlock(s+":", Render(healthy, RenderOptions{
				Theme: baseTheme, Shape: Shape(s), BarStyle: baseBar, Layout: baseLayout, ASCII: ascii, Now: now, Usage: &healthyUsage,
			}))
		}
		return
	}
	if barArg == "all" {
		for _, b := range QuotaBarStyleNames {
			printPreviewBlock(b+":", Render(healthy, RenderOptions{
				Theme: baseTheme, Shape: baseShape, BarStyle: QuotaBarStyle(b), Layout: baseLayout, ASCII: ascii, Now: now, Usage: &healthyUsage,
			}))
		}
		return
	}
	if layoutArg == "all" {
		for _, l := range LayoutNames {
			printPreviewBlock(l+" (120):", Render(healthy, RenderOptions{
				Theme: baseTheme, Shape: baseShape, BarStyle: baseBar, Layout: Layout(l), ASCII: ascii, Now: now, Usage: &healthyUsage,
			}))
		}
		return
	}

	ultrawide := healthy
	ultrawide.TerminalWidth = 180
	narrow := healthy
	narrow.TerminalWidth = 72

	opts := RenderOptions{Theme: baseTheme, Shape: baseShape, BarStyle: baseBar, Layout: baseLayout, ASCII: ascii, Now: now, Usage: &healthyUsage}
	burnOpts := RenderOptions{Theme: baseTheme, Shape: baseShape, BarStyle: baseBar, Layout: baseLayout, ASCII: ascii, Now: now, Usage: &burnUsage}

	printPreviewBlock("wide (180):", Render(ultrawide, opts))
	printPreviewBlock("plain (120):", Render(healthy, opts))
	printPreviewBlock("pill (120):", Render(healthy, RenderOptions{Theme: baseTheme, Shape: ShapePill, BarStyle: baseBar, Layout: baseLayout, ASCII: ascii, Now: now, Usage: &healthyUsage}))
	printPreviewBlock("powerline (120):", Render(healthy, RenderOptions{Theme: baseTheme, Shape: ShapePowerline, BarStyle: baseBar, Layout: baseLayout, ASCII: ascii, Now: now, Usage: &healthyUsage}))
	printPreviewBlock("alert (120):", Render(burnFast, burnOpts))
	printPreviewBlock("narrow (72):", Render(narrow, opts))
	printPreviewBlock("ascii (120):", Render(healthy, RenderOptions{ASCII: true, Shape: baseShape, BarStyle: baseBar, Layout: baseLayout, Now: now, Usage: &healthyUsage}))
}

func printUsage() {
	lines := []string{
		"agy-status - Native status line for Antigravity CLI",
		"",
		"Usage:",
		"  agy-status [render flags]               Read status JSON from stdin and print status line",
		"  agy-status install [install flags]      Install binary and register statusLine in settings.json",
		"  agy-status uninstall                    Remove statusLine from settings.json and delete binary",
		"  agy-status config [config flags]        View or update ~/.gemini/antigravity-cli/agy-status.json",
		"  agy-status preview [preview flags]      Render sample output across states, themes, and shapes",
		"  agy-status version                      Print version",
		"  agy-status help                         Show this help",
		"",
		"Render / Config Flags:",
		"  --theme <name>    " + strings.Join(ThemeNames, " | "),
		"  --shape <name>    " + strings.Join(ShapeNames, " | "),
		"  --bar <name>      " + strings.Join(QuotaBarStyleNames, " | "),
		"  --layout <mode>   " + strings.Join(LayoutNames, " | "),
		"  --ascii / --nerd  Toggle ASCII fallback vs Nerd Fonts",
		"  --no-model        Omit model segment (stack mode)",
		"  --cost / --no-cost Toggle cost segment",
		"  --reset           (config only) Reset agy-status.json to defaults",
		"",
		"Install Flags:",
		"  --stack           Stack below default status line (adds --no-model)",
		"  --ascii           Use ASCII fallback icons",
		"  --theme / --shape / --bar / --layout  Save initial appearance to agy-status.json",
		"",
		"Preview Flags:",
		"  --theme <name|all>  --shape <name|all>  --bar <name|all>  --layout <mode|all>  --ascii",
	}
	fmt.Println(strings.Join(lines, "\n"))
}
