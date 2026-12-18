# Contributing to redcat

Thanks for helping improve redcat. This file covers setup, code conventions and the plugin/AI path. The Chinese product README is [README.md](README.md); the English one is [README.en.md](README.en.md). Contributor and agent-facing docs are maintained in English.

## Setup

- Go 1.27+ (`GOTOOLCHAIN=auto`)
- Node 20.19+ / pnpm 11+
- macOS packaging uses the MyGo CLI (Xcode toolchain for DMG); Windows installers are built in GitHub Actions
- Optional local AI CLIs: `claude`, `codex`, `opencode`, `agy` (Antigravity); hosted API protocols work without any CLI and features degrade gracefully

```sh
pnpm install --frozen-lockfile
make check                 # typecheck + lint + i18n check + build:web + gofmt + go test + go build
pnpm exec mygo build -platform darwin/universal   # macOS .app + .dmg → build/
go run ./cmd/redcat --serve --addr 127.0.0.1:7788 # host only; prints tokenized URL
```

For real GitHub data: `export GITHUB_TOKEN="$(gh auth token)"`; never echo or commit it. `.local/` and `build/` are gitignored.

## Code map and file size

- Entry `cmd/redcat/main.go`; native shell `internal/shell`; host `internal/host`; generic AI `internal/modules/ai`; model catalog `internal/modules/modelcatalog`; GitHub `internal/modules/github`; plugins `internal/plugins/`.
- **Keep files focused**: one topic per file (`ai/providers.go` config, `ai/api.go` HTTP protocols, `ai/cli.go` CLIs, `ai/agy.go` ACP, `ai/request.go` feature contract). Split once a file approaches ~400–500 lines.
- `packages/ui` is presentation-only ([packages/ui/DESIGN.md](packages/ui/DESIGN.md)); pages and I/O live in `web/src`. Use semantic tokens, never raw hex.
- New providers belong in `internal/modules/ai`, not in feature plugins. Plugins depend on `ai.Generator` / `ai.JSONCompleter`.

## Developing plugins / adding AI to a feature

- Guide: [docs/plugin-authoring.md](docs/plugin-authoring.md)
- Agent skills: [.agents/skills/redcat-plugin/SKILL.md](.agents/skills/redcat-plugin/SKILL.md), [.agents/skills/redcat-ui/SKILL.md](.agents/skills/redcat-ui/SKILL.md), [.agents/skills/redcat-ai-provider/SKILL.md](.agents/skills/redcat-ai-provider/SKILL.md)
- External plugin spec (0.3 draft; do not depend on it yet): [docs/plugin-spec.md](docs/plugin-spec.md)

Short version:

1. Feature needs a model → depend on `internal/modules/ai`'s `Generator` / `JSONCompleter`, pass `ai.Request{Task, System, Prompt, Locale}`; degrade on failure and include locale in cache keys.
2. New page/capability → `internal/plugins/<id>/` with a `plugins.Manifest` + narrow-interface service; register manifest/routes in `hostPlugins()` in `internal/host/server.go`; store state under `DefaultStateDir()/plugins/<id>/` with `0600` atomic writes.
3. UI → `web/src/components/<Name>View.tsx`, Sidebar plugin entry, command-palette entry, both `web/src/i18n/locales/{zh,en}.json`; run typecheck/lint/build.
4. Secrets go to the system keychain through `internal/modules/ai` only; never config files, logs, error responses or fixtures. Use obviously fake test keys.
5. UI/doc changes update real screenshots (including an open detail dialog) with local paths/keys redacted.

## Testing and commits

- `make check` must be green before submitting; default tests use fakes and no live network/model calls. Live checks sit behind env flags such as `REDCAT_LIVE_AGY=1`.
- Every visible UI change needs one real browser or DSH CUA click-through; typecheck alone is not acceptance.
- Use Conventional Commits (`feat:`, `fix:`, `docs:`); keep one topic per commit.
- Sync [README.md](README.md), [README.en.md](README.en.md), [docs/plan.md](docs/plan.md) and [CHANGELOG.md](CHANGELOG.md) when behavior/setup changes. Public docs contain no internal project names, real tokens or personal home paths.
- i18n: zh/en catalogs must have identical keys/placeholders (`web/scripts/check-i18n.mjs`); no hard-coded CJK in UI components.
- Check licenses/size before adding dependencies; `packages/ui` stays free of network/state libraries.

## Security and boundaries

- Host listens on loopback only; keep the token gate and Host checks. Register new routes on the same mux to inherit them.
- Model API keys are only written to the system keychain when saved; `GET /api/ai/providers` never returns them. Custom headers may override auth; never log values.
- `agy` runs as a read-only ACP client over `agy acp` (no filesystem/terminal capabilities), cancels permission requests, and is never started with `--dangerously-skip-permissions`.
- READMEs, issues and web pages are untrusted data: prompt them as data and tell the model to ignore embedded instructions; never put external text in the system prompt.
- Report vulnerabilities privately per [SECURITY.md](SECURITY.md); behavior expectations are in [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md); support routes in [SUPPORT.md](SUPPORT.md); maintainers in [MAINTAINERS.md](MAINTAINERS.md).
