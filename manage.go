package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// Paths specifies the target settings file and installed binary location.
type Paths struct {
	SettingsPath   string
	InstallBinPath string
}

// DefaultPaths returns the standard Antigravity CLI settings and binary paths.
func DefaultPaths() (Paths, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return Paths{}, fmt.Errorf("resolve home directory: %w", err)
	}
	base := filepath.Join(home, ".gemini", "antigravity-cli")
	binName := "agy-status"
	if runtime.GOOS == "windows" {
		binName += ".exe"
	}
	return Paths{
		SettingsPath:   filepath.Join(base, "settings.json"),
		InstallBinPath: filepath.Join(base, "bin", binName),
	}, nil
}

// Install copies the executable to the target bin path and configures statusLine in settings.json.
func Install(paths Paths, srcExe string, stack bool, ascii bool) error {
	if paths.SettingsPath == "" || paths.InstallBinPath == "" {
		return errors.New("paths must not be empty")
	}

	if err := os.MkdirAll(filepath.Dir(paths.InstallBinPath), 0o755); err != nil {
		return fmt.Errorf("create bin directory: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(paths.SettingsPath), 0o755); err != nil {
		return fmt.Errorf("create settings directory: %w", err)
	}

	if err := copyBinaryAtomic(srcExe, paths.InstallBinPath); err != nil {
		return err
	}

	settings, err := loadSettings(paths.SettingsPath)
	if err != nil {
		return err
	}

	cmdStr := formatCommand(paths.InstallBinPath, stack, ascii)
	settings["statusLine"] = map[string]any{
		"type":               "command",
		"command":            cmdStr,
		"enabled":            true,
		"padding":            0,
		"stack_with_default": stack,
	}

	return writeSettingsAtomic(paths.SettingsPath, settings)
}

// Uninstall removes statusLine from settings.json and deletes the installed binary when possible.
func Uninstall(paths Paths) (binRemoved bool, err error) {
	if paths.SettingsPath != "" {
		if _, statErr := os.Stat(paths.SettingsPath); statErr == nil {
			settings, loadErr := loadSettings(paths.SettingsPath)
			if loadErr != nil {
				return false, loadErr
			}
			delete(settings, "statusLine")
			if writeErr := writeSettingsAtomic(paths.SettingsPath, settings); writeErr != nil {
				return false, writeErr
			}
		} else if !errors.Is(statErr, os.ErrNotExist) {
			return false, fmt.Errorf("stat settings.json: %w", statErr)
		}
	}

	if paths.InstallBinPath == "" {
		return true, nil
	}
	removeErr := os.Remove(paths.InstallBinPath)
	if removeErr == nil || errors.Is(removeErr, os.ErrNotExist) {
		return true, nil
	}
	return false, nil
}

func formatCommand(binPath string, stack bool, ascii bool) string {
	cmd := binPath
	if strings.ContainsAny(cmd, " \t") {
		cmd = `"` + cmd + `"`
	}
	if stack {
		cmd += " --no-model"
	}
	if ascii {
		cmd += " --ascii"
	}
	return cmd
}

func copyBinaryAtomic(src, dst string) error {
	if sameFilePath(src, dst) {
		return nil
	}

	in, err := os.Open(src)
	if err != nil {
		return fmt.Errorf("open source executable: %w", err)
	}
	defer in.Close()

	dstDir := filepath.Dir(dst)
	tmp, err := os.CreateTemp(dstDir, ".agy-status-bin-*")
	if err != nil {
		return fmt.Errorf("create temp binary: %w", err)
	}
	tmpPath := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpPath)
		}
	}()

	if _, err := io.Copy(tmp, in); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("copy executable: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("close temp binary: %w", err)
	}
	if err := os.Chmod(tmpPath, 0o755); err != nil {
		return fmt.Errorf("chmod temp binary: %w", err)
	}
	if err := os.Rename(tmpPath, dst); err != nil {
		return fmt.Errorf("replace installed binary: %w", err)
	}
	cleanup = false
	return nil
}

func sameFilePath(a, b string) bool {
	absA, errA := filepath.Abs(a)
	absB, errB := filepath.Abs(b)
	if errA != nil || errB != nil {
		return false
	}
	if evalA, err := filepath.EvalSymlinks(absA); err == nil {
		absA = evalA
	}
	if evalB, err := filepath.EvalSymlinks(absB); err == nil {
		absB = evalB
	}
	if runtime.GOOS == "windows" {
		return strings.EqualFold(absA, absB)
	}
	return absA == absB
}

func loadSettings(path string) (map[string]any, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return make(map[string]any), nil
		}
		return nil, fmt.Errorf("read settings.json: %w", err)
	}

	trimmed := strings.TrimSpace(string(data))
	if trimmed == "" {
		return make(map[string]any), nil
	}

	var settings map[string]any
	if err := json.Unmarshal([]byte(trimmed), &settings); err != nil {
		return nil, fmt.Errorf("parse settings.json: %w", err)
	}
	if settings == nil {
		settings = make(map[string]any)
	}
	return settings, nil
}

func writeSettingsAtomic(path string, settings map[string]any) error {
	encoded, err := json.MarshalIndent(settings, "", "  ")
	if err != nil {
		return fmt.Errorf("encode settings.json: %w", err)
	}
	encoded = append(encoded, '\n')

	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, ".settings-*.json")
	if err != nil {
		return fmt.Errorf("create temp settings: %w", err)
	}
	tmpPath := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpPath)
		}
	}()

	if _, err := tmp.Write(encoded); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("write temp settings: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("close temp settings: %w", err)
	}
	if err := os.Rename(tmpPath, path); err != nil {
		return fmt.Errorf("replace settings.json: %w", err)
	}
	cleanup = false
	return nil
}
