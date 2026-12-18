import { cn } from "../cn"

export interface PosterCoverProps {
  seed: string
  title: string
  language?: string
  category?: string
  repoName?: string
  /** Larger type for the detail stage. */
  large?: boolean
  className?: string
}

interface PosterTheme {
  tint: string
  ink: string
  highlight: string
  mix: number
  inkMix: number
  notes?: boolean
}

const THEMES: PosterTheme[] = [
  {
    tint: "--poster-tint-lavender",
    ink: "--poster-ink-lavender",
    highlight: "--poster-highlight-amber",
    mix: 30,
    inkMix: 18,
  },
  {
    tint: "--poster-tint-cream",
    ink: "--poster-ink-cream",
    highlight: "--poster-highlight-mint",
    mix: 26,
    inkMix: 16,
  },
  {
    tint: "--poster-tint-mint",
    ink: "--poster-ink-mint",
    highlight: "--poster-highlight-sky",
    mix: 28,
    inkMix: 18,
  },
  {
    tint: "--poster-tint-sky",
    ink: "--poster-ink-sky",
    highlight: "--poster-highlight-yellow",
    mix: 24,
    inkMix: 18,
  },
  {
    tint: "--poster-tint-notes",
    ink: "--poster-ink-notes",
    highlight: "--poster-highlight-notes",
    mix: 6,
    inkMix: 0,
    notes: true,
  },
]

function themeFor(seed: string): PosterTheme {
  let hash = 0
  for (let index = 0; index < seed.length; index += 1) {
    hash = (hash * 31 + seed.charCodeAt(index)) >>> 0
  }
  return THEMES[hash % THEMES.length]
}

/** Splits a headline so the middle key phrase can carry a highlighter-pen stroke. */
function splitHighlight(title: string): [string, string, string] {
  const trimmed = title.trim()
  if (trimmed.length <= 8) return ["", trimmed, ""]
  const words = trimmed.split(/\s+/)
  if (words.length >= 4) {
    const start = Math.floor(words.length / 3)
    const end = Math.min(words.length, start + Math.max(2, Math.floor(words.length / 3)))
    return [
      words.slice(0, start).join(" ") + " ",
      words.slice(start, end).join(" "),
      end < words.length ? " " + words.slice(end).join(" ") : "",
    ]
  }
  const chars = [...trimmed]
  const start = Math.floor(chars.length * 0.28)
  const end = Math.min(chars.length, Math.max(start + 4, Math.floor(chars.length * 0.68)))
  return [chars.slice(0, start).join(""), chars.slice(start, end).join(""), chars.slice(end).join("")]
}

/**
 * The editorial text-poster used when a repository has no usable cover image.
 * Its warm pastel sheets and highlighter-pen stroke echo the Xiaohongshu
 * poster cards while staying on the token system (and in dark mode via
 * color-mix against --bg-surface).
 */
export function PosterCover({ seed, title, language, category, repoName, large = false, className }: PosterCoverProps) {
  const theme = themeFor(seed)
  const [before, mark, after] = splitHighlight(title)
  const label = language || category || "开源"
  const sheet = `color-mix(in oklab, var(--bg-surface) ${100 - theme.mix}%, var(${theme.tint}) ${theme.mix}%)`
  const quote = theme.inkMix === 0
    ? `var(${theme.ink})`
    : `color-mix(in oklab, var(--ink-primary) ${theme.inkMix}%, var(${theme.ink}) ${100 - theme.inkMix}%)`
  const chip = "color-mix(in oklab, var(--bg-surface) 72%, transparent)"

  return (
    <div
      aria-hidden="true"
      className={cn("flex h-full w-full flex-col justify-between overflow-hidden", large ? "p-8 md:p-10" : "p-5 pr-8", className)}
      style={{ backgroundColor: sheet }}
    >
      <div className="flex items-start justify-between gap-2">
        {theme.notes ? (
          <span
            className={cn("font-medium tracking-tight", large ? "text-[16px]" : "text-[12px]")}
            style={{ color: quote }}
          >
            ‹ Notes
          </span>
        ) : (
          <span
            className={cn("font-serif leading-none font-bold select-none", large ? "text-[64px]" : "text-[46px]")}
            style={{ color: quote }}
          >
            “
          </span>
        )}
        <span
          className={cn(
            "max-w-[62%] shrink-0 truncate rounded-full px-2 py-0.5 font-medium text-[var(--ink-secondary)]",
            large ? "text-[12px]" : "text-[10.5px]",
          )}
          style={{ backgroundColor: chip }}
        >
          {label}
        </span>
      </div>

      <div className={cn("my-auto", large ? "py-6" : "py-3")}>
        <div
          className={cn(
            "font-semibold tracking-[-0.015em] text-[var(--ink-primary)]",
            large ? "line-clamp-6 text-[26px] leading-[1.42]" : "line-clamp-5 text-[18px] leading-[1.48]",
          )}
        >
          {before}
          <span
            className="rounded-[3px] px-0.5"
            style={{
              backgroundImage: `linear-gradient(transparent 56%, color-mix(in oklab, transparent 42%, var(${theme.highlight}) 58%) 56%)`,
            }}
          >
            {mark}
          </span>
          {after}
        </div>
      </div>

      <div className="flex items-center justify-between gap-2">
        <span className={cn("truncate font-mono text-[var(--ink-muted)]", large ? "text-[12px]" : "text-[11px]")}>
          {repoName || seed}
        </span>
        <span
          aria-hidden="true"
          className="h-[2px] w-4 shrink-0 rounded-full opacity-70"
          style={{ backgroundColor: quote }}
        />
      </div>
    </div>
  )
}
