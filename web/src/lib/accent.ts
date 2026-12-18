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

/** Empty/invalid values mean "use the default editorial red from tokens.css". */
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

/** Readable foreground for an arbitrary accent swatch (white for the editorial red). */
export function accentInk(value: string | null | undefined): string {
  const [r, g, b] = parseHex(value ?? "")
  const luma = (r * 299 + g * 587 + b * 114) / 1000
  return luma > 156 ? "#1c1b19" : "#ffffff"
}

export function accentSoft(value: string | null | undefined): string {
  const color = normalizeAccent(value) || DEFAULT_ACCENT
  return `color-mix(in oklab, ${color} 15%, transparent)`
}

/**
 * Apply a user accent on top of the semantic tokens. Passing an empty value
 * clears inline overrides so the default #ed0242 tokens from tokens.css win.
 */
export function applyAccentColor(value: string | null | undefined): void {
  if (typeof document === "undefined") return
  const root = document.documentElement
  const color = normalizeAccent(value)
  if (!color) {
    root.style.removeProperty("--accent")
    root.style.removeProperty("--accent-strong")
    root.style.removeProperty("--accent-soft")
    root.style.removeProperty("--ink-on-accent")
    return
  }
  root.style.setProperty("--accent", color)
  root.style.setProperty("--accent-strong", color)
  root.style.setProperty("--accent-soft", accentSoft(color))
  root.style.setProperty("--ink-on-accent", accentInk(color))
}
