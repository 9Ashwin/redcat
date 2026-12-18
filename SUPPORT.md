# Getting support

## Where to ask

- **Bug reports / reproducible issues:** [GitHub Issues](https://github.com/9Ashwin/redcat/issues) using the bug template. Include app version, OS, whether you built or downloaded a release asset, and the steps to reproduce. Remove tokens, API keys, and private repo content from logs/screenshots.
- **Feature requests / plugin ideas:** GitHub issue with the feature template. For plugin development start with [docs/plugin-authoring.md](docs/plugin-authoring.md) and [.agents/skills/redcat-plugin/SKILL.md](.agents/skills/redcat-plugin/SKILL.md).
- **Questions / setup help:** GitHub Discussions if enabled, otherwise an issue with the question label.
- **Security issues:** follow [SECURITY.md](SECURITY.md) (do not open a public issue).

## Before opening an issue

1. Run `pnpm install --frozen-lockfile && make check` on the latest `main` (or note that you use a release asset).
2. Check [README.md](README.md), [README.en.md](README.en.md), [docs/plan.md](docs/plan.md), and open/closed issues.
3. AI provider failures: try `GET /api/ai/providers` (or the AI settings dialog) to see whether a provider is detected/enabled; a missing CLI or invalid API key falls back to other providers and then to heuristic output.
4. Do not paste secrets. For API key issues confirm only "configured / not configured"; never paste a key or `Authorization` header value.

## What we support

- Current `main` and the latest tagged release on macOS and Windows. Linux is not a packaged target yet.
- GitHub.com (Enterprise endpoints via env/config are best-effort).
- CLI providers detected locally: Claude Code, Codex, OpenCode, Antigravity (`agy`), plus OpenAI-compatible, Anthropic Messages, and Gemini API protocols.
- Windows installers are built by CI; macOS local builds may be ad-hoc signed. Notarization/Developer ID signing is tracked separately.
- External third-party plugins are a future (0.3) capability; the current built-in plugin registration and AI module are documented in [docs/plugin-authoring.md](docs/plugin-authoring.md).
