<div align="right">
  <span>[<a href="./README.md">简体中文</a>]</span>
  <span>[<a href="./README.en.md">English</a>]</span>
</div>

<div align="center">
  <img src="assets/logo/mark-256.png" alt="redcat" height="84" />
  <h1>redcat · 小红猫</h1>
  <p>A local-first, plugin-oriented desktop GitHub workspace. Open source.<br />
  Discovery feed, streaming AI summaries, multi-source AI Digest, and personal inbox — all on your machine.</p>
  <p>
    <a href="https://github.com/9Ashwin/redcat/releases/latest">
      <img src="https://img.shields.io/github/v/release/9Ashwin/redcat?color=ff2347&label=Download" alt="Latest Release" />
    </a>
    <img src="https://img.shields.io/badge/macOS%20%2B%20Windows-v0.2.1-ff2347" alt="macOS + Windows" />
    <img src="https://img.shields.io/github/stars/9Ashwin/redcat?style=social" alt="Stars" />
    <img src="https://img.shields.io/github/forks/9Ashwin/redcat?style=social" alt="Forks" />
  </p>
  <h3>
    <a href="https://github.com/9Ashwin/redcat/releases/latest">Download</a> ·
    <a href="#get-started">Get Started</a> ·
    <a href="#screenshots">Screenshots</a> ·
    <a href="#why-redcat">Features</a> ·
    <a href="docs/plugin-authoring.md">Plugins</a> ·
    <a href="CHANGELOG.md">Changelog</a>
  </h3>
  <img src="docs/screenshots/overview-en.png" alt="redcat workspace overview" width="960" />
</div>

## What is redcat?

redcat is an open-source, local-first desktop workspace for developers. The outer shell stays minimal while **GitHub** and **AI Digest** run as switchable first-party plugins — no cloud backend to host, and your tokens and API keys never leave your machine.

Sign in with the built-in zero-config GitHub Device Flow (or reuse your existing `gh` CLI login automatically) to browse a warm-paper masonry discovery feed, toggle real GitHub stars, and manage notifications, PRs, and issues. Opening any repo streams an AI summary alongside its README, which can be machine-translated on demand and switched back to the original anytime.

Bring your local **Claude Code / Codex / OpenCode / Antigravity (`agy`)** CLI, or connect **OpenAI / Anthropic / Gemini** (with 300+ models.dev provider presets) to generate a daily structured AI Digest aggregated from GitHub, Hacker News, arXiv, and AI blogs.

## Get Started

### Download (Recommended)

Grab the latest release from [**GitHub Releases (Latest)**](https://github.com/9Ashwin/redcat/releases/latest) (includes `SHA256SUMS.txt`):

From v0.2.4, installed Windows copies support in-app updates under Settings → Check for updates. RedCat verifies the installer, closes for installation, and restores the previous copy if installation fails. For older copies, close RedCat and run the installer from the release page.

- **macOS (Universal: Apple Silicon + Intel)**: download `redcat-<version>.dmg` and drag `redcat.app` into **Applications**.
- **Windows**: download the `amd64` or `arm64` installer (CI-built; feedback on Windows hardware is welcome).

> **macOS first-launch note**: DMGs are currently ad-hoc signed. If Gatekeeper blocks first launch, right-click `redcat.app` in Applications → **Open**; if macOS reports it as damaged, run once in Terminal:
> ```bash
> xattr -cr /Applications/redcat.app
> ```

### Connect GitHub (2 steps)

1. If you are already signed in with `gh auth login`, redcat detects it automatically — **zero setup required**.
2. Otherwise, click **Connect GitHub** → an 8-character code is generated and copied automatically → click **Open on GitHub**, paste, and authorize (uses redcat's built-in public Device Flow Client ID; tokens are stored only in your system keychain).

<details>
<summary><strong>Build from source & developer configuration</strong></summary>

Requires Go 1.27+, Node.js 24+, and pnpm 11 (pinned to MyGo `1.0.0-beta.14`).

```bash
git clone https://github.com/9Ashwin/redcat.git
cd redcat
pnpm install --frozen-lockfile
pnpm dev                                              # Dev mode: Vite + local host + desktop window
```

Build & local install:

```bash
pnpm exec mygo build -platform darwin/universal       # Build macOS universal app + DMG
make install-macos                                    # Install to /Applications/redcat.app
make check                                            # Full gate: typecheck + lint + i18n + go test + build
```

Optional environment variables:

| Variable | Purpose |
| --- | --- |
| `REDCAT_GITHUB_CLIENT_ID` | Override the built-in public GitHub OAuth App Client ID |
| `REDCAT_GITHUB_TOKEN` / `GITHUB_TOKEN` | Process-only GitHub token (never written to disk) |
| `REDCAT_STATE_DIR` | Override state & cache directory (default `os.UserConfigDir()/redcat`) |

Repository layout:

```text
cmd/redcat/                 MyGo desktop shell entry point
internal/host/              Loopback API, one-time token gate, plugin registry, state & media proxy
internal/modules/ai/        Generic AI module (CLIs + OpenAI/Anthropic/Gemini + streaming)
internal/modules/github/    GitHub discovery, SSE streaming, Device Flow, README & AI summaries
internal/modules/modelcatalog/  models.dev 300+ provider catalog cache & normalization
internal/modules/translate/  README translation (Bing / Google / configured model + fragment cache)
internal/plugins/           First-party plugins (github, ai-digest) & manifest registry
web/                        React 19 + Vite SPA (zh/en i18n, whole-palette rotation)
packages/ui/                Pure UI design system (tokens.css, DESIGN.md, components & hooks)
```

</details>

## Why redcat?

- **Zero-config GitHub login**: built-in public OAuth Client ID for 2-step Device Flow + automatic local `gh` CLI detection; tokens and API keys stay strictly in your OS keychain.
- **Streaming & instant relaunch**: SSE progressive rendering for both discovery feeds and AI summaries, backed by persistent disk caches (15-min freshness + stale-while-revalidate + error fallback).
- **On-demand README translation**: modeled after DSH's thinking-translation plugin, using Bing / Google keyless endpoints or your configured AI provider; paragraph-preserving fragments, a 7-day local cache, original ↔ translation toggle, and retry while keeping the original on failure. Pick the service and target language in Settings.
- **Multi-source AI Digest**: parallel fetch across GitHub, Hacker News, Hugging Face Papers, arXiv, and AI blogs with 7-day deduplication, constrained LLM review, monthly archives, and weekly topic chips.
- **Model-agnostic local AI**: auto-discovers local CLIs (Claude Code / Codex / OpenCode / `agy`) without importing until you opt in, plus 300+ models.dev API presets and a one-click GitHub AI toggle.
- **Warm-paper craft & full-palette themes**: Icon Red `#ff2347` warm-paper light and true-dark themes, custom accent color with full-palette hue rotation, instant zh/en i18n, and built-in one-click updates.

## Screenshots

| Discovery feed (warm-paper masonry) | Detail dialog (streaming AI summary + translatable README) |
| :---: | :---: |
| <a href="docs/screenshots/home-light.png"><img src="docs/screenshots/home-light.png" alt="Warm-paper discovery feed" width="100%" /></a> | <a href="docs/screenshots/detail-light.png"><img src="docs/screenshots/detail-light.png" alt="GitHub detail dialog with translated README" width="100%" /></a> |

| AI Digest (multi-source brief & archive) | Whole-palette rotation (Indigo scheme) |
| :---: | :---: |
| <a href="docs/screenshots/digest.png"><img src="docs/screenshots/digest.png" alt="AI Digest plugin" width="100%" /></a> | <a href="docs/screenshots/palette-indigo-overview.png"><img src="docs/screenshots/palette-indigo-overview.png" alt="Indigo palette overview" width="100%" /></a> |

<details>
<summary><strong>More screenshots (Dark theme / AI settings / Chinese UI / Bookmarks)</strong></summary>

| Model providers & CLI discovery | Model API (models.dev provider presets) |
| :---: | :---: |
| <a href="docs/screenshots/ai-settings.png"><img src="docs/screenshots/ai-settings.png" alt="Model provider settings" width="100%" /></a> | <a href="docs/screenshots/ai-providers.png"><img src="docs/screenshots/ai-providers.png" alt="Model API settings" width="100%" /></a> |

| Chinese UI | Dark theme |
| :---: | :---: |
| <a href="docs/screenshots/overview.png"><img src="docs/screenshots/overview.png" alt="Chinese workspace overview" width="100%" /></a> | <a href="docs/screenshots/home-dark.png"><img src="docs/screenshots/home-dark.png" alt="Dark theme discovery feed" width="100%" /></a> |

More views: [Settings dialog & translation preferences](docs/screenshots/settings.png) · [Color scheme dialog](docs/screenshots/palette-dialog.png) · [Folded-corner bookmarks](docs/screenshots/saved.png) · [Indigo detail dialog](docs/screenshots/palette-indigo-detail.png)

</details>

## Documentation & Extending

- [Plugin authoring guide](docs/plugin-authoring.md) · [External plugin spec (0.3 draft)](docs/plugin-spec.md) · [Design system tokens](packages/ui/DESIGN.md)
- [Contributing](CONTRIBUTING.md) · [Changelog](CHANGELOG.md) · [Security](SECURITY.md) · [Support](SUPPORT.md)

## Project Status

![License](https://img.shields.io/github/license/9Ashwin/redcat) ![Last Commit](https://img.shields.io/github/last-commit/9Ashwin/redcat) ![Issues](https://img.shields.io/github/issues/9Ashwin/redcat) ![Pull Requests](https://img.shields.io/github/issues-pr/9Ashwin/redcat)

## Star History

[![Star History Chart](https://api.star-history.com/svg?repos=9Ashwin/redcat&type=Date)](https://star-history.com/#9Ashwin/redcat&Date)

## Contributors

<a href="https://github.com/9Ashwin/redcat/graphs/contributors">
  <img src="https://contrib.rocks/image?repo=9Ashwin/redcat" alt="Contributors" />
</a>

---

**LICENSE**: [MIT](LICENSE)

redcat is not affiliated with GitHub, Inc. GitHub and related marks are trademarks of their respective owners; the redcat mark is original artwork — see [assets/logo](assets/logo/).
