[中文](README.md)

# agy-status

## Project Overview

A single-binary status line tool built on the native Antigravity CLI `statusLine` interface, using Catppuccin Mocha colors and Nerd Fonts icons to display model and thinking effort, context window, token counts, session-cumulative cache hit rate bar, and segmented Gemini quota bars (5 blocks for 5h, 7 blocks for 7d).

## Development Setup

- Requirement: Go 1.24 or later (standard library only, no external dependencies or environment variables required).
- Local test and preview:

```powershell
go test ./...
go run . preview
```

## Build and Deployment

Build the executable:

```powershell
go build -o agy-status.exe .
```

Install or uninstall (updates or cleans `statusLine` in `~/.gemini/antigravity-cli/settings.json`):

```powershell
# Replace the default status line
.\agy-status.exe install

# Stack below the default status line (omits duplicate model name)
.\agy-status.exe install --stack

# Use plain-text fallback icons for terminals without Nerd Fonts
.\agy-status.exe install --ascii

# Uninstall and restore the default status line
.\agy-status.exe uninstall
```

You can also configure or remove it manually inside the Antigravity CLI TUI:

```text
/statusline ~/.gemini/antigravity-cli/bin/agy-status.exe
/statusline delete
```

## License

This project is licensed under the AGPL-3.0 License.
