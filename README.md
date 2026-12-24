# ggm (Golang Github Models)

`ggm` is a small Linux CLI/tray tool for watching GitHub Copilot / premium request usage.

It shows:

- **Included credits/requests usage (observed)**: discounted/included premium requests reported by GitHub billing usage.
- **Additional usage (billed)**: net/billed premium requests and net cost.
- A per-model breakdown (when available).

> Note: GitHub's personal billing APIs expose usage totals, but they do not currently expose a single universal "included allowance remaining" number for every personal Copilot plan. `ggm` reports what the API returns and clearly labels limits as "not exposed" unless a budget/limit can be detected.

## Features

- CLI output (human-readable, plain, or JSON)
- Linux tray applet (StatusNotifierItem / DBus) with tooltip and menu
- Minimal dependencies (Go stdlib + `godbus/dbus` for tray)
- User-level install (no root)
- Optional auto-start via systemd user service or XDG autostart desktop entry

## Requirements

- Go 1.24+ to build
- Linux desktop with StatusNotifierItem tray support (KDE, GNOME with appindicator extension, Cosmic, etc.)
- GitHub credentials with access to your own billing usage

## Authentication

`ggm` looks for credentials in this order:

1. `--token` flag
2. `GGM_TOKEN` environment variable
3. `GITHUB_TOKEN` environment variable
4. `gh auth token` (if GitHub CLI is installed and authenticated)

The token must be able to read your own billing/usage data. For GitHub's newer billing endpoints, a fine-grained token with appropriate user billing/plan read permissions may be required (and the account must have access to the relevant billing endpoints). If you get 403/404 errors, check token permissions and account billing platform availability.

## Usage

CLI:

```bash
ggm
ggm --json
ggm --plain
ggm --user your-login --month 12 --year 2026
```

Tray mode:

```bash
ggm --tray
ggm --tray --interval 5m
```

Flags:

- `--token` GitHub token
- `--user` GitHub username (default: authenticated user)
- `--tray` run tray applet
- `--interval` refresh interval for tray mode (default `5m`)
- `--json` JSON output (CLI mode)
- `--plain` disable ANSI colors
- `--month`, `--year` reporting period

## Tray behavior

- The tray title shows compact usage status (e.g. included/billed premium request counts, or percent when a limit is known).
- Tooltip shows detailed usage, net cost, top models, and last refresh time.
- Menu shows a breakdown and actions:
  - Refresh now
  - Open billing settings
  - Quit
- Left-click/activate refreshes.

The implementation uses the standard StatusNotifierItem DBus protocol (`org.kde.StatusNotifierItem`) and DBusMenu, which works on modern Linux desktops including Wayland sessions.

## Development

```bash
make dev             # run CLI in dev mode
make run ARGS='--tray --interval 2m'
make test
make build           # builds ./bin/ggm
```

## Install (user only, no sudo)

Install binary to `~/.local/bin`:

```bash
make install
```

Make sure `~/.local/bin` is in your `PATH`.

### Auto-start with systemd user service (recommended)

```bash
make install-service
```

This installs:

- binary: `~/.local/bin/ggm`
- service: `~/.config/systemd/user/ggm.service`
- env file (if missing): `~/.config/ggm/env`

Edit `~/.config/ggm/env` to set `GGM_TOKEN` if needed, then restart:

```bash
systemctl --user restart ggm.service
systemctl --user status ggm.service
```

### Auto-start with XDG autostart (generic desktop fallback)

```bash
make install-autostart
```

This installs `~/.config/autostart/ggm.desktop`, which is supported by most desktop environments.

## Uninstall

```bash
make uninstall
```

This removes the binary and auto-start entries (systemd user service and XDG autostart). The config file `~/.config/ggm/env` is kept.

Specific removals:

```bash
make uninstall-service
make uninstall-autostart
```

## GitHub API endpoints used

`ggm` uses the authenticated user's endpoints when possible:

- `GET /user`
- `GET /users/{username}/settings/billing/premium_request/usage?year=&month=`
- `GET /users/{username}/settings/billing/usage/summary?year=&month=` (optional/context)
- `GET /users/{username}/settings/billing/budgets` (optional, best effort)

## Notes / limitations

- This tool is intended for personal Copilot usage visibility. Org/enterprise admin billing endpoints are different.
- "Included credits" limits are plan-specific and may not be exposed as a numeric monthly cap by API; `ggm` reports observed included/discounted usage.
- If your account is not on the relevant GitHub billing platform or token lacks permissions, API calls may fail with 403/404.
- Tray support depends on the desktop's StatusNotifierItem host.

## License

Add a license if/when you publish this repository.
