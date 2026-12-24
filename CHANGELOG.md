# Changelog

All notable changes to redcat are documented here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and the project uses
Semantic Versioning once 1.0 is reached. Dates use the maintainer's local time
(Asia/Shanghai) in `YYYY-MM-DD`.

## [0.2.7] — 2026-12-24

### Added

- On-demand README translation in the GitHub detail dialog, modeled after DSH's thinking-translation plugin: `internal/modules/translate` and `POST /api/translate` default to Bing's anonymous endpoint, with Google or the configured AI provider selectable in Settings → Translation. Long READMEs are split on blank lines and UTF-16 request limits with whitespace preserved, translated with bounded concurrency, and cached per fragment for 7 days (`cache/translate/translations.json`, `0600`). The dialog keeps the original README and toggles between original and translation; failures keep the original text with retry, and provider preferences plus target language (`auto`, `zh-CN`, `zh-TW`, `en`, `ja`, `ko`) persist in `state.json`.

## [0.2.6] — 2026-12-22

### Added

- Local pinned repositories (`state.json` `pinnedRepos`, up to 24): pin/unpin from the repo detail modal or My Repositories view; pinned items float to the top of Saved, Starred, and My Repositories, and appear in a compact Pinned section on Overview when non-empty.

## [0.2.5] — 2026-12-22

### Added

- GitHub Starred repositories view (`GET /api/github/starred`, sidebar “已标星 / Starred” entry) with masonry card layout, pagination, and local filtering.
- Local one-line repository notes (`state.json` `notes`): non-blocking quick-note bar when starring or bookmarking a repo, inline note editing in the detail modal, note pills on cards, and note search across Saved, Starred, and the `⌘K` Command Palette.

### Changed

- Unified all workspace package versions (`package.json`, `web/package.json`, `packages/ui/package.json`, `internal/host/server.go`) to `0.2.5`.

## [0.2.4] — 2026-12-19

### Added

- Windows in-app updates now verify the architecture-specific installer, close the app normally, and reopen it after installation. A failed install restores the previous app and reports the recovery after restart.
- Native Windows CI runs Go tests and exercises WebView2 startup, installer rollback and an upgrade from the previous release.

### Fixed

- Accept both plain filenames and `./`-prefixed filenames in the release checksum manifest.

## [0.2.2] — 2026-12-19

### Fixed

- Keep AI CLI calls and version probes in the background on Windows so they do not open a terminal window.
- Recognize Windows executable extensions when looking for AI and GitHub CLIs outside PATH.
- Keep the sidebar, Settings and update checks aligned with the packaged version.
- Show the release-page download path on Windows, where in-app installation is unavailable.

## [0.2.1] — 2026-12-19

Published assets: macOS universal DMG (Apple Silicon + Intel), Windows amd64/arm64 installers, `SHA256SUMS.txt`.

### Added

- Zero-config GitHub login: redcat now ships with a built-in public GitHub OAuth App Client ID for Device Flow (`Ov23liguxDeygeQUH00l`, no Client Secret embedded). Opening "Connect GitHub" goes straight to the 8-character device code flow and auto-copies the code to the clipboard, while `REDCAT_GITHUB_CLIENT_ID` and Settings → GitHub still allow overriding it.
- GitHub streaming & progressive rendering: added `GET /api/github/discover/stream` and `GET /api/github/analysis/stream` SSE endpoints plus `ai.Streamer` (OpenAI / Anthropic / Gemini SSE and `agy` ACP chunk streaming). Discover feeds now render cards immediately when GitHub search responds and upgrade README covers in place as they resolve; Following mode streams repository cards incrementally; the detail dialog progressively renders `hookTitle`, `summary`, `intro` and `features` as model tokens arrive; `Profile()` now fetches `/user` and `/notifications` in parallel.
- Model API settings are now provider-first using models.dev: pick a model provider (searchable list, e.g. Anthropic, OpenAI, Google, DeepSeek, OpenRouter…) and redcat fills the protocol, Base URL and API-key env hint, then lists that provider's models (deprecated/non-chat/embedding models filtered). A custom option keeps manual protocol/Base URL entry. The selected provider ID is persisted as `catalogSource`.
- Heart/star controls on GitHub feed cards, the detail dialog and AI Digest highlights now toggle the real GitHub star for the signed-in user (`POST /api/github/star` → `PUT`/`DELETE /user/starred/{owner}/{repo}`) and turn accent red while starred; unauthenticated clicks open the GitHub sign-in dialog.
- Persistent GitHub host caches under `DefaultStateDir()/cache/github/` for discover feeds (15-minute TTL, stale-while-revalidate background refresh, error fallback), README, AI analysis and profile; caches survive restarts so the first screen is served from disk without refetching, and caches are invalidated on GitHub AI toggle, auth changes and logout.
- GitHub AI switch (`githubDisableAI` in `state.json`, Settings → AI): disables model-backed repo analysis while keeping heuristic summaries and leaving AI Digest untouched; runtime toggle clears cached AI analyses.
- Check & one-click update (Settings → Workspace, Firefly-style): silent startup and manual GitHub Releases check (semver comparison incl. preview builds), SHA-256 verification against `SHA256SUMS.txt`, macOS DMG mount + atomic app replacement with rollback and automatic relaunch; `/api/updates/status|check|apply` routes with injectable installer for tests.
- AI Digest parity additions: `GET /api/plugins/digest/weekly` aggregates trailing 7-day tags/dates; DigestView shows 本周主题 chips (jump to latest issue), per-issue keyword filter, and a Star button on each highlight.
- AI Digest rebuilt as a full Whale-style research brief: parallel multi-source fetch (GitHub search with read-only host token, Hacker News, HF Daily Papers, arXiv, AI blogs/RSS) with per-source window and non-fatal warnings; 7-day cross-day dedupe with memory snapshots and GitHub star velocity; policy scoring; constrained LLM review selection with heuristic fallback; structured synthesis (`signals`, `groups`, `projects`, `sources`, Markdown `content`) validated against the candidate pool; deterministic degraded brief with reason; legacy highlights-only archives normalized on read.
- New AI Digest UI: month-grouped issue archive sidebar with prev/next navigation, Brief / Raw safe Markdown view, source filters with counts, weekly theme chips, per-issue keyword filter across all sections, project cards with real Star toggle, run-note disclosure, and refreshed screenshot.
- Unified the UI palette to the icon red `#ff2347`: primary buttons, active underlines, bookmark corners, selected filters and focus rings use the exact icon red; links/tags switch from blue to the accessible darker sibling `#d11433` (dark `#ff8a9a`), danger red moves into the same hue (`#b9102c` / `#ff6b7f`), and the default color-scheme preset is renamed 图标红 / Icon red. README, AGENTS, UI docs and the GitHub auth callback page were updated to match.
- New brand icon: bright-red rounded-square mark with white cat face and `redcat>_` wordmark replaces the layered-card mark across `resources/icon.png`, sidebar logo, favicon, README assets and refreshed screenshots; variants include `mark-256`, `mark-64`, `mark-on-dark` and `mark-mono`.

- GitHub AI analysis now records `degradedReason`, uses a 120s per-request timeout, and caches failed rule-based fallbacks for only 2 minutes so reopening/refreshing retries AI instead of sticking on "未调用 AI CLI" for 6 hours; the detail dialog shows the real failure reason with retry/config actions.
- `ai.Request.Timeout` lets features override the 55s per-call CLI timeout; digest uses 90s review / 120s synthesis with a 300s route budget. `github.Service.Token()` exposes the host-only token so the digest fetcher authenticates GitHub search without placing credentials in URLs, logs or responses.

### Changed

- GitHub settings no longer show the manual "Use gh CLI sign-in" checkbox; local `gh` credentials are used automatically unless the user explicitly signed out, and "Use existing local auth" re-enables them.

### Fixed

- Fixed concurrency races in `ai.Manager.Discover`, `agy` ACP stderr capture, and `modelcatalog` HTTP 304 snapshot updates; removed the hardcoded 65s HTTP client timeout on model API calls so 120s analysis/digest budgets are honored.
- Fixed GitHub cache & auth edge cases: unauthenticated/failed `following` responses are no longer cached, auth changes clear `following` cache, 401 responses no longer fall back to a stale authenticated profile, cold-start `refresh=true` preserves existing disk README/analysis caches, and `following` mode now respects language filters.
- Fixed AI Digest concurrency and regeneration: `Run()` no longer blocks archive/weekly reads behind `s.mu`, force-regenerating today's brief no longer dedupes against today's previous degraded run, and `GitHub New Repos` is attributed to its own source weight.
- Fixed SemVer 2.0.0 prerelease numeric comparison in the updater (`0.2.0-preview.10` > `0.2.0-preview.2`) and error cleanup in macOS DMG installation.
- Fixed frontend bugs: Discover `refresh` flag no longer stays stuck on after the first manual reload, Digest empty-archive "Return to today" button works, Connect GitHub dialog no longer stacks Setup and Device Flow panels, Overview avatars route through the host media proxy, and `following` reloads automatically after sign-in.
- `gh` CLI tokens are now found when redcat is launched from Finder/Dock, where PATH omits Homebrew and user bin directories (adds `/opt/homebrew/bin`, `/usr/local/bin`, `~/.local/bin` and similar fallbacks).
- Toasts now render above modal dialogs (`z-[100]`), so errors such as a failed "Use existing local auth" are readable instead of blurred behind the overlay.
- AI Digest now automatically regenerates after model provider settings are saved when today's archived digest is the rule-based fallback, instead of leaving the stale "no AI model configured" digest on screen; the fallback banner also offers a direct regenerate action.
- Degraded AI Digests now record and display the actual AI failure reason (`degradedReason`) rather than always claiming no model was configured.

## [0.2.0] — 2026-12-18

First stable 0.2 release. Published assets: macOS universal DMG, Windows amd64/arm64 installers, `SHA256SUMS.txt`.

### Highlights in the 0.2.0 stable release

### Added

- Generic AI module (`internal/modules/ai`, formerly `aicli`) with `Generator` / `JSONCompleter` contracts (`ai.Request`, `ai.CompleteJSON`) for any workbench feature; `ai` request supports task/system/locale/JSON hints.
- Model protocols in the API provider: OpenAI-compatible Chat Completions, Anthropic Messages (`x-api-key`, `anthropic-version`), and Google Gemini `generateContent` (`x-goog-api-key`) in addition to OpenCode CLI and Antigravity (`agy acp`, Agent Client Protocol).
- Host-side models.dev catalog cache (`internal/modules/modelcatalog`, `/api/ai/catalog?protocol=`) with ETag revalidation, 30-minute TTL, 32 MiB limit, stale fallback, and 0600 disk snapshot.
- Plugin registry/manifests: first-party `github` source plugin and `ai-digest` feature plugin, each with manifest + route registration; `/api/plugins` lists manifests.
- AI 日报 plugin page and backend: daily digest from GitHub discovery candidates, AI generation with heuristic fallback, per-date archive and history, manual regenerate.
- Built-in `packages/ui/DESIGN.md` design-system document (principles, token table, package layout, consuming rules).
- `cmd/redcat/main.go` entry point (MyGo `main` config), keeping `redcat` as the single app/bundle identity.
- Internationalization (515 zh/en keys, typed catalogs, `{name}` interpolation, fallback chain, `web/scripts/check-i18n.mjs`, host state `locale`, zh/en switch in sidebar/command palette) across shell, overview, sidebar, feed, detail dialog, auth/model settings, AI Digest and command palette.
- Workspace shell: top-level plugin switcher (Overview / GitHub / AI Digest), Overview dashboard, GitHub-only secondary navigation, `⌘1` shortcut, and discovery-only AI provider onboarding (explicit Import & enable).
- Custom color schemes: six presets plus any `#rrggbb`, automatic contrasting ink, persisted in host state `accentColor`; default Editorial Red `#ed0242` shared across light/dark buttons, underlines, badges and bookmark corners.
- Local-secret browser authorization for GitHub: Authorization Code + PKCE (S256) + random loopback callback (`http://127.0.0.1:<port>/`) handled by the host root, write-only OAuth Client Secret stored only in the system keychain (`PUT /api/github/auth/client-secret`), start/status APIs, loopback callback HTML, automatic polling sign-in, and Device Flow switch fallback. Verified via Go unit/host tests with mock OAuth/API and browser UI start/wait/cancel/poll end-to-end (real GitHub consent with a real secret not exercised).
- GitHub sign-in setup guidance: when OAuth App credentials are missing, the Connect dialog now shows explicit “Open Settings” and “Create OAuth App on GitHub” buttons plus the `http://127.0.0.1/` callback hint; if only the Client Secret is missing, a banner points to Settings for one-click browser auth.
- In-dialog GitHub setup wizard for new users: three numbered steps with copyable `Application name` / `Homepage URL` / `Redirect URI` values, expiry/Device Flow hints, Client ID + Secret inputs saved together, and auto-switch to “Authorize GitHub in browser” once verified. “Already have a Client ID? Use Device Flow” saves just the Client ID and enters the code flow without requiring a Client Secret. Missing credentials no longer require bouncing to Settings.
- Fixed "Use existing local auth" doing nothing after a prior sign-out: the button now clears persisted `githubDisableGhCli`, verifies immediately with `fetchProfile(true)`, closes on success or shows a clear failure toast. Host `PUT /api/state` now applies the gh CLI toggle at runtime (previously only startup did), with regression tests.
- Device Flow is now the default GitHub sign-in UX (recommended for a no-backend open-source app): the setup wizard only requires Client ID + Enable Device Flow; “Save & get code” persists Client ID and enters the code flow immediately. Browser one-click sign-in is folded into an optional “needs Client Secret” section; opening the dialog with existing credentials defaults to Device Flow with a link to browser authorization.
- Reliable system-browser opening: `POST /api/system/open` (https or http-loopback URLs only, validated) runs the OS URL opener from the host so WebView `window.open` limitations no longer block OAuth/authorize/create-app/Device Flow links; frontend `openExternal` uses it with a browser fallback.
- Brand tagline aligned with workspace positioning: `本地优先工作台` / `Local-first workspace` instead of the old GitHub-only tagline.
- Whole-palette custom schemes: non-default accents derive canvas/surfaces/borders/ink/links and all five poster sheets + highlighter marks in the chosen hue with per-theme light/dark values; toggling theme re-derives and reset removes every inline token override. Default red keeps the hand-tuned warm-paper palette.
- GitHub sign-in settings in the Settings dialog: account row shows `@login · authSource` (keychain / gh CLI / env) and opens the Device Flow dialog even when `gh` auto-login is active; OAuth Client ID field (public `githubClientId` in `state.json`, applied live to `AuthOptions`/Device Flow with env fallback); “Use gh CLI sign-in” toggle (`githubDisableGhCli`, applied live via `SetUseGhCLI`); real sign-out clears the keychain token and disables gh CLI fallback persistently, while env-token auth is labelled non-sign-out-able in-app. Verified with browser checks and Go tests (keychain→logout → no token/source, env survives logout, gh disabled).
- Unified Settings dialog in the shell: sidebar footer keeps only Settings and the version; theme, language, color scheme, model providers, and refresh live inside concise icon rows. Overview copy was shortened and reduced to two primary actions.
- Auto preview packages on push to `main`: `.github/workflows/release.yml` now triggers on branch pushes and tags; `scripts/release-version.mjs` derives `v0.2.<run_number>` from `package.json` major.minor + run number (numeric semver for NSIS/DMG compatibility) and publishes a pre-release with macOS DMG, Windows amd64/arm64 installers and `SHA256SUMS.txt`. Stable `v*` tags still validate against the manifest version and publish as Latest. Package baseline bumped to `0.2.0` (root/web/ui/mygo config/host health).
- macOS installer helper `scripts/install-macos.sh` / `make install-macos`: installs the built app with `ditto` into `/Applications` (fallback `~/Applications`), clears local quarantine, and re-registers LaunchServices so Finder/Spotlight launch the installed bundle instead of a mounted-DMG copy.
- The macOS install helper now removes the `build/.../redcat.app` staging copy after installing, leaving a single `/Applications/redcat.app` in LaunchServices/Spotlight instead of duplicate icons.
- English contributor/agent docs (`AGENTS.md`, `CONTRIBUTING.md`, `docs/plugin-authoring.md`, `.agents/skills/{redcat-plugin,redcat-ui,redcat-ai-provider}`), `SECURITY.md`, `CODE_OF_CONDUCT.md`, `SUPPORT.md`, `MAINTAINERS.md`, `CLAUDE.md`, Copilot instructions, issue/PR templates, Dependabot, and refreshed README screenshots (including an open GitHub detail dialog and English overview).

## [0.1.0] — 2026-12-18

First tagged release. Published assets: macOS DMG, Windows amd64/arm64
installers, `SHA256SUMS.txt`.

### Added

- MyGo desktop shell with embedded React SPA and token-gated loopback host (`--serve`), host state persisted atomically in `state.json` (`0600`).
- GitHub discovery feed with warm-paper editorial UI, five poster themes, README cover extraction, media/avatar allowlisted proxy, 24h/3d/7d windows and language/channel filters.
- GitHub personal area: GitHub OAuth Device Flow (keychain-backed token), notifications read/read-all, review PRs, authored PRs, assigned issues, repositories.
- README plain-text reader with AI analysis (Claude Code / Codex CLI auto-detection, configurable preference, fallback, 6h cache) and heuristic fallback.
- Modal detail view with fixed-height adaptive layout, bookmark corner, copy link, star/fork counts; global keyboard shortcuts and command palette.
- CI (lint/typecheck/test/build) and tag Release workflow producing flattened Windows installer artifacts with checksums.

### Known limits

- Windows installers are CI-built and were not exercised on a real Windows machine in 0.1.0.
- macOS local builds are ad-hoc signed; Developer ID signing/notarization not configured.
- AI README overviews render cleaned plain text, not full Markdown or remote images.
