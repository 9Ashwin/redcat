import { useState, type CSSProperties, type KeyboardEvent, type ReactNode } from "react"
import { ExternalLink } from "lucide-react"
import { cn } from "../cn"
import { Badge } from "./Badge"

export interface FeedCardAuthor {
  name: string
  avatarUrl?: string
}

export interface FeedCardStat {
  icon?: ReactNode
  label: ReactNode
  title?: string
}

export interface FeedCardMedia {
  src: string
  alt?: string
  width?: number
  height?: number
}

export interface FeedCardProps {
  author?: FeedCardAuthor
  meta?: ReactNode
  title: ReactNode
  description?: string
  language?: { name: string; color?: string }
  tags?: string[]
  media?: FeedCardMedia
  stats?: FeedCardStat[]
  bookmarked?: boolean
  onOpen?: () => void
  onBookmark?: () => void
  onOpenExternal?: () => void
  focused?: boolean
  index?: number
  className?: string
}

function Avatar({ author }: { author: FeedCardAuthor }) {
  const [broken, setBroken] = useState(false)
  const initial = (author.name.trim()[0] || "r").toUpperCase()
  if (!author.avatarUrl || broken) {
    return (
      <span className="flex h-5 w-5 shrink-0 items-center justify-center rounded-full bg-[var(--bg-subtle)] text-[10px] font-semibold text-[var(--ink-muted)]">
        {initial}
      </span>
    )
  }
  return (
    <img
      src={author.avatarUrl}
      alt=""
      loading="lazy"
      onError={() => setBroken(true)}
      className="h-5 w-5 shrink-0 rounded-full bg-[var(--bg-subtle)] object-cover"
    />
  )
}

/**
 * The feed's text card. Presentational: all data and actions come from props.
 * The dog-ear at the top-right is the brand's bookmark signature.
 */
export function FeedCard({
  author,
  meta,
  title,
  description,
  language,
  tags,
  media,
  stats,
  bookmarked = false,
  onOpen,
  onBookmark,
  onOpenExternal,
  focused = false,
  index,
  className,
}: FeedCardProps) {
  const [mediaBroken, setMediaBroken] = useState(false)

  function onKeyDown(event: KeyboardEvent<HTMLElement>) {
    if (event.target === event.currentTarget && event.key === "Enter") {
      event.preventDefault()
      onOpen?.()
    }
  }

  const mediaStyle: CSSProperties | undefined =
    media && (media.width ?? media.height)
      ? { aspectRatio: media.width && media.height ? `${media.width} / ${media.height}` : "16 / 8" }
      : undefined

  return (
    <article
      data-feed-card
      data-feed-index={index}
      tabIndex={-1}
      aria-current={focused ? "true" : undefined}
      onClick={onOpen}
      onKeyDown={onKeyDown}
      style={{ boxShadow: "var(--shadow-card)" }}
      className={cn(
        "rc-transition group relative cursor-default rounded-[var(--radius-card)] border border-[var(--border-subtle)] bg-[var(--bg-surface)] p-4 outline-none hover:-translate-y-px hover:border-[var(--border-strong)]",
        focused && "border-[var(--border-strong)] ring-2 ring-[var(--accent)] ring-offset-2 ring-offset-[var(--bg-canvas)]",
        className,
      )}
    >
      {onBookmark ? (
        <button
          type="button"
          aria-label={bookmarked ? "取消收藏" : "收藏"}
          aria-pressed={bookmarked}
          title={bookmarked ? "取消收藏 · S" : "收藏 · S"}
          onClick={(event) => {
            event.stopPropagation()
            onBookmark()
          }}
          className="absolute top-0 right-0 z-10 flex h-8 w-8 items-start justify-end rounded-bl-[var(--radius-control)]"
        >
          <span
            aria-hidden
            className={cn(
              "rc-transition absolute top-0 right-0 h-3.5 w-3.5 rounded-tr-[var(--radius-card)]",
              bookmarked ? "opacity-100" : "opacity-0 group-hover:opacity-100",
            )}
            style={{
              clipPath: "polygon(100% 0, 100% 100%, 0 0)",
              background: bookmarked ? "var(--accent-strong)" : "var(--border-strong)",
            }}
          />
        </button>
      ) : null}

      {author ? (
        <div className="mb-2 flex min-w-0 items-center gap-2 pr-5 text-[var(--text-xs)] text-[var(--ink-muted)]">
          <Avatar author={author} />
          <span className="truncate font-medium text-[var(--ink-secondary)]">{author.name}</span>
          {meta ? <span className="ml-auto shrink-0 rc-tabular">{meta}</span> : null}
        </div>
      ) : null}

      <h2 className="text-[15px] leading-snug font-semibold tracking-[-0.01em] text-[var(--ink-primary)]">
        <button
          type="button"
          className="line-clamp-2 text-left focus-visible:outline-none"
          onClick={(event) => {
            event.stopPropagation()
            onOpen?.()
          }}
        >
          {title}
        </button>
      </h2>

      {description ? (
        <p className="mt-1.5 line-clamp-3 text-[var(--text-sm)] leading-relaxed text-[var(--ink-secondary)]">
          {description}
        </p>
      ) : null}

      {media && !mediaBroken ? (
        <div className="mt-3 overflow-hidden rounded-[var(--radius-control)] border border-[var(--border-subtle)] bg-[var(--bg-subtle)]">
          <img
            src={media.src}
            alt={media.alt ?? ""}
            loading="lazy"
            onError={() => setMediaBroken(true)}
            style={mediaStyle}
            className="block h-full w-full object-cover"
          />
        </div>
      ) : null}

      {tags?.length ? (
        <div className="mt-3 flex flex-wrap gap-1.5">
          {tags.slice(0, 4).map((tag) => (
            <Badge key={tag}>{tag}</Badge>
          ))}
        </div>
      ) : null}

      {language || stats?.length || onOpenExternal ? (
        <div className="mt-3.5 flex min-w-0 items-center gap-3 text-[var(--text-xs)] text-[var(--ink-muted)]">
          {language ? (
            <span className="flex min-w-0 items-center gap-1.5">
              <span
                aria-hidden
                className="h-2 w-2 shrink-0 rounded-full"
                style={{ background: language.color ?? "var(--ink-muted)" }}
              />
              <span className="truncate">{language.name}</span>
            </span>
          ) : null}
          {stats?.slice(0, 3).map((stat, i) => (
            <span key={i} title={stat.title} className="flex shrink-0 items-center gap-1 rc-tabular">
              {stat.icon}
              {stat.label}
            </span>
          ))}
          {onOpenExternal ? (
            <button
              type="button"
              aria-label="在浏览器打开"
              onClick={(event) => {
                event.stopPropagation()
                onOpenExternal()
              }}
              className="rc-transition ml-auto inline-flex h-6 w-6 shrink-0 items-center justify-center rounded-[var(--radius-badge)] hover:bg-[var(--bg-subtle)] hover:text-[var(--ink-primary)]"
            >
              <ExternalLink aria-hidden className="h-3.5 w-3.5" />
            </button>
          ) : null}
        </div>
      ) : null}
    </article>
  )
}
