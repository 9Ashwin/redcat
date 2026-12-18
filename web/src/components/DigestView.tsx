import { useEffect, useState } from "react"
import { BrainCircuit, CalendarDays, ExternalLink, Heart, LoaderCircle, Newspaper, RefreshCw, Sparkles } from "lucide-react"
import { Button, cn } from "@redcat/ui"
import { fetchDigest, fetchDigestArchive, runDigest } from "../lib/api"
import { categoryLabel, digestReasonLabel } from "../lib/display"
import { formatError } from "../lib/errors"
import { formatDateTime, formatNumber } from "../lib/format"
import type { DailyDigest, DigestArchiveEntry } from "../lib/types"
import { useI18n, type MessageKey, type TFunction } from "../i18n"

interface DigestViewProps {
  refreshNonce: number
  onOpenUrl: (url: string) => void
  onOpenSettings: () => void
}

function engineLabel(engine: string, t: TFunction): string {
  switch (engine) {
    case "claude":
      return "Claude Code"
    case "codex":
      return "Codex CLI"
    case "opencode":
      return "OpenCode"
    case "agy":
      return "Antigravity (agy)"
    case "api":
      return t("digest.engineApi")
    default:
      return t("digest.engineHeuristic")
  }
}

export function DigestView({ refreshNonce, onOpenUrl, onOpenSettings }: DigestViewProps) {
  const { locale, t } = useI18n()
  const [selectedDate, setSelectedDate] = useState("")
  const [date, setDate] = useState("")
  const [digest, setDigest] = useState<DailyDigest | null>(null)
  const [exists, setExists] = useState(false)
  const [loading, setLoading] = useState(true)
  const [running, setRunning] = useState(false)
  const [error, setError] = useState<{ value: unknown; fallback: MessageKey } | null>(null)
  const [archive, setArchive] = useState<DigestArchiveEntry[]>([])
  const [reloadKey, setReloadKey] = useState(0)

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
    return () => controller.abort()
  }, [selectedDate, refreshNonce, reloadKey])

  async function handleRun() {
    if (running) return
    setRunning(true)
    setError(null)
    try {
      const result = await runDigest(true, "")
      setSelectedDate("")
      setDate(result.date)
      setDigest(result)
      setExists(true)
      setReloadKey((value) => value + 1)
    } catch (err) {
      setError({ value: err, fallback: "digest.runFailed" })
    } finally {
      setRunning(false)
    }
  }

  const isToday = !selectedDate
  const archiveDates = archive.filter((item) => item.date !== date)
  const errorMessage = error ? formatError(error.value, t, error.fallback) : null

  return (
    <div className="rc-scroll h-full overflow-y-auto">
      <div className="mx-auto w-full max-w-[920px] px-5 pt-5 pb-12 md:px-8">
        <header className="flex flex-wrap items-start justify-between gap-4">
          <div className="flex items-start gap-3">
            <span className="flex h-11 w-11 shrink-0 items-center justify-center rounded-[14px] bg-[var(--accent-soft)] text-[var(--accent)]">
              <Newspaper aria-hidden="true" className="h-[21px] w-[21px]" strokeWidth={1.75} />
            </span>
            <div>
              <div className="flex items-center gap-2">
                <h1 className="text-[26px] leading-tight font-semibold tracking-[-0.025em] text-[var(--ink-primary)]">{t("digest.title")}</h1>
                <span className="rounded-full bg-[var(--bg-subtle)] px-2 py-0.5 text-[10.5px] font-medium text-[var(--ink-muted)]">
                  {t("digest.versionBadge")}
                </span>
              </div>
              <p className="mt-1 text-[var(--text-sm)] text-[var(--ink-secondary)]">
                {t("digest.subtitle")}
              </p>
            </div>
          </div>
          <div className="flex flex-wrap items-center gap-2">
            <label className="inline-flex h-9 items-center gap-1.5 rounded-full bg-[var(--bg-subtle)] px-3 text-[var(--text-xs)] text-[var(--ink-secondary)]">
              <CalendarDays aria-hidden="true" className="h-3.5 w-3.5" />
              <select
                aria-label={t("digest.chooseDateAria")}
                value={selectedDate}
                onChange={(event) => setSelectedDate(event.target.value)}
                className="cursor-pointer bg-transparent outline-none"
              >
                <option value="">{t("digest.today")}{date ? ` · ${date}` : ""}</option>
                {archiveDates.map((item) => (
                  <option key={item.date} value={item.date}>
                    {item.date}
                  </option>
                ))}
              </select>
            </label>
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
          </div>
        </header>

        {errorMessage ? (
          <div role="alert" className="mt-5 flex flex-wrap items-center justify-between gap-3 rounded-[var(--radius-card)] border border-[var(--border-subtle)] bg-[var(--bg-surface)] px-4 py-3 text-[var(--text-sm)] text-[var(--status-danger)]">
            <span>{errorMessage}</span>
            <Button size="sm" variant="secondary" onClick={() => setReloadKey((value) => value + 1)}>
              {t("common.retry")}
            </Button>
          </div>
        ) : null}

        {loading && !digest ? (
          <div className="mt-6 space-y-4">
            <div className="h-56 animate-pulse rounded-[var(--radius-card)] bg-[var(--bg-surface)]" />
            <div className="grid gap-3 sm:grid-cols-2">
              <div className="h-36 animate-pulse rounded-[var(--radius-card)] bg-[var(--bg-surface)]" />
              <div className="h-36 animate-pulse rounded-[var(--radius-card)] bg-[var(--bg-surface)]" />
            </div>
          </div>
        ) : null}

        {!loading && !exists && !running ? (
          <section className="mt-6 flex flex-col items-center justify-center rounded-[var(--radius-card)] border border-dashed border-[var(--border-strong)] bg-[var(--bg-surface)] px-6 py-16 text-center">
            <span className="flex h-14 w-14 items-center justify-center rounded-2xl bg-[var(--accent-soft)] text-[var(--accent)]">
              <Sparkles aria-hidden="true" className="h-6 w-6" strokeWidth={1.6} />
            </span>
            <h2 className="mt-4 text-[20px] font-semibold tracking-[-0.02em] text-[var(--ink-primary)]">
              {isToday ? t("digest.emptyTodayTitle") : t("digest.emptyArchiveTitle", { date: selectedDate })}
            </h2>
            <p className="mt-2 max-w-[480px] text-[var(--text-sm)] leading-relaxed text-[var(--ink-secondary)]">
              {t("digest.emptyBody")}
            </p>
            <div className="mt-5 flex flex-wrap items-center justify-center gap-2">
              <Button
                variant="primary"
                leadingIcon={<Sparkles aria-hidden="true" className="h-4 w-4" />}
                disabled={!isToday || loading}
                onClick={() => void handleRun()}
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
          <section className="mt-6 flex flex-col items-center justify-center rounded-[var(--radius-card)] border border-[var(--border-subtle)] bg-[var(--bg-surface)] px-6 py-16 text-center">
            <LoaderCircle aria-hidden="true" className="h-7 w-7 animate-spin text-[var(--accent)]" />
            <h2 className="mt-4 text-[18px] font-semibold text-[var(--ink-primary)]">{t("digest.runningTitle")}</h2>
            <p className="mt-1.5 text-[var(--text-sm)] text-[var(--ink-secondary)]">{t("digest.runningBody")}</p>
          </section>
        ) : null}

        {digest && !running ? (
          <div className="mt-6 space-y-4">
            <article className="overflow-hidden rounded-[var(--radius-card)] border border-[var(--border-subtle)] bg-[var(--bg-surface)] shadow-[var(--shadow-card)]">
              <div className="border-b border-[var(--border-subtle)] px-6 py-6 md:px-8 md:py-7">
                <div className="flex flex-wrap items-center gap-2 text-[11.5px] text-[var(--ink-muted)]">
                  <span className="rounded-full bg-[var(--accent-soft)] px-2.5 py-0.5 font-medium text-[var(--accent)]">
                    {engineLabel(digest.engine, t)}
                  </span>
                  <span className="rc-tabular">{digest.date}</span>
                  <span>·</span>
                  <span>{t("digest.generatedAt", { time: formatDateTime(digest.generatedAt, locale) })}</span>
                  {digest.cached ? <span>{t("digest.archived")}</span> : null}
                </div>
                <h2 className="mt-3 text-[26px] leading-[1.3] font-semibold tracking-[-0.025em] text-[var(--ink-primary)] md:text-[30px]">
                  {digest.title}
                </h2>
                <p className="mt-3 text-[15px] leading-[1.75] text-[var(--ink-secondary)]">{digest.summary}</p>
                {digest.intro ? <p className="mt-2 text-[13.5px] leading-[1.75] text-[var(--ink-muted)]">{digest.intro}</p> : null}
                {digest.tags && digest.tags.length > 0 ? (
                  <div className="mt-4 flex flex-wrap gap-x-2 gap-y-1 text-[13px] text-[var(--link)]">
                    {digest.tags.map((tag) => (
                      <span key={tag}>#{tag}</span>
                    ))}
                  </div>
                ) : null}
                {digest.engine === "heuristic" ? (
                  <div className="mt-4 flex flex-wrap items-center justify-between gap-2 rounded-[var(--radius-control)] bg-[var(--bg-subtle)] px-3.5 py-2.5 text-[12px] text-[var(--ink-muted)]">
                    <span>{t("digest.heuristicNote")}</span>
                    <button type="button" onClick={onOpenSettings} className="shrink-0 text-[var(--link)] hover:underline">
                      {t("digest.configure")}
                    </button>
                  </div>
                ) : null}
              </div>
              <div className="px-6 py-5 md:px-8 md:py-6">
                <div className="mb-3 flex items-center justify-between text-[12px] text-[var(--ink-muted)]">
                  <span className="inline-flex items-center gap-1.5 font-medium text-[var(--ink-secondary)]">
                    <BrainCircuit aria-hidden="true" className="h-3.5 w-3.5" />
                    {t("digest.highlightsTitle")}
                  </span>
                  <span className="rc-tabular">{t("digest.highlightsCount", { count: digest.highlights.length })}</span>
                </div>
                <div className="grid gap-3 sm:grid-cols-2">
                  {digest.highlights.map((item, index) => (
                    <article
                      key={item.repo}
                      className="group flex min-w-0 flex-col rounded-[var(--radius-control)] border border-[var(--border-subtle)] bg-[var(--bg-surface)] p-4 transition-colors hover:border-[var(--border-strong)]"
                    >
                      <div className="flex items-start justify-between gap-3">
                        <span className="rc-tabular font-mono text-[11px] text-[var(--accent)]">{String(index + 1).padStart(2, "0")}</span>
                        <span className="flex shrink-0 items-center gap-1 text-[11px] text-[var(--ink-muted)]">
                          {item.language || (item.category ? categoryLabel(item.category, t) : t("digest.itemFallback"))}
                        </span>
                      </div>
                      <h3 className="mt-1.5 text-[16px] leading-[1.45] font-semibold tracking-[-0.01em] text-[var(--ink-primary)]">
                        {item.hookTitle || item.repo}
                      </h3>
                      <p className="mt-1.5 line-clamp-3 text-[13px] leading-[1.65] text-[var(--ink-secondary)]">{item.summary}</p>
                      {item.reason ? (
                        <p className="mt-2 text-[12px] leading-relaxed text-[var(--ink-muted)]">
                          {digestReasonLabel(item.reason, t)}
                        </p>
                      ) : null}
                      <div className="mt-auto flex items-center justify-between gap-2 pt-4">
                        <span className="rc-tabular inline-flex min-w-0 items-center gap-1.5 text-[11.5px] text-[var(--ink-muted)]">
                          <Heart aria-hidden="true" className="h-3.5 w-3.5 shrink-0" strokeWidth={1.75} />
                          {formatNumber(item.stars, locale)}
                          <span className="truncate font-mono">· {item.repo}</span>
                        </span>
                        <button
                          type="button"
                          onClick={() => onOpenUrl(item.url)}
                          aria-label={t("digest.openOnGitHubAria", { repo: item.repo })}
                          className="rc-transition inline-flex h-7 w-7 shrink-0 items-center justify-center rounded-full text-[var(--ink-secondary)] hover:bg-[var(--bg-subtle)] hover:text-[var(--ink-primary)]"
                        >
                          <ExternalLink aria-hidden="true" className="h-3.5 w-3.5" strokeWidth={1.75} />
                        </button>
                      </div>
                    </article>
                  ))}
                </div>
                <footer className="mt-5 flex flex-wrap items-center justify-between gap-3 border-t border-[var(--border-subtle)] pt-4">
                  <p className="text-[11px] leading-relaxed text-[var(--ink-muted)]">
                    {t("digest.footer", { engine: engineLabel(digest.engine, t) })}
                  </p>
                  {isToday ? (
                    <Button
                      size="sm"
                      variant="secondary"
                      leadingIcon={<RefreshCw aria-hidden="true" className="h-3.5 w-3.5" />}
                      disabled={running}
                      onClick={() => void handleRun()}
                      className="rounded-full"
                    >
                      {t("digest.regenerate")}
                    </Button>
                  ) : (
                    <Button size="sm" variant="ghost" onClick={() => setSelectedDate("")}>
                      {t("digest.backToToday")}
                    </Button>
                  )}
                </footer>
              </div>
            </article>

            {archive.length > 0 ? (
              <section className="pt-2">
                <h3 className="mb-2 text-[12px] font-medium tracking-wide text-[var(--ink-muted)]">{t("digest.archiveTitle")}</h3>
                <div className="flex flex-wrap gap-2">
                  {archive.map((item) => (
                    <button
                      key={item.date}
                      type="button"
                      onClick={() => setSelectedDate(item.date)}
                      className={cn(
                        "rc-transition rc-tabular flex items-center gap-2 rounded-full border px-3 py-1.5 text-[12px]",
                        selectedDate === item.date
                          ? "border-[var(--accent)] bg-[var(--accent-soft)] text-[var(--accent)]"
                          : "border-[var(--border-subtle)] bg-[var(--bg-surface)] text-[var(--ink-secondary)] hover:border-[var(--border-strong)]",
                      )}
                    >
                      <span>{item.date}</span>
                      <span className="text-[var(--ink-muted)]">{t("digest.archiveCount", { count: item.highlightCount })}</span>
                    </button>
                  ))}
                </div>
              </section>
            ) : null}
          </div>
        ) : null}
      </div>
    </div>
  )
}
