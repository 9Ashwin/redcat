import type { Theme } from "@redcat/ui"

export const DEFAULT_ACCENT = "#ed0242"

export const ACCENT_PRESETS = [
  { color: DEFAULT_ACCENT, labelKey: "palette.presetEditorial" },
  { color: "#4f46e5", labelKey: "palette.presetIndigo" },
  { color: "#0f766e", labelKey: "palette.presetTeal" },
  { color: "#15803d", labelKey: "palette.presetGreen" },
  { color: "#b45309", labelKey: "palette.presetAmber" },
  { color: "#7c3aed", labelKey: "palette.presetViolet" },
] as const

const HEX_COLOR = /^#[0-9a-fA-F]{6}$/

/** Empty/invalid values mean "use the default Editorial Red from tokens.css". */
export function normalizeAccent(value: string | null | undefined): string {
  const text = value?.trim() ?? ""
  return HEX_COLOR.test(text) ? text.toLowerCase() : ""
}

function parseHex(value: string): [number, number, number] {
  const normalized = normalizeAccent(value) || DEFAULT_ACCENT
  return [
    Number.parseInt(normalized.slice(1, 3), 16),
    Number.parseInt(normalized.slice(3, 5), 16),
    Number.parseInt(normalized.slice(5, 7), 16),
  ]
}

/** RGB → HSL with h in degrees, s/l in percent. */
function rgbToHsl(r: number, g: number, b: number): [number, number, number] {
  const rn = r / 255
  const gn = g / 255
  const bn = b / 255
  const max = Math.max(rn, gn, bn)
  const min = Math.min(rn, gn, bn)
  const l = (max + min) / 2
  const delta = max - min
  if (delta === 0) return [0, 0, l * 100]
  const s = delta / (1 - Math.abs(2 * l - 1))
  let h: number
  if (max === rn) h = ((gn - bn) / delta) % 6
  else if (max === gn) h = (bn - rn) / delta + 2
  else h = (rn - gn) / delta + 4
  h *= 60
  if (h < 0) h += 360
  return [h, s * 100, l * 100]
}

function norm(hue: number): number {
  return ((hue % 360) + 360) % 360
}

function clamp(value: number, min: number, max: number): number {
  return Math.min(max, Math.max(min, value))
}

function hsl(hue: number, sat: number, light: number, alpha?: number): string {
  const h = Math.round(norm(hue) * 10) / 10
  const s = Math.round(clamp(sat, 0, 100))
  const l = Math.round(clamp(light, 0, 100))
  return alpha === undefined ? `hsl(${h} ${s}% ${l}%)` : `hsl(${h} ${s}% ${l}% / ${alpha})`
}

/** Readable foreground for an arbitrary accent swatch (white for Editorial Red). */
export function accentInk(value: string | null | undefined): string {
  const [r, g, b] = parseHex(value ?? "")
  const luma = (r * 299 + g * 587 + b * 114) / 1000
  return luma > 156 ? "#1c1b19" : "#ffffff"
}

export function accentSoft(value: string | null | undefined, theme: Theme = "light"): string {
  const color = normalizeAccent(value) || DEFAULT_ACCENT
  return `color-mix(in oklab, ${color} ${theme === "dark" ? 22 : 12}%, transparent)`
}

const BASE_HUE = rgbToHsl(...parseHex(DEFAULT_ACCENT))[0]

// Poster palette anchor hues (derived from tokens.css at the default accent).
// Rotating every anchor by the user's accent hue shift turns all five poster
// sheets and their highlighter marks together.
const POSTER_HUES = {
  lavender: 292,
  cream: 82,
  mint: 175,
  sky: 250,
  notes: 88,
  highlightAmber: 82,
  highlightMint: 142,
  highlightSky: 210,
  highlightYellow: 95,
  highlightNotes: 92,
} as const

const SCHEME_KEYS = [
  "--accent",
  "--accent-strong",
  "--accent-soft",
  "--ink-on-accent",
  "--link",
  "--bg-canvas",
  "--bg-surface",
  "--bg-subtle",
  "--bg-inset",
  "--bg-elevated",
  "--border-subtle",
  "--border-strong",
  "--ink-primary",
  "--ink-secondary",
  "--ink-muted",
  "--poster-tint-lavender",
  "--poster-tint-cream",
  "--poster-tint-mint",
  "--poster-tint-sky",
  "--poster-tint-notes",
  "--poster-ink-lavender",
  "--poster-ink-cream",
  "--poster-ink-mint",
  "--poster-ink-sky",
  "--poster-ink-notes",
  "--poster-highlight-amber",
  "--poster-highlight-mint",
  "--poster-highlight-sky",
  "--poster-highlight-yellow",
  "--poster-highlight-notes",
] as const

export type AccentScheme = Record<(typeof SCHEME_KEYS)[number], string>

/**
 * Build a complete semantic palette for a custom accent. The chosen accent is
 * kept exact; surfaces, borders, ink, links, poster sheets and highlighter
 * marks are regenerated for the active theme. The default accent is not passed
 * here so Editorial Red keeps the hand-tuned warm-paper tokens in tokens.css.
 */
export function buildAccentScheme(accentValue: string, theme: Theme): AccentScheme | null {
  const accent = normalizeAccent(accentValue)
  if (!accent) return null
  const [h, s] = rgbToHsl(...parseHex(accent))
  const shift = h - BASE_HUE
  const hue = (base: number) => norm(base + shift)
  const posterInk = (baseHue: number) => hsl(hue(baseHue), clamp(s * 0.45, 28, 48), 48)
  const posterTint = (baseHue: number, light: number) => hsl(hue(baseHue), clamp(s * 0.5, 28, 56), light)
  const posterHighlight = (baseHue: number) => hsl(hue(baseHue), clamp(s * 0.72, 42, 78), 77)

  const poster = {
    "--poster-tint-lavender": posterTint(POSTER_HUES.lavender, 86),
    "--poster-tint-cream": posterTint(POSTER_HUES.cream, 90),
    "--poster-tint-mint": posterTint(POSTER_HUES.mint, 87),
    "--poster-tint-sky": posterTint(POSTER_HUES.sky, 86),
    "--poster-tint-notes": posterTint(POSTER_HUES.notes, 93),
    "--poster-ink-lavender": posterInk(POSTER_HUES.lavender),
    "--poster-ink-cream": posterInk(POSTER_HUES.cream),
    "--poster-ink-mint": posterInk(POSTER_HUES.mint),
    "--poster-ink-sky": posterInk(POSTER_HUES.sky),
    "--poster-ink-notes": posterInk(POSTER_HUES.notes),
    "--poster-highlight-amber": posterHighlight(POSTER_HUES.highlightAmber),
    "--poster-highlight-mint": posterHighlight(POSTER_HUES.highlightMint),
    "--poster-highlight-sky": posterHighlight(POSTER_HUES.highlightSky),
    "--poster-highlight-yellow": posterHighlight(POSTER_HUES.highlightYellow),
    "--poster-highlight-notes": posterHighlight(POSTER_HUES.highlightNotes),
  }

  const base = {
    "--accent": accent,
    "--accent-strong": accent,
    "--accent-soft": accentSoft(accent, theme),
    "--ink-on-accent": accentInk(accent),
  }

  if (theme === "dark") {
    return {
      ...base,
      "--link": hsl(h, clamp(s * 0.7, 45, 78), 76),
      "--bg-canvas": hsl(h, clamp(s * 0.22, 10, 22), 7),
      "--bg-surface": hsl(h, clamp(s * 0.2, 9, 20), 10),
      "--bg-subtle": hsl(h, clamp(s * 0.2, 9, 20), 13),
      "--bg-inset": hsl(h, clamp(s * 0.22, 10, 22), 8),
      "--bg-elevated": hsl(h, clamp(s * 0.2, 9, 20), 16),
      "--border-subtle": hsl(h, clamp(s * 0.25, 12, 26), 80, 0.12),
      "--border-strong": hsl(h, clamp(s * 0.25, 12, 26), 80, 0.22),
      "--ink-primary": hsl(h, clamp(s * 0.15, 6, 16), 95),
      "--ink-secondary": hsl(h, clamp(s * 0.14, 6, 15), 72),
      "--ink-muted": hsl(h, clamp(s * 0.12, 5, 14), 52),
      ...poster,
    }
  }

  return {
    ...base,
    "--link": hsl(h, clamp(s * 0.62, 42, 62), 45),
    "--bg-canvas": hsl(h, clamp(s * 0.32, 16, 38), 96.5),
    "--bg-surface": hsl(h, clamp(s * 0.24, 12, 30), 99.2),
    "--bg-subtle": hsl(h, clamp(s * 0.28, 14, 34), 93),
    "--bg-inset": hsl(h, clamp(s * 0.26, 13, 32), 95),
    "--bg-elevated": hsl(h, clamp(s * 0.24, 12, 30), 99.5),
    "--border-subtle": hsl(h, clamp(s * 0.22, 12, 28), 88),
    "--border-strong": hsl(h, clamp(s * 0.22, 12, 28), 80),
    "--ink-primary": hsl(h, clamp(s * 0.2, 10, 20), 12),
    "--ink-secondary": hsl(h, clamp(s * 0.16, 8, 18), 36),
    "--ink-muted": hsl(h, clamp(s * 0.14, 7, 16), 52),
    ...poster,
  }
}

/**
 * Apply (or clear) complete custom palette overrides on top of tokens.css.
 * Passing no accent removes every inline token so the default Editorial Red
 * light/dark palette returns exactly as designed.
 */
export function applyAccentColor(value: string | null | undefined, theme: Theme = "light"): void {
  if (typeof document === "undefined") return
  const root = document.documentElement
  const scheme = buildAccentScheme(value ?? "", theme)
  for (const key of SCHEME_KEYS) {
    if (scheme) root.style.setProperty(key, scheme[key])
    else root.style.removeProperty(key)
  }
}
