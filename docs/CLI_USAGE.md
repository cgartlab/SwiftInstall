# CLI Usage — SwiftInstall (`sis`)

## Overview

SwiftInstall is a cross-platform batch software installer. The primary interface is the `sis` CLI (Go), with legacy `.bat` (Windows) and `.sh` (macOS) scripts as fallbacks.

Two backends ship today, selected automatically by operating system:

- **macOS** → Homebrew (formula + cask)
- **Windows** → winget

Linux builds are produced, but no package backend is available there yet (running package commands returns a clear "platform not supported" error).

## Installation

```bash
# macOS one-liner
curl -fsSL https://raw.githubusercontent.com/cgartlab/SwiftInstall/main/install.sh | sh

# From source
go install github.com/cgartlab/SwiftInstall/cmd/sis@latest
```

## Commands

| Command | Description |
|---|---|
| `sis app` | Desktop window: the same UI in its own window, rendered by the system webview (WebView2 / WKWebView / WebKitGTK — no browser bundled). Only in builds made with the `gui` tag; otherwise it says so and points at `sis web` |
| `sis web` | The same UI in a browser on a loopback port (`--lan` for other devices, `--port`, `--no-open`) — for WSL, a server over SSH, or previewing |
| `sis gui` | Shorthand: opens the window when this build has one, the browser otherwise |
| `sis tui` | Interactive terminal UI for browsing the manifest and installing |
| `sis search <q>` | Search the current backend's software repository — Homebrew formulae + casks on macOS, the winget source on Windows (实测 Windows 上 `sis search ripgrep --format json` 返回 7 条命中) |
| `sis audit` | First-run environment check: scan installed apps, evaluate on verifiable dimensions, and suggest free/open alternatives. `--catalog <file>` uses a custom toollist YAML |
| `sis guide [app]` | Read-only migration playbook from an app to its free/open alternative (`--list` to list all; `--catalog` for a custom toollist) |
| `sis toollist` | `list` / `show [id]` / `export [id] [-o file]` — inspect and export a shareable toollist YAML (others load it with `sis audit --catalog`) |
| `sis explain <app>` | AI (LLM) first-pass: what the app is + free/open alternatives + migration notes. Requires `sis llm set`; output marked AI-generated |
| `sis doctor` | One-shot environment self-check: package manager, installed-app scan, toollist freshness, LLM config |
| `sis preset` | Save / list / show / delete named manifest presets |
| `sis install --preset <name>` | Install using a saved preset (also `-p` on list/status/gui/tui) |
| `sis install` | Install software from a manifest file |
| `sis uninstall` | Uninstall software listed in a manifest (`--yes` required) |
| `sis list` | List the packages in a manifest |
| `sis status` | Check which manifest packages are installed |
| `sis version` | Show version |

Built-in toollists: `mac-designers`, `developers`, `creators`, `essentials`, `privacy` (macOS) and `windows-essentials` (Windows); catalogs are filtered by the current OS. `sis audit` and `sis guide` accept `--toollist <id>` to choose one (default is chosen by the operating system: `mac-designers` on macOS, `windows-essentials` on Windows).

Global flags (available on every subcommand):

| Flag | Description |
|---|---|
| `-f, --file string` | Manifest path (default: auto-detect `sis.yaml` / `sis.yml` / `software_list.txt` / `packages.txt`) |
| `--format string` | Output format: `table`, `json`, `silent` (default `table`) |
| `--no-color` | Disable ANSI colours |

## Exit codes

Exit codes are the contract scripts rely on. Check the code; do not parse the Chinese output — that text changes.

| Code | Meaning | Typical cause | What a script should do |
|---|---|---|---|
| `0` | Success | Everything installed / removed, query answered | Continue |
| `1` | Failure (uncategorised) | An unexpected runtime error | Read `sis logs`; retrying may work |
| `2` | Usage error | Bad flag, invalid `--format`, malformed manifest, wrong argument count, missing `--yes` without a terminal | **Do not retry**; fix the command |
| `3` | Environment missing | Manifest file not found, no winget / Homebrew on this machine | Install the prerequisite, then retry |
| `4` | Partial failure | Some packages succeeded, some failed | Retry only the failed ones |
| `5` | Total failure | Nothing succeeded | Usually environment or permissions — fix that first |

`sis version --format json` gives machine-readable build info.

## Manifest Format

A manifest is a YAML file, or a plain-text list with one package ID per line.

```yaml
# packages.txt (YAML content)
proxy: http://127.0.0.1:7890
skip_existing: true
retry_count: 2
retry_delay: 3

packages:
  - id: git
    category: Dev
  - id: python@3.12
    category: Dev
  - id: visual-studio-code
    category: Dev
    kind: cask
  - id: figma
    category: Design
    kind: cask
    optional: true
```

Both the flat layout above and a nested `settings:` block are accepted. The parsed format is decided by **content**, not by extension: a file containing a `packages:` or `settings:` key is YAML even if it is named `.txt`; anything else is read as a one-ID-per-line list. Duplicate IDs are collapsed.

### Package fields

| Field | Type | Description |
|---|---|---|
| `id` | string | Package ID / Homebrew token (required) |
| `category` | string | Grouping for `sis list` |
| `kind` | string | `formula` or `cask` (Homebrew only; empty = auto-detect, formula first, then cask) |
| `optional` | bool | Failure does not count as `failed` and does not affect the exit code |

Plain-text list:

```text
# Dev
git
python@3.12
# Design
visual-studio-code
```

## Cross-Platform Support

| Platform | Primary | Legacy |
|---|---|---|
| macOS | `sis` CLI (Homebrew backend, formula + cask) | `macOS/install_packages.sh` (Homebrew) |
| Windows | `sis` CLI (winget backend) | `Windows/software_install.bat` |
| Linux | build artifacts only — no package backend yet | — |

The macOS sample manifest lives at [`macOS/packages.txt`](../macOS/packages.txt); it uses real lowercase Homebrew tokens and marks GUI apps with `kind: cask`.

## Test Manifests

Test fixtures live in the project root as `test_manifest_*` files and are not used at runtime:

| File | Purpose |
|---|---|
| `test_manifest_valid.yaml` | Valid manifest, three packages |
| `test_manifest_dup.yaml` | Duplicate IDs — collapsed to two packages |
| `test_manifest_invalid.yaml` | Contains an empty ID — rejected by validation |
| `test_manifest_empty.yaml` | No packages — rejected by validation |
| `test_manifest_optional.yaml` | Exercises `optional: true` |
| `test_manifest_unknown_fields.yaml` | Unknown keys are ignored |
| `test_manifest_broken.yaml` | Malformed YAML — parse error |
| `test_manifest_txt.txt` | Plain-text list with category comments |

## Project Layout

```
SwiftInstall/
├── cmd/sis/          # CLI entry point
├── internal/
│   ├── cli/          # Cobra commands + global flags + gui + tui
│   ├── engine/       # batch install/uninstall orchestration
│   ├── manifest/     # manifest parsing, dedupe, validation
│   ├── backend/      # Backend interface + registry + homebrew + winget
│   ├── gui/          # local web GUI (HTTP + SSE) with embedded front-end
│   ├── tui/          # interactive terminal UI (bubbletea/lipgloss)
│   └── ui/           # terminal / json / silent renderers
├── Windows/          # legacy .bat installer + example manifest
├── macOS/            # legacy .sh installer + example manifest
├── install.sh        # macOS one-line installer
└── install.ps1       # Windows one-line installer
```

## Troubleshooting

- Homebrew not found on macOS — install it from <https://brew.sh/> and ensure `brew` is on `PATH`.
- `winget is not installed or not in PATH` — install App Installer from the Microsoft Store.
- `未找到清单文件` — pass `-f <path>` or create one of the auto-detected manifest names.
- `清单文件校验失败` — the manifest has no packages or a package with an empty ID.
- `No available formula or cask` on macOS — check the token; GUI apps need `kind: cask`.
- Check `DESIGN_ISSUES.md` for historical design decisions and limitations.
