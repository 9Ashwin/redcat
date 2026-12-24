import { useEffect, useRef, useState } from "react"
import {
  Bookmark,
  BookmarkCheck,
  BrainCircuit,
  ExternalLink,
  GitFork,
  Heart,
  Languages,
  Link2,
  LoaderCircle,
  Pin,
  StickyNote,
  X,
} from "lucide-react"
import { Button, PosterCover, cn, useToast } from "@redcat/ui"
import { fetchReadme, mediaSrc, streamAnalysis, translateText } from "../lib/api"
import { categoryLabel } from "../lib/display"
import { formatCompact, formatNumber } from "../lib/format"
import { formatError } from "../lib/errors"
import type { DiscoverCard, GitHubAnalysis, GitHubReadme } from "../lib/types"
import { useI18n, type TFunction } from "../i18n"

interface PosterDetailModalProps {
  card: DiscoverCard | null
  bookmarked: boolean
  starred?: boolean
  starring?: boolean
  pinned?: boolean
  note?: string
  onClose: () => void
  onToggleBookmark: (card: DiscoverCard) => void
  onToggleStar?: (card: DiscoverCard) => void
  onTogglePin?: (card: DiscoverCard) => void
  onSaveNote?: (card: DiscoverCard, note: string) => void
  onOpenExternal: (card: DiscoverCard) => void
  onOpenAISettings?: () => void
  translationProvider?: string
  translationTargetLanguage?: string
}

export function PosterDetailModal({
  card,
  bookmarked,
  starred = false,
  starring = false,
  pinned = false,
  note = "",
  onClose,
  onToggleBookmark,
  onToggleStar,
  onTogglePin,
  onSaveNote,
  onOpenExternal,
  onOpenAISettings,
  translationProvider = "bing",
  translationTargetLanguage = "zh-CN",
}: PosterDetailModalProps) {
  if (!card) return null
  return (
    <DetailSheet
      key={card.id}
      card={card}
      bookmarked={bookmarked}
      starred={starred}
      starring={starring}
      pinned={pinned}
      note={note}
      onClose={onClose}
      onToggleBookmark={onToggleBookmark}
      onToggleStar={onToggleStar}
      onTogglePin={onTogglePin}
      onSaveNote={onSaveNote}
      onOpenExternal={onOpenExternal}
      onOpenAISettings={onOpenAISettings}
      translationProvider={translationProvider}
      translationTargetLanguage={translationTargetLanguage}
    />
  )
}

/** Turns common README Markdown into readable plain text without executing HTML. */
function softReadme(raw: string, t: TFunction): string {
  let text = raw.replace(/\r\n/g, "\n")
  text = text.replace(/```[^\n]*\n?/g, "")
  text = text.replace(/<!--[\s\S]*?-->/g, "")
  text = text.replace(/!\[([^\]]*)\]\([^)]*\)/g, (_, alt: string) =>
    alt.trim() ? t("detail.imageAlt", { alt: alt.trim() }) : "",
  )
  text = text.replace(/!\[([^\]]*)\]\[[^\]]*\]/g, (_, alt: string) =>
    alt.trim() ? t("detail.imageAlt", { alt: alt.trim() }) : "",
  )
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

function DetailSheet({
  card,
  bookmarked,
  starred = false,
  starring = false,
  pinned = false,
  note,
  onClose,
  onToggleBookmark,
  onToggleStar,
  onTogglePin,
  onSaveNote,
  onOpenExternal,
  onOpenAISettings,
  translationProvider,
  translationTargetLanguage,
}: {
  card: DiscoverCard
  bookmarked: boolean
  starred?: boolean
  starring?: boolean
  pinned?: boolean
  note: string
  onClose: () => void
  onToggleBookmark: (card: DiscoverCard) => void
  onToggleStar?: (card: DiscoverCard) => void
  onTogglePin?: (card: DiscoverCard) => void
  onSaveNote?: (card: DiscoverCard, note: string) => void
  onOpenExternal: (card: DiscoverCard) => void
  onOpenAISettings?: () => void
  translationProvider: string
  translationTargetLanguage: string
}) {
  const { toast } = useToast()
  const { locale, t } = useI18n()
  const [imageFailed, setImageFailed] = useState(false)
  const [noteDraft, setNoteDraft] = useState(note)
  const [analysis, setAnalysis] = useState<GitHubAnalysis | null>(null)
  const [streamingAnalysis, setStreamingAnalysis] = useState<GitHubAnalysis | null>(null)
  const [analysisLoading, setAnalysisLoading] = useState(true)
  const [analysisError, setAnalysisError] = useState<unknown>(null)
  const [analysisNonce, setAnalysisNonce] = useState(0)
  const [readme, setReadme] = useState<GitHubReadme | null>(null)
  const [readmeLoading, setReadmeLoading] = useState(true)
  const [readmeError, setReadmeError] = useState<unknown>(null)
  const [readmeNonce, setReadmeNonce] = useState(0)
  const [readmeTranslation, setReadmeTranslation] = useState<{ text: string; provider: string } | null>(null)
  const [readmeTranslationLoading, setReadmeTranslationLoading] = useState(false)
  const [readmeTranslationError, setReadmeTranslationError] = useState<unknown>(null)
  const [showOriginalReadme, setShowOriginalReadme] = useState(false)
  const readmeTranslationController = useRef<AbortController | null>(null)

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
    setStreamingAnalysis(null)
    streamAnalysis(
      card.fullName,
      card.description ?? "",
      analysisNonce > 0,
      {
        onPartial: (partial) => {
          if (!controller.signal.aborted) setStreamingAnalysis(partial)
        },
        onDone: (response) => {
          if (!controller.signal.aborted) {
            setAnalysis(response)
            setStreamingAnalysis(null)
          }
        },
      },
      controller.signal,
    )
      .catch((error: unknown) => {
        if (controller.signal.aborted) return
        setAnalysisError(error)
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
        setReadmeError(error)
      })
      .finally(() => {
        if (!controller.signal.aborted) setReadmeLoading(false)
      })
    return () => controller.abort()
  }, [card.fullName, readmeNonce])

  useEffect(() => {
    readmeTranslationController.current?.abort()
    readmeTranslationController.current = null
    setReadmeTranslation(null)
    setReadmeTranslationError(null)
    setReadmeTranslationLoading(false)
    setShowOriginalReadme(false)
  }, [card.fullName, readme?.text, translationProvider, translationTargetLanguage])

  useEffect(
    () => () => {
      readmeTranslationController.current?.abort()
    },
    [],
  )

  async function copyLink() {
    try {
      await navigator.clipboard.writeText(card.url)
      toast(t("detail.copySuccess"), { tone: "success" })
    } catch {
      toast(t("detail.copyFailed"), { tone: "danger" })
    }
  }

  async function translateReadme() {
    if (!readme || !readmeText || readmeTranslationLoading) return
    readmeTranslationController.current?.abort()
    const controller = new AbortController()
    readmeTranslationController.current = controller
    setReadmeTranslationLoading(true)
    setReadmeTranslationError(null)
    try {
      const result = await translateText(
        {
          text: readme.text,
          targetLanguage: translationTargetLanguage,
          provider: translationProvider,
        },
        controller.signal,
      )
      if (controller.signal.aborted) return
      setReadmeTranslation({ text: result.text, provider: result.provider })
      setShowOriginalReadme(false)
    } catch (error) {
      if (controller.signal.aborted) return
      setReadmeTranslation(null)
      setReadmeTranslationError(error)
    } finally {
      if (!controller.signal.aborted) setReadmeTranslationLoading(false)
    }
  }

  const activeAnalysis = streamingAnalysis ?? analysis
  const isStreaming = Boolean(streamingAnalysis) && analysisLoading
  const analysisErrorMessage = analysisError == null ? null : formatError(analysisError, t)
  const readmeErrorMessage = readmeError == null ? null : formatError(readmeError, t)
  const readmeText = readme ? softReadme(readme.text, t) : ""
  const translatedReadmeText = readmeTranslation ? softReadme(readmeTranslation.text, t) : ""
  const displayedReadmeText =
    readmeTranslation && !showOriginalReadme ? translatedReadmeText || readmeTranslation.text : readmeText
  const readmeTranslationErrorMessage =
    readmeTranslationError == null
      ? null
      : formatError(readmeTranslationError, t, "errors.codes.translationFailed")
  const hashtags = card.topics.length > 0 ? card.topics.slice(0, 10) : (activeAnalysis?.tags ?? [])
  const categoryText = activeAnalysis?.category || card.category
  const displayCategory = categoryText ? categoryLabel(categoryText, t) : t("detail.otherCategory")

  return (
    <div
      role="dialog"
      aria-modal="true"
      aria-label={t("detail.dialogAria", { repo: card.fullName })}
      onClick={(event) => {
        if (event.target === event.currentTarget) onClose()
      }}
      className="fixed inset-0 z-50 flex items-center justify-center bg-[var(--overlay)] p-4 pt-16 pb-8 backdrop-blur-[2px] sm:px-6 sm:pt-20 sm:pb-10"
    >
      <button
        type="button"
        aria-label={t("detail.closeAria")}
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
                category={displayCategory}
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
              {t("detail.openGitHub")}
            </Button>
          </header>

          <div className="rc-scroll min-h-0 flex-1 space-y-4 overflow-y-auto px-5 py-4">
            <h2 className="text-[18px] leading-[1.4] font-semibold tracking-[-0.015em] text-[var(--ink-primary)]">
              {activeAnalysis?.hookTitle || title}
            </h2>

            <div className="space-y-2.5 text-[14px] leading-[1.65] text-[var(--ink-secondary)]">
              {analysisLoading && !activeAnalysis ? (
                <div className="space-y-2 py-1">
                  <div className="h-3.5 w-5/6 animate-pulse rounded bg-[var(--bg-subtle)]" />
                  <div className="h-3.5 w-3/4 animate-pulse rounded bg-[var(--bg-subtle)]" />
                  <div className="h-3.5 w-2/3 animate-pulse rounded bg-[var(--bg-subtle)]" />
                </div>
              ) : activeAnalysis ? (
                <>
                  {activeAnalysis.summary ? <p className="text-[var(--ink-primary)]">{activeAnalysis.summary}</p> : null}
                  {activeAnalysis.intro ? <p>{activeAnalysis.intro}</p> : null}
                  {activeAnalysis.features && activeAnalysis.features.length > 0 ? (
                    <ul className="space-y-1 text-[13.5px]">
                      {activeAnalysis.features.map((feature, index) => (
                        <li key={`${index}-${feature}`} className="flex gap-2">
                          <span className="mt-[9px] h-1 w-1 shrink-0 rounded-full bg-[var(--ink-muted)]" />
                          <span>{feature}</span>
                        </li>
                      ))}
                    </ul>
                  ) : null}
                  {isStreaming ? (
                    <div className="flex items-center gap-1.5 text-[11.5px] text-[var(--ink-muted)]">
                      <LoaderCircle aria-hidden="true" className="h-3 w-3 animate-spin text-[var(--accent)]" />
                      <span>{t("detail.analyzing")}</span>
                    </div>
                  ) : null}
                  {!isStreaming && activeAnalysis.engine === "heuristic" ? (
                    <div className="flex items-center justify-between gap-2 rounded-[var(--radius-control)] bg-[var(--bg-subtle)] px-3 py-2 text-[11.5px] leading-relaxed text-[var(--ink-muted)]">
                      <span>
                        {activeAnalysis.degradedReason
                          ? t("detail.heuristicFailed", { reason: activeAnalysis.degradedReason })
                          : activeAnalysis.degraded
                            ? t("detail.heuristicDegraded")
                            : t("detail.heuristic")}
                      </span>
                      {onOpenAISettings ? (
                        <button
                          type="button"
                          onClick={onOpenAISettings}
                          className="shrink-0 text-[var(--link)] underline-offset-2 hover:underline"
                        >
                          {t("detail.configureAI")}
                        </button>
                      ) : null}
                    </div>
                  ) : null}
                </>
              ) : card.description ? (
                <p>{card.description}</p>
              ) : (
                <p className="text-[var(--ink-muted)]">{t("detail.noDescription")}</p>
              )}
              {analysisErrorMessage && !analysis ? (
                <div className="flex items-center justify-between gap-2 rounded-[var(--radius-control)] bg-[var(--bg-subtle)] px-3 py-2 text-[11.5px] text-[var(--ink-muted)]">
                  <span>{t("detail.analysisUnavailable", { error: analysisErrorMessage })}</span>
                  <button
                    type="button"
                    className="shrink-0 text-[var(--link)] hover:underline"
                    onClick={() => setAnalysisNonce((value) => value + 1)}
                  >
                    {t("common.retry")}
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
              <span>{displayCategory}</span>
              {card.language ? <span>· {card.language}</span> : null}
              <span className="inline-flex items-center gap-1">
                <Heart aria-hidden="true" className="h-3.5 w-3.5" strokeWidth={1.75} />
                {formatCompact(card.stars, locale)}
              </span>
              {card.starsPerDay && card.starsPerDay > 0 ? (
                <span className="text-[var(--status-success)]" title={t("detail.avgStarsTitle")}>
                  +{formatCompact(Math.round(card.starsPerDay), locale)}
                </span>
              ) : null}
              <button
                type="button"
                onClick={() => setAnalysisNonce((value) => value + 1)}
                disabled={analysisLoading}
                aria-label={t("detail.regenerateAria")}
                title={t("detail.regenerateAria")}
                className="rc-transition ml-auto inline-flex items-center gap-1 text-[11.5px] text-[var(--ink-muted)] hover:text-[var(--ink-primary)] disabled:opacity-50"
              >
                {analysisLoading ? (
                  <LoaderCircle aria-hidden="true" className="h-3 w-3 animate-spin" />
                ) : (
                  <BrainCircuit aria-hidden="true" className="h-3 w-3" />
                )}
                <span>{analysisLoading ? t("detail.analyzing") : t("detail.refreshSummary")}</span>
              </button>
            </div>

            <section className="space-y-1.5 border-b border-[var(--border-subtle)] pb-3.5">
              <div className="flex items-center justify-between text-[12px] font-medium text-[var(--ink-muted)]">
                <span className="inline-flex items-center gap-1.5">
                  <StickyNote aria-hidden="true" className="h-3.5 w-3.5 text-[var(--accent)]" />
                  <span>{t("notes.detailLabel")}</span>
                </span>
                {noteDraft.trim() !== note.trim() ? (
                  <button
                    type="button"
                    onClick={() => onSaveNote?.(card, noteDraft)}
                    className="text-[11.5px] font-medium text-[var(--accent)] hover:underline"
                  >
                    {t("notes.save")}
                  </button>
                ) : note.trim() ? (
                  <button
                    type="button"
                    onClick={() => {
                      setNoteDraft("")
                      onSaveNote?.(card, "")
                    }}
                    className="text-[11.5px] text-[var(--ink-muted)] hover:text-[var(--ink-primary)]"
                  >
                    {t("notes.clear")}
                  </button>
                ) : null}
              </div>
              <input
                type="text"
                value={noteDraft}
                maxLength={400}
                aria-label={t("notes.inputAria")}
                placeholder={t("notes.quickPlaceholder")}
                onChange={(event) => setNoteDraft(event.target.value)}
                onBlur={() => {
                  if (noteDraft.trim() !== note.trim()) onSaveNote?.(card, noteDraft)
                }}
                onKeyDown={(event) => {
                  if (event.key === "Enter") {
                    event.preventDefault()
                    if (noteDraft.trim() !== note.trim()) onSaveNote?.(card, noteDraft)
                    event.currentTarget.blur()
                  }
                }}
                className="rc-transition w-full rounded-[var(--radius-control)] border border-[var(--border-subtle)] bg-[var(--bg-subtle)] px-3 py-2 text-[12.5px] text-[var(--ink-primary)] placeholder:text-[var(--ink-muted)] outline-none focus:border-[var(--accent)]"
              />
            </section>

            <section className="space-y-2 pb-2">
              <div className="flex items-center justify-between gap-2 text-[12px] font-medium text-[var(--ink-muted)]">
                <div className="flex min-w-0 items-center gap-2">
                  <span>README</span>
                  {readme && readmeText ? (
                    readmeTranslation ? (
                      <button
                        type="button"
                        onClick={() => setShowOriginalReadme((value) => !value)}
                        className="rc-transition inline-flex items-center gap-1 rounded-full px-1.5 py-0.5 text-[11.5px] font-medium text-[var(--link)] hover:bg-[var(--bg-subtle)]"
                      >
                        <Languages aria-hidden="true" className="h-3 w-3" strokeWidth={1.75} />
                        {t(showOriginalReadme ? "detail.viewTranslation" : "detail.viewOriginal")}
                      </button>
                    ) : (
                      <button
                        type="button"
                        onClick={() => void translateReadme()}
                        disabled={readmeTranslationLoading}
                        className="rc-transition inline-flex items-center gap-1 rounded-full px-1.5 py-0.5 text-[11.5px] font-medium text-[var(--link)] hover:bg-[var(--bg-subtle)] disabled:opacity-60"
                      >
                        {readmeTranslationLoading ? (
                          <LoaderCircle aria-hidden="true" className="h-3 w-3 animate-spin" />
                        ) : (
                          <Languages aria-hidden="true" className="h-3 w-3" strokeWidth={1.75} />
                        )}
                        {t(readmeTranslationLoading ? "detail.translating" : "detail.translateReadme")}
                      </button>
                    )
                  ) : null}
                </div>
                {readme ? (
                  <span className="shrink-0 font-normal tabular-nums text-[var(--ink-muted)]">
                    {t("detail.readmeChars", { count: formatNumber(readme.characters, locale) })}
                  </span>
                ) : null}
              </div>
              {readmeTranslationErrorMessage && !readmeTranslation ? (
                <div className="flex items-center justify-between gap-2 rounded-[var(--radius-control)] bg-[var(--bg-subtle)] px-3 py-2 text-[11.5px] leading-relaxed text-[var(--ink-muted)]">
                  <span>{t("detail.translateFailed", { error: readmeTranslationErrorMessage })}</span>
                  <button
                    type="button"
                    onClick={() => void translateReadme()}
                    className="shrink-0 text-[var(--link)] hover:underline"
                  >
                    {t("common.retry")}
                  </button>
                </div>
              ) : null}
              {readmeLoading && !readme ? (
                <div className="py-2 text-[12.5px] text-[var(--ink-muted)]">{t("detail.readmeLoading")}</div>
              ) : readmeErrorMessage && !readme ? (
                <div className="flex items-center justify-between gap-2 py-2 text-[12.5px] text-[var(--ink-muted)]">
                  <span>{t("detail.readmeError", { error: readmeErrorMessage })}</span>
                  <button
                    type="button"
                    onClick={() => setReadmeNonce((value) => value + 1)}
                    className="shrink-0 text-[var(--link)] hover:underline"
                  >
                    {t("common.retry")}
                  </button>
                </div>
              ) : readme && readmeText ? (
                <div className="rc-scroll overflow-x-auto">
                  <pre className="font-sans text-[12.5px] leading-[1.72] whitespace-pre-wrap break-words text-[var(--ink-secondary)]">
                    {displayedReadmeText}
                    {readme.truncated ? t("detail.readmeTruncated") : ""}
                  </pre>
                </div>
              ) : readme ? (
                <div className="py-2 text-[12.5px] text-[var(--ink-muted)]">{t("detail.readmeEmpty")}</div>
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
                <span>{bookmarked ? t("detail.saved") : t("detail.save")}</span>
              </button>
              {onTogglePin ? (
                <button
                  type="button"
                  aria-pressed={pinned}
                  onClick={() => onTogglePin(card)}
                  className={cn(
                    "rc-transition flex h-8 items-center gap-1.5 rounded-full px-3 text-[12px] font-medium",
                    pinned
                      ? "bg-[var(--accent-soft)] text-[var(--accent)]"
                      : "bg-[var(--bg-subtle)] text-[var(--ink-secondary)] hover:bg-[var(--bg-inset)] hover:text-[var(--ink-primary)]",
                  )}
                >
                  <Pin aria-hidden="true" className="h-3.5 w-3.5" />
                  <span>{pinned ? t("pins.pinned") : t("pins.pin")}</span>
                </button>
              ) : null}
              <button
                type="button"
                onClick={() => void copyLink()}
                className="rc-transition flex h-8 items-center gap-1.5 rounded-full bg-[var(--bg-subtle)] px-3 text-[12px] font-medium text-[var(--ink-secondary)] hover:bg-[var(--bg-inset)] hover:text-[var(--ink-primary)]"
              >
                <Link2 aria-hidden="true" className="h-3.5 w-3.5" />
                <span>{t("detail.copyLink")}</span>
              </button>
            </div>
            <div className="flex items-center gap-3 text-[12.5px] tabular-nums text-[var(--ink-secondary)]">
              <span className="inline-flex items-center gap-1" title={t("detail.starsTitle", { count: formatNumber(card.stars, locale) })}>
                {onToggleStar ? (
                  <button
                    type="button"
                    aria-pressed={starred}
                    aria-label={starred ? t("card.unstar", { repo: card.fullName }) : t("card.star", { repo: card.fullName })}
                    title={starred ? t("card.starredTitle") : t("card.starTitle")}
                    disabled={starring}
                    onClick={() => onToggleStar(card)}
                    className="rc-transition inline-flex items-center gap-1 rounded-full hover:text-[var(--ink-primary)] disabled:opacity-60"
                  >
                    <Heart
                      aria-hidden="true"
                      className={`h-[17px] w-[17px]${starred ? " fill-[var(--accent)] text-[var(--accent)]" : ""}`}
                      strokeWidth={1.75}
                    />
                    {formatCompact(card.stars, locale)}
                  </button>
                ) : (
                  <>
                    <Heart aria-hidden="true" className="h-[17px] w-[17px]" strokeWidth={1.75} />
                    {formatCompact(card.stars, locale)}
                  </>
                )}
              </span>
              <span className="inline-flex items-center gap-1" title={t("detail.forksTitle", { count: formatNumber(card.forks, locale) })}>
                <GitFork aria-hidden="true" className="h-[15px] w-[15px]" strokeWidth={1.75} />
                {formatCompact(card.forks, locale)}
              </span>
              <button
                type="button"
                aria-label={t("detail.openInBrowserAria")}
                title={t("detail.openInBrowserAria")}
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
