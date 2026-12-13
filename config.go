package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Config stores persistent user appearance and display preferences in agy-status.json.
type Config struct {
	Theme    string `json:"theme,omitempty"`
	Shape    string `json:"shape,omitempty"`
	Bar      string `json:"bar,omitempty"`
	Layout   string `json:"layout,omitempty"`
	ASCII    *bool  `json:"ascii,omitempty"`
	ShowCost *bool  `json:"show_cost,omitempty"`
}

func defaultConfigPath() string {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return ""
	}
	return filepath.Join(home, ".gemini", "antigravity-cli", "agy-status.json")
}

// LoadConfig loads agy-status.json if present; missing files return an empty Config without error.
func LoadConfig(path string) (Config, error) {
	if path == "" {
		return Config{}, nil
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return Config{}, nil
		}
		return Config{}, fmt.Errorf("read config: %w", err)
	}
	trimmed := strings.TrimSpace(string(raw))
	if trimmed == "" {
		return Config{}, nil
	}
	var cfg Config
	if err := json.Unmarshal([]byte(trimmed), &cfg); err != nil {
		return Config{}, fmt.Errorf("parse config: %w", err)
	}
	return cfg, nil
}

// SaveConfig atomically writes Config to path.
func SaveConfig(path string, cfg Config) error {
	if path == "" {
		return errors.New("config path is empty")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("create config dir: %w", err)
	}
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return fmt.Errorf("encode config: %w", err)
	}
	data = append(data, '\n')

	tmp, err := os.CreateTemp(filepath.Dir(path), ".agy-status-cfg-*.json")
	if err != nil {
		return fmt.Errorf("create temp config: %w", err)
	}
	tmpPath := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpPath)
		}
	}()
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("write temp config: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("close temp config: %w", err)
	}
	if err := os.Rename(tmpPath, path); err != nil {
		return fmt.Errorf("replace config: %w", err)
	}
	cleanup = false
	return nil
}

func boolVal(p *bool, def bool) bool {
	if p == nil {
		return def
	}
	return *p
}

func boolPtr(v bool) *bool { return &v }

// EffectiveRenderOptions merges Config defaults with explicit CLI overrides.
func EffectiveRenderOptions(cfg Config, overrides RenderOptions, cliSet RenderFlagsSet) RenderOptions {
	opts := RenderOptions{
		Theme:       "cometix",
		Shape:       ShapePlain,
		BarStyle:    BarCells,
		Layout:      LayoutAuto,
		HideCost:    !boolVal(cfg.ShowCost, true),
		ASCII:       boolVal(cfg.ASCII, false),
		HideModel:   overrides.HideModel,
		Now:         overrides.Now,
		CacheHitPct: overrides.CacheHitPct,
		Usage:       overrides.Usage,
	}

	if cfg.Theme != "" {
		if t, ok := NormalizeTheme(cfg.Theme); ok {
			opts.Theme = t
		}
	}
	if cfg.Shape != "" {
		if s, ok := NormalizeShape(cfg.Shape); ok {
			opts.Shape = s
		}
	}
	if cfg.Bar != "" {
		if b, ok := NormalizeBarStyle(cfg.Bar); ok {
			opts.BarStyle = b
		}
	}
	if cfg.Layout != "" {
		if l, ok := NormalizeLayout(cfg.Layout); ok {
			opts.Layout = l
		}
	}

	if cliSet.Theme {
		opts.Theme = overrides.Theme
	}
	if cliSet.Shape {
		opts.Shape = overrides.Shape
	}
	if cliSet.BarStyle {
		opts.BarStyle = overrides.BarStyle
	}
	if cliSet.Layout {
		opts.Layout = overrides.Layout
	}
	if cliSet.ASCII {
		opts.ASCII = overrides.ASCII
	}
	if cliSet.HideCost {
		opts.HideCost = overrides.HideCost
	}
	return opts
}

// RenderFlagsSet records which options were explicitly specified on the command line.
type RenderFlagsSet struct {
	Theme    bool
	Shape    bool
	BarStyle bool
	Layout   bool
	ASCII    bool
	HideCost bool
}
