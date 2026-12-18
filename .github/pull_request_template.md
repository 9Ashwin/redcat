## Summary

<!-- What changed and why? Link the issue if any. -->

## Scope / files

<!-- Key files; note if a new plugin manifest or AI provider protocol was added. -->

## Verification

- [ ] `make check` passes
- [ ] Backend tests use fakes (no live model/network calls by default)
- [ ] UI change verified in a browser or on device (not just typecheck)
- [ ] Screenshots updated if UI changed (redact keys and local paths)

## Checklist

- [ ] No API keys/tokens/secrets, private paths, or internal project names in diff, logs, docs, or screenshots
- [ ] New user-facing text added to both `web/src/i18n/locales/zh.json` and `en.json`
- [ ] New AI usage goes through `internal/modules/ai` (`Generator` / `CompleteJSON`) with locale-aware caching and a degraded path
- [ ] New plugin manifest/routes registered in host; plugin state under `DefaultStateDir()/plugins/<id>` with `0600`
- [ ] Docs/changelog updated when behavior or setup changes
