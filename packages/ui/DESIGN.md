# `@redcat/ui` Design System

A pure, reusable React 19 + Tailwind CSS v4 presentation package for redcat's
desktop surfaces. It owns **looks, layout primitives and interaction polish** —
never data fetching, routing, i18n catalogs, credentials or domain logic.

- Product/UX specification: [../../docs/ui-ux.md](../../docs/ui-ux.md)
- Repository rules: [../../AGENTS.md](../../AGENTS.md)
- Token source of truth: [src/tokens.css](src/tokens.css)

## Principles

1. **Presentation only.** No component imports an API client, host state,
   keychain or `/api/*` URL. Components receive data, labels and callbacks as
   props; the web app owns I/O, locale and persisted preferences.
2. **Warm Paper & Editorial Feed.** Light mode is a warm paper canvas with pure
   white cards and a coral-red action accent; dark mode is true charcoal with
   the same accent family. Cards lead with editorial covers/posters; metadata
   stays in a quiet 11–12px layer.
3. **One accent, semantic statuses.** Icon red (`--accent #ff2347`) is reserved for
   primary actions, active underlines, key dots and bookmarked corners. Never
   fill navigation or card surfaces with it. Success/warning/danger tokens are
   for status only.
4. **Tokens, never raw colors.** Components consume semantic CSS variables from
   `tokens.css`; literal colors belong only in token definitions and the
   documented poster/highlight tints. Tailwind utility classes may consume
   `var(--token)` for one-off geometry/spacing, not hard-coded hex values.
5. **Dense, calm chrome.** The 208px warm-paper sidebar, centered pill search,
   four-column masonry feed and a fixed-height detail dialog are the shell's
   signature. Numbers use `tabular-nums`; interactive targets are at least 32px.
6. **Motion with restraint.** Short state transitions respect
   `prefers-reduced-motion`; drawers and dialogs fade/slide without bounce.
7. **Accessible by default.** Dialogs are `role="dialog"` + `aria-modal`, icon
   buttons carry labels, focus rings use `--accent`, and hover-only controls
   remain reachable by keyboard/focus.
8. **Locale-agnostic package.** User-visible copy arrives via props or the web
   app's i18n provider; this package never embeds Chinese/English strings.

## Tokens (excerpt)

| Group | Tokens |
| --- | --- |
| Canvas & surfaces | `--bg-canvas`, `--bg-surface`, `--bg-subtle`, `--bg-inset`, `--bg-elevated` |
| Borders & ink | `--border-subtle`, `--border-strong`, `--ink-primary`, `--ink-secondary`, `--ink-muted` |
| Accent | `--accent`, `--accent-strong`, `--accent-soft`, `--ink-on-accent`, `--link` |
| Status | `--status-success`, `--status-warning`, `--status-danger` |
| Editorial media | `--poster-tint-*`, `--poster-ink-*`, `--poster-highlight-*`, `--media-pill-bg`, `--media-pill-ink` |
| Geometry | `--radius-card`, `--radius-control`, `--radius-panel`, `--radius-cover`, `--radius-sheet`, `--sidebar-width`, `--topbar-height`, `--feed-gap` |
| Typography | `--font-sans`, `--font-mono`, `--text-xs`, `--text-sm`, `--text-base`, `--text-md` |
| Depth & motion | `--shadow-card`, `--shadow-panel`, `--overlay`, `--focus-ring`, `--motion-fast`, `--motion-drawer`, `--motion-ease` |

Exact values for light, dark and `prefers-color-scheme: dark` live in
[src/tokens.css](src/tokens.css); product-level token usage tables live in
[docs/ui-ux.md](../../docs/ui-ux.md).

## Package layout

```
packages/ui/
├── package.json          # exports ".", "./tokens.css", "./components", "./hooks"
├── tsconfig.json
├── DESIGN.md             # this document: principles, tokens and package shape
└── src/
    ├── index.ts          # barrel (components, hooks, cn, types)
    ├── cn.ts             # clsx + tailwind-merge class helper
    ├── tokens.css        # light/dark tokens, scrollbars, motion, base primitives
    ├── hooks/
    │   ├── index.ts
    │   └── useTheme.ts   # mirrors host theme onto <html data-theme>
    └── components/
        ├── AppShellLayout.tsx  # sidebar slot + main canvas
        ├── Badge.tsx
        ├── Button.tsx          # primary / secondary / ghost + loading
        ├── DetailDrawer.tsx
        ├── EmptyState.tsx
        ├── FeedCard.tsx
        ├── FeedMasonry.tsx
        ├── PosterCard.tsx      # editorial cover / poster card + bookmark corner
        ├── PosterCover.tsx     # five pastel poster themes + highlight marks
        ├── SearchField.tsx
        ├── Skeleton.tsx
        ├── Tabs.tsx
        ├── Toast.tsx
        └── index.ts
```

## Consuming it

The web app imports the tokens once (see `web/src/styles.css`) and lets
Tailwind scan the package sources:

```css
@import "tailwindcss";
@import "@redcat/ui/tokens.css";
@source "../../packages/ui/src/**/*.{ts,tsx}";
```

Mount the theme hook near the root and pass host-owned data/callbacks into
`AppShellLayout`, `PosterCard`, `FeedMasonry`, dialogs and `Toast`. The UI
package never reads `state.json`, browser storage or the network.

## Adding a component

- Accept data and callbacks via props; provide localized labels (or
  `aria-label` strings) from the caller rather than hard-coding copy.
- Use semantic tokens for color/surface/border/depth; add a token to
  `tokens.css` only when a new semantic role is genuinely needed.
- Add the export to `src/index.ts` (and `components/index.ts` for components)
  and run `pnpm typecheck` / `pnpm build:web`.
- Keep files focused: one component family per file; split variants when a file
  starts owning more than one interaction model.
