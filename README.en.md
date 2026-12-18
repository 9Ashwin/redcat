<p align="center">
  <img src="assets/logo/mark-256.png" alt="redcat" width="112" />
</p>

<h1 align="center">redcat</h1>

<p align="center"><strong>A local-first, plugin-friendly desktop GitHub workspace. First make browsing GitHub feel as effortless as a Xiaohongshu feed, then let everyone shape it into their own workspace.</strong></p>

<p align="center"><a href="README.md">简体中文</a> · English</p>

> Status: `0.1.0` developer preview. macOS and Windows packages are built by the GitHub Actions tag release workflow. They are currently unsigned (no Developer ID / notarization or Windows code-signing certificate configured).

<p align="center">
  <img src="docs/screenshots/home-light.png" alt="redcat discovery feed, light theme" width="920" />
</p>
<p align="center">
  <a href="docs/screenshots/detail-light.png">Detail modal with README analysis</a> ·
  <a href="docs/screenshots/home-dark.png">Dark theme</a> ·
  <a href="docs/screenshots/saved.png">Bookmarked</a> ·
  <a href="docs/screenshots/ai-settings.png">AI tool settings</a>
</p>

## What it does today

- **Editorial discovery feed**: warm-paper rail, centered pill search, segmented time windows, language select and red underline channel tabs; four-column waterfall; README images proxied by the host allowlist; generated text posters with highlighter strokes when no image is available (lavender, cream, mint, sky and Notes themes). Default GitHub OG cards are no longer dumped into the feed.
- **Card details**: owner avatar and name, heart counts, a `+Stars` pill on image covers, and a folded-corner bookmark signature. Theme, filters, bookmarks and AI preferences live in a host-owned state file and survive restarts.
- **Detail modal**: a 620px visual stage plus a 440px content column; rounded split card, floating top-left close button, author bar with a crimson primary action, AI quick-read, hashtags, README and a bottom bookmark/share bar.
- **GitHub views**: `Home / Following / Latest / Saved`, plus a personal area for `Notifications` (unread and mark all read), `Review requests`, `My PRs`, `Issues` and `Repositories`.
- **Sign in with GitHub**: OAuth Device Flow is the primary sign-in path (one-time code, automatic polling, optional `repo` scope). Access tokens are kept only on the host in the OS keychain (macOS Keychain, Windows Credential Manager, Linux Secret Service). `GITHUB_TOKEN` / `REDCAT_GITHUB_TOKEN` and the local `gh auth token` remain fallbacks.
- **AI README analysis**: automatically discovers and imports local **Claude Code CLI** and **Codex CLI**, reusing the login each CLI already has. Sidebar → `AI 分析工具` or `⌘K` lets you pick the preferred tool, enable/disable providers, and override the binary path or model. The detail modal asks the preferred CLI for a hook title, summary, highlights, tags and audience; if it fails or no CLI is available it falls back to a deterministic quick-read. Analyses are cached for 6 hours and README content for 15 minutes.
- **Local-first**: the Go host owns state (atomic `0600` files); React is just the view. Each session gets a one-time API token, the Host header accepts loopback only, and the media proxy allows only allowlisted HTTPS hosts, image types and an 8 MiB cap.
- **Keyboard and accessibility**: `J/K` or arrows move, `Enter` opens, `S` bookmarks, `O` opens externally, `/` focuses search, `⌘K / Ctrl+K` opens the command palette, `Esc` closes dialogs; `aria-*`, skeletons, empty/error states and `prefers-reduced-motion` are handled.

## Run it

Requirements: Go 1.27+, Node.js 24+, pnpm 11. The project pins MyGo `1.0.0-beta.14`.

```sh
pnpm install
pnpm dev                 # MyGo dev: Vite + local host + desktop window
```

Production build and browser debugging:

```sh
pnpm build:web
go build -o .local/redcat ./cmd/redcat
.local/redcat             # desktop window (embedded SPA, random loopback port, one-time token)
go run ./cmd/redcat --serve   # host only; prints the tokenized URL
```

Local desktop packages:

```sh
pnpm exec mygo build -platform darwin/universal     # macOS: build/darwin-universal/redcat-0.1.0.dmg
pnpm exec mygo build -platform windows/amd64        # needs NSIS; skipped on macOS if NSIS is absent
```

## Authentication and configuration

| Variable | Purpose |
| --- | --- |
| `REDCAT_GITHUB_CLIENT_ID` | Public Client ID of a GitHub OAuth App with Device Flow enabled. Without it, the Connect dialog shows setup guidance and `gh` / `GITHUB_TOKEN` still work. |
| `REDCAT_GITHUB_TOKEN` / `GITHUB_TOKEN` | Optional explicit GitHub token. Anonymous search is limited to roughly 10 requests/minute; a token raises the limit. |
| `REDCAT_STATE_DIR` | Override the host state directory (defaults to `os.UserConfigDir()/redcat`; contains `state.json` and `ai-providers.json`). |
| `REDCAT_GITHUB_API_BASE` | Override the GitHub API base URL (tests / enterprise proxies). |
| `REDCAT_GITHUB_OAUTH_BASE` | Override the OAuth base URL (tests only). |

- **Device Flow setup**: create an OAuth App in GitHub Developer settings, enable Device Flow, and expose its public Client ID as `REDCAT_GITHUB_CLIENT_ID`. The base scope is `read:user notifications`; ticking the private-repos option in the dialog adds `repo`. Tokens are persisted only in the OS keychain on the host side and are never embedded in page code, URLs or logs.
- **Fallback order**: explicit env token → Device Flow token in the keychain → `gh auth token`. `GITHUB_TOKEN` is process-local and is not written to disk.
- **No usable keychain** (e.g. a headless Linux session): the Device Flow token still works in memory for the current host session and the UI warns that it will not survive a restart.

## AI analysis tools

Open `AI 分析工具` at the bottom of the sidebar, or `⌘K` → `AI 分析工具…`.

- Auto-detects `claude` and `codex` in `PATH`, `~/.local/bin`, `~/.cargo/bin`, `~/go/bin`, `/opt/homebrew/bin` and `/usr/local/bin`; detected tools are enabled automatically.
- Configure the preferred provider (Auto: Claude Code first, then Codex CLI), enable/disable each provider, and override the executable path and model.
- Invocations:
  - Claude Code: `claude -p --tools "" --no-session-persistence --output-format json`, prompt on stdin.
  - Codex CLI: `codex exec --skip-git-repo-check --ephemeral --sandbox read-only --color never --output-last-message <tmp> -`, prompt on stdin.
  - Both run in a fresh temporary directory and use the CLI's existing login. redcat does not read or persist their credentials and leaves agent tools disabled. If the preferred CLI fails, the next enabled CLI is tried; if all fail the modal shows the deterministic quick-read and keeps a `刷新速读` retry.
- **README**: fetched through the GitHub raw README API (so private repos work with the current token), capped at 60,000 characters in the response with a truncation notice.
- **Caching**: per-repo analyses are cached in host memory for 6 hours; `刷新速读` forces a fresh CLI run.

Use `claude auth status` and `codex login status` to check each CLI's login state.

## Development checks

```sh
pnpm typecheck           # web + packages/ui
pnpm lint                # ESLint 10 + typescript-eslint + React hooks rules
make lint                # pnpm lint + golangci-lint run ./...
make check               # typecheck + lint + build:web + fmt-check + go test + go build
```

ESLint lives in `eslint.config.js`; Go lint lives in `.golangci.yml` (standard defaults plus bodyclose, errorlint, misspell, modernize, noctx, unconvert and usestdlibvars). `make lint` expects `golangci-lint` v2.16.0 or newer on the machine.

```text
cmd/redcat/main.go          MyGo native shell entry point (mygo.config.ts main points here)
internal/host/              loopback API, auth gate, media/state routes, lifecycle
internal/shell/             the only package importing mygo
internal/modules/github/    discovery, personal views, Device Flow, media proxy, covers, README, AI analysis
internal/modules/aicli/     Claude Code / Codex CLI discovery, persisted config and invocation
internal/plugins/           built-in plugin manifests/registry: github and ai-digest
web/                        React 19 + Vite SPA
packages/ui/                semantic tokens and presentational components
docs/                       design, plan, UI/UX, screenshots
```

## CI and Releases

- `.github/workflows/ci.yml` runs on pushes/PRs to `main` (Ubuntu): `pnpm install --frozen-lockfile`, typecheck, ESLint, golangci-lint, SPA build, `gofmt` check, Go tests and host build.
- `.github/workflows/release.yml` runs on `v*` tags (or `workflow_dispatch`) and builds:
  - macOS universal: `redcat-0.1.0.dmg`
  - Windows: `redcat-setup-0.1.0-amd64.exe` and `redcat-setup-0.1.0-arm64.exe` (NSIS installers built on an Ubuntu runner)
  - The publish job collects the artifacts, writes `SHA256SUMS.txt` and creates or updates the GitHub Release.
- **Signing**: the workflows do not yet configure an Apple Developer ID / notarization or a Windows code-signing certificate. Release artifacts are unsigned preview builds; add those secrets before a public signed release.
- **Before releasing**: keep `package.json`, `mygo.config.ts` and the tag in sync (`0.1.0` ↔ `v0.1.0`).

## Known limits

- GitHub write actions (Star, clone, comment) are not exposed yet. The modal's primary action opens GitHub; bookmarks stay local.
- Device Flow only works when `REDCAT_GITHUB_CLIENT_ID` is configured; no real Client ID is bundled.
- README content is rendered as sanitized plain text, not full Markdown, and remote images inside READMEs are not fetched.
- AI quality depends on the installed CLI's models and quota; offline/headless environments fall back to the deterministic quick-read.
- Windows installers are built in CI but have not been launched on a physical Windows machine; macOS verification notes live in `docs/plan.md`.

## Contributing and license

Issues and ideas are welcome; see [docs/plan.md](docs/plan.md) for remaining work. MIT licensed — see [LICENSE](LICENSE).

Design details live in [docs/design.md](docs/design.md), [docs/ui-ux.md](docs/ui-ux.md), [docs/plugin-spec.md](docs/plugin-spec.md) and [spec/v1](spec/v1/).

---

redcat is not affiliated with GitHub, Inc. GitHub, Invertocat and Octocat are trademarks of GitHub, Inc. The redcat mark is original artwork — see [assets/logo](assets/logo/).
