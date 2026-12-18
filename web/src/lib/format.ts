import { translate } from "../i18n"
import type { Locale } from "./types"

export function formatCompact(value: number, locale: Locale = "zh"): string {
  if (locale === "en") {
    return new Intl.NumberFormat("en-US", {
      notation: "compact",
      maximumFractionDigits: 1,
    }).format(value)
  }
  if (value >= 10_000) {
    const v = (value / 10_000).toFixed(1).replace(/\.0$/, "")
    return translate(locale, "number.tenThousand", { value: v })
  }
  if (value >= 1_000) {
    const v = (value / 1_000).toFixed(1).replace(/\.0$/, "")
    return `${v}k`
  }
  return String(value)
}

export function formatNumber(value: number, locale: Locale = "zh"): string {
  return new Intl.NumberFormat(locale === "en" ? "en-US" : "zh-CN").format(value)
}

export function formatRelativeTime(
  input: string | undefined | null,
  localeOrNow: Locale | number = "zh",
  now = Date.now(),
): string {
  if (!input) return ""
  const time = new Date(input).getTime()
  if (!Number.isFinite(time)) return ""
  const locale: Locale = typeof localeOrNow === "number" ? "zh" : localeOrNow
  const current = typeof localeOrNow === "number" ? localeOrNow : now
  const seconds = Math.max(0, Math.round((current - time) / 1000))
  if (seconds < 60) return translate(locale, "time.justNow")

  if (locale === "en") {
    const formatter = new Intl.RelativeTimeFormat("en", { numeric: "auto" })
    if (seconds < 3600) return formatter.format(-Math.floor(seconds / 60), "minute")
    if (seconds < 86_400) return formatter.format(-Math.floor(seconds / 3600), "hour")
    if (seconds < 2_592_000) return formatter.format(-Math.floor(seconds / 86_400), "day")
    if (seconds < 31_536_000) return formatter.format(-Math.floor(seconds / 2_592_000), "month")
    return formatter.format(-Math.floor(seconds / 31_536_000), "year")
  }

  if (seconds < 3600) return translate(locale, "time.minutesAgo", { count: Math.floor(seconds / 60) })
  if (seconds < 86_400) return translate(locale, "time.hoursAgo", { count: Math.floor(seconds / 3600) })
  if (seconds < 2_592_000) return translate(locale, "time.daysAgo", { count: Math.floor(seconds / 86_400) })
  if (seconds < 31_536_000) {
    return translate(locale, "time.monthsAgo", { count: Math.floor(seconds / 2_592_000) })
  }
  return translate(locale, "time.yearsAgo", { count: Math.floor(seconds / 31_536_000) })
}

export function formatDateTime(input: string | undefined | null, locale: Locale = "zh"): string {
  if (!input) return "—"
  const date = new Date(input)
  if (!Number.isFinite(date.getTime())) return "—"
  if (locale === "en") {
    return new Intl.DateTimeFormat("en-US", {
      year: "numeric",
      month: "short",
      day: "numeric",
      hour: "2-digit",
      minute: "2-digit",
    }).format(date)
  }
  const pad = (n: number) => String(n).padStart(2, "0")
  return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())} ${pad(date.getHours())}:${pad(date.getMinutes())}`
}

export function formatClock(iso: string | null | undefined, locale: Locale = "zh"): string {
  if (!iso) return ""
  const date = new Date(iso)
  if (!Number.isFinite(date.getTime())) return ""
  return new Intl.DateTimeFormat(locale === "en" ? "en-US" : "zh-CN", {
    hour: "2-digit",
    minute: "2-digit",
  }).format(date)
}

const languageColors: Record<string, string> = {
  Go: "#00add8",
  TypeScript: "#3178c6",
  JavaScript: "#e9c21a",
  Rust: "#dea584",
  Python: "#3572a5",
  "C++": "#f34b7d",
  C: "#777777",
  "C#": "#178600",
  Java: "#b07219",
  Swift: "#f05138",
  Kotlin: "#a97bff",
  Ruby: "#701516",
  PHP: "#4f5d95",
  Shell: "#89e051",
  HTML: "#e34c26",
  CSS: "#663399",
  Vue: "#41b883",
  Svelte: "#ff3e00",
  Dart: "#00b4ab",
  "Jupyter Notebook": "#da5b0b",
  Zig: "#ec915c",
  Lua: "#000080",
}

export function languageColor(language: string): string | undefined {
  return languageColors[language]
}

export function prettyLanguage(language: string, locale: Locale = "zh"): string {
  return language || translate(locale, "time.languageUnknown")
}
