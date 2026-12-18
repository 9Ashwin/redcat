import type { DiscoverWindow } from "./types"

export const CHANNELS = ["推荐", "AI", "效率", "桌面", "前端", "后端", "工具", "其他"] as const

export interface WindowOption {
  value: DiscoverWindow
  label: string
  short: string
  hint: string
}

export const WINDOWS: WindowOption[] = [
  { value: "24h", label: "24h 热榜", short: "24 小时", hint: "过去 24 小时新建" },
  { value: "3d", label: "3天", short: "3 天", hint: "过去 3 天新建" },
  { value: "7d", label: "7天", short: "7 天", hint: "过去 7 天新建" },
]

export const LANGUAGES = [
  { value: "all", label: "全部语言" },
  { value: "Go", label: "Go" },
  { value: "TypeScript", label: "TypeScript" },
  { value: "Rust", label: "Rust" },
  { value: "Python", label: "Python" },
  { value: "JavaScript", label: "JavaScript" },
  { value: "C++", label: "C++" },
  { value: "Java", label: "Java" },
  { value: "Swift", label: "Swift" },
]

export function windowLabel(value: DiscoverWindow): string {
  return WINDOWS.find((item) => item.value === value)?.label ?? value
}
