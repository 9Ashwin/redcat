import type { Ref } from "react"
import { CHANNELS, LANGUAGES, WINDOWS, channelLabel } from "../lib/filters"
import type { DiscoverWindow } from "../lib/types"
import { useI18n } from "../i18n"
import { LocalizedSearchField } from "./LocalizedSearchField"

export type DiscoverTab = "home" | "following" | "latest" | "saved" | "starred"

export interface DiscoverHeaderProps {
  tab: DiscoverTab
  channel: string
  onChannelChange: (channel: string) => void
  windowValue: DiscoverWindow
  onWindowChange: (value: DiscoverWindow) => void
  language: string
  onLanguageChange: (language: string) => void
  search: string
  onSearchChange: (value: string) => void
  searchInputRef: Ref<HTMLInputElement>
}

export function DiscoverHeader({
  tab,
  channel,
  onChannelChange,
  windowValue,
  onWindowChange,
  language,
  onLanguageChange,
  search,
  onSearchChange,
  searchInputRef,
}: DiscoverHeaderProps) {
  const { t } = useI18n()
  const showFilters = tab !== "saved" && tab !== "starred"
  const showChannels = tab === "home"
  const searchPlaceholder =
    tab === "saved" || tab === "starred" ? t("header.searchNotesPlaceholder") : t("header.searchPlaceholder")

  return (
    <header className="relative flex shrink-0 flex-col items-center gap-2.5 px-5 pt-4 pb-2 md:px-6">
      <div className="relative flex w-full items-center justify-center">
        <LocalizedSearchField
          ref={searchInputRef}
          pill
          value={search}
          onChange={onSearchChange}
          ariaLabel={t("header.searchAria")}
          placeholder={searchPlaceholder}
          shortcut="⌘K"
          className="max-w-[560px] xl:max-w-[620px]"
        />
      </div>

      {showFilters ? (
        <div className="flex flex-wrap items-center justify-center gap-2">
          <div
            role="tablist"
            aria-label={t("header.timeRange")}
            className="inline-flex items-center rounded-full bg-[var(--bg-subtle)] p-[2px]"
          >
            {WINDOWS.map((option) => {
              const active = option.value === windowValue
              return (
                <button
                  key={option.value}
                  type="button"
                  role="tab"
                  aria-selected={active}
                  onClick={() => onWindowChange(option.value)}
                  className={
                    active
                      ? "h-7 rounded-full bg-[var(--bg-surface)] px-3 text-[12px] font-semibold text-[var(--ink-primary)] shadow-[var(--shadow-card)]"
                      : "h-7 rounded-full px-3 text-[12px] text-[var(--ink-muted)] transition-colors hover:text-[var(--ink-primary)]"
                  }
                >
                  {t(tab === "home" ? option.labelKey : option.shortKey)}
                </button>
              )
            })}
          </div>

          <select
            aria-label={t("header.filterByLanguage")}
            value={language}
            onChange={(event) => onLanguageChange(event.target.value)}
            className="h-8 cursor-pointer rounded-full border-0 bg-[var(--bg-subtle)] px-3 text-[12px] text-[var(--ink-secondary)] outline-none transition-colors hover:bg-[var(--border-subtle)]"
          >
            {LANGUAGES.map((option) => (
              <option key={option.value} value={option.value}>
                {option.value === "all" ? t("filters.allLanguages") : option.label}
              </option>
            ))}
          </select>
        </div>
      ) : null}

      {showChannels ? (
        <nav aria-label={t("header.channelsNav")} className="flex max-w-full items-center justify-center gap-0.5 overflow-x-auto px-1">
          {CHANNELS.map((item) => {
            const active = item === channel
            return (
              <button
                key={item}
                type="button"
                aria-pressed={active}
                onClick={() => onChannelChange(item)}
                className={
                  active
                    ? "relative flex h-9 shrink-0 cursor-pointer items-center justify-center px-3.5 text-[var(--text-base)] font-semibold text-[var(--ink-primary)]"
                    : "relative flex h-9 shrink-0 cursor-pointer items-center justify-center px-3.5 text-[var(--text-base)] text-[var(--ink-muted)] transition-colors hover:text-[var(--ink-primary)]"
                }
              >
                <span>{channelLabel(item, t)}</span>
                {active ? (
                  <span
                    aria-hidden="true"
                    className="absolute bottom-0.5 left-1/2 h-[2.5px] w-6 -translate-x-1/2 rounded-full bg-[var(--accent)]"
                  />
                ) : null}
              </button>
            )
          })}
        </nav>
      ) : null}
    </header>
  )
}
