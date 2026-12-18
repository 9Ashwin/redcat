---
name: redcat-ai-provider
description: Add or change redcat model providers (CLI, OpenAI-compatible, Anthropic Messages, Gemini, agy ACP) or the models.dev catalog. Use when extending internal/modules/ai or modelcatalog.
---

# Extending redcat AI providers

The generic module is `internal/modules/ai`. Feature plugins depend on `ai.Generator` / `ai.JSONCompleter`; provider config/secrets stay behind the host's `/api/ai/*` endpoints.

## File map

| File | Responsibility |
| --- | --- |
| `internal/modules/ai/providers.go` | provider constants/specs, config/view/request types, protocol helpers, header validation, keychain variables |
| `internal/modules/ai/manager.go` | config load/save, Discover/Update, Generate (preferred + fallback), binary discovery/version probe |
| `internal/modules/ai/request.go` | generic `Request`/`Generator`/`JSONCompleter`, `CompleteJSON` |
| `internal/modules/ai/api.go` | API protocols: OpenAI-compatible / Anthropic Messages / Gemini generateContent, secret lookup, error mapping, custom headers |
| `internal/modules/ai/cli.go` | `claude -p`, `codex exec`, `opencode run` argument building, temp dirs, timeouts/error classification |
| `internal/modules/ai/agy.go` | minimal `agy acp` JSON-RPC client: initialize → session/new → optional session/set_model → session/prompt; collects text chunks |
| `internal/modules/modelcatalog` | host-side fetch of `https://models.dev/api.json`: ETag/TTL (30m)/32 MiB/0600 snapshot/stale fallback; normalizes all usable providers (protocol inferred from `npm`, default Base URL overrides for SDK-default endpoints) and serves `/api/ai/catalog` (provider summaries) and `/api/ai/catalog?source=<id>` (one provider with models) |

## Steps

1. **Declare**: add a `specs` entry in `providers.go` (CLI binary or unified `ProviderAPI` + `Protocol`); update `validPreferred`; add protocol validation/path building in `api.go`. Feature code never branches on a provider ID.
2. **Invoke**:
   - API protocol: dispatch in `invokeAPI`; read key with `keyringGet(secretService, secretPrefix+provider.ID)`; apply custom headers last; map 401/403 to `ErrAuth`; limit responses to 2 MiB; reject empty/non-JSON output. Accept base URLs with or without `/v1`.
   - CLI: `exec.CommandContext`, temp cwd, pass prompt via stdin or a fixed argument (never shell concatenation); add no dangerous permission bypass flags; classify stderr into friendly errors so fallback works.
   - `agy`: ACP is newline-delimited JSON-RPC. Advertise text-only client capabilities (fs/terminal false); answer `session/request_permission` with `cancelled` and other agent→client requests with `-32601`; collect `agent_message_chunk` text; close stdin, kill and wait on exit; set model via `session/set_model`.
3. **Catalog**: models.dev providers become selectable vendors when their `npm` maps to a supported protocol (`@ai-sdk/anthropic` → anthropic, `@ai-sdk/google` → gemini, `@ai-sdk/openai`, `@ai-sdk/openai-compatible`, `@openrouter/ai-sdk-provider` → openai) or `vendorDefaults` supplies the protocol/default Base URL for SDK-default endpoints; providers with template/forked URLs are skipped. Bump `snapVersion` when the normalized snapshot shape changes.
4. **UI**: in `AISettingsDialog`, the provider picker (`供应商`) drives protocol, Base URL, API-key env hint and the model `<datalist>` from `/api/ai/catalog?source=<id>`; keep a custom/manual option and persist `catalogSource` on the API provider. API key input is write-only, placeholder from `hasApiKey`; any new text goes to both i18n catalogs.
5. **Tests**:
   - API: httptest asserts endpoint/header/body (`x-api-key` + `anthropic-version`; `x-goog-api-key` + `:generateContent`), response joining, error statuses, custom headers; assert the key is absent from config file and `Discover` output.
   - CLI: fake executable scripts; default tests never call real models/network.
   - `agy`: live check runs only with `REDCAT_LIVE_AGY=1 go test ./internal/modules/ai -run TestAgyACPGenerateLive` (needs logged-in `agy`); everything else uses fakes/parsing tests.
   - Catalog: httptest covers normalization, sorting/cap, memory cache, stale fallback, `0600` disk cache.
6. **Close out**: `gofmt`, `make check`; update README/CHANGELOG and report honestly which protocols only have httptest coverage and what was exercised live. Do not tag a release unless authorized.

## Never

- Write API keys to config/GET responses/logs/error text/frontend state; fake test keys look like `sk-test-...`.
- Talk to models.dev from the browser or accept an upstream URL from the request; URL is host-configured (default + test injection).
- Pretend a one-shot CLI flag supports ACP; `agy` must use its `agy acp` session protocol.
- Pass `--dangerously-skip-permissions` to `agy`.
