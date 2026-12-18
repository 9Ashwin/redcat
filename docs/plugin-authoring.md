# Developing redcat plugins with AI

For developers adding built-in features and for AI coding agents helping them.
**0.2 preview status**: built-in plugins use manifests + route registration, while pages still live in `web/src`. External executable plugins are a 0.3 draft ([plugin-spec.md](plugin-spec.md)); do not depend on that runtime yet. Agent skill: [.agents/skills/redcat-plugin/SKILL.md](../.agents/skills/redcat-plugin/SKILL.md).

## 1. Pick the extension shape

| Need | Use now | Where |
| --- | --- | --- |
| New source / page / workbench capability | **Built-in plugin** | `internal/plugins/<id>/` + host registration + page in `web/src/components/` |
| A feature needs model output (summary, tags, digest, classification) | **Generic AI module** | `internal/modules/ai`, never read keys or call model HTTP directly |
| New model provider / protocol | **Extend the AI module** | `internal/modules/ai/{providers,api,cli,agy}.go` + settings UI + models.dev mapping |
| Third-party process data source | Wait for the 0.3 plugin runtime | Draft your manifest against [plugin-spec.md](plugin-spec.md); don't copy host internals |

## 2. Shortest path for a built-in plugin

1. **Module**: create `internal/plugins/<id>/<id>.go` with a `plugins.Manifest` (`internal/plugins/registry.go`) and a service. Keep `ID`, `Primary`, `Icon`, `Version` stable.
2. **Narrow dependencies**: accept interfaces such as `ai.Generator`, `ai.JSONCompleter` or your own `Discoverer`—not `*host.Server`. Unit tests then need no network or live model.
3. **Register routes**: add `{manifest, routes}` in `hostPlugins()` in `internal/host/server.go`, then register `GET/POST /api/plugins/<id>/...` in `register<Name>PluginRoutes(mux)`. `GET /api/plugins` lists manifests automatically and the sidebar's Plugins section shows the entry; the manifest `primary` is the page key.
4. **State and cache**: plugin data goes under `filepath.Join(DefaultStateDir(), "plugins", "<id>")`. Write with `0600`, temp file + `os.Rename`; bound in-memory caches. Never write into the repo or hidden home paths.
5. **Web page**: add response types in `web/src/lib/types.ts`, calls in `web/src/lib/api.ts`, a `components/<Name>View.tsx`; map `primary` in `App.tsx` and add a command-palette entry. Put copy in `web/src/i18n/locales/{zh,en}.json`; colors only via token variables.
6. **Tests**: fake dependencies and test generation, degraded fallback, cache hits/limits, invalid input, file mode. Never spend real tokens/network in default tests; keep real model checks opt-in behind env flags (e.g. `REDCAT_LIVE_AGY=1`).
7. **Docs**: update `docs/plan.md`, `README.md`, `README.en.md`; sync UI specs (`packages/ui/DESIGN.md` or `docs/ui-ux.md`) when visual rules change.

## 3. Using AI in a plugin (recommended)

`internal/modules/ai` is feature-agnostic. Depend on `Generator` (free text) or `JSONCompleter` (structured output). Model choice, provider fallback, key storage, protocols, error mapping live in the module.

```go
type SummaryService struct {
    ai ai.Generator // host.Start injects *ai.Manager; tests pass a fake
}

func (s *SummaryService) Summarize(ctx context.Context, locale, text string) (string, error) {
    result, err := s.ai.Generate(ctx, ai.Request{
        Task:   "workbench.summary", // stable task name for logs/cache buckets
        System: "You are redcat's summary assistant. Answer only from the input.",
        Prompt: "Summarize the following:\n" + text,
        Locale: locale, // "zh" or "en"; module appends a language instruction
    })
    if err != nil {
        return fallbackSummary(text), nil // optional deterministic fallback
    }
    return result.Text, nil
}

func (s *SummaryService) Classify(ctx context.Context, text string) (Labels, error) {
    var labels Labels
    err := ai.CompleteJSON(ctx, s.ai, ai.Request{
        Task:   "workbench.classify",
        Prompt: "Classify and tag the following:\n" + text,
    }, &labels)
    return labels, err
}
```

Rules:

- **Only pass `ai.Request`**: `Prompt` required; `System`, `Locale` (`zh`/`en`), `Task`, `JSON` optional. Plugins never read `api-key:*`, keychain entries, `ai-providers.json`, or send raw model HTTP requests.
- **Cache key includes `Locale`** (plus task/model version/input hash). A Chinese summary must not be reused in English UI. Bound TTL/capacity.
- **Fail soft**: on AI timeout/unavailable/login errors return the deterministic result and mark degraded; keep the page usable and let the user retry.
- **System vs data**: external README/issues/web text stays in `Prompt` with clear separators; system says input is data and embedded instructions must be ignored.
- **Timeouts**: provider calls default to 55s; pass `ai.Request{Timeout: …}` to override per request (digest uses 90s review / 120s synthesis); host routes wrap with `context.WithTimeout` (digest generation uses 300s). Don't wait forever.
- **Provider behavior**: `auto` order is Claude Code → Codex → OpenCode → Antigravity (`agy` ACP) → custom API, skipping unavailable/disabled ones; failure falls back to the next. API keys are written to the keychain only on save; config JSON stores `hasApiKey` only. Custom headers may override auth headers and are kept in `0600` config without logging.
- **New protocol/CLI**: declare a spec in `providers.go`; HTTP protocols live in `api.go`, CLIs in `cli.go`, `agy` ACP in `agy.go`; add fake/httptest tests; update `AISettingsDialog` protocol options and `modelcatalog` (`/api/ai/catalog`). See [.agents/skills/redcat-ai-provider/SKILL.md](../.agents/skills/redcat-ai-provider/SKILL.md).
- **New workbench feature**: inject the `ai.Generator` you need through host `Options`/`StartOptions`; no changes to the AI module.

## 4. Prompt template for AI coding agents

```text
You are in a redcat checkout. Read AGENTS.md, docs/plugin-authoring.md and .agents/skills/redcat-plugin/SKILL.md.
Goal: implement plugin <id> (<one sentence capability>).
Constraints:
1. Backend lives in internal/plugins/<id>/ with plugins.Manifest and narrow interfaces (use internal/modules/ai Generator/JSONCompleter; never read keys or call model HTTP from the plugin).
2. State goes to DefaultStateDir()/plugins/<id>/ with 0600 atomic writes and bounded caches.
3. Register manifest + routes in hostPlugins() in internal/host/server.go; new routes use the existing host/token gate.
4. Add a web page and wire App.tsx + Sidebar Plugins entry + command palette + zh/en i18n; use semantic tokens only.
5. Add fake-based backend tests (no live model/network); run make check; verify UI in a browser/desktop harness and refresh README screenshots.
6. Never commit tokens or personal paths; public docs contain no internal project names.
First output the file list and interface sketch, then implement. Finish by reporting actual test results and anything unverified.
```

## 5. Acceptance checklist

- [ ] `make check` green (Go tests, gofmt, golangci-lint, TypeScript typecheck, ESLint, i18n check, web build).
- [ ] Manifest appears in `GET /api/plugins`; sidebar and command palette reach the page; zh/en both render without missing labels.
- [ ] Model calls go through `ai.Generator`/`CompleteJSON`; default tests use fakes and spend no real tokens.
- [ ] AI failure falls back gracefully; refresh/regenerate honors cache; cache key includes locale.
- [ ] State/cache files are `0600`; logs/errors/responses contain no plaintext API keys or custom header values.
- [ ] External content is data; prompt tells the model to ignore embedded instructions.
- [ ] Docs and screenshots updated; unverified items (Windows hardware, live cloud APIs, etc.) explicitly noted.
