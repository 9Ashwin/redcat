import { useEffect, useState } from "react"
import { BrainCircuit, CalendarDays, ExternalLink, Heart, LoaderCircle, Newspaper, RefreshCw, Sparkles } from "lucide-react"
import { Button, cn } from "@redcat/ui"
import { fetchDigest, fetchDigestArchive, runDigest } from "../lib/api"
import { formatDateTime } from "../lib/format"
import type { DailyDigest, DigestArchiveEntry } from "../lib/types"

interface DigestViewProps {
  refreshNonce: number
  onOpenUrl: (url: string) => void
  onOpenSettings: () => void
}

function engineLabel(engine: string): string {
  switch (engine) {
    case "claude":
      return "Claude Code"
    case "codex":
      return "Codex CLI"
    case "opencode":
      return "OpenCode"
    case "api":
      return "自定义 API"
    default:
      return "规则整理"
  }
}

function formatNumber(value: number): string {
  return value.toLocaleString("zh-CN")
}

export function DigestView({ refreshNonce, onOpenUrl, onOpenSettings }: DigestViewProps) {
  const [selectedDate, setSelectedDate] = useState("")
  const [date, setDate] = useState("")
  const [digest, setDigest] = useState<DailyDigest | null>(null)
  const [exists, setExists] = useState(false)
  const [loading, setLoading] = useState(true)
  const [running, setRunning] = useState(false)
  const [error, setError] = useState<string | null>(null)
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
        setError(err instanceof Error ? err.message : "读取 AI 日报失败")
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
      setError(err instanceof Error ? err.message : "生成 AI 日报失败，请稍后重试")
    } finally {
      setRunning(false)
    }
  }

  const isToday = !selectedDate
  const archiveDates = archive.filter((item) => item.date !== date)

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
                <h1 className="text-[26px] leading-tight font-semibold tracking-[-0.025em] text-[var(--ink-primary)]">AI 日报</h1>
                <span className="rounded-full bg-[var(--bg-subtle)] px-2 py-0.5 text-[10.5px] font-medium text-[var(--ink-muted)]">插件 · v0.1.0</span>
              </div>
              <p className="mt-1 text-[var(--text-sm)] text-[var(--ink-secondary)]">
                每天一份 GitHub 开源项目速览，由你配置的 AI 分析工具编辑整理。
              </p>
            </div>
          </div>
          <div className="flex flex-wrap items-center gap-2">
            <label className="inline-flex h-9 items-center gap-1.5 rounded-full bg-[var(--bg-subtle)] px-3 text-[var(--text-xs)] text-[var(--ink-secondary)]">
              <CalendarDays aria-hidden="true" className="h-3.5 w-3.5" />
              <select
                aria-label="选择日报日期"
                value={selectedDate}
                onChange={(event) => setSelectedDate(event.target.value)}
                className="cursor-pointer bg-transparent outline-none"
              >
                <option value="">今天{date ? ` · ${date}` : ""}</option>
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
              刷新
            </Button>
          </div>
        </header>

        {error ? (
          <div role="alert" className="mt-5 flex flex-wrap items-center justify-between gap-3 rounded-[var(--radius-card)] border border-[var(--border-subtle)] bg-[var(--bg-surface)] px-4 py-3 text-[var(--text-sm)] text-[var(--status-danger)]">
            <span>{error}</span>
            <Button size="sm" variant="secondary" onClick={() => setReloadKey((value) => value + 1)}>
              重试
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
              {isToday ? "今天还没有 AI 日报" : `${selectedDate} 没有日报存档`}
            </h2>
            <p className="mt-2 max-w-[480px] text-[var(--text-sm)] leading-relaxed text-[var(--ink-secondary)]">
              生成时 redcat 会从过去 24 小时的 GitHub 新仓库里挑出候选，再交给首选模型洞察编辑成 4–8 条重点。没有可用模型时会退回规则榜单。
            </p>
            <div className="mt-5 flex flex-wrap items-center justify-center gap-2">
              <Button
                variant="primary"
                leadingIcon={<Sparkles aria-hidden="true" className="h-4 w-4" />}
                disabled={!isToday || loading}
                onClick={() => void handleRun()}
                className="rounded-full px-5"
              >
                {isToday ? "生成今日 AI 日报" : "请回到今天生成"}
              </Button>
              <Button variant="ghost" onClick={onOpenSettings} className="rounded-full">
                配置模型提供商
              </Button>
            </div>
            <p className="mt-3 text-[11px] text-[var(--ink-muted)]">生成一次通常需要 10–60 秒，可随时离开页面；完成后写入本机日报存档。</p>
          </section>
        ) : null}

        {running ? (
          <section className="mt-6 flex flex-col items-center justify-center rounded-[var(--radius-card)] border border-[var(--border-subtle)] bg-[var(--bg-surface)] px-6 py-16 text-center">
            <LoaderCircle aria-hidden="true" className="h-7 w-7 animate-spin text-[var(--accent)]" />
            <h2 className="mt-4 text-[18px] font-semibold text-[var(--ink-primary)]">正在生成 AI 日报…</h2>
            <p className="mt-1.5 text-[var(--text-sm)] text-[var(--ink-secondary)]">正在读取今日候选项目，并请首选模型挑选重点。</p>
          </section>
        ) : null}

        {digest && !running ? (
          <div className="mt-6 space-y-4">
            <article className="overflow-hidden rounded-[var(--radius-card)] border border-[var(--border-subtle)] bg-[var(--bg-surface)] shadow-[var(--shadow-card)]">
              <div className="border-b border-[var(--border-subtle)] px-6 py-6 md:px-8 md:py-7">
                <div className="flex flex-wrap items-center gap-2 text-[11.5px] text-[var(--ink-muted)]">
                  <span className="rounded-full bg-[var(--accent-soft)] px-2.5 py-0.5 font-medium text-[var(--accent)]">
                    {engineLabel(digest.engine)}
                  </span>
                  <span className="rc-tabular">{digest.date}</span>
                  <span>·</span>
                  <span>生成于 {formatDateTime(digest.generatedAt)}</span>
                  {digest.cached ? <span>· 已存档</span> : null}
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
                    <span>AI 模型暂不可用，这份日报由规则榜单生成；配置可用模型后可重新生成。</span>
                    <button type="button" onClick={onOpenSettings} className="shrink-0 text-[var(--link)] hover:underline">
                      配置模型提供商
                    </button>
                  </div>
                ) : null}
              </div>
              <div className="px-6 py-5 md:px-8 md:py-6">
                <div className="mb-3 flex items-center justify-between text-[12px] text-[var(--ink-muted)]">
                  <span className="inline-flex items-center gap-1.5 font-medium text-[var(--ink-secondary)]">
                    <BrainCircuit aria-hidden="true" className="h-3.5 w-3.5" />
                    今日精选
                  </span>
                  <span className="rc-tabular">{digest.highlights.length} 个项目</span>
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
                          {item.language || item.category || "开源"}
                        </span>
                      </div>
                      <h3 className="mt-1.5 text-[16px] leading-[1.45] font-semibold tracking-[-0.01em] text-[var(--ink-primary)]">
                        {item.hookTitle || item.repo}
                      </h3>
                      <p className="mt-1.5 line-clamp-3 text-[13px] leading-[1.65] text-[var(--ink-secondary)]">{item.summary}</p>
                      {item.reason ? <p className="mt-2 text-[12px] leading-relaxed text-[var(--ink-muted)]">{item.reason}</p> : null}
                      <div className="mt-auto flex items-center justify-between gap-2 pt-4">
                        <span className="rc-tabular inline-flex min-w-0 items-center gap-1.5 text-[11.5px] text-[var(--ink-muted)]">
                          <Heart aria-hidden="true" className="h-3.5 w-3.5 shrink-0" strokeWidth={1.75} />
                          {formatNumber(item.stars)}
                          <span className="truncate font-mono">· {item.repo}</span>
                        </span>
                        <button
                          type="button"
                          onClick={() => onOpenUrl(item.url)}
                          aria-label={`在 GitHub 打开 ${item.repo}`}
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
                    由本机 {engineLabel(digest.engine)} 生成 · 结果为 AI 整理，请以仓库实际 README 为准。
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
                      重新生成日报
                    </Button>
                  ) : (
                    <Button size="sm" variant="ghost" onClick={() => setSelectedDate("")}>
                      回到今日
                    </Button>
                  )}
                </footer>
              </div>
            </article>

            {archive.length > 0 ? (
              <section className="pt-2">
                <h3 className="mb-2 text-[12px] font-medium tracking-wide text-[var(--ink-muted)]">历史日报</h3>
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
                      <span className="text-[var(--ink-muted)]">{item.highlightCount} 项</span>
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
