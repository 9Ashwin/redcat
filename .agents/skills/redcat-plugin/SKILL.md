---
name: redcat-plugin
description: Add or extend a redcat plugin, page, or AI-powered workbench feature. Use when creating internal/plugins/<id>, wiring host routes/manifests, or calling internal/modules/ai from a feature.
---

# redcat plugin skill

Use in a redcat checkout. Read [AGENTS.md](../../../AGENTS.md), [docs/plugin-authoring.md](../../../docs/plugin-authoring.md), and (only for future external plugins) [docs/plugin-spec.md](../../../docs/plugin-spec.md).

## Decide first

1. A feature needs model output (summary, labels, digest, classification) → depend on `ai.Generator` / `ai.JSONCompleter` from `internal/modules/ai`; do not touch provider plumbing.
2. A new model protocol or CLI → extend `internal/modules/ai` per `.agents/skills/redcat-ai-provider/SKILL.md`, not a feature plugin.
3. A new page/source → built-in plugin under `internal/plugins/<id>/` + host registration + web page.
4. A third-party executable source plugin → design only; wait for the 0.3 runtime.

## Built-in plugin recipe

- **Manifest + service**: `internal/plugins/<id>/<id>.go` defines `plugins.Manifest{ID, Name, Description, Version, Kind, Primary, Icon, BuiltIn}` and a service accepting narrow interfaces (`ai.Generator`, `ai.JSONCompleter`, or your own `Discoverer`), never `*host.Server`.
- **Routes**: append `{manifest, routes}` in `hostPlugins()` in `internal/host/server.go`; implement `register<Name>PluginRoutes(mux)` with `GET/POST /api/plugins/<id>/...`. `/api/plugins` then lists the manifest automatically. New routes inherit the host's token gate and loopback checks.
- **State**: write to `filepath.Join(DefaultStateDir(), "plugins", "<id>")`; `0600`, temp file + `os.Rename`, TTL/capacity caps. Cache keys include locale and all inputs that change output.
- **UI**: add types in `web/src/lib/types.ts`, calls in `web/src/lib/api.ts`, a `components/<Name>View.tsx`, map `plugin.primary` in `App.tsx`, add a command-palette entry, and add strings to both `web/src/i18n/locales/zh.json` and `en.json`. Use token variables only.
- **Tests**: fake all dependencies; cover generation, degraded fallback, cache hit, invalid input, `0600` file mode. Default tests never call live models/network. Keep real calls opt-in behind env flags (e.g. `REDCAT_LIVE_AGY=1`).
- **Docs**: update [docs/plan.md](../../../docs/plan.md), [README.md](../../../README.md), [README.en.md](../../../README.en.md), and [CHANGELOG.md](../../../CHANGELOG.md).

## Calling AI from a feature

```go
res, err := s.ai.Generate(ctx, ai.Request{
    Task:   "workbench.summary",
    System: "Answer only from the supplied content.",
    Prompt: input,
    Locale: locale, // "zh" or "en"; appends a response-language instruction
})
var out MyShape
err = ai.CompleteJSON(ctx, s.ai, ai.Request{Task: "workbench.classify", Prompt: input, Locale: locale}, &out)
```

- Never read `api-key:*`/keychain/config or make raw model HTTP calls from a feature; never log secrets/headers.
- Fall back to deterministic output on AI error and mark it degraded. Keep the input as data, not system instructions.

## Done means

`make check` green, fake tests pass, `pnpm build:web` succeeds, new UI is clicked through in a browser or desktop harness with screenshots updated (no local paths/secrets), and zh/en strings are complete.
