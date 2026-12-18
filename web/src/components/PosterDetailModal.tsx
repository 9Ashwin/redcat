import { useEffect, useState } from "react"
import {
  Bookmark,
  BookmarkCheck,
  BrainCircuit,
  ExternalLink,
  GitFork,
  Heart,
  Link2,
  LoaderCircle,
  X,
} from "lucide-react"
import { Button, PosterCover, cn, useToast } from "@redcat/ui"
import { fetchAnalysis, fetchReadme, mediaSrc } from "../lib/api"
import { formatCompact } from "../lib/format"
import type { DiscoverCard, GitHubAnalysis, GitHubReadme } from "../lib/types"

interface PosterDetailModalProps {
  card: DiscoverCard | null
  bookmarked: boolean
  onClose: () => void
  onToggleBookmark: (card: DiscoverCard) => void
  onOpenExternal: (card: DiscoverCard) => void
  onOpenAISettings?: () => void
}

export function PosterDetailModal({
  card,
  bookmarked,
  onClose,
  onToggleBookmark,
  onOpenExternal,
  onOpenAISettings,
}: PosterDetailModalProps) {
  if (!card) return null
  return (
    <DetailSheet
      key={card.id}
      card={card}
      bookmarked={bookmarked}
      onClose={onClose}
      onToggleBookmark={onToggleBookmark}
      onOpenExternal={onOpenExternal}
      onOpenAISettings={onOpenAISettings}
    />
  )
}

function formatNumber(value: number): string {
  return value.toLocaleString("zh-CN")
}

/** Turns common README Markdown into readable plain text without executing HTML. */
function softReadme(raw: string): string {
  let text = raw.replace(/\r\n/g, "\n")
  text = text.replace(/```[^\n]*\n?/g, "")
  text = text.replace(/<!--[\s\S]*?-->/g, "")
  text = text.replace(/!\[([^\]]*)\]\([^)]*\)/g, (_, alt: string) => (alt.trim() ? `〔图片：${alt.trim()}〕` : ""))
  text = text.replace(/!\[([^\]]*)\]\[[^\]]*\]/g, (_, alt: string) => (alt.trim() ? `〔图片：${alt.trim()}〕` : ""))
  text = text.replace(/\[([^\]]+)\]\([^)]*\)/g, "$1")
  text = text.replace(/\[([^\]]+)\]\[[^\]]*\]/g, "$1")
  text = text.replace(/^#{1,6}\s+/gm, "")
  text = text.replace(/^\s*[-*+]\s+/gm, "• ")
  text = text.replace(/^\s*>\s?/gm, "")
  text = text.replace(/<\/?[a-zA-Z][^>]*>/g, "")
  text = text.replace(/^\s*\|?(\s*:?-{2,}:?\s*\|)+\s*:?-*:?\s*$/gm, "")
  text = text.replace(/\*\*|__|~~|`/g, "")
  text = text.replace(/^\s*\|(.*)\|\s*$/gm, (_, row: string) => row.split("|").map((cell) => cell.trim()).join("  ·  "))
  text = text.replace(/\|/g, " · ")
  text = text.replace(/[ \t]+\n/g, "\n")
  text = text.replace(/\n{3,}/g, "\n\n")
  return text.trim()
}

function errorText(error: unknown): string {
  if (error instanceof DOMException && error.name === "AbortError") return ""
  if (error instanceof Error) return error.message
  return "请求失败，请稍后重试。"
}

function DetailSheet({
  card,
  bookmarked,
  onClose,
  onToggleBookmark,
  onOpenExternal,
  onOpenAISettings,
}: {
  card: DiscoverCard
  bookmarked: boolean
  onClose: () => void
  onToggleBookmark: (card: DiscoverCard) => void
  onOpenExternal: (card: DiscoverCard) => void
  onOpenAISettings?: () => void
}) {
  const { toast } = useToast()
  const [imageFailed, setImageFailed] = useState(false)
  const [analysis, setAnalysis] = useState<GitHubAnalysis | null>(null)
  const [analysisLoading, setAnalysisLoading] = useState(true)
  const [analysisError, setAnalysisError] = useState<string | null>(null)
  const [analysisNonce, setAnalysisNonce] = useState(0)
  const [readme, setReadme] = useState<GitHubReadme | null>(null)
  const [readmeLoading, setReadmeLoading] = useState(true)
  const [readmeError, setReadmeError] = useState<string | null>(null)
  const [readmeNonce, setReadmeNonce] = useState(0)

  const cover = mediaSrc(card.coverUrl)
  const avatar = mediaSrc(card.ownerAvatar)
  const showImage = Boolean(cover) && card.coverKind !== "poster" && !imageFailed
  const title = card.hookTitle || card.summary || card.description || card.repoName

  useEffect(() => {
    function onKeyDown(event: KeyboardEvent) {
      if (event.key === "Escape") {
        event.preventDefault()
        onClose()
      }
    }
    window.addEventListener("keydown", onKeyDown)
    return () => window.removeEventListener("keydown", onKeyDown)
  }, [onClose])

  useEffect(() => {
    const controller = new AbortController()
    setAnalysisLoading(true)
    setAnalysisError(null)
    fetchAnalysis(card.fullName, card.description ?? "", analysisNonce > 0, controller.signal)
      .then((response) => {
        if (!controller.signal.aborted) setAnalysis(response)
      })
      .catch((error: unknown) => {
        if (controller.signal.aborted) return
        setAnalysisError(errorText(error))
      })
      .finally(() => {
        if (!controller.signal.aborted) setAnalysisLoading(false)
      })
    return () => controller.abort()
  }, [card.fullName, card.description, analysisNonce])

  useEffect(() => {
    const controller = new AbortController()
    setReadmeLoading(true)
    setReadmeError(null)
    fetchReadme(card.fullName, readmeNonce > 0, controller.signal)
      .then((response) => {
        if (!controller.signal.aborted) setReadme(response)
      })
      .catch((error: unknown) => {
        if (controller.signal.aborted) return
        setReadmeError(errorText(error))
      })
      .finally(() => {
        if (!controller.signal.aborted) setReadmeLoading(false)
      })
    return () => controller.abort()
  }, [card.fullName, readmeNonce])

  async function copyLink() {
    try {
      await navigator.clipboard.writeText(card.url)
      toast("已复制仓库链接", { tone: "success" })
    } catch {
      toast("复制失败，请手动选择链接", { tone: "danger" })
    }
  }

  const readmeText = readme ? softReadme(readme.text) : ""
  const hashtags = card.topics.length > 0 ? card.topics.slice(0, 10) : (analysis?.tags ?? [])

  return (
    <div
      role="dialog"
      aria-modal="true"
      aria-label={`${card.fullName} 详情`}
      onClick={(event) => {
        if (event.target === event.currentTarget) onClose()
      }}
      className="fixed inset-0 z-50 flex items-center justify-center bg-[var(--overlay)] p-4 pt-16 pb-8 backdrop-blur-[2px] sm:px-6 sm:pt-20 sm:pb-10"
    >
      <button
        type="button"
        aria-label="关闭详情"
        onClick={onClose}
        autoFocus
        className="rc-transition fixed top-5 left-5 z-10 flex h-10 w-10 items-center justify-center rounded-full bg-[var(--bg-surface)]/90 text-[var(--ink-primary)] shadow-[var(--shadow-card)] ring-1 ring-[var(--border-subtle)] hover:bg-[var(--bg-surface)] sm:top-7 sm:left-7"
      >
        <X aria-hidden="true" className="h-[18px] w-[18px]" />
      </button>

      <div
        onClick={(event) => event.stopPropagation()}
        style={{ height: "min(760px, calc(100dvh - 7.5rem))" }}
        className="flex min-h-0 w-[min(94vw,1060px)] overflow-hidden rounded-[var(--radius-sheet)] border border-[var(--border-subtle)] bg-[var(--bg-surface)] shadow-[var(--shadow-panel)]"
      >
        {/* Left visual stage: ~620px wide against the 440px content column. */}
        <div className="relative hidden min-w-0 flex-1 items-center justify-center overflow-hidden bg-[var(--bg-inset)] md:flex">
          {showImage ? (
            <img
              src={cover}
              alt=""
              onError={() => setImageFailed(true)}
              className="h-full w-full object-contain"
            />
          ) : (
            <div className="h-full w-full">
              <PosterCover
                seed={card.fullName}
                title={title}
                language={card.language}
                category={card.category}
                repoName={card.repoName}
                large
              />
            </div>
          )}
        </div>

        <div className="flex min-h-0 w-full min-w-0 flex-col border-l border-[var(--border-subtle)] bg-[var(--bg-surface)] md:w-[440px] md:shrink-0">
          <header className="flex shrink-0 items-center justify-between gap-3 border-b border-[var(--border-subtle)] px-5 py-3.5">
            <div className="flex min-w-0 items-center gap-2.5">
              {avatar ? (
                <img
                  src={avatar}
                  alt=""
                  onError={(event) => {
                    event.currentTarget.style.display = "none"
                  }}
                  className="h-9 w-9 shrink-0 rounded-full bg-[var(--bg-subtle)] object-cover"
                />
              ) : (
                <span className="flex h-9 w-9 shrink-0 items-center justify-center rounded-full bg-[var(--bg-subtle)] text-[12px] font-semibold text-[var(--ink-muted)]">
                  {(card.owner || "?").slice(0, 1).toUpperCase()}
                </span>
              )}
              <div className="min-w-0">
                <div className="truncate text-[14px] font-medium text-[var(--ink-primary)]">{card.owner}</div>
                <div className="truncate font-mono text-[11px] text-[var(--ink-muted)]">{card.repoName}</div>
              </div>
            </div>
            <Button
              size="sm"
              variant="primary"
              trailingIcon={<ExternalLink aria-hidden="true" className="h-3.5 w-3.5" />}
              onClick={() => onOpenExternal(card)}
              className="h-9 shrink-0 rounded-full px-4 text-[13px] font-semibold"
            >
              打开 GitHub
            </Button>
          </header>

          <div className="rc-scroll min-h-0 flex-1 space-y-4 overflow-y-auto px-5 py-4">
            <h2 className="text-[18px] leading-[1.4] font-semibold tracking-[-0.015em] text-[var(--ink-primary)]">
              {analysis?.hookTitle || title}
            </h2>

            <div className="space-y-2.5 text-[14px] leading-[1.65] text-[var(--ink-secondary)]">
              {analysisLoading && !analysis ? (
                <div className="space-y-2 py-1">
                  <div className="h-3.5 w-5/6 animate-pulse rounded bg-[var(--bg-subtle)]" />
                  <div className="h-3.5 w-3/4 animate-pulse rounded bg-[var(--bg-subtle)]" />
                  <div className="h-3.5 w-2/3 animate-pulse rounded bg-[var(--bg-subtle)]" />
                </div>
              ) : analysis ? (
                <>
                  <p className="text-[var(--ink-primary)]">{analysis.summary}</p>
                  {analysis.intro ? <p>{analysis.intro}</p> : null}
                  {analysis.features && analysis.features.length > 0 ? (
                    <ul className="space-y-1 text-[13.5px]">
                      {analysis.features.map((feature) => (
                        <li key={feature} className="flex gap-2">
                          <span className="mt-[9px] h-1 w-1 shrink-0 rounded-full bg-[var(--ink-muted)]" />
                          <span>{feature}</span>
                        </li>
                      ))}
                    </ul>
                  ) : null}
                  {analysis.engine === "heuristic" ? (
                    <div className="flex items-center justify-between gap-2 rounded-[var(--radius-control)] bg-[var(--bg-subtle)] px-3 py-2 text-[11.5px] leading-relaxed text-[var(--ink-muted)]">
                      <span>
                        {analysis.degraded ? "未调用 AI CLI，当前为规则速读。" : "规则速读。"}
                      </span>
                      {onOpenAISettings ? (
                        <button
                          type="button"
                          onClick={onOpenAISettings}
                          className="shrink-0 text-[var(--link)] underline-offset-2 hover:underline"
                        >
                          配置 AI 工具
                        </button>
                      ) : null}
                    </div>
                  ) : null}
                </>
              ) : card.description ? (
                <p>{card.description}</p>
              ) : (
                <p className="text-[var(--ink-muted)]">这个仓库还没有写简介。</p>
              )}
              {analysisError && !analysis ? (
                <div className="flex items-center justify-between gap-2 rounded-[var(--radius-control)] bg-[var(--bg-subtle)] px-3 py-2 text-[11.5px] text-[var(--ink-muted)]">
                  <span>AI 速读暂不可用：{analysisError}</span>
                  <button
                    type="button"
                    className="shrink-0 text-[var(--link)] hover:underline"
                    onClick={() => setAnalysisNonce((value) => value + 1)}
                  >
                    重试
                  </button>
                </div>
              ) : null}
            </div>

            {hashtags.length > 0 ? (
              <div className="flex flex-wrap gap-x-2 gap-y-1 text-[13.5px] text-[var(--link)]">
                {hashtags.map((topic) => (
                  <span key={topic}>#{topic}</span>
                ))}
              </div>
            ) : null}

            <div className="flex flex-wrap items-center gap-x-2.5 gap-y-1 border-b border-[var(--border-subtle)] pb-3.5 text-[12px] tabular-nums text-[var(--ink-muted)]">
              <span>{analysis?.category || card.category || "其他"}</span>
              {card.language ? <span>· {card.language}</span> : null}
              <span className="inline-flex items-center gap-1">
                <Heart aria-hidden="true" className="h-3.5 w-3.5" strokeWidth={1.75} />
                {formatCompact(card.stars)}
              </span>
              {card.starsPerDay && card.starsPerDay > 0 ? (
                <span className="text-[var(--status-success)]" title="平均每天新增 Star">
                  +{formatCompact(Math.round(card.starsPerDay))}
                </span>
              ) : null}
              <button
                type="button"
                onClick={() => setAnalysisNonce((value) => value + 1)}
                disabled={analysisLoading}
                aria-label="重新生成 AI 速读"
                title="重新生成 AI 速读"
                className="rc-transition ml-auto inline-flex items-center gap-1 text-[11.5px] text-[var(--ink-muted)] hover:text-[var(--ink-primary)] disabled:opacity-50"
              >
                {analysisLoading ? (
                  <LoaderCircle aria-hidden="true" className="h-3 w-3 animate-spin" />
                ) : (
                  <BrainCircuit aria-hidden="true" className="h-3 w-3" />
                )}
                <span>{analysisLoading ? "分析中…" : "刷新速读"}</span>
              </button>
            </div>

            <section className="space-y-2 pb-2">
              <div className="flex items-center justify-between text-[12px] font-medium text-[var(--ink-muted)]">
                <span>README</span>
                {readme ? (
                  <span className="font-normal tabular-nums text-[var(--ink-muted)]">
                    {formatNumber(readme.characters)} 字
                  </span>
                ) : null}
              </div>
              {readmeLoading && !readme ? (
                <div className="py-2 text-[12.5px] text-[var(--ink-muted)]">正在读取 README…</div>
              ) : readmeError && !readme ? (
                <div className="flex items-center justify-between gap-2 py-2 text-[12.5px] text-[var(--ink-muted)]">
                  <span>README 读取失败：{readmeError}</span>
                  <button
                    type="button"
                    onClick={() => setReadmeNonce((value) => value + 1)}
                    className="shrink-0 text-[var(--link)] hover:underline"
                  >
                    重试
                  </button>
                </div>
              ) : readme && readmeText ? (
                <div className="rc-scroll overflow-x-auto">
                  <pre className="font-sans text-[12.5px] leading-[1.72] whitespace-pre-wrap break-words text-[var(--ink-secondary)]">
                    {readmeText}
                    {readme.truncated ? "\n\n…（README 较长，仅显示前 60,000 字）" : ""}
                  </pre>
                </div>
              ) : readme ? (
                <div className="py-2 text-[12.5px] text-[var(--ink-muted)]">该项目没有 README。</div>
              ) : null}
            </section>
          </div>

          <footer className="flex shrink-0 items-center justify-between gap-2 border-t border-[var(--border-subtle)] px-4 py-3">
            <div className="flex items-center gap-1.5">
              <button
                type="button"
                aria-pressed={bookmarked}
                onClick={() => onToggleBookmark(card)}
                className={cn(
                  "rc-transition flex h-8 items-center gap-1.5 rounded-full px-3 text-[12px] font-medium",
                  bookmarked
                    ? "bg-[var(--accent-soft)] text-[var(--accent)]"
                    : "bg-[var(--bg-subtle)] text-[var(--ink-secondary)] hover:bg-[var(--bg-inset)] hover:text-[var(--ink-primary)]",
                )}
              >
                {bookmarked ? (
                  <BookmarkCheck aria-hidden="true" className="h-3.5 w-3.5" />
                ) : (
                  <Bookmark aria-hidden="true" className="h-3.5 w-3.5" />
                )}
                <span>{bookmarked ? "已收藏" : "收藏"}</span>
              </button>
              <button
                type="button"
                onClick={() => void copyLink()}
                className="rc-transition flex h-8 items-center gap-1.5 rounded-full bg-[var(--bg-subtle)] px-3 text-[12px] font-medium text-[var(--ink-secondary)] hover:bg-[var(--bg-inset)] hover:text-[var(--ink-primary)]"
              >
                <Link2 aria-hidden="true" className="h-3.5 w-3.5" />
                <span>复制链接</span>
              </button>
            </div>
            <div className="flex items-center gap-3 text-[12.5px] tabular-nums text-[var(--ink-secondary)]">
              <span className="inline-flex items-center gap-1" title={`${formatNumber(card.stars)} Stars`}>
                <Heart aria-hidden="true" className="h-[17px] w-[17px]" strokeWidth={1.75} />
                {formatCompact(card.stars)}
              </span>
              <span className="inline-flex items-center gap-1" title={`${formatNumber(card.forks)} Forks`}>
                <GitFork aria-hidden="true" className="h-[15px] w-[15px]" strokeWidth={1.75} />
                {formatCompact(card.forks)}
              </span>
              <button
                type="button"
                aria-label="在浏览器打开 GitHub"
                title="在浏览器打开 GitHub"
                onClick={() => onOpenExternal(card)}
                className="rc-transition inline-flex h-7 w-7 items-center justify-center rounded-full text-[var(--ink-secondary)] hover:bg-[var(--bg-subtle)] hover:text-[var(--ink-primary)]"
              >
                <ExternalLink aria-hidden="true" className="h-[17px] w-[17px]" strokeWidth={1.75} />
              </button>
            </div>
          </footer>
        </div>
      </div>
    </div>
  )
}
