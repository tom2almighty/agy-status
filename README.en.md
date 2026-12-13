[中文](README.md)

# agy-status

## Project Overview

A zero-dependency single-binary status line tool built on the native Antigravity CLI `statusLine` interface. Supports 8 color themes (`cometix`, `catppuccin`, `tokyo-night`, `rose-pine`, `gruvbox`, `nord`, `dracula`, `mono`), 3 frame shapes (`plain`, `pill`, `powerline`), 4 quota bar styles (`cells`, `thin`, `ring`, `none`), and width-adaptive layouts (`auto`, `single`, `two-line`), displaying model and thinking effort, context window, tokens and session-cumulative cache hit rate, native CLI session/daily cost, and Gemini 5h/7d quota bars.

## Development Setup

- Requirement: Go 1.24 or later (standard library only, no external dependencies, no network requests, and no environment variables required).
- Local test and preview:

```powershell
go test ./...
go run . preview
go run . preview --theme all
go run . preview --shape all
go run . preview --bar all
go run . preview --layout all
```

## Build and Deployment

Build the executable:

```powershell
go build -o agy-status.exe .
```

Install or uninstall (updates or cleans `statusLine` in `~/.gemini/antigravity-cli/settings.json`):

```powershell
# Replace the default status line (optional initial appearance saved to agy-status.json)
.\agy-status.exe install
.\agy-status.exe install --theme cometix --shape powerline --bar cells

# Stack below the default status line (omits duplicate model name)
.\agy-status.exe install --stack

# Use plain-text fallback icons for terminals without Nerd Fonts
.\agy-status.exe install --ascii

# Uninstall and restore the default status line
.\agy-status.exe uninstall
```

Switch themes, shapes, or layout at any time (writes to `~/.gemini/antigravity-cli/agy-status.json` and takes effect on the next status refresh without restarting `agy`):

```powershell
# Inspect current settings and available options
agy-status config

# Update theme, shape, quota bar style, layout, or toggles
agy-status config --theme tokyo-night --shape pill --bar thin
agy-status config --layout two-line
agy-status config --no-cost
agy-status config --reset
```

You can also configure or remove it manually inside the Antigravity CLI TUI:

```text
/statusline ~/.gemini/antigravity-cli/bin/agy-status.exe
/statusline delete
```

## License

This project is licensed under the AGPL-3.0 License. Color themes and frame layouts are inspired by [ncdeng/agy-zh-pack](https://github.com/ncdeng/agy-zh-pack) (MIT License).
