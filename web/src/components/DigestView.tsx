import { useCallback, useEffect, useMemo, useState } from "react"
import {
  CalendarDays,
  ChevronDown,
  ChevronLeft,
  ChevronRight,
  LoaderCircle,
  Newspaper,
  RefreshCw,
  Search,
  Sparkles,
} from "lucide-react"
import { Button, cn } from "@redcat/ui"
import { fetchDigest, fetchDigestArchive, fetchDigestWeekly, runDigest } from "../lib/api"
import { formatError } from "../lib/errors"
import type { DailyDigest, DigestArchiveEntry, DigestWeeklyResponse, DigestWeeklyTopic } from "../lib/types"
import { useI18n, type MessageKey } from "../i18n"
import { DigestBrief } from "./DigestBrief"
import { DigestMarkdown } from "./DigestMarkdown"

interface DigestViewProps {
  refreshNonce: number
  onOpenUrl: (url: string) => void
  onOpenSettings: () => void
  /** True after model provider settings were saved; regenerate a fallback digest once. */
  autoRegenerate?: boolean
  onAutoRegenerateConsumed?: () => void
  starredRepos?: Record<string, boolean>
  starringRepos?: Record<string, boolean>
  onToggleStar?: (repo: string) => void
}

interface MonthGroup {
  month: string
  items: DigestArchiveEntry[]
}

function monthLabel(month: string, locale: string): string {
  const [year, mon] = month.split("-").map(Number)
  if (!year || !mon) return month
  return new Intl.DateTimeFormat(locale === "en" ? "en-US" : "zh-CN", { year: "numeric", month: "long" }).format(
    new Date(year, mon - 1, 1),
  )
}

export function DigestView({
  refreshNonce,
  onOpenUrl,
  onOpenSettings,
  autoRegenerate = false,
  onAutoRegenerateConsumed,
  starredRepos = {},
  starringRepos = {},
  onToggleStar,
}: DigestViewProps) {
  const { locale, t } = useI18n()
  const [selectedDate, setSelectedDate] = useState("")
  const [date, setDate] = useState("")
  const [digest, setDigest] = useState<DailyDigest | null>(null)
  const [exists, setExists] = useState(false)
  const [loading, setLoading] = useState(true)
  const [running, setRunning] = useState(false)
  const [error, setError] = useState<{ value: unknown; fallback: MessageKey } | null>(null)
  const [archive, setArchive] = useState<DigestArchiveEntry[]>([])
  const [weekly, setWeekly] = useState<DigestWeeklyResponse>({ days: [], topics: [] })
  const [todayDate, setTodayDate] = useState("")
  const [query, setQuery] = useState("")
  const [reloadKey, setReloadKey] = useState(0)
  const [viewMode, setViewMode] = useState<"brief" | "raw">("brief")
  const [collapsedMonths, setCollapsedMonths] = useState<Record<string, boolean>>({})

  useEffect(() => {
    const controller = new AbortController()
    setLoading(true)
    setError(null)
    fetchDigest(selectedDate || undefined, controller.signal)
      .then((response) => {
        if (controller.signal.aborted) return
        setDate(response.date)
        setDigest(response.digest)
        setExists(response.exists)
        if (!selectedDate) setTodayDate(response.date)
      })
      .catch((err: unknown) => {
        if (controller.signal.aborted) return
        setError({ value: err, fallback: "digest.loadFailed" })
      })
      .finally(() => {
        if (!controller.signal.aborted) setLoading(false)
      })
    fetchDigestArchive()
      .then((response) => {
        if (!controller.signal.aborted) setArchive(response.items)
      })
      .catch(() => {
        // Archive is optional; the current digest still renders.
      })
    fetchDigestWeekly()
      .then((response) => {
        if (!controller.signal.aborted) setWeekly(response)
      })
      .catch(() => {
        // Weekly themes are optional; hide the strip on failure.
      })
    return () => controller.abort()
  }, [selectedDate, refreshNonce, reloadKey])

  const handleRun = useCallback(async () => {
    if (running) return
    setRunning(true)
    setError(null)
    try {
      const result = await runDigest(true, "")
      setSelectedDate("")
      setDate(result.date)
      setDigest(result)
      setExists(true)
      setViewMode("brief")
      setReloadKey((value) => value + 1)
    } catch (err) {
      setError({ value: err, fallback: "digest.runFailed" })
    } finally {
      setRunning(false)
    }
  }, [running])

  const isToday = !selectedDate

  useEffect(() => {
    // Saving provider settings used to leave an archived rule-based digest
    // untouched, so the page kept claiming no AI model was configured.
    if (!autoRegenerate || loading || running || !isToday) return
    onAutoRegenerateConsumed?.()
    if (digest && digest.engine === "heuristic") {
      void handleRun()
    }
  }, [autoRegenerate, loading, running, isToday, digest, handleRun, onAutoRegenerateConsumed])

  const errorMessage = error ? formatError(error.value, t, error.fallback) : null

  const months = useMemo<MonthGroup[]>(() => {
    const grouped: MonthGroup[] = []
    for (const item of archive) {
      const month = item.date.slice(0, 7)
      const last = grouped[grouped.length - 1]
      if (last && last.month === month) last.items.push(item)
      else grouped.push({ month, items: [item] })
    }
    return grouped
  }, [archive])

  const activeDate = selectedDate || date
  const currentIndex = archive.findIndex((item) => item.date === activeDate)
  const older = currentIndex >= 0 ? archive[currentIndex + 1] : undefined
  const newer = currentIndex > 0 ? archive[currentIndex - 1] : undefined
  const todayEntry = archive.find((item) => item.date === todayDate)

  function chooseDate(next: string) {
    setSelectedDate(next === todayDate ? "" : next)
  }

  function selectTopic(topic: DigestWeeklyTopic) {
    const latest = topic.dates[0]
    if (!latest) return
    chooseDate(latest)
  }

  const archiveSidebar = (
    <aside className="hidden w-[220px] shrink-0 flex-col border-r border-[var(--border-subtle)] bg-[var(--bg-canvas)] lg:flex">
      <div className="shrink-0 space-y-2 border-b border-[var(--border-subtle)] p-3">
        <div className="flex items-center gap-2">
          <Newspaper aria-hidden="true" className="h-3.5 w-3.5 text-[var(--accent)]" strokeWidth={1.75} />
          <span className="text-[12px] font-semibold text-[var(--ink-primary)]">{t("digest.archiveNavTitle")}</span>
          <span className="rc-tabular ml-auto text-[11px] text-[var(--ink-muted)]">
            {t("digest.archiveIssues", { count: archive.length })}
          </span>
        </div>
        <div className="flex items-center gap-1.5">
          {todayEntry ? (
            <Button
              size="sm"
              variant="primary"
              leadingIcon={<Sparkles aria-hidden="true" className="h-3.5 w-3.5" />}
              disabled={running}
              onClick={() => chooseDate("")}
              className="min-w-0 flex-1 justify-center rounded-full"
            >
              {t("digest.today")}
            </Button>
          ) : (
            <Button
              size="sm"
              variant="primary"
              leadingIcon={<Sparkles aria-hidden="true" className="h-3.5 w-3.5" />}
              disabled={running}
              onClick={() => void handleRun()}
              className="min-w-0 flex-1 justify-center rounded-full"
            >
              {t("digest.generateToday")}
            </Button>
          )}
          <button
            type="button"
            aria-label={t("digest.regenerate")}
            title={t("digest.regenerate")}
            disabled={running}
            onClick={() => void handleRun()}
            className="rc-transition inline-flex h-8 w-8 shrink-0 items-center justify-center rounded-full bg-[var(--bg-subtle)] text-[var(--ink-secondary)] hover:bg-[var(--bg-inset)] hover:text-[var(--ink-primary)] disabled:opacity-60"
          >
            <RefreshCw aria-hidden="true" className={cn("h-3.5 w-3.5", running && "animate-spin")} strokeWidth={1.75} />
          </button>
        </div>
      </div>
      <div className="rc-scroll min-h-0 flex-1 overflow-y-auto">
        {months.length === 0 ? (
          <p className="px-3 py-4 text-[12px] leading-relaxed text-[var(--ink-muted)]">{t("digest.emptyTodayTitle")}</p>
        ) : (
          <div className="divide-y divide-[var(--border-subtle)]">
            {months.map((group) => {
              const collapsed = Boolean(collapsedMonths[group.month])
              return (
                <section key={group.month}>
                  <button
                    type="button"
                    aria-expanded={!collapsed}
                    onClick={() => setCollapsedMonths((prev) => ({ ...prev, [group.month]: !collapsed }))}
                    className="sticky top-0 z-10 flex w-full items-center gap-1.5 border-b border-[var(--border-subtle)] bg-[var(--bg-subtle)] px-3 py-2 text-left"
                  >
                    <ChevronDown
                      aria-hidden="true"
                      className={cn("h-3 w-3 shrink-0 text-[var(--ink-muted)] transition-transform", collapsed && "-rotate-90")}
                      strokeWidth={1.75}
                    />
                    <span className="font-mono text-[11px] font-semibold text-[var(--ink-secondary)]">{monthLabel(group.month, locale)}</span>
                    <span className="rc-tabular ml-auto text-[10.5px] text-[var(--ink-muted)]">{group.items.length}</span>
                  </button>
                  {!collapsed ? (
                    <ul className="divide-y divide-[var(--border-subtle)]">
                      {group.items.map((item) => {
                        const active = item.date === activeDate
                        return (
                          <li key={item.date}>
                            <button
                              type="button"
                              onClick={() => chooseDate(item.date)}
                              className={cn(
                                "block w-full border-l-2 px-3 py-2.5 text-left transition-colors",
                                active
                                  ? "border-[var(--accent)] bg-[var(--bg-surface)]"
                                  : "border-transparent hover:bg-[var(--bg-surface)]",
                              )}
                            >
                              <div className="flex items-center gap-1.5">
                                <CalendarDays aria-hidden="true" className="h-3 w-3 shrink-0 text-[var(--ink-muted)]" strokeWidth={1.75} />
                                <span className="rc-tabular font-mono text-[11.5px] font-medium text-[var(--ink-primary)]">{item.date}</span>
                                {item.date === todayDate ? (
                                  <span className="rounded-full bg-[var(--accent-soft)] px-1.5 py-0.5 text-[10px] font-medium text-[var(--accent)]">
                                    {t("digest.today")}
                                  </span>
                                ) : null}
                              </div>
                              <div className="mt-1 line-clamp-2 text-[11.5px] leading-snug text-[var(--ink-secondary)]">{item.title}</div>
                              <div className="rc-tabular mt-0.5 text-[10.5px] text-[var(--ink-muted)]">
                                {t("digest.archiveCount", { count: item.sourceCount || item.highlightCount })}
                              </div>
                            </button>
                          </li>
                        )
                      })}
                    </ul>
                  ) : null}
                </section>
              )
            })}
          </div>
        )}
      </div>
    </aside>
  )

  return (
    <div className="flex h-full min-h-0">
      {archiveSidebar}
      <div className="flex min-w-0 flex-1 flex-col">
        <div className="flex shrink-0 flex-wrap items-center gap-2 border-b border-[var(--border-subtle)] px-5 py-2.5">
          <div className="flex items-center gap-0.5">
            <button
              type="button"
              aria-label={t("digest.prevIssue")}
              title={t("digest.prevIssue")}
              disabled={!older}
              onClick={() => older && chooseDate(older.date)}
              className="rc-transition inline-flex h-7 w-7 items-center justify-center rounded-full text-[var(--ink-secondary)] hover:bg-[var(--bg-subtle)] hover:text-[var(--ink-primary)] disabled:opacity-40"
            >
              <ChevronLeft aria-hidden="true" className="h-4 w-4" strokeWidth={1.75} />
            </button>
            <button
              type="button"
              aria-label={t("digest.nextIssue")}
              title={t("digest.nextIssue")}
              disabled={!newer}
              onClick={() => newer && chooseDate(newer.date)}
              className="rc-transition inline-flex h-7 w-7 items-center justify-center rounded-full text-[var(--ink-secondary)] hover:bg-[var(--bg-subtle)] hover:text-[var(--ink-primary)] disabled:opacity-40"
            >
              <ChevronRight aria-hidden="true" className="h-4 w-4" strokeWidth={1.75} />
            </button>
          </div>
          <span className="min-w-0 max-w-[320px] truncate text-[13px] font-semibold text-[var(--ink-primary)]">
            {digest?.title || t("digest.title")}
          </span>
          {digest?.sourceCount ? (
            <span className="hidden rounded-full border border-[var(--border-subtle)] px-2 py-0.5 text-[10.5px] font-medium text-[var(--ink-secondary)] sm:inline-flex">
              {t("digest.sourceCount", { count: digest.sourceCount })}
            </span>
          ) : null}
          {digest?.degraded ? (
            <span className="hidden rounded-full border border-[var(--border-strong)] px-2 py-0.5 text-[10.5px] font-medium text-[var(--ink-secondary)] sm:inline-flex">
              {t("digest.degradedBadge")}
            </span>
          ) : null}
          <span className="flex-1" />
          <label className="inline-flex h-8 items-center gap-1.5 rounded-full bg-[var(--bg-subtle)] px-2.5 text-[11.5px] text-[var(--ink-secondary)]">
            <Search aria-hidden="true" className="h-3.5 w-3.5 shrink-0" />
            <input
              type="search"
              value={query}
              onChange={(event) => setQuery(event.target.value)}
              aria-label={t("digest.filterAria")}
              placeholder={t("digest.filterPlaceholder")}
              spellCheck={false}
              className="w-[124px] bg-transparent outline-none placeholder:text-[var(--ink-muted)] sm:w-[156px]"
            />
          </label>
          <div role="group" aria-label={t("digest.viewBrief")} className="inline-flex h-8 items-center rounded-full bg-[var(--bg-subtle)] p-0.5 text-[11px]">
            {(["brief", "raw"] as const).map((mode) => (
              <button
                key={mode}
                type="button"
                aria-pressed={viewMode === mode}
                onClick={() => setViewMode(mode)}
                className={cn(
                  "rc-transition h-7 rounded-full px-2.5 font-medium",
                  viewMode === mode
                    ? "bg-[var(--bg-surface)] text-[var(--ink-primary)] shadow-[var(--shadow-card)]"
                    : "text-[var(--ink-muted)] hover:text-[var(--ink-primary)]",
                )}
              >
                {mode === "brief" ? t("digest.viewBrief") : t("digest.viewRaw")}
              </button>
            ))}
          </div>
          <Button
            size="sm"
            variant="secondary"
            leadingIcon={<RefreshCw aria-hidden="true" className={cn("h-3.5 w-3.5", loading && "animate-spin")} />}
            disabled={loading}
            onClick={() => setReloadKey((value) => value + 1)}
            className="rounded-full"
          >
            {t("common.refresh")}
          </Button>
          <label className="inline-flex h-8 items-center gap-1.5 rounded-full bg-[var(--bg-subtle)] px-2.5 text-[11.5px] text-[var(--ink-secondary)] lg:hidden">
            <CalendarDays aria-hidden="true" className="h-3.5 w-3.5 shrink-0" />
            <select
              aria-label={t("digest.mobileArchiveAria")}
              value={selectedDate}
              onChange={(event) => chooseDate(event.target.value)}
              className="cursor-pointer bg-transparent outline-none"
            >
              <option value="">{t("digest.today")}{todayDate ? ` · ${todayDate}` : ""}</option>
              {archive.map((item) => (
                <option key={item.date} value={item.date}>
                  {item.date}
                </option>
              ))}
            </select>
          </label>
        </div>

        {weekly.topics.length > 0 ? (
          <div className="flex shrink-0 flex-wrap items-center gap-x-2 gap-y-1.5 border-b border-[var(--border-subtle)] px-5 py-2">
            <span className="inline-flex items-center gap-1.5 text-[11px] font-medium tracking-wide text-[var(--ink-muted)]">
              <CalendarDays aria-hidden="true" className="h-3.5 w-3.5" strokeWidth={1.75} />
              {t("digest.weeklyTitle")}
            </span>
            {weekly.topics.map((topic) => (
              <button
                key={topic.topic}
                type="button"
                onClick={() => selectTopic(topic)}
                title={t("digest.weeklyTopicTitle", { dates: topic.dates.join(" · ") })}
                className="rc-transition inline-flex items-center gap-1 rounded-full border border-[var(--border-subtle)] bg-[var(--bg-surface)] px-2.5 py-1 text-[11px] text-[var(--ink-secondary)] hover:border-[var(--border-strong)] hover:text-[var(--ink-primary)]"
              >
                <span className="max-w-[160px] truncate">{topic.topic}</span>
                <span className="rc-tabular text-[var(--ink-muted)]">×{topic.count}</span>
              </button>
            ))}
          </div>
        ) : null}

        <div className="rc-scroll min-h-0 flex-1 overflow-y-auto">
          <div className="mx-auto w-full max-w-[1040px] px-5 py-6 md:px-8">
            {errorMessage ? (
              <div role="alert" className="mb-5 flex flex-wrap items-center justify-between gap-3 rounded-[var(--radius-card)] border border-[var(--border-subtle)] bg-[var(--bg-surface)] px-4 py-3 text-[var(--text-sm)] text-[var(--status-danger)]">
                <span>{errorMessage}</span>
                <Button size="sm" variant="secondary" onClick={() => setReloadKey((value) => value + 1)}>
                  {t("common.retry")}
                </Button>
              </div>
            ) : null}

            {loading && !digest ? (
              <div className="space-y-4">
                <div className="h-56 animate-pulse rounded-[var(--radius-card)] bg-[var(--bg-surface)]" />
                <div className="grid gap-3 sm:grid-cols-2">
                  <div className="h-36 animate-pulse rounded-[var(--radius-card)] bg-[var(--bg-surface)]" />
                  <div className="h-36 animate-pulse rounded-[var(--radius-card)] bg-[var(--bg-surface)]" />
                </div>
              </div>
            ) : null}

            {!loading && !exists && !running ? (
              <section className="flex flex-col items-center justify-center rounded-[var(--radius-card)] border border-dashed border-[var(--border-strong)] bg-[var(--bg-surface)] px-6 py-16 text-center">
                <span className="flex h-14 w-14 items-center justify-center rounded-2xl bg-[var(--accent-soft)] text-[var(--accent)]">
                  <Sparkles aria-hidden="true" className="h-6 w-6" strokeWidth={1.6} />
                </span>
                <h2 className="mt-4 text-[20px] font-semibold tracking-[-0.02em] text-[var(--ink-primary)]">
                  {isToday ? t("digest.emptyTodayTitle") : t("digest.emptyArchiveTitle", { date: selectedDate })}
                </h2>
                <p className="mt-2 max-w-[560px] text-[var(--text-sm)] leading-relaxed text-[var(--ink-secondary)]">{t("digest.emptyBody")}</p>
                <div className="mt-5 flex flex-wrap items-center justify-center gap-2">
                  <Button
                    variant="primary"
                    leadingIcon={<Sparkles aria-hidden="true" className="h-4 w-4" />}
                    disabled={loading || running}
                    onClick={() => (isToday ? void handleRun() : chooseDate(""))}
                    className="rounded-full px-5"
                  >
                    {isToday ? t("digest.generateToday") : t("digest.returnToday")}
                  </Button>
                  <Button variant="ghost" onClick={onOpenSettings} className="rounded-full">
                    {t("digest.configure")}
                  </Button>
                </div>
                <p className="mt-3 text-[11px] text-[var(--ink-muted)]">{t("digest.durationNote")}</p>
              </section>
            ) : null}

            {running ? (
              <section className="flex flex-col items-center justify-center rounded-[var(--radius-card)] border border-[var(--border-subtle)] bg-[var(--bg-surface)] px-6 py-16 text-center">
                <LoaderCircle aria-hidden="true" className="h-7 w-7 animate-spin text-[var(--accent)]" />
                <h2 className="mt-4 text-[18px] font-semibold text-[var(--ink-primary)]">{t("digest.runningTitle")}</h2>
                <p className="mt-1.5 max-w-[520px] text-[var(--text-sm)] leading-relaxed text-[var(--ink-secondary)]">{t("digest.runningBody")}</p>
              </section>
            ) : null}

            {digest && !running ? (
              viewMode === "raw" && digest.content ? (
                <article className="rounded-[var(--radius-card)] border border-[var(--border-subtle)] bg-[var(--bg-surface)] px-6 py-6 shadow-[var(--shadow-card)] md:px-8">
                  <DigestMarkdown content={digest.content} onOpenUrl={onOpenUrl} />
                </article>
              ) : (
                <DigestBrief
                  key={digest.date}
                  digest={digest}
                  query={query}
                  isToday={isToday}
                  running={running}
                  starredRepos={starredRepos}
                  starringRepos={starringRepos}
                  onToggleStar={onToggleStar}
                  onOpenUrl={onOpenUrl}
                  onOpenSettings={onOpenSettings}
                  onRegenerate={() => void handleRun()}
                  onBackToToday={() => chooseDate("")}
                />
              )
            ) : null}
          </div>
        </div>
      </div>
    </div>
  )
}
