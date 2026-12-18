import { useCallback, useEffect, useMemo, useRef, useState } from "react"
import {
  Bell,
  Bot,
  Bookmark,
  CircleDot,
  Compass,
  FolderGit2,
  GitPullRequest,
  KeyRound,
  Moon,
  Newspaper,
  RefreshCw,
  Search,
  SearchX,
  Sparkles,
  Sun,
  Users,
  WifiOff,
} from "lucide-react"
import {
  AppShellLayout,
  Badge,
  Button,
  EmptyState,
  FeedMasonry,
  FeedMasonryItem,
  PosterCard,
  cn,
  useTheme,
  useToast,
} from "@redcat/ui"
import { CommandPalette, type PaletteCommand } from "./components/CommandPalette"
import { AISettingsDialog } from "./components/AISettingsDialog"
import { ConnectGitHubDialog } from "./components/ConnectGitHubDialog"
import { DigestView } from "./components/DigestView"
import { DiscoverHeader, type DiscoverTab } from "./components/DiscoverHeader"
import { PersonalView } from "./components/PersonalView"
import { PosterDetailModal } from "./components/PosterDetailModal"
import { Sidebar } from "./components/Sidebar"
import { fetchPlugins, fetchState, mediaSrc, saveState } from "./lib/api"
import { CHANNELS, LANGUAGES, WINDOWS, windowLabel } from "./lib/filters"
import { formatClock, formatCompact, languageColor } from "./lib/format"
import type { DiscoverCard, DiscoverMode, DiscoverWindow, PersonalTab, PluginManifest, Primary } from "./lib/types"
import { useDiscoverFeed, type DiscoverQuery } from "./lib/useDiscover"
import { useGitHubProfile } from "./lib/useGitHub"

function isKnownChannel(value: string): boolean {
  return (CHANNELS as readonly string[]).includes(value)
}

function isKnownLanguage(value: string): boolean {
  return LANGUAGES.some((option) => option.value === value)
}

function isEditableTarget(target: EventTarget | null): boolean {
  if (!(target instanceof HTMLElement)) return false
  const tag = target.tagName
  return tag === "INPUT" || tag === "TEXTAREA" || tag === "SELECT" || target.isContentEditable
}

function cardMatchesSearch(card: DiscoverCard, query: string): boolean {
  const q = query.trim().toLowerCase()
  if (!q) return true
  const haystack = [card.fullName, card.description, card.language, card.category, ...(card.topics ?? [])]
    .join(" ")
    .toLowerCase()
  return haystack.includes(q)
}

function PosterSkeleton({ index }: { index: number }) {
  return (
    <div>
      <div
        className={cn(
          "animate-pulse rounded-[var(--radius-cover)] bg-[var(--bg-subtle)]",
          index % 3 === 0 ? "aspect-[4/3]" : "aspect-[4/5]",
        )}
      />
      <div className="mt-2.5 h-3.5 w-4/5 animate-pulse rounded bg-[var(--bg-subtle)]" />
      <div className="mt-1.5 h-3 w-3/5 animate-pulse rounded bg-[var(--bg-subtle)]" />
      <div className="mt-3 flex items-center justify-between">
        <div className="flex items-center gap-2">
          <div className="h-5 w-5 animate-pulse rounded-full bg-[var(--bg-subtle)]" />
          <div className="h-3 w-20 animate-pulse rounded bg-[var(--bg-subtle)]" />
        </div>
        <div className="h-3 w-8 animate-pulse rounded bg-[var(--bg-subtle)]" />
      </div>
    </div>
  )
}

const FEED_PRIMARIES: Primary[] = ["home", "following", "latest"]
const PERSONAL_PRIMARIES: Primary[] = ["notifications", "review", "authored", "issues", "repos"]
const DEFAULT_PLUGINS: PluginManifest[] = [
  {
    id: "github",
    name: "GitHub",
    description: "GitHub 发现流、个人区与 AI 速读。",
    version: "0.1.0",
    kind: "source",
    primary: "home",
    icon: "github",
    builtIn: true,
  },
  {
    id: "ai-digest",
    name: "AI 日报",
    description: "每日 AI 整理的 GitHub 发现日报。",
    version: "0.1.0",
    kind: "feature",
    primary: "digest",
    icon: "newspaper",
    builtIn: true,
  },
]

function isPersonalPrimary(primary: Primary): primary is PersonalTab {
  return PERSONAL_PRIMARIES.includes(primary)
}

export default function App() {
  const { toast } = useToast()
  const { theme, setTheme, toggleTheme } = useTheme()

  const [primary, setPrimary] = useState<Primary>("home")
  const [channel, setChannel] = useState("推荐")
  const [windowValue, setWindowValue] = useState<DiscoverWindow>("24h")
  const [language, setLanguage] = useState("all")
  const [searchInput, setSearchInput] = useState("")
  const [search, setSearch] = useState("")
  const [bookmarked, setBookmarked] = useState<Record<string, DiscoverCard>>({})
  const [hydrated, setHydrated] = useState(false)
  const [selectedId, setSelectedId] = useState<string | null>(null)
  const [focusedIndex, setFocusedIndex] = useState(-1)
  const [paletteOpen, setPaletteOpen] = useState(false)
  const [connectOpen, setConnectOpen] = useState(false)
  const [aiOpen, setAiOpen] = useState(false)
  const [personalNonce, setPersonalNonce] = useState(0)
  const [digestNonce, setDigestNonce] = useState(0)
  const [plugins, setPlugins] = useState<PluginManifest[]>(DEFAULT_PLUGINS)

  const searchInputRef = useRef<HTMLInputElement>(null)
  const loadMoreRef = useRef<HTMLDivElement | null>(null)
  const profileState = useGitHubProfile()
  const profile = profileState.data

  const feedMode: DiscoverMode = primary === "following" ? "following" : primary === "latest" ? "latest" : "home"
  const feedEnabled = FEED_PRIMARIES.includes(primary)
  const query = useMemo<DiscoverQuery>(
    () => ({ mode: feedMode, window: windowValue, channel, language, search }),
    [feedMode, windowValue, channel, language, search],
  )
  const feed = useDiscoverFeed(query, feedEnabled)
  const loadMoreFeed = feed.loadMore

  const savedCards = useMemo(() => Object.values(bookmarked), [bookmarked])
  const savedFiltered = useMemo(
    () => savedCards.filter((card) => cardMatchesSearch(card, search)),
    [savedCards, search],
  )
  const visibleCards = useMemo(
    () => (primary === "saved" ? savedFiltered : feedEnabled ? feed.cards : []),
    [primary, savedFiltered, feedEnabled, feed.cards],
  )
  const selectedCard = selectedId ? (visibleCards.find((card) => card.id === selectedId) ?? null) : null
  const selectedBookmarked = selectedCard ? Boolean(bookmarked[selectedCard.id]) : false

  useEffect(() => {
    let cancelled = false
    fetchPlugins()
      .then((response) => {
        if (!cancelled && response.plugins && response.plugins.length > 0) setPlugins(response.plugins)
      })
      .catch(() => {
        // Built-in defaults keep the shell usable while the host starts up.
      })
    return () => {
      cancelled = true
    }
  }, [])

  useEffect(() => {
    const timer = window.setTimeout(() => setSearch(searchInput.trim()), 320)
    return () => window.clearTimeout(timer)
  }, [searchInput])

  useEffect(() => {
    let cancelled = false
    fetchState()
      .then((state) => {
        if (cancelled) return
        if (state.theme === "light" || state.theme === "dark") setTheme(state.theme)
        if (state.channel && isKnownChannel(state.channel)) setChannel(state.channel)
        if (state.window === "24h" || state.window === "3d" || state.window === "7d") {
          setWindowValue(state.window)
        }
        if (state.language && isKnownLanguage(state.language)) setLanguage(state.language)
        if (state.bookmarks) setBookmarked(state.bookmarks)
        setHydrated(true)
      })
      .catch(() => {
        if (!cancelled) setHydrated(true)
      })
    return () => {
      cancelled = true
    }
  }, [setTheme])

  useEffect(() => {
    if (!hydrated) return
    const timer = window.setTimeout(() => {
      void saveState({
        theme,
        channel,
        window: windowValue,
        language,
        bookmarks: bookmarked,
      }).catch(() => {
        // The UI keeps working even if the state file cannot be written.
      })
    }, 250)
    return () => window.clearTimeout(timer)
  }, [hydrated, theme, channel, windowValue, language, bookmarked])

  useEffect(() => {
    setSelectedId(null)
    setFocusedIndex(-1)
  }, [primary, channel, windowValue, language, search])

  useEffect(() => {
    if (selectedId !== null && !selectedCard) setSelectedId(null)
  }, [selectedId, selectedCard])

  useEffect(() => {
    if (focusedIndex < 0) return
    const element = document.querySelector<HTMLElement>(`[data-feed-card][data-feed-index="${focusedIndex}"]`)
    if (!element) return
    element.focus({ preventScroll: true })
    element.scrollIntoView({ block: "nearest" })
  }, [focusedIndex])

  const openUrl = useCallback((url: string) => {
    window.open(url, "_blank", "noopener,noreferrer")
  }, [])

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

  const handleConnectClose = useCallback(() => setConnectOpen(false), [])
  const handleAISettingsClose = useCallback(() => setAiOpen(false), [])
  const handleAuthenticated = useCallback(() => {
    setConnectOpen(false)
    profileState.reload()
  }, [profileState])

  const refreshActive = useCallback(() => {
    if (feedEnabled) {
      feed.reload()
      return
    }
    if (primary === "saved") {
      setPrimary("home")
      feed.reload()
      return
    }
    if (primary === "digest") {
      setDigestNonce((value) => value + 1)
      return
    }
    setPersonalNonce((value) => value + 1)
    profileState.reload()
  }, [feed, feedEnabled, primary, profileState])

  useEffect(() => {
    function onKeyDown(event: KeyboardEvent) {
      if (aiOpen || connectOpen) return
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

      if (selectedCard) {
        if (event.key === "s" || event.key === "b") {
          event.preventDefault()
          toggleBookmark(selectedCard)
        } else if (event.key === "o") {
          event.preventDefault()
          openUrl(selectedCard.url)
        }
        return
      }

      if (event.key === "/") {
        event.preventDefault()
        searchInputRef.current?.focus()
        return
      }
      if (!["home", "following", "latest", "saved"].includes(primary)) return
      if (event.key === "j" || event.key === "ArrowDown") {
        event.preventDefault()
        if (visibleCards.length === 0) return
        setFocusedIndex((previous) => (previous < 0 ? 0 : Math.min(previous + 1, visibleCards.length - 1)))
        return
      }
      if (event.key === "k" || event.key === "ArrowUp") {
        event.preventDefault()
        if (visibleCards.length === 0) return
        setFocusedIndex((previous) => (previous < 0 ? 0 : Math.max(previous - 1, 0)))
        return
      }
      const focusedCard = focusedIndex >= 0 ? visibleCards[focusedIndex] : undefined
      if (!focusedCard) return
      if (event.key === "s" || event.key === "b") {
        event.preventDefault()
        toggleBookmark(focusedCard)
      } else if (event.key === "o") {
        event.preventDefault()
        openUrl(focusedCard.url)
      }
    }

    window.addEventListener("keydown", onKeyDown)
    return () => window.removeEventListener("keydown", onKeyDown)
  }, [paletteOpen, aiOpen, connectOpen, primary, visibleCards, focusedIndex, selectedCard, toggleBookmark, openUrl])

  useEffect(() => {
    const target = loadMoreRef.current
    if (!target || !feedEnabled || feed.status !== "ready" || !feed.hasMore || feed.loadingMore) return
    const observer = new IntersectionObserver(
      (entries) => {
        if (entries.some((entry) => entry.isIntersecting)) void loadMoreFeed()
      },
      { rootMargin: "720px 0px" },
    )
    observer.observe(target)
    return () => observer.disconnect()
  }, [feedEnabled, feed.status, feed.hasMore, feed.loadingMore, loadMoreFeed])

  const commands = useMemo<PaletteCommand[]>(() => {
    const items: PaletteCommand[] = [
      {
        id: "refresh",
        label: "刷新当前页面",
        hint: "R",
        icon: <RefreshCw aria-hidden="true" className="h-4 w-4" />,
        keywords: "refresh reload 刷新",
        run: refreshActive,
      },
      {
        id: "theme",
        label: theme === "dark" ? "切换到浅色模式" : "切换到深色模式",
        icon: theme === "dark" ? <Sun aria-hidden="true" className="h-4 w-4" /> : <Moon aria-hidden="true" className="h-4 w-4" />,
        keywords: "theme light dark 主题 深浅",
        run: toggleTheme,
      },
      {
        id: "ai-tools",
        label: "AI 分析工具…",
        icon: <Bot aria-hidden="true" className="h-4 w-4" />,
        keywords: "ai claude codex cli readme 分析 配置 工具",
        run: () => setAiOpen(true),
      },
      {
        id: "ai-digest",
        label: "AI 日报 · 插件",
        icon: <Newspaper aria-hidden="true" className="h-4 w-4" />,
        keywords: "digest daily ai 日报 晨报 插件",
        run: () => setPrimary("digest"),
      },
      {
        id: "home",
        label: "首页 · 推荐发现",
        icon: <Compass aria-hidden="true" className="h-4 w-4" />,
        keywords: "home discover feed 首页 发现",
        run: () => setPrimary("home"),
      },
      {
        id: "following",
        label: "关注动态",
        icon: <Users aria-hidden="true" className="h-4 w-4" />,
        keywords: "following feed 关注",
        run: () => setPrimary("following"),
      },
      {
        id: "latest",
        label: "最新开源项目",
        icon: <Sparkles aria-hidden="true" className="h-4 w-4" />,
        keywords: "latest new 最新",
        run: () => setPrimary("latest"),
      },
      {
        id: "saved",
        label: "打开收藏",
        hint: `${savedCards.length}`,
        icon: <Bookmark aria-hidden="true" className="h-4 w-4" />,
        keywords: "saved bookmark 收藏",
        run: () => setPrimary("saved"),
      },
      {
        id: "notifications",
        label: "通知",
        hint: profile?.unreadCount ? `${profile.unreadCount}` : undefined,
        icon: <Bell aria-hidden="true" className="h-4 w-4" />,
        keywords: "notifications inbox 通知",
        run: () => setPrimary("notifications"),
      },
      {
        id: "review",
        label: "待审 PR",
        icon: <GitPullRequest aria-hidden="true" className="h-4 w-4" />,
        keywords: "pull request review PR 审查",
        run: () => setPrimary("review"),
      },
      {
        id: "authored",
        label: "我的 PR",
        icon: <GitPullRequest aria-hidden="true" className="h-4 w-4" />,
        keywords: "pull request authored PR 我的",
        run: () => setPrimary("authored"),
      },
      {
        id: "issues",
        label: "Issue",
        icon: <CircleDot aria-hidden="true" className="h-4 w-4" />,
        keywords: "issue 议题",
        run: () => setPrimary("issues"),
      },
      {
        id: "repos",
        label: "仓库",
        icon: <FolderGit2 aria-hidden="true" className="h-4 w-4" />,
        keywords: "repos repositories 仓库",
        run: () => setPrimary("repos"),
      },
      {
        id: "focus-search",
        label: "聚焦搜索框",
        hint: "/",
        icon: <Search aria-hidden="true" className="h-4 w-4" />,
        keywords: "search find 搜索",
        run: () => window.setTimeout(() => searchInputRef.current?.focus(), 0),
      },
    ]
    if (!profile?.authenticated) {
      items.push({
        id: "connect",
        label: "连接 GitHub…",
        icon: <KeyRound aria-hidden="true" className="h-4 w-4" />,
        keywords: "login connect auth 登录 连接",
        run: () => setConnectOpen(true),
      })
    }
    return items
  }, [profile, refreshActive, savedCards.length, theme, toggleTheme])

  const onSearchFromPalette = useCallback((value: string) => {
    setPrimary("home")
    setSearchInput(value)
    setSearch(value)
  }, [])

  const feedTab: DiscoverTab = primary === "saved" ? "saved" : primary === "following" ? "following" : primary === "latest" ? "latest" : "home"
  const windowOption = WINDOWS.find((option) => option.value === windowValue) ?? WINDOWS[0]

  function contextCopy(): string {
    if (primary === "home") {
      return search ? `搜索「${search}」 · ${windowLabel(windowValue)}` : `${windowOption.hint} · 按 Star 排序`
    }
    if (primary === "latest") {
      return search ? `搜索「${search}」 · 按更新时间排序` : "最近有更新的开源项目 · 按更新时间排序"
    }
    if (primary === "following") {
      return `来自你关注的人 · 最近 ${windowOption.short}`
    }
    return "用折角收下的仓库，留到有空再看"
  }

  function countCopy(): string {
    if (primary === "saved") return `${visibleCards.length} 张`
    if (feed.status === "loading" && feed.cards.length === 0) return "正在翻…"
    if (feed.status === "error") return "读取失败"
    if (primary === "following") return `${visibleCards.length} 条动态`
    return `共 ${formatCompact(feed.total)} 个结果`
  }

  function emptyCopy(): { title: string; description: string; action: React.ReactNode } {
    if (primary === "saved") {
      if (savedCards.length === 0) {
        return {
          title: "还没有折角的卡片",
          description: "在信息流里点卡片右上的折角，或按 S，把想以后再看的东西留在这里。",
          action: (
            <Button variant="primary" onClick={() => setPrimary("home")}>
              去发现
            </Button>
          ),
        }
      }
      return {
        title: "收藏里没有匹配的项目",
        description: `没有名字、简介或标签命中「${search}」的收藏。`,
        action: (
          <Button variant="secondary" onClick={() => setSearchInput("")}>
            清空搜索
          </Button>
        ),
      }
    }
    if (primary === "following" && feed.authRequired) {
      return {
        title: "连接 GitHub，看看你关注的人在刷什么",
        description: feed.note ?? "关注动态需要 GitHub 登录。",
        action: (
          <Button variant="primary" onClick={() => setConnectOpen(true)}>
            连接 GitHub
          </Button>
        ),
      }
    }
    if (search) {
      return {
        title: `没有找到匹配「${search}」的项目`,
        description: "换个关键词，或试试别的频道与时间窗。",
        action: (
          <Button variant="secondary" onClick={() => setSearchInput("")}>
            清空搜索
          </Button>
        ),
      }
    }
    if (primary === "following") {
      return {
        title: "关注动态还是空的",
        description: feed.note ?? "你关注的人最近还没有新的 Star、Release 或新建仓库。",
        action: (
          <Button variant="secondary" onClick={() => setPrimary("home")}>
            回首页看看
          </Button>
        ),
      }
    }
    if (primary === "latest") {
      return {
        title: "这段时间还没有活跃的新仓库",
        description: feed.note ?? "换一个时间窗或语言，或者点刷新再试。",
        action: (
          <Button variant="secondary" onClick={() => feed.reload()}>
            刷新
          </Button>
        ),
      }
    }
    return {
      title: feed.authRequired ? "搜索限流了，连接 GitHub 提高额度" : "这个频道暂时没有新仓库",
      description: feed.authRequired ? feed.note ?? "匿名 GitHub 搜索限流是 10 次/分钟。" : feed.note ?? "换个频道、时间窗或语言，或者点刷新再试。",
      action: (
        <Button variant={feed.authRequired ? "primary" : "secondary"} onClick={() => (feed.authRequired ? setConnectOpen(true) : feed.reload())}>
          {feed.authRequired ? "连接 GitHub" : "刷新"}
        </Button>
      ),
    }
  }

  function renderDiscover() {
    const empty = emptyCopy()
    const showFeedState =
      feedEnabled && feed.status === "loading" && feed.cards.length === 0
        ? "loading"
        : feedEnabled && feed.status === "error"
          ? "error"
          : feedEnabled && feed.status === "ready" && feed.cards.length === 0
            ? "empty"
            : primary === "saved" && visibleCards.length === 0
              ? "empty"
              : "cards"
    const masonryLabel =
      primary === "saved" ? "收藏的仓库" : primary === "following" ? "关注动态" : "开源项目信息流"

    return (
      <div className="flex h-full min-h-0 flex-col">
        <DiscoverHeader
          tab={feedTab}
          channel={channel}
          onChannelChange={setChannel}
          windowValue={windowValue}
          onWindowChange={setWindowValue}
          language={language}
          onLanguageChange={setLanguage}
          search={searchInput}
          onSearchChange={setSearchInput}
          searchInputRef={searchInputRef}
        />

        <div className="rc-scroll min-h-0 flex-1 overflow-y-auto px-5 pb-8 pt-1 md:px-6">
          <div className="mx-auto w-full max-w-[1500px]">
            <div className="mb-3 flex flex-wrap items-center justify-between gap-x-3 gap-y-1 px-1 text-[var(--text-xs)] text-[var(--ink-muted)]">
              <span className="min-w-0 truncate">{contextCopy()}</span>
              <span className="flex shrink-0 items-center gap-2">
                {feedEnabled && feed.cached ? <Badge>缓存</Badge> : null}
                <span aria-live="polite" className="rc-tabular">
                  {countCopy()}
                </span>
                {feedEnabled && feed.updatedAt && feed.status !== "loading" ? (
                  <span className="rc-tabular">更新于 {formatClock(feed.updatedAt)}</span>
                ) : null}
              </span>
            </div>

            {showFeedState === "loading" ? (
              <FeedMasonry aria-label="正在加载">
                {Array.from({ length: 12 }, (_, index) => (
                  <FeedMasonryItem key={index}>
                    <PosterSkeleton index={index} />
                  </FeedMasonryItem>
                ))}
              </FeedMasonry>
            ) : null}

            {showFeedState === "error" ? (
              <EmptyState
                icon={<WifiOff aria-hidden="true" className="h-5 w-5" />}
                title="没能翻到 GitHub"
                description={feed.error ?? "请稍后再试。"}
                action={
                  <Button variant="primary" onClick={() => feed.reload()}>
                    重试
                  </Button>
                }
              />
            ) : null}

            {showFeedState === "empty" ? (
              <EmptyState
                icon={
                  primary === "saved" ? (
                    <Bookmark aria-hidden="true" className="h-5 w-5" />
                  ) : primary === "following" ? (
                    feed.authRequired ? (
                      <KeyRound aria-hidden="true" className="h-5 w-5" />
                    ) : (
                      <Users aria-hidden="true" className="h-5 w-5" />
                    )
                  ) : (
                    <SearchX aria-hidden="true" className="h-5 w-5" />
                  )
                }
                title={empty.title}
                description={empty.description}
                action={empty.action}
              />
            ) : null}

            {visibleCards.length > 0 ? (
              <>
                <FeedMasonry aria-label={masonryLabel}>
                  {visibleCards.map((card, index) => (
                    <FeedMasonryItem key={card.id} index={index}>
                      <PosterCard
                        index={index}
                        fullName={card.fullName}
                        owner={card.owner}
                        repoName={card.repoName}
                        title={card.hookTitle || card.description || card.repoName}
                        category={card.category}
                        language={card.language}
                        languageColor={languageColor(card.language)}
                        stars={card.stars}
                        coverUrl={mediaSrc(card.coverUrl)}
                        coverKind={card.coverKind}
                        ownerAvatarUrl={mediaSrc(card.ownerAvatar)}
                        reason={card.reason}
                        bookmarked={Boolean(bookmarked[card.id])}
                        focused={index === focusedIndex}
                        onOpen={() => setSelectedId(card.id)}
                        onBookmark={() => toggleBookmark(card)}
                        formatCount={formatCompact}
                      />
                    </FeedMasonryItem>
                  ))}
                </FeedMasonry>

                {feed.loadMoreError ? (
                  <div className="mt-2 flex flex-wrap items-center justify-center gap-3 py-3 text-[var(--text-sm)] text-[var(--status-danger)]">
                    <span>{feed.loadMoreError}</span>
                    <Button size="sm" variant="secondary" onClick={() => void feed.loadMore()}>
                      再试一次
                    </Button>
                  </div>
                ) : null}

                {feedEnabled && feed.hasMore ? (
                  <div ref={loadMoreRef} className="mt-2 flex flex-col items-center gap-1.5 py-6">
                    {feed.loadingMore ? (
                      <span className="flex items-center gap-2 text-[var(--text-xs)] text-[var(--ink-muted)]">
                        <RefreshCw aria-hidden="true" className="h-3.5 w-3.5 animate-spin" />
                        正在加载更多…
                      </span>
                    ) : (
                      <Button variant="ghost" size="sm" onClick={() => void feed.loadMore()}>
                        加载更多
                      </Button>
                    )}
                    <p className="text-[11px] text-[var(--ink-muted)]">继续往下，自动接上</p>
                  </div>
                ) : (
                  <p className="rc-tabular mt-2 py-6 text-center text-[var(--text-xs)] text-[var(--ink-muted)]">
                    共 {visibleCards.length} 个开源项目
                  </p>
                )}

                <div className="mt-3 flex flex-wrap items-center justify-center gap-x-4 gap-y-2 border-t border-[var(--border-subtle)] pt-4 text-[11px] text-[var(--ink-muted)]">
                  <span>
                    <kbd className="rc-mono">J</kbd> <kbd className="rc-mono">K</kbd> 移动
                  </span>
                  <span>
                    <kbd className="rc-mono">Enter</kbd> 详情
                  </span>
                  <span>
                    <kbd className="rc-mono">S</kbd> 收藏
                  </span>
                  <span>
                    <kbd className="rc-mono">O</kbd> 打开
                  </span>
                  <span>
                    <kbd className="rc-mono">⌘K</kbd> 命令与搜索
                  </span>
                </div>
              </>
            ) : null}
          </div>
        </div>
      </div>
    )
  }

  const personalTab = isPersonalPrimary(primary) ? primary : null
  const sidebarRefresh = () => refreshActive()
  const refreshing = (feedEnabled && feed.status === "loading") || (personalTab !== null && profileState.loading)

  return (
    <>
      <AppShellLayout
        sidebar={
          <Sidebar
            primary={primary}
            onPrimaryChange={setPrimary}
            unread={profile?.unreadCount ?? 0}
            profile={profile}
            profileLoading={profileState.loading}
            onProfileClick={() => (profile?.authenticated ? setPrimary("repos") : setConnectOpen(true))}
            theme={theme}
            onToggleTheme={toggleTheme}
            onRefresh={sidebarRefresh}
            refreshing={refreshing}
            onOpenAI={() => setAiOpen(true)}
            plugins={plugins}
          />
        }
      >
        {primary === "digest" ? (
          <DigestView
            refreshNonce={digestNonce}
            onOpenUrl={openUrl}
            onOpenSettings={() => setAiOpen(true)}
          />
        ) : personalTab ? (
          <PersonalView
            key={`${personalTab}-${personalNonce}`}
            tab={personalTab}
            profile={profile}
            profileLoading={profileState.loading}
            profileError={profileState.error}
            onProfileReload={profileState.reload}
            onOpenExternal={openUrl}
            onConnect={() => setConnectOpen(true)}
          />
        ) : (
          renderDiscover()
        )}
      </AppShellLayout>

      <PosterDetailModal
        card={selectedCard}
        bookmarked={selectedBookmarked}
        onClose={() => setSelectedId(null)}
        onToggleBookmark={toggleBookmark}
        onOpenExternal={(card) => openUrl(card.url)}
        onOpenAISettings={() => {
          setSelectedId(null)
          setAiOpen(true)
        }}
      />

      <CommandPalette
        open={paletteOpen}
        onClose={() => setPaletteOpen(false)}
        commands={commands}
        onSearch={onSearchFromPalette}
      />

      {connectOpen ? (
        <ConnectGitHubDialog
          onClose={handleConnectClose}
          onAuthenticated={handleAuthenticated}
          onUseExisting={() => {
            setConnectOpen(false)
            profileState.reload()
          }}
        />
      ) : null}

      {aiOpen ? <AISettingsDialog onClose={handleAISettingsClose} /> : null}
    </>
  )
}
