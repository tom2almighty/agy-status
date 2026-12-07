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

var version = "0.3.0"

const maxStdinSize = 4 << 20 // 4 MiB

func main() {
	args := os.Args[1:]

	if len(args) == 0 || strings.HasPrefix(args[0], "--") && args[0] != "--version" && args[0] != "--help" {
		hideModel := false
		ascii := false
		for _, a := range args {
			switch a {
			case "--no-model":
				hideModel = true
			case "--ascii":
				ascii = true
			case "-h", "--help":
				printUsage()
				return
			default:
				fmt.Fprintf(os.Stderr, "unknown flag: %s\n", a)
				os.Exit(1)
			}
		}
		runStatusLine(hideModel, ascii)
		return
	}

	switch args[0] {
	case "install":
		stack := false
		ascii := false
		for _, a := range args[1:] {
			switch a {
			case "--stack":
				stack = true
			case "--ascii":
				ascii = true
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
	case "preview":
		runPreview()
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

func runStatusLine(hideModel bool, ascii bool) {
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

	var cacheHitPct *float64
	if pct, ok := ResolveSessionCache(defaultCacheDir(), payload); ok {
		cacheHitPct = &pct
	}

	line := Render(payload, RenderOptions{
		HideModel:   hideModel,
		ASCII:       ascii,
		Now:         time.Now(),
		CacheHitPct: cacheHitPct,
	})
	if line != "" {
		fmt.Println(line)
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

func runPreview() {
	now := time.Date(2026, 12, 7, 16, 30, 0, 0, time.UTC)

	healthyRem5h := 0.94
	healthyRem7d := 0.87
	healthySec5h := int64(2*3600 + 30*60)    // 50% time left -> slower than pace
	healthySec7d := int64(3*86400 + 12*3600) // 50% time left -> slower than pace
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
				CacheReadInputTokens: 83600, // 88%
			},
		},
		Quota: map[string]QuotaBucket{
			"gemini-argon-wtu-5h": {
				RemainingFraction: &healthyRem5h,
				ResetInSeconds:    &healthySec5h,
			},
			"gemini-argon-wtu-weekly": {
				RemainingFraction: &healthyRem7d,
				ResetInSeconds:    &healthySec7d,
			},
		},
		CycleMode:     "plan",
		TerminalWidth: 136,
	}

	freshRem5h := 0.98
	freshRem7d := 0.97
	freshSec5h := int64(4*3600 + 56*60) // ~98.7% time left -> calm normal marker
	freshSec7d := int64(6*86400 + 22*3600)
	freshWin := Payload{
		Model: &ModelInfo{
			ID:          "Gemini 4 Neon",
			DisplayName: "Gemini 4 Neon",
			Effort:      "high",
		},
		ContextWindow: &ContextWindow{
			TotalInputTokens:  22400,
			TotalOutputTokens: 8120,
			ContextWindowSize: 1048576,
			UsedPercentage:    4.8,
			CurrentUsage: &CurrentUsage{
				InputTokens:          2800,
				OutputTokens:         400,
				CacheReadInputTokens: 17200, // 86%
			},
		},
		Quota: map[string]QuotaBucket{
			"gemini-5h": {
				RemainingFraction: &freshRem5h,
				ResetInSeconds:    &freshSec5h,
			},
			"gemini-weekly": {
				RemainingFraction: &freshRem7d,
				ResetInSeconds:    &freshSec7d,
			},
		},
		CycleMode:     "auto",
		TerminalWidth: 136,
	}

	fastRem5h := 0.40
	fastRem7d := 0.12
	fastSec5h := int64(4*3600 + 20*60) // ~87% time left -> faster than pace
	fastSec7d := int64(6 * 86400)      // ~86% time left -> faster than pace
	burnFast := Payload{
		Model: &ModelInfo{
			ID:          "Gemini 4 Argon",
			DisplayName: "Gemini 4 Argon",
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
				CacheReadInputTokens: 45000, // 45%
			},
		},
		Quota: map[string]QuotaBucket{
			"gemini-argon-wtu-5h": {
				RemainingFraction: &fastRem5h,
				ResetInSeconds:    &fastSec5h,
			},
			"gemini-argon-wtu-weekly": {
				RemainingFraction: &fastRem7d,
				ResetInSeconds:    &fastSec7d,
			},
		},
		CycleMode:     "accept-edits",
		TerminalWidth: 136,
	}

	med := healthy
	med.TerminalWidth = 100

	narrow := healthy
	narrow.TerminalWidth = 68

	fmt.Printf("%-16s %s\n", "healthy (136):", Render(healthy, RenderOptions{Now: now}))
	fmt.Printf("%-16s %s\n", "fresh-win (136):", Render(freshWin, RenderOptions{Now: now}))
	fmt.Printf("%-16s %s\n", "burn-fast (136):", Render(burnFast, RenderOptions{Now: now}))
	fmt.Printf("%-16s %s\n", "medium (100):", Render(med, RenderOptions{Now: now}))
	fmt.Printf("%-16s %s\n", "narrow (68):", Render(narrow, RenderOptions{Now: now}))
	fmt.Printf("%-16s %s\n", "ascii (136):", Render(healthy, RenderOptions{ASCII: true, Now: now}))
}

func printUsage() {
	lines := []string{
		"agy-status - Native status line for Antigravity CLI",
		"",
		"Usage:",
		"  agy-status [--no-model] [--ascii]       Read status JSON from stdin and print status line",
		"  agy-status install [--stack] [--ascii]  Install binary and register statusLine in settings.json",
		"  agy-status uninstall                    Remove statusLine from settings.json and delete binary",
		"  agy-status preview                      Render sample output across states and widths",
		"  agy-status version                      Print version",
		"  agy-status help                         Show this help",
	}
	fmt.Println(strings.Join(lines, "\n"))
}
