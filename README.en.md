<div align="center">
  <img src="assets/logo/mark-256.png" alt="redcat" width="96" />
  <h1>redcat · 小红猫</h1>
  <p><strong>A local-first, plugin-oriented desktop GitHub workspace. The outer layer is the workspace; GitHub and AI Digest are switchable plugins.</strong></p>
  <p>
    <a href="https://github.com/9Ashwin/redcat/releases/latest"><img src="https://img.shields.io/badge/%E2%AC%87%20Download-v0.2.0-EA4C89?style=flat-square" alt="Download v0.2.0" /></a>
    <img src="https://img.shields.io/badge/macOS%20%2B%20Windows-preview-EA4C89?style=flat-square" alt="macOS + Windows preview" />
    <img src="https://img.shields.io/badge/Go-1.27-00ADD8?style=flat-square" alt="Go 1.27" />
    <img src="https://img.shields.io/badge/React-19-61DAFB?style=flat-square" alt="React 19" />
    <img src="https://img.shields.io/badge/MyGo-1.0.0--beta.14-4355E8?style=flat-square" alt="MyGo 1.0.0-beta.14" />
  </p>
  <p><a href="README.md">简体中文</a> · English</p>
</div>

> **Download the stable release: [v0.2.0 · redcat](https://github.com/9Ashwin/redcat/releases/latest)** · **Latest preview: [v0.2.12 (preview)](https://github.com/9Ashwin/redcat/releases/tag/v0.2.12)** — macOS universal DMG (Apple Silicon + Intel), Windows amd64/arm64 installers, `SHA256SUMS.txt`.
> Status: `v0.2.0` is published as Latest; the `v0.2.12` preview adds SSE streaming for GitHub discovery & AI analysis, concurrency/cache fixes, and refreshed screenshots. Local macOS builds are ad-hoc signed (right-click Open may be needed for downloaded DMGs); Windows installers are CI-built and not yet exercised on Windows hardware.

## Screenshots

<p align="center">
  <img src="docs/screenshots/overview.png" alt="redcat workspace overview with the workspace plugin switcher and GitHub / model provider / AI Digest cards" width="920" />
  <br/><sub><strong>Workspace overview</strong>: the top-level sidebar switches between workspace plugins (Overview / GitHub / AI Digest); GitHub is no longer the whole app. Overview summarizes account, model availability, today’s digest, and shortcuts.</sub>
</p>

| GitHub detail dialog (AI summary + README) | Warm-paper editorial feed |
| :---: | :---: |
| <a href="docs/screenshots/detail-light.png"><img src="docs/screenshots/detail-light.png" alt="Open GitHub detail dialog with AI summary, README, bookmark and copy-link footer" width="100%" /></a> | <a href="docs/screenshots/home-light.png"><img src="docs/screenshots/home-light.png" alt="Warm-paper editorial discovery feed" width="100%" /></a> |
| **Detail dialog**: two-column stage + 440px content column with a fixed footer, shown with a real AI summary and README | **GitHub plugin**: pill search, channel underline tabs, four-column masonry, poster covers, heart counts, and bookmark corners |

| Model providers & onboarding | Model API: protocols / models.dev / custom headers |
| :---: | :---: |
| <a href="docs/screenshots/ai-settings.png"><img src="docs/screenshots/ai-settings.png" alt="Model provider settings: discover without importing, explicit import action per CLI" width="100%" /></a> | <a href="docs/screenshots/ai-providers.png"><img src="docs/screenshots/ai-providers.png" alt="Model API settings: OpenAI / Anthropic / Gemini protocols, models.dev suggestions, custom headers" width="100%" /></a> |
| **Discover ≠ import**: local Claude Code / Codex / OpenCode / Antigravity CLIs are detected, but only become active after the user ticks “Import & enable” or supplies a custom path / API config and saves | **Generic AI module**: OpenAI-compatible / Anthropic Messages / native Gemini protocols; model suggestions come from host-cached models.dev; API keys go to the system keychain |

| AI Digest plugin | English workspace UI |
| :---: | :---: |
| <a href="docs/screenshots/digest.png"><img src="docs/screenshots/digest.png" alt="AI Digest plugin with issue archive, weekly themes, core signals and selected projects" width="100%" /></a> | <a href="docs/screenshots/overview-en.png"><img src="docs/screenshots/overview-en.png" alt="redcat workspace overview in English" width="100%" /></a> |
| Aggregates GitHub / Hacker News / arXiv / AI blogs, reviews and synthesizes core signals, selected projects and grouped dynamics; issue archive, weekly themes, source/keyword filters and raw view | Instant zh / English switch covering titles, empty states, errors, dates/numbers and aria labels |

| Whole-palette rotation: Indigo overview | Rotated detail dialog (Notes sheet + primary action) |
| :---: | :---: |
| <a href="docs/screenshots/palette-indigo-overview.png"><img src="docs/screenshots/palette-indigo-overview.png" alt="Workspace overview in the Indigo scheme: cool lavender paper, indigo buttons and cards" width="100%" /></a> | <a href="docs/screenshots/palette-indigo-detail.png"><img src="docs/screenshots/palette-indigo-detail.png" alt="Detail dialog in the Indigo scheme: the Notes sheet turns rose, primary button indigo" width="100%" /></a> |
| Canvas, surfaces, cards, borders, ink, links and badges all derive together—not just buttons | The five poster sheets and highlighter marks rotate in hue; light and dark each get their own full palette |

<p align="center">
  <a href="docs/screenshots/settings.png">Settings dialog (GitHub sign-in included)</a> ·
  <a href="docs/screenshots/palette-dialog.png">Color scheme dialog</a> ·
  <a href="docs/screenshots/home-dark.png">Dark theme</a> ·
  <a href="docs/screenshots/saved.png">Folded-corner bookmarks</a>
</p>

## What it does today

### Workspace shell
- **Start from the workspace**: the top-level sidebar is a workspace plugin switcher (Overview / GitHub / AI Digest). GitHub’s Home, Following, Latest, Saved and personal navigation only appears while the GitHub plugin is active; AI Digest shows just its own page.
- **Settings entry**: the sidebar footer keeps only Settings and the version; theme (Light/Dark), language (中文/EN), color scheme, model providers, GitHub AI toggle, check/one-click update and Refresh current page live in the Settings dialog, while the `⌘K` palette still exposes direct commands.
- **Overview panel**: GitHub connection state, unread/saved counts, model availability/preference/detected list, today’s digest card, plugin cards and quick links. `⌘1` / `Ctrl+1` or the command palette returns to Overview; refresh reloads the data sources.
- **Icon red `#ff2347` default** (matching the app icon) on warm-paper light and true-dark themes; bookmark corners, unread badges, active underlines and primary actions share the exact same red; links/tags use a darker accessible sibling `#d11433` (dark `#ff8a9a`) and error red belongs to the same family. **Custom color schemes** (Settings → Color scheme): six presets plus any `#rrggbb` color, with automatic dark/light ink contrast, saved in host `state.json` and easy to reset. **Whole-palette rotation**: non-default accents derive canvas, card surfaces, borders, primary/secondary/muted ink, links, the five poster sheets (including Notes) and highlighter marks in the chosen hue, with separate light and dark values; radii and typography stay. Default Icon Red keeps the hand-tuned warm-paper tokens, and reset removes every inline override.
- **zh / en i18n**: typed catalogs with `{name}` interpolation and locale → English → key fallback; `?lang=zh|en` overrides and persists to host state; switch it from the Settings dialog or command palette. Numbers/dates use `Intl` or localized helpers; `web/scripts/check-i18n.mjs` enforces key/placeholder parity and flags hard-coded CJK in UI code.

### GitHub plugin
- **GitHub sign-in settings** (Settings → GitHub): account row with `@login · source` (keychain / gh CLI / env token), OAuth Client ID (public; stored in `state.json`, blank falls back to `REDCAT_GITHUB_CLIENT_ID`), OAuth Client Secret (**write-only, stored only in the system keychain—never `state.json`, never echoed**), and “Sign out”. Local `gh` credentials are detected and used automatically (including install locations outside the minimal GUI PATH: `/opt/homebrew/bin`, `~/.local/bin`, …) without a manual toggle; signing out clears the keychain token and disables the `gh` fallback (persisted in `state.json`), while “Use existing local auth” re-enables it. Env tokens show the env source and are marked as not sign-out-able in-app.
- **Sign-in methods**: **Device Flow (code sign-in)** is the default—the first connection opens an in-dialog 3-step wizard: open GitHub's Create OAuth App page with one click, copy `Application name / Homepage URL / Redirect URI`, check Enable Device Flow and uncheck Expire user access tokens; paste the **Client ID**, press “Save & get code”, then enter the GitHub code. No Client Secret is required.
- **One-click browser authorization (optional, self-hosted local mode)**: expand “One-click browser sign-in (optional)” in the wizard and paste your OAuth App's **Client Secret** (write-only, system keychain only—never `state.json`, never echoed). The sign-in dialog then offers “Authorize GitHub in browser”: system browser opens GitHub's authorize page → click **Authorize** → redcat signs in automatically. Set the Redirect URI to `http://127.0.0.1/` (random loopback port is allowed); Authorization Code + PKCE(S256) + `state` protect the callback. For public distribution keep Device Flow as default or use an OAuth relay rather than shipping one shared secret.
- **Discovery feed**: warm-paper canvas, 208px sidebar, centered pill search, `24h / 3d / 7d` windows and language filter, channel underline tabs, four-column masonry, README image covers or five generated poster themes, clickable heart Star buttons (real GitHub star/unstar, accent red when starred), `+N` pill and folded-corner bookmarks. Supports **SSE streaming & progressive rendering** (`/api/github/discover/stream` streams cached and fresh cards incrementally), parallel profile `/user` + notifications fetching, and persistent host caches (`DefaultStateDir()/cache/github/`, 15-minute freshness + stale-while-revalidate + error fallback), so relaunches render from cache instead of refetching.
- **GitHub AI switch** (Settings → AI): turn off model-backed GitHub features; repo details then use only the local heuristic summary without calling a model, while AI Digest is unaffected. Failed model calls show the actual reason with retry, and degraded fallbacks are cached for only 2 minutes.
- **Detail dialog**: desktop `height: min(760px, calc(100dvh - 7.5rem))`; left visual stage + 440px content column, floating close button, fixed footer kept inside the viewport at 1440×900 and 1280×700. **Streaming AI summaries over SSE** (`/api/github/analysis/stream`, supporting Claude CLI `stream-json` and native OpenAI / Anthropic / Gemini streaming so hook title, summary, intro and features render progressively) + README plain text + bookmark/copy-link/open footer.
- **Personal area**: notifications (unread + mark all read), review PRs, authored PRs, assigned issues, repositories; GitHub OAuth Device Flow with the token stored only in the host system keychain, plus `GITHUB_TOKEN` / `gh auth token` fallbacks and optional `repo` scope.
- **Local-first state**: theme, channel, window, language, locale, bookmarks, custom accent and AI config live in host `state.json` / `ai-providers.json` (atomic writes, mode `0600`); business state is not persisted in localStorage.

### AI Digest plugin
- Registered as a first-party feature plugin with a manifest and routes (`/api/plugins/digest*`), shown in the plugin switcher, overview and command palette.
- **Parallel multi-source aggregation** (modelled on Whale's digest pipeline): GitHub search (trending/new repos, borrowing the host's read-only GitHub credential to avoid anonymous 403s), Hacker News (Algolia), Hugging Face Daily Papers, arXiv, Simon Willison / HF Blog / OpenAI News / Latent Space Atom/RSS. Default windows are HN 48h, GitHub 7d, arXiv 72h, blogs 72h; a failed source becomes a warning without blocking the rest.
- **Cross-day dedupe and rule ranking**: builds a seen index from the last 7 days of archives plus `plugins/digest/memory.json` and GitHub star snapshots (for velocity), then scores by source weight, keywords, freshness and velocity; when too few candidates remain it relaxes dedupe with a warning.
- **Model review + synthesis**: asks the model to select 10–14 items under constraints (≥5 sources, ≤4 per source, ≤50% GitHub; falls back to rule selection on review failure), then writes a structured brief: `Core signals` (with takeaways), `Selected projects & papers`, `Dynamics by topic`, and `Raw source index`. Project and group URLs are validated against the candidate pool; model errors, timeouts or a missing provider produce a deterministic degraded brief with the reason recorded.
- **Views**: issue archive sidebar (month groups, prev/next issue), weekly theme chips (jump to the latest issue containing the theme), per-issue keyword filter, source filter (All / GitHub / Hacker News / arXiv / Blogs), clickable **Star** on GitHub project cards, Brief / Raw toggle (safe React Markdown renderer, no HTML injection), run notes and degraded banner; saving model settings regenerates a fallback brief automatically.
- Archives atomically (`0600`) per day to `DefaultStateDir()/plugins/digest/digests/<date>.json` with structured fields and Markdown content; legacy highlights-only archives are normalized on read. Verified live with Claude Code and local `agy` (Antigravity ACP).
- **Check & one-click update** (Settings → Workspace): silent startup check plus manual check against GitHub Releases (preview included), showing version and notes; on macOS it downloads the DMG, verifies `SHA256SUMS.txt`, atomically replaces the app and relaunches (backup/rollback/quarantine flow like Firefly); dev builds and other platforms get a release-page hint.

### Generic AI module (not GitHub-specific)
Feature code depends only on `ai.Generator` (free text) or `ai.JSONCompleter` / `ai.CompleteJSON` (structured JSON) from `internal/modules/ai`, passing `ai.Request{Task, System, Prompt, Locale, JSON}`. Prompt assembly, preferred-provider fallback, credentials, protocols, timeouts and error mapping stay in the module. See [docs/plugin-authoring.md](docs/plugin-authoring.md) and [.agents/skills/redcat-plugin/SKILL.md](.agents/skills/redcat-plugin/SKILL.md).

- **CLI providers** (auto-discovered only; users explicitly tick “Import & enable” and save in settings):
  - Claude Code: `claude -p --tools "" --no-session-persistence --output-format json`, prompt via stdin.
  - Codex CLI: `codex exec --skip-git-repo-check --ephemeral --sandbox read-only --color never --output-last-message <tmp> -`, prompt via stdin.
  - OpenCode: `opencode run --model <provider/model>`, reusing the user’s own `opencode.json / opencode.jsonc` (providers, models and headers stay in OpenCode’s config).
  - Antigravity (`agy`): a minimal **Agent Client Protocol** client over `agy acp` (initialize → session/new → optional session/set_model → session/prompt), collecting only `agent_message_chunk` text. It advertises no filesystem/terminal capabilities, cancels permission requests, and never passes `--dangerously-skip-permissions`. Verified against a logged-in local agy.
- **Model API provider** (`GET/PUT /api/ai/providers`; config stays on the host and keys go only to the system keychain):
  - Protocols: **OpenAI-compatible Chat Completions**, **Anthropic Messages** (`x-api-key` + `anthropic-version: 2023-06-01`), **Google Gemini `generateContent`** (`x-goog-api-key`).
  - Configurable Base URL (protocol switch fills defaults), model, write-only API key, and up to 20 custom request headers (`Name: Value`; can override Authorization).
  - **models.dev catalog (provider-first)**: host-only fetch of `https://models.dev/api.json` (clients cannot pass a URL), ETag revalidation, 30-minute TTL, 32 MiB cap, `0600` disk snapshot and stale fallback; normalizes 300+ providers from `npm` + default endpoints (protocol / default Base URL / API-key env var / models). Settings picks a provider first, filling protocol and Base URL, then suggests that provider's models; `GET /api/ai/catalog` lists providers and `GET /api/ai/catalog?source=<id>` returns one provider's models; a Custom option still allows manual protocol/Base URL.
- Falls back in preferred order across imported, available providers; when none work, features degrade gracefully.
- Custom paths, models and preference are managed in the AI settings dialog; default tests use fakes/httptest and never call live models.

## Quick start

Requires Go 1.27+, Node.js 24+, pnpm 11. Pinned to MyGo `1.0.0-beta.14`.

```sh
pnpm install --frozen-lockfile
pnpm dev                                  # MyGo dev: Vite + local host + desktop window
pnpm build:web && go build -o .local/redcat ./cmd/redcat
.local/redcat                             # desktop window (embedded SPA + loopback host + per-launch token)
go run ./cmd/redcat --serve --addr 127.0.0.1:7788   # host only; prints the tokenized URL
```

Packaging:

```sh
pnpm exec mygo build -platform darwin/universal     # macOS build/darwin-universal/redcat-0.1.0.dmg (local ad-hoc)
pnpm exec mygo build -platform windows/amd64        # needs NSIS; Windows artifacts are primarily built in CI
```

After building on macOS, install it into `/Applications` and point LaunchServices at the installed copy:

```sh
chmod +x scripts/install-macos.sh
make install-macos            # or ./scripts/install-macos.sh --open
```

The DMG includes an `Applications` shortcut; drag `redcat.app` there before opening. Running directly from the read-only DMG and then clicking a stale icon after ejecting the volume produces “The application redcat can no longer be opened”; use `make install-macos` or drag to Applications instead.

## Configuration

| Variable | Purpose |
| --- | --- |
| `REDCAT_GITHUB_CLIENT_ID` | Public Client ID of a Device Flow-enabled GitHub OAuth App; when omitted, the connect dialog explains the fallback to `gh` / `GITHUB_TOKEN` |
| `REDCAT_GITHUB_TOKEN` / `GITHUB_TOKEN` | Optional GitHub token (anonymous search is ~10 req/min); process-only, never written to disk |
| `REDCAT_STATE_DIR` | Overrides the host state dir (default `os.UserConfigDir()/redcat`; holds `state.json`, `ai-providers.json`, `cache/models-dev.json`, `plugins/`) |
| `REDCAT_GITHUB_API_BASE` / `REDCAT_GITHUB_OAUTH_BASE` | Override GitHub API / OAuth base URLs for testing or enterprise proxies |
| `REDCAT_LIVE_AGY` | Set to `1` to run the live `agy acp` test (`go test ./internal/modules/ai -run TestAgyACPGenerateLive`) |

- **Device Flow**: create an OAuth App in GitHub Developer settings, enable Device Flow, and export its Client ID. Default scope is `read:user notifications`; ticking “read private repos/notifications” adds `repo`. Tokens are written to the system keychain by the host and never reach pages, URLs or logs.
- **Model API keys**: written only to the system keychain via `go-keyring`; `GET /api/ai/providers` exposes `hasApiKey` only. CLI credentials belong to each CLI; redcat never reads or stores them.

## Development & checks

```sh
make check            # single gate: typecheck + ESLint/i18n + build:web + gofmt + go test + go build
make lint             # ESLint + i18n check + golangci-lint
pnpm check:i18n       # zh/en key/placeholder parity + hard-coded CJK check
REDCAT_LIVE_AGY=1 go test ./internal/modules/ai -run TestAgyACPGenerateLive -v
```

```text
cmd/redcat/main.go          MyGo shell entry (mygo.config.ts main: "./cmd/redcat")
internal/host/              loopback API, token gate, plugin registration, state, media/catalog handlers
internal/shell/             the only package importing MyGo
internal/modules/ai/        generic AI module (providers / manager / request / api / cli / agy)
internal/modules/modelcatalog/  models.dev fetch, normalization, cache and stale fallback
internal/modules/github/    GitHub plugin backend (discovery, personal area, Device Flow, media, README, AI summary)
internal/plugins/           plugin registry/manifests; github and ai-digest plugins
web/                        React 19 + Vite SPA (pages, I/O, i18n catalogs, color schemes)
packages/ui/                presentation-only package: tokens.css, DESIGN.md, components and hooks
docs/                       design, plan, UI/UX, plugin authoring and screenshots
.agents/skills/             coding-agent skills (plugin, UI/i18n/screenshots, AI provider)
```

## Build plugins & use AI from any feature

- [CONTRIBUTING.md](CONTRIBUTING.md) · [docs/plugin-authoring.md](docs/plugin-authoring.md) · [.agents/skills/redcat-plugin/SKILL.md](.agents/skills/redcat-plugin/SKILL.md) · [.agents/skills/redcat-ai-provider/SKILL.md](.agents/skills/redcat-ai-provider/SKILL.md)
- External executable plugin spec (0.3 draft; built-in plugins do not use an external process yet): [docs/plugin-spec.md](docs/plugin-spec.md)
- Community & security: [SECURITY.md](SECURITY.md), [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md), [SUPPORT.md](SUPPORT.md), [MAINTAINERS.md](MAINTAINERS.md), [CHANGELOG.md](CHANGELOG.md)

## CI & Release

- `.github/workflows/ci.yml`: installs with `pnpm install --frozen-lockfile`, runs typecheck, ESLint + i18n check, golangci-lint, web build, gofmt check, Go tests and the host build on push/PR to `main`.
- `.github/workflows/release.yml`:
  - **push `main` / manual `workflow_dispatch`**: `scripts/release-version.mjs` derives `v0.2.<run>` from the `package.json` major.minor (`0.2.0`) plus the workflow run number (numeric-only semver, safe for DMG names and Windows NSIS version resources), builds the macOS universal DMG and Windows amd64/arm64 installers, flattens artifacts, generates `SHA256SUMS.txt`, and creates a **pre-release** GitHub Release with those assets (without taking over Latest).
  - **push `v*` tags**: requires the tag (minus `v`) to equal the `package.json` version, builds the same assets, and publishes the stable Latest release (`v0.2.0` uses this path; docs-only pushes are skipped via `paths-ignore`).
  - For a stable release, align `package.json`, `web/package.json`, `packages/ui/package.json` and `mygo.config.ts` versions and push the tag; locally test with `pnpm exec mygo build -platform darwin/universal -version 0.2.77`.
- `v0.1.0` (2026-12-18), **`v0.2.0` (2026-12-18, Latest)**, and the latest preview **[`v0.2.12`](https://github.com/9Ashwin/redcat/releases/tag/v0.2.12)** are published; preview builds appear as pre-releases on Releases. Download page: [Releases / latest](https://github.com/9Ashwin/redcat/releases/latest). Configure Apple Developer ID notarization and Windows code-signing certificates for signed public distribution.

## Known limits

- External-process plugin runtime, dynamic frontend plugin loading and a fully “everything is a plugin” runtime remain 0.3 work; today plugins use manifests + route registration while pages still compile in `web/src`.
- The generic AI module supports a `Locale` hint and per-request `Timeout` overrides, but GitHub README summaries and AI Digest currently use Chinese host prompts; their AI-generated text may stay Chinese in English UI (heuristic enum labels are mapped). Shell, labels, empty states, errors and settings are fully bilingual.
- README renders cleaned plain text; README HTML and remote images are not executed or embedded (full Markdown is future work).
- GitHub write actions (Star, Clone, comments) are not exposed; the detail primary button opens GitHub.
- Windows installers are CI-built and not tested on Windows hardware; local macOS builds are ad-hoc signed.
- `agy` is used as a read-only, no-filesystem/terminal ACP client for one-shot analysis; complex tool-using agent sessions are out of scope for this version.
- One-click browser authorization currently uses a local OAuth App with its Client Secret in the local keychain (self-use). It has not been exercised against real GitHub consent with a real secret; coverage is Go tests with mock OAuth/API plus end-to-end local host loopback start/cancel/poll checks. Public distribution needs a relay/backend or Device Flow.

## Contributing & license

Contributions are welcome. Start with [CONTRIBUTING.md](CONTRIBUTING.md) and [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md); report security issues privately per [SECURITY.md](SECURITY.md). Licensed under [MIT](LICENSE).

---

redcat is not affiliated with GitHub, Inc. GitHub and related marks are trademarks of their respective owners; the redcat mark is original artwork — see [assets/logo](assets/logo/).
