import { useState, type KeyboardEvent } from "react"
import { Heart, Pin, StickyNote } from "lucide-react"
import { PosterCover, cn, type PosterCardProps } from "@redcat/ui"
import { formatCompact, formatNumber } from "../lib/format"
import { useI18n } from "../i18n"

function OwnerAvatar({ owner, url }: { owner: string; url?: string }) {
  const [broken, setBroken] = useState(false)
  const initial = (owner.trim()[0] || "R").toUpperCase()
  if (!url || broken) {
    return (
      <span className="flex h-5 w-5 shrink-0 items-center justify-center rounded-full bg-[var(--bg-subtle)] text-[10px] font-semibold text-[var(--ink-muted)]">
        {initial}
      </span>
    )
  }
  return (
    <img
      src={url}
      alt=""
      loading="lazy"
      onError={() => setBroken(true)}
      className="h-5 w-5 shrink-0 rounded-full bg-[var(--bg-subtle)] object-cover"
    />
  )
}

/**
 * Localized counterpart of `@redcat/ui`'s PosterCard. The visual structure and
 * bookmark interaction match the shared card exactly; only its accessible
 * labels and star tooltips come from the app's locale catalogs so English mode
 * does not inherit hardcoded Chinese copy from the UI package.
 */
export interface LocalizedPosterCardProps extends PosterCardProps {
  note?: string
  pinned?: boolean
}

export function LocalizedPosterCard({
  fullName,
  owner,
  repoName,
  title,
  category,
  language,
  languageColor,
  stars,
  coverUrl,
  coverKind,
  ownerAvatarUrl,
  reason,
  note,
  pinned = false,
  bookmarked = false,
  focused = false,
  index,
  starred = false,
  starring = false,
  onOpen,
  onBookmark,
  onStar,
  formatCount,
}: LocalizedPosterCardProps & {
  starred?: boolean
  starring?: boolean
  onStar?: () => void
}) {
  const { locale, t } = useI18n()
  const [imageFailed, setImageFailed] = useState(false)
  const [lastCover, setLastCover] = useState(coverUrl)
  if (lastCover !== coverUrl) {
    setLastCover(coverUrl)
    if (imageFailed) setImageFailed(false)
  }

  const showImage = Boolean(coverUrl) && coverKind !== "poster" && !imageFailed
  const formatCardCount = formatCount ?? ((value: number) => formatCompact(value, locale))

  function onKeyDown(event: KeyboardEvent<HTMLElement>) {
    if (event.target === event.currentTarget && (event.key === "Enter" || event.key === " ")) {
      event.preventDefault()
      onOpen?.()
    }
  }

  return (
    <article
      data-feed-card
      data-feed-index={index}
      data-poster-repo={fullName}
      tabIndex={-1}
      aria-current={focused ? "true" : undefined}
      onClick={onOpen}
      onKeyDown={onKeyDown}
      className="group flex cursor-pointer flex-col text-left outline-none"
    >
      <div
        className={cn(
          "rc-transition relative w-full overflow-hidden rounded-[var(--radius-cover)] border bg-[var(--bg-subtle)]",
          focused
            ? "border-[var(--accent)] ring-2 ring-[var(--accent)] ring-offset-2 ring-offset-[var(--bg-canvas)]"
            : "border-[var(--border-subtle)] group-hover:border-[var(--border-strong)]",
        )}
      >
        {showImage ? (
          <div
            className={cn(
              "relative w-full overflow-hidden bg-[var(--bg-subtle)]",
              coverKind === "og" ? "aspect-[16/9]" : "aspect-[4/3]",
            )}
          >
            <img
              src={coverUrl}
              alt=""
              loading="lazy"
              onError={() => setImageFailed(true)}
              className="h-full w-full object-cover transition-transform duration-200 ease-out group-hover:scale-[1.02] motion-reduce:transform-none"
            />
            {language ? (
              <span className="pointer-events-none absolute bottom-2.5 left-2.5 inline-flex items-center gap-1.5 rounded-full bg-[color-mix(in_oklab,var(--bg-surface)_82%,transparent)] px-2.5 py-1 text-[11px] font-medium text-[var(--ink-primary)] backdrop-blur-sm">
                <span
                  aria-hidden="true"
                  className="h-1.5 w-1.5 rounded-full"
                  style={{ backgroundColor: languageColor || "var(--ink-muted)" }}
                />
                {language}
              </span>
            ) : null}
            {stars > 0 ? (
              <span
                title={t("detail.starsTitle", { count: formatNumber(stars, locale) })}
                className="rc-tabular absolute top-2.5 right-10 z-20 rounded-full px-2 py-0.5 text-[11px] font-medium backdrop-blur-sm"
                style={{ backgroundColor: "var(--media-pill-bg)", color: "var(--media-pill-ink)" }}
              >
                +{formatCardCount(stars)}
              </span>
            ) : null}
          </div>
        ) : (
          <div className="aspect-[4/5] w-full">
            <PosterCover
              seed={fullName}
              title={title}
              language={language}
              category={category}
              repoName={repoName}
            />
          </div>
        )}

        {onBookmark ? (
          <button
            type="button"
            aria-label={bookmarked ? t("card.unsave") : t("card.save")}
            aria-pressed={bookmarked}
            title={bookmarked ? t("card.unsaveTitle") : t("card.saveTitle")}
            onClick={(event) => {
              event.stopPropagation()
              onBookmark()
            }}
            className="absolute top-0 right-0 z-10 flex h-9 w-9 items-start justify-end rounded-bl-[var(--radius-control)]"
          >
            <span
              aria-hidden="true"
              className={cn(
                "rc-transition absolute top-0 right-0 h-4 w-4 rounded-tr-[var(--radius-cover)]",
                bookmarked ? "opacity-100" : "opacity-0 group-hover:opacity-100 focus-visible:opacity-100",
              )}
              style={{
                clipPath: "polygon(100% 0, 100% 100%, 0 0)",
                background: bookmarked ? "var(--accent-strong)" : "var(--border-strong)",
              }}
            />
          </button>
        ) : null}
      </div>

      <div className="px-1 pt-2.5">
        {reason ? <p className="mb-1 line-clamp-1 text-[11px] text-[var(--ink-muted)]">{reason}</p> : null}
        <h2 className="line-clamp-2 text-[14px] leading-[1.45] font-medium text-[var(--ink-primary)]">{title}</h2>
        {note ? (
          <p
            title={note}
            className="mt-1.5 inline-flex max-w-full items-center gap-1 rounded-[var(--radius-badge)] bg-[var(--accent-soft)] px-2 py-0.5 text-[11.5px] leading-[1.35] text-[var(--ink-primary)]"
          >
            <StickyNote aria-hidden="true" className="h-3 w-3 shrink-0 text-[var(--accent)]" strokeWidth={1.9} />
            <span className="truncate">{note}</span>
          </p>
        ) : null}
        <div className="mt-2 flex items-center justify-between gap-2 text-[var(--text-xs)] text-[var(--ink-muted)]">
          <div className="flex min-w-0 items-center gap-1.5">
            <OwnerAvatar owner={owner} url={ownerAvatarUrl} />
            <span className="truncate">{owner}</span>
            {pinned ? (
              <Pin
                aria-label={t("pins.pinnedLabel")}
                className="h-3 w-3 shrink-0 text-[var(--accent)]"
                strokeWidth={2}
              />
            ) : null}
          </div>
          {onStar ? (
            <button
              type="button"
              aria-pressed={starred}
              aria-label={starred ? t("card.unstar", { repo: fullName }) : t("card.star", { repo: fullName })}
              title={starred ? t("card.starredTitle") : t("card.starTitle")}
              disabled={starring}
              onClick={(event) => {
                event.stopPropagation()
                onStar()
              }}
              className="rc-transition rc-tabular -mx-1 flex shrink-0 items-center gap-1 rounded-full px-1 hover:text-[var(--ink-primary)] disabled:opacity-60"
            >
              <Heart
                aria-hidden="true"
                className={cn("h-3.5 w-3.5", starred && "fill-[var(--accent)] text-[var(--accent)]")}
                strokeWidth={1.75}
              />
              {formatCardCount(stars)}
            </button>
          ) : (
            <span
              className="rc-tabular flex shrink-0 items-center gap-1"
              title={t("detail.starsTitle", { count: formatNumber(stars, locale) })}
            >
              <Heart aria-hidden="true" className="h-3.5 w-3.5" strokeWidth={1.75} />
              {formatCardCount(stars)}
            </span>
          )}
        </div>
      </div>
    </article>
  )
}
