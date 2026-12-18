import type { MessageKey, TFunction } from "../i18n"
import type { DiscoverWindow } from "./types"

// Channel values are API/state contract values and must stay untranslated.
// Only their display labels come from the locale catalogs.
export const CHANNELS = ["推荐", "AI", "效率", "桌面", "前端", "后端", "工具", "其他"] as const

export type Channel = (typeof CHANNELS)[number]

export const CHANNEL_LABEL_KEYS: Record<Channel, MessageKey> = {
  "推荐": "filters.channels.recommend",
  AI: "filters.channels.ai",
  "效率": "filters.channels.productivity",
  "桌面": "filters.channels.desktop",
  "前端": "filters.channels.frontend",
  "后端": "filters.channels.backend",
  "工具": "filters.channels.tools",
  "其他": "filters.channels.other",
}

export function channelLabel(channel: string, t: TFunction): string {
  const key = (CHANNEL_LABEL_KEYS as Record<string, MessageKey | undefined>)[channel]
  return key ? t(key) : channel
}

export interface WindowOption {
  value: DiscoverWindow
  labelKey: MessageKey
  shortKey: MessageKey
  hintKey: MessageKey
}

export const WINDOWS: WindowOption[] = [
  {
    value: "24h",
    labelKey: "filters.windows.w24h.label",
    shortKey: "filters.windows.w24h.short",
    hintKey: "filters.windows.w24h.hint",
  },
  {
    value: "3d",
    labelKey: "filters.windows.w3d.label",
    shortKey: "filters.windows.w3d.short",
    hintKey: "filters.windows.w3d.hint",
  },
  {
    value: "7d",
    labelKey: "filters.windows.w7d.label",
    shortKey: "filters.windows.w7d.short",
    hintKey: "filters.windows.w7d.hint",
  },
]

export const LANGUAGES = [
  { value: "all", label: "All languages" },
  { value: "Go", label: "Go" },
  { value: "TypeScript", label: "TypeScript" },
  { value: "Rust", label: "Rust" },
  { value: "Python", label: "Python" },
  { value: "JavaScript", label: "JavaScript" },
  { value: "C++", label: "C++" },
  { value: "Java", label: "Java" },
  { value: "Swift", label: "Swift" },
]

export function windowLabel(value: DiscoverWindow, t: TFunction): string {
  const option = WINDOWS.find((item) => item.value === value)
  return option ? t(option.labelKey) : value
}
