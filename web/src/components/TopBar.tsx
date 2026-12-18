import type { Ref } from "react"
import { RefreshCw, Moon, Sun } from "lucide-react"
import { Button, IconButton, SearchField, Tabs, type Theme } from "@redcat/ui"
import { CHANNELS, LANGUAGES, WINDOWS } from "../lib/filters"
import type { DiscoverView, DiscoverWindow } from "../lib/types"

export interface TopBarProps {
  view: DiscoverView
  onViewChange: (view: DiscoverView) => void
  channel: string
  onChannelChange: (channel: string) => void
  windowValue: DiscoverWindow
  onWindowChange: (value: DiscoverWindow) => void
  language: string
  onLanguageChange: (language: string) => void
  search: string
  onSearchChange: (value: string) => void
  searchInputRef: Ref<HTMLInputElement>
  loading: boolean
  onRefresh: () => void
  theme: Theme
  onToggleTheme: () => void
  savedCount: number
}

const selectClass =
  "h-8 shrink-0 rounded-[var(--radius-control)] border border-[var(--border-subtle)] bg-[var(--bg-subtle)] px-2 text-[var(--text-xs)] text-[var(--ink-secondary)] outline-none hover:border-[var(--border-strong)] focus:border-[var(--border-strong)]"

export function TopBar({
  view,
  onViewChange,
  channel,
  onChannelChange,
  windowValue,
  onWindowChange,
  language,
  onLanguageChange,
  search,
  onSearchChange,
  searchInputRef,
  loading,
  onRefresh,
  theme,
  onToggleTheme,
  savedCount,
}: TopBarProps) {
  const themeButton = (
    <IconButton
      label={theme === "dark" ? "切换到浅色模式" : "切换到深色模式"}
      onClick={onToggleTheme}
      className="hidden sm:inline-flex"
    >
      {theme === "dark" ? <Sun aria-hidden className="h-4 w-4" /> : <Moon aria-hidden className="h-4 w-4" />}
    </IconButton>
  )

  if (view === "saved") {
    return (
      <div className="flex min-w-0 flex-1 items-center gap-3">
        <div className="min-w-0 flex-1">
          <div className="flex items-baseline gap-2">
            <span className="text-[15px] font-semibold text-[var(--ink-primary)]">收藏</span>
            <span className="text-[var(--text-xs)] text-[var(--ink-muted)]">{savedCount} 张卡片</span>
          </div>
        </div>
        <Button size="sm" variant="secondary" onClick={() => onViewChange("discover")}>
          回到发现
        </Button>
        {themeButton}
      </div>
    )
  }

  return (
    <>
      <Tabs
        items={CHANNELS.map((item) => ({ id: item, label: item }))}
        value={channel}
        onChange={onChannelChange}
        ariaLabel="频道"
        className="min-w-0 flex-1"
      />
      <SearchField
        ref={searchInputRef}
        value={search}
        onChange={onSearchChange}
        ariaLabel="搜索 GitHub 仓库"
        placeholder="搜索仓库或关键词"
        shortcut="⌘K"
        className="w-[180px] shrink-0 lg:w-[210px] xl:w-[260px]"
      />
      <select
        aria-label="时间窗"
        className={selectClass}
        value={windowValue}
        onChange={(event) => onWindowChange(event.target.value as DiscoverWindow)}
      >
        {WINDOWS.map((item) => (
          <option key={item.value} value={item.value} title={item.hint}>
            {item.label}
          </option>
        ))}
      </select>
      <select
        aria-label="语言"
        className={`${selectClass} hidden xl:block`}
        value={language}
        onChange={(event) => onLanguageChange(event.target.value)}
      >
        {LANGUAGES.map((item) => (
          <option key={item.value} value={item.value}>
            {item.label}
          </option>
        ))}
      </select>
      <IconButton label={loading ? "正在刷新" : "刷新信息流"} onClick={onRefresh} disabled={loading}>
        <RefreshCw aria-hidden className={loading ? "h-4 w-4 animate-spin" : "h-4 w-4"} />
      </IconButton>
      {themeButton}
    </>
  )
}
