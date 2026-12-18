---
name: redcat-ui
description: Change redcat UI, design tokens, zh/en copy, or README screenshots. Covers packages/ui, web pages, i18n catalogs, browser/desktop verification and screenshot updates.
---

# redcat UI work

## Read

1. [docs/ui-ux.md](../../../docs/ui-ux.md) — sole source for visual and interaction truth (layout, token roles, dialog/sidebar/card rules).
2. [packages/ui/DESIGN.md](../../../packages/ui/DESIGN.md) — pure presentation package boundaries, token table, exports.
3. For copy: `web/src/i18n/index.tsx` and `web/src/i18n/locales/{zh,en}.json`. For numbers/dates: `web/src/lib/format.ts`.
4. For screenshots: [README.md](../../../README.md) and `docs/screenshots/`.

## Steps

1. **Pick the layer**: reusable primitives go in `packages/ui` (props/callbacks only; no I/O, state, i18n or DOM storage); pages in `web/src/components`; I/O in `web/src/lib/api.ts`; host fields in `internal/host/state.go` and `web/src/lib/types.ts`.
2. **Use tokens**: consume `packages/ui/src/tokens.css` for colors, radii, shadows and motion. `--accent` only for solid primary actions/active indicator/bookmark corner; links use `--link`; numbers use `tabular-nums`; respect `prefers-reduced-motion`. Add a token only for a genuinely new semantic role and update `docs/ui-ux.md` + `DESIGN.md`.
3. **Both languages**: every user-visible string (aria-label/title/placeholder/empty/error/toast) lands in both zh/en catalogs; no hard-coded sentences in components. Keep API filter values (`推荐`, `全部`, etc.) unchanged and translate only their display labels.
4. **Checks**: `pnpm typecheck`, `pnpm lint` (includes i18n parity/hard-coded CJK checks), `pnpm build:web`; final gate `make check`.
5. **Real verification + screenshots**: launch the built host or MyGo app and use a browser / DSH CUA to click through:
   - home light/dark and English UI;
   - **an open GitHub detail dialog** (AI summary + README + footer);
   - AI settings (protocol, model, Base URL, API key, custom headers, agy/OpenCode cards);
   - AI Digest page (empty state, generated digest/archive).
   Save into `docs/screenshots/`, check size and text completeness, confirm no local absolute paths/keys/tokens, then update `README.md` / `README.en.md`.

## Acceptance

- `make check` green (including i18n key/placeholder check).
- No visible untranslated Chinese in English mode; no clipping/overflow in Chinese.
- Detail dialog keeps its footer inside the viewport at 1440×900 and 1280×700, with breathing space top/bottom.
- Screenshots and docs come from a real build—not mockups or stale assets.
