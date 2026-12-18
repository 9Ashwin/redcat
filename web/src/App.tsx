import { useCallback, useEffect, useMemo, useRef, useState } from "react"
import {
  Bookmark,
  BookmarkCheck,
  Compass,
  ExternalLink,
  GitFork,
  RefreshCw,
  Search,
  SearchX,
  Star,
  Sun,
  Moon,
  WifiOff,
} from "lucide-react"
import {
  AppShellLayout,
  Badge,
  Button,
  DetailDrawer,
  EmptyState,
  FeedCard,
  FeedMasonry,
  FeedMasonryItem,
  Kbd,
  Skeleton,
  useTheme,
  useToast,
  type Theme,
} from "@redcat/ui"
import { CommandPalette, type PaletteCommand } from "./components/CommandPalette"
import { Sidebar } from "./components/Sidebar"
import { TopBar } from "./components/TopBar"
import { WINDOWS, windowLabel } from "./lib/filters"
import { formatClock, formatCompact, formatDateTime, formatRelativeTime, languageColor } from "./lib/format"
import type { DiscoverCard, DiscoverView, DiscoverWindow } from "./lib/types"
import { useDiscoverFeed } from "./lib/useDiscover"

const BOOKMARK_KEY = "redcat.bookmarks"
const THEME_KEY = "redcat.theme"

function loadBookmarks(): Record<string, DiscoverCard> {
  try {
    const raw = sessionStorage.getItem(BOOKMARK_KEY)
    if (!raw) return {}
    const parsed: unknown = JSON.parse(raw)
    if (!parsed || typeof parsed !== "object" || Array.isArray(parsed)) return {}
    return parsed as Record<string, DiscoverCard>
  } catch {
    return {}
  }
}

function loadTheme(): Theme | undefined {
  try {
    const value = sessionStorage.getItem(THEME_KEY)
    return value === "light" || value === "dark" ? value : undefined
  } catch {
    return undefined
  }
}

function isEditableTarget(target: EventTarget | null): boolean {
  if (!(target instanceof HTMLElement)) return false
  const tag = target.tagName
  return tag === "INPUT" || tag === "TEXTAREA" || tag === "SELECT" || target.isContentEditable
}

function FeedCardSkeleton() {
  return (
    <div className="rounded-[var(--radius-card)] border border-[var(--border-subtle)] bg-[var(--bg-surface)] p-4">
      <div className="flex items-center gap-2">
        <Skeleton className="h-5 w-5 rounded-full" />
        <Skeleton className="h-3 w-24" />
        <Skeleton className="ml-auto h-3 w-12" />
      </div>
      <Skeleton className="mt-3 h-4 w-4/5" />
      <Skeleton className="mt-2 h-3 w-full" />
      <Skeleton className="mt-1.5 h-3 w-2/3" />
      <div className="mt-4 flex gap-2">
        <Skeleton className="h-4 w-14" />
        <Skeleton className="h-4 w-12" />
      </div>
    </div>
  )
}

function StatTile({ label, value }: { label: string; value: string }) {
  return (
    <div className="rounded-[var(--radius-control)] border border-[var(--border-subtle)] bg-[var(--bg-subtle)] px-3 py-2.5">
      <div className="text-[11px] text-[var(--ink-muted)]">{label}</div>
      <div className="rc-mono mt-0.5 text-[18px] leading-tight font-semibold text-[var(--ink-primary)]">{value}</div>
    </div>
  )
}

function FeedSkeleton() {
  return (
    <FeedMasonry aria-label="正在加载">
      {Array.from({ length: 6 }, (_, index) => (
        <FeedMasonryItem key={index}>
          <FeedCardSkeleton />
        </FeedMasonryItem>
      ))}
    </FeedMasonry>
  )
}

export default function App() {
  const { toast } = useToast()
  const { theme, toggleTheme } = useTheme(loadTheme())

  const [channel, setChannel] = useState("推荐")
  const [windowValue, setWindowValue] = useState<DiscoverWindow>("24h")
  const [language, setLanguage] = useState("all")
  const [searchInput, setSearchInput] = useState("")
  const [search, setSearch] = useState("")
  const [view, setView] = useState<DiscoverView>("discover")
  const [bookmarked, setBookmarked] = useState<Record<string, DiscoverCard>>(loadBookmarks)
  const [selectedId, setSelectedId] = useState<string | null>(null)
  const [focusedIndex, setFocusedIndex] = useState(-1)
  const [paletteOpen, setPaletteOpen] = useState(false)

  const searchInputRef = useRef<HTMLInputElement>(null)
  const loadMoreRef = useRef<HTMLDivElement | null>(null)

  const query = useMemo(
    () => ({ window: windowValue, channel, language, search }),
    [windowValue, channel, language, search],
  )
  const feed = useDiscoverFeed(query)

  const savedCards = useMemo(() => Object.values(bookmarked), [bookmarked])
  const visibleCards = view === "saved" ? savedCards : feed.cards
  const selectedCard = selectedId
    ? (visibleCards.find((card) => card.id === selectedId) ?? null)
    : null
  const selectedBookmarked = selectedCard ? Boolean(bookmarked[selectedCard.id]) : false

  useEffect(() => {
    const timer = window.setTimeout(() => setSearch(searchInput.trim()), 320)
    return () => window.clearTimeout(timer)
  }, [searchInput])

  useEffect(() => {
    try {
      sessionStorage.setItem(THEME_KEY, theme)
    } catch {
      // sessionStorage is a convenience, not a requirement.
    }
  }, [theme])

  useEffect(() => {
    try {
      sessionStorage.setItem(BOOKMARK_KEY, JSON.stringify(bookmarked))
    } catch {
      // Ignore storage quota / privacy modes.
    }
  }, [bookmarked])

  useEffect(() => {
    setSelectedId(null)
    setFocusedIndex(-1)
  }, [search, windowValue, channel, language, view])

  useEffect(() => {
    if (selectedId !== null && !selectedCard) setSelectedId(null)
  }, [selectedId, selectedCard])

  useEffect(() => {
    if (focusedIndex < 0) return
    const element = document.querySelector<HTMLElement>(
      `[data-feed-card][data-feed-index="${focusedIndex}"]`,
    )
    if (!element) return
    element.focus({ preventScroll: true })
    element.scrollIntoView({ block: "nearest" })
  }, [focusedIndex])

  const toggleBookmark = useCallback(
    (card: DiscoverCard) => {
      const wasSaved = Boolean(bookmarked[card.id])
      setBookmarked((previous) => {
        const next = { ...previous }
        if (next[card.id]) delete next[card.id]
        else next[card.id] = card
        return next
      })
      toast(wasSaved ? "已取消收藏" : "已收藏", { tone: wasSaved ? "info" : "success" })
    },
    [bookmarked, toast],
  )

  const openExternal = useCallback((card: DiscoverCard) => {
    window.open(card.url, "_blank", "noopener,noreferrer")
  }, [])

  useEffect(() => {
    function onKeyDown(event: KeyboardEvent) {
      if ((event.metaKey || event.ctrlKey) && event.key.toLowerCase() === "k") {
        event.preventDefault()
        setPaletteOpen((open) => !open)
        return
      }
      if (paletteOpen) {
        if (event.key === "Escape") setPaletteOpen(false)
        return
      }
      if (isEditableTarget(event.target)) return
      if (event.metaKey || event.ctrlKey || event.altKey) return

      if (event.key === "/") {
        event.preventDefault()
        searchInputRef.current?.focus()
        return
      }

      if (event.key === "j" || event.key === "ArrowDown") {
        event.preventDefault()
        if (visibleCards.length === 0) return
        const next = focusedIndex < 0 ? 0 : Math.min(focusedIndex + 1, visibleCards.length - 1)
        setFocusedIndex(next)
        if (selectedCard) setSelectedId(visibleCards[next]?.id ?? null)
        return
      }
      if (event.key === "k" || event.key === "ArrowUp") {
        event.preventDefault()
        if (visibleCards.length === 0) return
        const next = focusedIndex < 0 ? 0 : Math.max(focusedIndex - 1, 0)
        setFocusedIndex(next)
        if (selectedCard) setSelectedId(visibleCards[next]?.id ?? null)
        return
      }

      const actionTarget = selectedCard ?? (focusedIndex >= 0 ? visibleCards[focusedIndex] : null)
      if (actionTarget && event.key === "s") {
        event.preventDefault()
        toggleBookmark(actionTarget)
        return
      }
      if (actionTarget && event.key === "o") {
        event.preventDefault()
        openExternal(actionTarget)
      }
    }

    window.addEventListener("keydown", onKeyDown)
    return () => window.removeEventListener("keydown", onKeyDown)
  }, [paletteOpen, visibleCards, focusedIndex, selectedCard, selectedId, toggleBookmark, openExternal])

  useEffect(() => {
    const target = loadMoreRef.current
    if (!target || view !== "discover" || feed.status !== "ready" || !feed.hasMore) return
    const observer = new IntersectionObserver(
      (entries) => {
        if (entries.some((entry) => entry.isIntersecting)) void feed.loadMore()
      },
      { rootMargin: "600px 0px" },
    )
    observer.observe(target)
    return () => observer.disconnect()
  }, [view, feed.status, feed.hasMore, feed.loadMore])

  const commands = useMemo<PaletteCommand[]>(
    () => [
      {
        id: "refresh",
        label: "刷新发现",
        hint: "R",
        icon: <RefreshCw aria-hidden className="h-4 w-4" />,
        keywords: "refresh reload",
        run: () => {
          setView("discover")
          feed.reload()
        },
      },
      {
        id: "theme",
        label: theme === "dark" ? "切换到浅色模式" : "切换到深色模式",
        icon:
          theme === "dark" ? (
            <Sun aria-hidden className="h-4 w-4" />
          ) : (
            <Moon aria-hidden className="h-4 w-4" />
          ),
        keywords: "theme light dark 主题 深浅",
        run: toggleTheme,
      },
      {
        id: "saved",
        label: "打开收藏",
        hint: `${savedCards.length}`,
        icon: <Bookmark aria-hidden className="h-4 w-4" />,
        keywords: "saved bookmark saved",
        run: () => setView("saved"),
      },
      {
        id: "discover",
        label: "回到发现",
        icon: <Compass aria-hidden className="h-4 w-4" />,
        keywords: "discover feed home",
        run: () => setView("discover"),
      },
      {
        id: "focus-search",
        label: "聚焦搜索框",
        hint: "/",
        icon: <Search aria-hidden className="h-4 w-4" />,
        keywords: "search find",
        run: () => window.setTimeout(() => searchInputRef.current?.focus(), 0),
      },
    ],
    [feed.reload, savedCards.length, theme, toggleTheme],
  )

  const feedHint =
    WINDOWS.find((option) => option.value === windowValue)?.hint ?? `过去 ${windowValue} 新建`

  function onSearchFromPalette(value: string) {
    setView("discover")
    setSearchInput(value)
    setSearch(value)
  }

  function handleRefresh() {
    feed.reload()
  }

  function renderCard(card: DiscoverCard, index: number) {
    return (
      <FeedMasonryItem key={card.id} index={index}>
        <FeedCard
          index={index}
          author={{ name: card.owner, avatarUrl: card.ownerAvatar }}
          meta={formatRelativeTime(card.createdAt) ? `${formatRelativeTime(card.createdAt)}创建` : ""}
          title={card.fullName}
          description={card.description || "这个仓库还没有写介绍。"}
          language={
            card.language
              ? { name: card.language, color: languageColor(card.language) }
              : undefined
          }
          tags={card.topics.slice(0, 2)}
          stats={[
            {
              icon: <Star aria-hidden className="h-3.5 w-3.5" strokeWidth={1.75} />,
              label: formatCompact(card.stars),
              title: "Stars",
            },
            {
              icon: <GitFork aria-hidden className="h-3.5 w-3.5" strokeWidth={1.75} />,
              label: formatCompact(card.forks),
              title: "Forks",
            },
          ]}
          bookmarked={Boolean(bookmarked[card.id])}
          onBookmark={() => toggleBookmark(card)}
          onOpen={() => setSelectedId(card.id)}
          onOpenExternal={() => openExternal(card)}
          focused={view === "discover" && index === focusedIndex}
        />
      </FeedMasonryItem>
    )
  }

  function renderDiscover() {
    const hasQuery = search !== ""
    const countCopy =
      feed.status === "loading"
        ? "正在翻…"
        : feed.status === "error"
          ? "读取失败"
          : `共 ${formatCompact(feed.total)} 个结果`
    return (
      <section
        aria-busy={feed.status === "loading" || feed.loadingMore}
        className="mx-auto w-full max-w-[1560px] px-4 pt-5 pb-10 xl:px-6"
      >
        <header className="mb-4 flex flex-wrap items-end justify-between gap-3">
          <div className="min-w-0">
            <div className="flex flex-wrap items-center gap-2">
              <h1 className="text-[22px] leading-none font-semibold tracking-[-0.03em] text-[var(--ink-primary)]">
                {hasQuery ? "搜索结果" : "发现"}
              </h1>
              <Badge tone="accent">{windowLabel(windowValue)}</Badge>
              {hasQuery ? <Badge>“{search}”</Badge> : <Badge>{channel}</Badge>}
              {feed.cached ? <Badge>本次走缓存</Badge> : null}
            </div>
            <p className="mt-2 text-[var(--text-sm)] text-[var(--ink-secondary)]">
              {hasQuery ? "搜索会同时作用于当前时间窗与语言。" : `${feedHint} · 按 Star 排序`}
            </p>
          </div>
          <div className="flex items-center gap-3 text-[var(--text-xs)] text-[var(--ink-muted)]">
            <span aria-live="polite">{countCopy}</span>
            {feed.updatedAt ? <span className="rc-tabular">更新于 {formatClock(feed.updatedAt)}</span> : null}
          </div>
        </header>

        {feed.status === "loading" ? <FeedSkeleton /> : null}

        {feed.status === "error" ? (
          <EmptyState
            icon={<WifiOff aria-hidden className="h-5 w-5" />}
            title="没能读到 GitHub"
            description={feed.error ?? "请稍后再试。"}
            action={
              <Button variant="primary" onClick={handleRefresh}>
                重试
              </Button>
            }
          />
        ) : null}

        {feed.status === "ready" && feed.cards.length === 0 ? (
          <EmptyState
            icon={<SearchX aria-hidden className="h-5 w-5" />}
            title="没有找到仓库"
            description="换个时间窗、语言或关键词试试；也可以回到推荐频道。"
            action={
              <Button
                variant="secondary"
                onClick={() => {
                  setSearchInput("")
                  setSearch("")
                  setChannel("推荐")
                  setLanguage("all")
                }}
              >
                清空筛选
              </Button>
            }
          />
        ) : null}

        {feed.status === "ready" && feed.cards.length > 0 ? (
          <>
            <FeedMasonry aria-label="GitHub 仓库信息流">
              {feed.cards.map((card, index) => renderCard(card, index))}
            </FeedMasonry>

            {feed.loadMoreError ? (
              <div className="mt-2 flex flex-wrap items-center justify-center gap-3 py-2 text-[var(--text-sm)] text-[var(--status-danger)]">
                <span>{feed.loadMoreError}</span>
                <Button size="sm" variant="secondary" onClick={() => void feed.loadMore()}>
                  再试一次
                </Button>
              </div>
            ) : null}

            {feed.hasMore ? (
              <div ref={loadMoreRef} className="mt-2 flex flex-col items-center gap-2 py-3">
                <Button
                  variant="secondary"
                  loading={feed.loadingMore}
                  onClick={() => void feed.loadMore()}
                >
                  {feed.loadingMore ? "正在加载" : "加载更多"}
                </Button>
                <p className="text-[var(--text-xs)] text-[var(--ink-muted)]">继续往下，会自己接上</p>
              </div>
            ) : (
              <p className="mt-2 py-3 text-center text-[var(--text-xs)] text-[var(--ink-muted)]">
                刷到底了 · 共 {feed.cards.length} 张
              </p>
            )}
          </>
        ) : null}

        <div className="mt-5 flex flex-wrap items-center justify-center gap-x-4 gap-y-2 border-t border-[var(--border-subtle)] pt-4 text-[11px] text-[var(--ink-muted)]">
          <span>
            <Kbd>J</Kbd> <Kbd>K</Kbd> 移动
          </span>
          <span>
            <Kbd>Enter</Kbd> 详情
          </span>
          <span>
            <Kbd>S</Kbd> 收藏
          </span>
          <span>
            <Kbd>O</Kbd> 打开
          </span>
          <span>
            <Kbd>⌘K</Kbd> 命令与搜索
          </span>
        </div>
      </section>
    )
  }

  function renderSaved() {
    return (
      <section className="mx-auto w-full max-w-[1560px] px-4 pt-5 pb-10 xl:px-6">
        <header className="mb-4 flex flex-wrap items-end justify-between gap-3">
          <div>
            <h1 className="text-[22px] leading-none font-semibold tracking-[-0.03em] text-[var(--ink-primary)]">
              收藏
            </h1>
            <p className="mt-2 text-[var(--text-sm)] text-[var(--ink-secondary)]">
              右上角那片折角，就是你按过 S 的仓库。
            </p>
          </div>
          <span className="text-[var(--text-xs)] text-[var(--ink-muted)]">{savedCards.length} 张卡片</span>
        </header>

        {savedCards.length === 0 ? (
          <EmptyState
            icon={<Bookmark aria-hidden className="h-5 w-5" />}
            title="还没有折角的卡片"
            description="在信息流里点卡片右上的折角，或按 S，把想以后再看的东西留在这里。"
            action={
              <Button variant="primary" onClick={() => setView("discover")}>
                去发现
              </Button>
            }
          />
        ) : (
          <FeedMasonry aria-label="收藏的仓库">
            {savedCards.map((card, index) => renderCard(card, index))}
          </FeedMasonry>
        )}
      </section>
    )
  }

  const detail = selectedCard ? (
    <DetailDrawer
      eyebrow={`GitHub 仓库 · ${windowLabel(windowValue)}`}
      title={<span className="rc-mono block break-all text-[18px]">{selectedCard.fullName}</span>}
      subtitle={selectedCard.description || "这个仓库还没有写介绍。"}
      onClose={() => setSelectedId(null)}
      actions={
        <Button
          size="sm"
          variant={selectedBookmarked ? "primary" : "secondary"}
          leadingIcon={
            selectedBookmarked ? (
              <BookmarkCheck aria-hidden className="h-4 w-4" />
            ) : (
              <Bookmark aria-hidden className="h-4 w-4" />
            )
          }
          onClick={() => toggleBookmark(selectedCard)}
        >
          {selectedBookmarked ? "已收藏" : "收藏"}
        </Button>
      }
      footer={
        <div className="flex w-full flex-wrap items-center justify-between gap-2 text-[11px] text-[var(--ink-muted)]">
          <span>
            <Kbd>S</Kbd> 收藏 · <Kbd>O</Kbd> 在浏览器打开
          </span>
          <Button
            size="sm"
            variant="primary"
            trailingIcon={<ExternalLink aria-hidden className="h-3.5 w-3.5" />}
            onClick={() => openExternal(selectedCard)}
          >
            在 GitHub 打开
          </Button>
        </div>
      }
    >
      <div className="grid grid-cols-3 gap-2">
        <StatTile label="Stars" value={formatCompact(selectedCard.stars)} />
        <StatTile label="Forks" value={formatCompact(selectedCard.forks)} />
        <StatTile label="Open Issues" value={formatCompact(selectedCard.openIssues)} />
      </div>

      <dl className="mt-6 grid grid-cols-[88px_1fr] gap-x-3 gap-y-2.5 text-[var(--text-sm)]">
        <dt className="text-[var(--ink-muted)]">语言</dt>
        <dd className="flex items-center gap-2 text-[var(--ink-primary)]">
          {selectedCard.language ? (
            <>
              <span
                aria-hidden
                className="h-2 w-2 rounded-full"
                style={{ background: languageColor(selectedCard.language) ?? "var(--ink-muted)" }}
              />
              {selectedCard.language}
            </>
          ) : (
            "未标注"
          )}
        </dd>
        <dt className="text-[var(--ink-muted)]">创建</dt>
        <dd className="rc-tabular text-[var(--ink-primary)]">{formatDateTime(selectedCard.createdAt)}</dd>
        <dt className="text-[var(--ink-muted)]">最近推送</dt>
        <dd className="rc-tabular text-[var(--ink-primary)]">{formatDateTime(selectedCard.pushedAt)}</dd>
        <dt className="text-[var(--ink-muted)]">链接</dt>
        <dd className="min-w-0">
          <a
            href={selectedCard.url}
            target="_blank"
            rel="noreferrer noopener"
            className="block truncate text-[var(--accent)] underline-offset-2 hover:underline"
          >
            {selectedCard.url.replace(/^https?:\/\//, "")}
          </a>
        </dd>
      </dl>

      {selectedCard.topics.length > 0 ? (
        <div className="mt-6">
          <h3 className="text-[var(--text-xs)] font-medium tracking-[0.08em] text-[var(--ink-muted)]">
            TOPICS
          </h3>
          <div className="mt-2 flex flex-wrap gap-1.5">
            {selectedCard.topics.map((topic) => (
              <Badge key={topic}>#{topic}</Badge>
            ))}
          </div>
        </div>
      ) : null}

      <div className="mt-6 rounded-[var(--radius-control)] border border-[var(--border-subtle)] bg-[var(--bg-subtle)] px-3 py-2.5 text-[var(--text-xs)] leading-relaxed text-[var(--ink-secondary)]">
        这条是在「{windowLabel(windowValue)}」时间窗里新建的 GitHub 仓库，按 Star 排序。
        收藏只留在本机这次会话里。
      </div>
    </DetailDrawer>
  ) : undefined

  return (
    <>
      <AppShellLayout
        sidebar={
          <Sidebar
            view={view}
            onViewChange={setView}
            savedCount={savedCards.length}
            theme={theme}
            onToggleTheme={toggleTheme}
          />
        }
        topbar={
          <TopBar
            view={view}
            onViewChange={setView}
            channel={channel}
            onChannelChange={setChannel}
            windowValue={windowValue}
            onWindowChange={setWindowValue}
            language={language}
            onLanguageChange={setLanguage}
            search={searchInput}
            onSearchChange={setSearchInput}
            searchInputRef={searchInputRef}
            loading={view === "discover" && feed.status === "loading"}
            onRefresh={handleRefresh}
            theme={theme}
            onToggleTheme={toggleTheme}
            savedCount={savedCards.length}
          />
        }
        detail={detail}
        detailOpen={Boolean(selectedCard)}
        onDismissDetail={() => setSelectedId(null)}
      >
        {view === "saved" ? renderSaved() : renderDiscover()}
      </AppShellLayout>

      <CommandPalette
        open={paletteOpen}
        onClose={() => setPaletteOpen(false)}
        commands={commands}
        onSearch={onSearchFromPalette}
      />
    </>
  )
}
