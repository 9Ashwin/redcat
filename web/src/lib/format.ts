export function formatCompact(value: number): string {
  if (value >= 10_000) {
    const v = (value / 10_000).toFixed(1).replace(/\.0$/, "")
    return `${v}万`
  }
  if (value >= 1_000) {
    const v = (value / 1_000).toFixed(1).replace(/\.0$/, "")
    return `${v}k`
  }
  return String(value)
}

export function formatRelativeTime(input: string | undefined | null, now = Date.now()): string {
  if (!input) return ""
  const time = new Date(input).getTime()
  if (!Number.isFinite(time)) return ""
  const seconds = Math.max(0, Math.round((now - time) / 1000))
  if (seconds < 60) return "刚刚"
  if (seconds < 3600) return `${Math.floor(seconds / 60)} 分钟前`
  if (seconds < 86_400) return `${Math.floor(seconds / 3600)} 小时前`
  if (seconds < 2_592_000) return `${Math.floor(seconds / 86_400)} 天前`
  if (seconds < 31_536_000) return `${Math.floor(seconds / 2_592_000)} 个月前`
  return `${Math.floor(seconds / 31_536_000)} 年前`
}

export function formatDateTime(input: string | undefined | null): string {
  if (!input) return "—"
  const date = new Date(input)
  if (!Number.isFinite(date.getTime())) return "—"
  const pad = (n: number) => String(n).padStart(2, "0")
  return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())} ${pad(date.getHours())}:${pad(date.getMinutes())}`
}

export function formatClock(iso: string | null | undefined): string {
  if (!iso) return ""
  const date = new Date(iso)
  if (!Number.isFinite(date.getTime())) return ""
  return new Intl.DateTimeFormat("zh-CN", { hour: "2-digit", minute: "2-digit" }).format(date)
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

export function prettyLanguage(language: string): string {
  return language || "未标注语言"
}
