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
  LayoutDashboard,
  Languages,
  Moon,
  Newspaper,
  Palette,
  RefreshCw,
  Search,
  SearchX,
  Settings,
  Sparkles,
  Star,
  StickyNote,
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
  cn,
  useTheme,
  useToast,
} from "@redcat/ui"
import { CommandPalette, type PaletteCommand } from "./components/CommandPalette"
import { AISettingsDialog } from "./components/AISettingsDialog"
import { ConnectGitHubDialog } from "./components/ConnectGitHubDialog"
import { DigestView } from "./components/DigestView"
import { OverviewView } from "./components/OverviewView"
import { PaletteDialog } from "./components/PaletteDialog"
import { SettingsDialog } from "./components/SettingsDialog"
import { DiscoverHeader, type DiscoverTab } from "./components/DiscoverHeader"
import { PersonalView } from "./components/PersonalView"
import { PosterDetailModal } from "./components/PosterDetailModal"
import { QuickNoteBar } from "./components/QuickNoteBar"
import { Sidebar } from "./components/Sidebar"
import { LocalizedPosterCard } from "./components/LocalizedPosterCard"
import { ApiRequestError, applyUpdate, checkForUpdates, fetchPlugins, fetchProfile, fetchState, fetchUpdateStatus, logoutGitHub, mediaSrc, openExternal, saveState, setRepoStar } from "./lib/api"
import { applyAccentColor, normalizeAccent } from "./lib/accent"
import { CHANNELS, LANGUAGES, WINDOWS, windowLabel } from "./lib/filters"
import { cardCategoryLabel, cardReasonLabel, categoryLabel } from "./lib/display"
import { formatError, formatServerNote } from "./lib/errors"
import { formatClock, formatCompact, languageColor } from "./lib/format"
import type { AppState, DiscoverCard, DiscoverMode, DiscoverWindow, PersonalTab, PluginManifest, Primary, UpdateState } from "./lib/types"
import { useDiscoverFeed, type DiscoverQuery } from "./lib/useDiscover"
import { useGitHubProfile, useStarredFeed } from "./lib/useGitHub"
import { getUrlLocale, useI18n, type TFunction } from "./i18n"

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

function cardMatchesSearch(card: DiscoverCard, query: string, t: TFunction, note?: string): boolean {
  const q = query.trim().toLowerCase()
  if (!q) return true
  const haystack = [
    card.fullName,
    card.description,
    card.language,
    card.category,
    categoryLabel(card.category, t),
    cardReasonLabel(card.reason, t),
    note ?? "",
    ...(card.topics ?? []),
  ]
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
    description: "",
    version: "0.1.0",
    kind: "source",
    primary: "home",
    icon: "github",
    builtIn: true,
  },
  {
    id: "ai-digest",
    name: "AI Digest",
    description: "",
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
  const { locale, setLocale, toggleLocale, t } = useI18n()

  const [primary, setPrimary] = useState<Primary>("overview")
  const [channel, setChannel] = useState<string>(CHANNELS[0])
  const [windowValue, setWindowValue] = useState<DiscoverWindow>("24h")
  const [language, setLanguage] = useState("all")
  const [searchInput, setSearchInput] = useState("")
  const [search, setSearch] = useState("")
  const [bookmarked, setBookmarked] = useState<Record<string, DiscoverCard>>({})
  const [starredRepos, setStarredRepos] = useState<Record<string, boolean>>({})
  const [starringRepos, setStarringRepos] = useState<Record<string, boolean>>({})
  const [updateState, setUpdateState] = useState<UpdateState | null>(null)
  const [updateAction, setUpdateAction] = useState<"idle" | "checking" | "applying">("idle")
  const [notes, setNotes] = useState<Record<string, string>>({})
  const [pinnedRepos, setPinnedRepos] = useState<string[]>([])
  const [quickNoteCard, setQuickNoteCard] = useState<DiscoverCard | null>(null)
  const [hydrated, setHydrated] = useState(false)
  const [selectedId, setSelectedId] = useState<string | null>(null)
  const [focusedIndex, setFocusedIndex] = useState(-1)
  const [paletteOpen, setPaletteOpen] = useState(false)
  const [connectOpen, setConnectOpen] = useState(false)
  const [aiOpen, setAiOpen] = useState(false)
  const [personalNonce, setPersonalNonce] = useState(0)
  const [digestNonce, setDigestNonce] = useState(0)
  const [digestAutoRegenerate, setDigestAutoRegenerate] = useState(false)
  const [overviewNonce, setOverviewNonce] = useState(0)
  const [plugins, setPlugins] = useState<PluginManifest[]>(DEFAULT_PLUGINS)
  const [accentColor, setAccentColor] = useState("")
  const [githubClientId, setGithubClientId] = useState("")
  const [githubDisableGhCli, setGithubDisableGhCli] = useState(false)
  const [githubDisableAI, setGithubDisableAI] = useState(false)
  const [translationProvider, setTranslationProvider] = useState("bing")
  const [translationTargetLanguage, setTranslationTargetLanguage] = useState("auto")
  const [githubLoggingOut, setGithubLoggingOut] = useState(false)
  const [paletteDialogOpen, setPaletteDialogOpen] = useState(false)
  const [settingsOpen, setSettingsOpen] = useState(false)

  const searchInputRef = useRef<HTMLInputElement>(null)
  const loadMoreRef = useRef<HTMLDivElement | null>(null)
  const profileState = useGitHubProfile()
  const profile = profileState.data

  const feedMode: DiscoverMode = primary === "following" ? "following" : primary === "latest" ? "latest" : "home"
  const feedEnabled = FEED_PRIMARIES.includes(primary)
  const starredEnabled = primary === "starred"
  const query = useMemo<DiscoverQuery>(
    () => ({ mode: feedMode, window: windowValue, channel, language, search }),
    [feedMode, windowValue, channel, language, search],
  )
  const feed = useDiscoverFeed(query, feedEnabled)
  const starred = useStarredFeed(starredEnabled)
  const loadMoreFeed = feed.loadMore
  const loadMoreStarred = starred.loadMore

  const savedCards = useMemo(() => Object.values(bookmarked), [bookmarked])
  const pinOrder = useMemo(() => new Map(pinnedRepos.map((repo, index) => [repo, index])), [pinnedRepos])
  const sortPinnedFirst = useCallback(
    (cards: DiscoverCard[]) => {
      if (pinOrder.size === 0) return cards
      return [...cards].sort((a, b) => {
        const ra = pinOrder.get(a.fullName) ?? Number.MAX_SAFE_INTEGER
        const rb = pinOrder.get(b.fullName) ?? Number.MAX_SAFE_INTEGER
        return ra - rb
      })
    },
    [pinOrder],
  )
  const savedFiltered = useMemo(
    () => sortPinnedFirst(savedCards.filter((card) => cardMatchesSearch(card, search, t, notes[card.id]))),
    [savedCards, search, t, notes, sortPinnedFirst],
  )
  const starredFiltered = useMemo(
    () => sortPinnedFirst(starred.cards.filter((card) => cardMatchesSearch(card, search, t, notes[card.id]))),
    [starred.cards, search, t, notes, sortPinnedFirst],
  )
  const visibleCards = useMemo(
    () => (primary === "saved" ? savedFiltered : primary === "starred" ? starredFiltered : feedEnabled ? feed.cards : []),
    [primary, savedFiltered, starredFiltered, feedEnabled, feed.cards],
  )
  const selectedCard = selectedId
    ? (visibleCards.find((card) => card.id === selectedId) ?? bookmarked[selectedId] ?? starred.cards.find((card) => card.id === selectedId) ?? null)
    : null
  const selectedBookmarked = selectedCard ? Boolean(bookmarked[selectedCard.id]) : false
  const selectedStarred = selectedCard ? Boolean(starredRepos[selectedCard.fullName]) : false
  const selectedStarring = selectedCard ? Boolean(starringRepos[selectedCard.fullName]) : false

  useEffect(() => {
    applyAccentColor(accentColor, theme)
  }, [accentColor, theme])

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
    let restoredUpdateError = false
    fetchUpdateStatus()
      .then((state) => {
        restoredUpdateError = state.recovered === true
        if (!cancelled) setUpdateState(state)
      })
      .catch(() => {
        // Updater status is optional; settings can still check manually.
      })
    const timer = window.setTimeout(() => {
      if (restoredUpdateError) return
      checkForUpdates()
        .then((state) => {
          if (!cancelled) setUpdateState(state)
        })
        .catch(() => {
          // Silent startup check never interrupts the user.
        })
    }, 6000)
    return () => {
      cancelled = true
      window.clearTimeout(timer)
    }
  }, [])

  useEffect(() => {
    if (updateState?.status !== "downloading" && updateState?.status !== "installing") return
    const timer = window.setInterval(() => {
      fetchUpdateStatus()
        .then((state) => setUpdateState(state))
        .catch(() => {
          // Keep the last known update state until the app exits or responds.
        })
    }, 1000)
    return () => window.clearInterval(timer)
  }, [updateState?.status])

  const handleCheckUpdates = useCallback(async () => {
    if (updateAction !== "idle") return
    setUpdateAction("checking")
    try {
      setUpdateState(await checkForUpdates())
    } catch (err) {
      toast(formatError(err, t), { tone: "danger" })
    } finally {
      setUpdateAction("idle")
    }
  }, [updateAction, t, toast])

  const handleApplyUpdate = useCallback(async () => {
    if (updateAction !== "idle") return
    setUpdateAction("applying")
    try {
      setUpdateState(await applyUpdate())
    } catch (err) {
      toast(formatError(err, t), { tone: "danger" })
    } finally {
      setUpdateAction("idle")
    }
  }, [updateAction, t, toast])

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
        if (!getUrlLocale() && (state.locale === "zh" || state.locale === "en")) setLocale(state.locale)
        if (state.bookmarks) setBookmarked(state.bookmarks)
        if (state.notes) setNotes(state.notes)
        if (state.pinnedRepos) setPinnedRepos(state.pinnedRepos)
        if (state.accentColor) setAccentColor(normalizeAccent(state.accentColor))
        if (state.githubClientId) setGithubClientId(state.githubClientId)
        if (state.githubDisableGhCli) setGithubDisableGhCli(true)
        if (state.githubDisableAI) setGithubDisableAI(true)
        if (
          state.translationProvider === "bing" ||
          state.translationProvider === "google" ||
          state.translationProvider === "model"
        ) {
          setTranslationProvider(state.translationProvider)
        }
        if (state.translationTargetLanguage) setTranslationTargetLanguage(state.translationTargetLanguage)
        setHydrated(true)
      })
      .catch(() => {
        if (!cancelled) setHydrated(true)
      })
    return () => {
      cancelled = true
    }
  }, [setLocale, setTheme])

  const persistState = useCallback(
    (overrides: Partial<AppState> = {}) =>
      saveState({
        theme,
        channel,
        window: windowValue,
        language,
        locale,
        accentColor,
        githubClientId,
        githubDisableGhCli,
        githubDisableAI,
        translationProvider,
        translationTargetLanguage,
        bookmarks: bookmarked,
        notes,
        pinnedRepos,
        ...overrides,
      }),
    [
      theme,
      channel,
      windowValue,
      language,
      locale,
      accentColor,
      githubClientId,
      githubDisableGhCli,
      githubDisableAI,
      translationProvider,
      translationTargetLanguage,
      bookmarked,
      notes,
      pinnedRepos,
    ],
  )

  useEffect(() => {
    if (!hydrated) return
    const timer = window.setTimeout(() => {
      void persistState().catch(() => {
        // The UI keeps working even if the state file cannot be written.
      })
    }, 250)
    return () => window.clearTimeout(timer)
  }, [hydrated, persistState])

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
    void openExternal(url).catch(() => {
      window.open(url, "_blank", "noopener,noreferrer")
    })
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
      if (wasSaved) {
        setQuickNoteCard((current) => (current?.id === card.id ? null : current))
        toast(t("app.toastUnsaved"), { tone: "info" })
      } else {
        setQuickNoteCard(card)
      }
    },
    [bookmarked, t, toast],
  )

  const toggleStar = useCallback(
    async (repo: string) => {
      if (starringRepos[repo]) return
      const next = !starredRepos[repo]
      setStarredRepos((previous) => ({ ...previous, [repo]: next }))
      setStarringRepos((previous) => ({ ...previous, [repo]: true }))
      try {
        const result = await setRepoStar(repo, next)
        setStarredRepos((previous) => ({ ...previous, [repo]: result.starred }))
        if (result.starred) {
          const card =
            visibleCards.find((item) => item.fullName === repo) ??
            bookmarked[repo] ??
            starred.cards.find((item) => item.fullName === repo) ??
            null
          if (card) setQuickNoteCard(card)
        }
        toast(result.starred ? t("card.starSuccess", { repo }) : t("card.unstarSuccess", { repo }), { tone: "success" })
      } catch (err) {
        setStarredRepos((previous) => ({ ...previous, [repo]: !next }))
        if (err instanceof ApiRequestError && err.code === "github_auth_required") {
          setConnectOpen(true)
        }
        toast(formatError(err, t, "card.starFailed"), { tone: "danger" })
      } finally {
        setStarringRepos((previous) => {
          const copy = { ...previous }
          delete copy[repo]
          return copy
        })
      }
    },
    [bookmarked, starred.cards, starredRepos, starringRepos, t, toast, visibleCards],
  )

  const saveNote = useCallback(
    (card: DiscoverCard, raw: string) => {
      const trimmed = raw.trim()
      setNotes((previous) => {
        const next = { ...previous }
        if (trimmed) next[card.id] = trimmed
        else delete next[card.id]
        return next
      })
      toast(trimmed ? t("notes.toastSaved") : t("notes.toastCleared"), { tone: trimmed ? "success" : "info" })
    },
    [t, toast],
  )

  const togglePin = useCallback(
    (repo: string) => {
      const target = repo.trim()
      if (!target) return
      const wasPinned = pinnedRepos.includes(target)
      if (!wasPinned && pinnedRepos.length >= 24) {
        toast(t("pins.toastLimit"), { tone: "info" })
        return
      }
      setPinnedRepos((previous) =>
        previous.includes(target) ? previous.filter((item) => item !== target) : [target, ...previous],
      )
      toast(wasPinned ? t("pins.toastUnpinned") : t("pins.toastPinned"), { tone: wasPinned ? "info" : "success" })
    },
    [pinnedRepos, t, toast],
  )

  const openPinnedRepo = useCallback(
    (repo: string) => {
      const savedCard = bookmarked[repo]
      if (savedCard) {
        setPrimary("saved")
        setSearchInput("")
        setSearch("")
        window.setTimeout(() => setSelectedId(savedCard.id), 0)
        return
      }
      const starredCard = starred.cards.find((item) => item.fullName === repo)
      if (starredCard) {
        setPrimary("starred")
        setSearchInput("")
        setSearch("")
        window.setTimeout(() => setSelectedId(starredCard.id), 0)
        return
      }
      openUrl(`https://github.com/${repo}`)
    },
    [bookmarked, openUrl, starred.cards],
  )

  const handleConnectClose = useCallback(() => setConnectOpen(false), [])
  const handleAISettingsClose = useCallback(() => setAiOpen(false), [])
  const handleGithubAIChange = useCallback(
    (enabled: boolean) => {
      setGithubDisableAI(!enabled)
      persistState({ githubDisableAI: !enabled }).catch((err: unknown) => {
        toast(formatError(err, t), { tone: "danger" })
      })
    },
    [persistState, t, toast],
  )
  const handleAISettingsSaved = useCallback(() => setDigestAutoRegenerate(true), [])
  const handleDigestAutoRegenerateConsumed = useCallback(() => setDigestAutoRegenerate(false), [])
  const handleAuthenticated = useCallback(() => {
    setConnectOpen(false)
    profileState.reload()
    if (primary === "following") feed.reload()
  }, [feed, primary, profileState])

  const handleLogoutGitHub = useCallback(() => {
    if (githubLoggingOut || !profile?.authenticated) return
    if (profile.authSource === "env") {
      toast(t("settings.githubEnvNote"), { tone: "info" })
      return
    }
    setGithubLoggingOut(true)
    // An explicit sign-out clears the keychain token AND disables gh CLI
    // fallback in persisted state, otherwise gh would silently re-authenticate.
    setGithubDisableGhCli(true)
    persistState({ githubDisableGhCli: true })
      .then(() => logoutGitHub())
      .then(() => {
        toast(t("settings.githubLogoutDone"), { tone: "success" })
        profileState.reload()
      })
      .catch((err: unknown) => {
        toast(formatError(err, t), { tone: "danger" })
      })
      .finally(() => setGithubLoggingOut(false))
  }, [githubLoggingOut, persistState, profile, profileState, t, toast])

  const handleSaveGithubClientId = useCallback(
    async (value: string) => {
      const normalized = value.replace(/[^A-Za-z0-9._-]/g, "").slice(0, 80)
      setGithubClientId(normalized)
      await persistState({ githubClientId: normalized })
    },
    [persistState],
  )

  const handleUseExistingAuth = useCallback(async () => {
    try {
      // "Use existing local auth" must explicitly re-enable the gh CLI
      // fallback that a previous sign-out persisted as disabled.
      setGithubDisableGhCli(false)
      await persistState({ githubDisableGhCli: false })
      const next = await fetchProfile(true)
      profileState.reload()
      if (next.authenticated) {
        setConnectOpen(false)
        if (primary === "following") feed.reload()
        toast(t("connect.useExistingSuccess"), { tone: "success" })
      } else {
        toast(t("connect.useExistingFailed"), { tone: "danger" })
      }
    } catch (err) {
      toast(formatError(err, t), { tone: "danger" })
    }
  }, [feed, persistState, primary, profileState, t, toast])

  const refreshActive = useCallback(() => {
    if (primary === "overview") {
      setOverviewNonce((value) => value + 1)
      return
    }
    if (feedEnabled) {
      feed.reload()
      return
    }
    if (primary === "starred") {
      starred.reload()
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
  }, [feed, feedEnabled, primary, profileState, starred])

  useEffect(() => {
    function onKeyDown(event: KeyboardEvent) {
      if (aiOpen || connectOpen || paletteDialogOpen || settingsOpen) return
      if ((event.metaKey || event.ctrlKey) && event.key === "1") {
        event.preventDefault()
        setPrimary("overview")
        return
      }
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
      if (!["home", "following", "latest", "saved", "starred"].includes(primary)) return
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
  }, [paletteOpen, aiOpen, connectOpen, paletteDialogOpen, settingsOpen, primary, visibleCards, focusedIndex, selectedCard, toggleBookmark, openUrl])

  useEffect(() => {
    const target = loadMoreRef.current
    if (!target) return
    if (feedEnabled && feed.status === "ready" && feed.hasMore && !feed.loadingMore) {
      const observer = new IntersectionObserver(
        (entries) => {
          if (entries.some((entry) => entry.isIntersecting)) void loadMoreFeed()
        },
        { rootMargin: "720px 0px" },
      )
      observer.observe(target)
      return () => observer.disconnect()
    }
    if (starredEnabled && starred.status === "ready" && starred.hasMore && !starred.loadingMore && !search) {
      const observer = new IntersectionObserver(
        (entries) => {
          if (entries.some((entry) => entry.isIntersecting)) void loadMoreStarred()
        },
        { rootMargin: "720px 0px" },
      )
      observer.observe(target)
      return () => observer.disconnect()
    }
    return undefined
  }, [
    feedEnabled,
    feed.status,
    feed.hasMore,
    feed.loadingMore,
    loadMoreFeed,
    starredEnabled,
    starred.status,
    starred.hasMore,
    starred.loadingMore,
    loadMoreStarred,
    search,
  ])

  const commands = useMemo<PaletteCommand[]>(() => {
    const items: PaletteCommand[] = [
      {
        id: "workspace-overview",
        label: t("commands.overview"),
        hint: "⌘1",
        icon: <LayoutDashboard aria-hidden="true" className="h-4 w-4" />,
        keywords: "overview workspace dashboard home",
        run: () => setPrimary("overview"),
      },
      {
        id: "refresh",
        label: t("commands.refresh"),
        hint: "R",
        icon: <RefreshCw aria-hidden="true" className="h-4 w-4" />,
        keywords: "refresh reload",
        run: refreshActive,
      },
      {
        id: "theme",
        label: theme === "dark" ? t("commands.themeLight") : t("commands.themeDark"),
        icon: theme === "dark" ? <Sun aria-hidden="true" className="h-4 w-4" /> : <Moon aria-hidden="true" className="h-4 w-4" />,
        keywords: "theme light dark",
        run: toggleTheme,
      },
      {
        id: "language",
        label: locale === "zh" ? t("commands.switchToEnglish") : t("commands.switchToChinese"),
        icon: <Languages aria-hidden="true" className="h-4 w-4" />,
        keywords: "language locale i18n english chinese",
        run: toggleLocale,
      },
      {
        id: "ai-tools",
        label: t("commands.aiTools"),
        icon: <Bot aria-hidden="true" className="h-4 w-4" />,
        keywords: "ai claude codex cli readme analysis settings tools",
        run: () => setAiOpen(true),
      },
      {
        id: "settings",
        label: t("commands.settings"),
        icon: <Settings aria-hidden="true" className="h-4 w-4" />,
        keywords: "settings preferences appearance theme language palette color",
        run: () => setSettingsOpen(true),
      },
      {
        id: "palette",
        label: t("commands.palette"),
        icon: <Palette aria-hidden="true" className="h-4 w-4" />,
        keywords: "palette color accent appearance theme custom",
        run: () => setPaletteDialogOpen(true),
      },
      {
        id: "ai-digest",
        label: t("commands.aiDigest"),
        icon: <Newspaper aria-hidden="true" className="h-4 w-4" />,
        keywords: "digest daily ai plugin",
        run: () => setPrimary("digest"),
      },
      {
        id: "home",
        label: t("commands.home"),
        icon: <Compass aria-hidden="true" className="h-4 w-4" />,
        keywords: "home discover feed",
        run: () => setPrimary("home"),
      },
      {
        id: "following",
        label: t("commands.following"),
        icon: <Users aria-hidden="true" className="h-4 w-4" />,
        keywords: "following feed",
        run: () => setPrimary("following"),
      },
      {
        id: "latest",
        label: t("commands.latest"),
        icon: <Sparkles aria-hidden="true" className="h-4 w-4" />,
        keywords: "latest new",
        run: () => setPrimary("latest"),
      },
      {
        id: "saved",
        label: t("commands.saved"),
        hint: `${savedCards.length}`,
        icon: <Bookmark aria-hidden="true" className="h-4 w-4" />,
        keywords: "saved bookmark",
        run: () => setPrimary("saved"),
      },
      {
        id: "starred",
        label: t("commands.starred"),
        icon: <Star aria-hidden="true" className="h-4 w-4" />,
        keywords: "starred stars github favorites",
        run: () => setPrimary("starred"),
      },
      {
        id: "notifications",
        label: t("commands.notifications"),
        hint: profile?.unreadCount ? `${profile.unreadCount}` : undefined,
        icon: <Bell aria-hidden="true" className="h-4 w-4" />,
        keywords: "notifications inbox",
        run: () => setPrimary("notifications"),
      },
      {
        id: "review",
        label: t("commands.review"),
        icon: <GitPullRequest aria-hidden="true" className="h-4 w-4" />,
        keywords: "pull request review pr",
        run: () => setPrimary("review"),
      },
      {
        id: "authored",
        label: t("commands.authored"),
        icon: <GitPullRequest aria-hidden="true" className="h-4 w-4" />,
        keywords: "pull request authored pr",
        run: () => setPrimary("authored"),
      },
      {
        id: "issues",
        label: t("commands.issues"),
        icon: <CircleDot aria-hidden="true" className="h-4 w-4" />,
        keywords: "issue",
        run: () => setPrimary("issues"),
      },
      {
        id: "repos",
        label: t("commands.repos"),
        icon: <FolderGit2 aria-hidden="true" className="h-4 w-4" />,
        keywords: "repos repositories",
        run: () => setPrimary("repos"),
      },
      {
        id: "focus-search",
        label: t("commands.focusSearch"),
        hint: "/",
        icon: <Search aria-hidden="true" className="h-4 w-4" />,
        keywords: "search find",
        run: () => window.setTimeout(() => searchInputRef.current?.focus(), 0),
      },
    ]
    for (const [repoId, noteText] of Object.entries(notes)) {
      const trimmed = noteText.trim()
      if (!trimmed) continue
      const savedCard = bookmarked[repoId]
      const starredCard = starred.cards.find((item) => item.id === repoId)
      const knownCard = savedCard ?? starredCard
      items.push({
        id: `note:${repoId}`,
        label: `${repoId} · ${trimmed}`,
        hint: t("notes.paletteHint"),
        icon: <StickyNote aria-hidden="true" className="h-4 w-4 text-[var(--accent)]" />,
        keywords: `note remark memo ${repoId} ${trimmed}`,
        run: () => {
          if (savedCard) {
            setPrimary("saved")
            setSearchInput("")
            setSearch("")
            window.setTimeout(() => setSelectedId(savedCard.id), 0)
          } else if (knownCard) {
            setSelectedId(knownCard.id)
          } else {
            openUrl(`https://github.com/${repoId}`)
          }
        },
      })
    }
    if (!profile?.authenticated) {
      items.push({
        id: "connect",
        label: t("commands.connect"),
        icon: <KeyRound aria-hidden="true" className="h-4 w-4" />,
        keywords: "login connect auth",
        run: () => setConnectOpen(true),
      })
    }
    return items
  }, [bookmarked, locale, notes, openUrl, profile, refreshActive, savedCards.length, starred.cards, t, theme, toggleLocale, toggleTheme])

  const onSearchFromPalette = useCallback((value: string) => {
    setPrimary("home")
    setSearchInput(value)
    setSearch(value)
  }, [])

  const feedTab: DiscoverTab =
    primary === "saved"
      ? "saved"
      : primary === "starred"
        ? "starred"
        : primary === "following"
          ? "following"
          : primary === "latest"
            ? "latest"
            : "home"
  const windowOption = WINDOWS.find((option) => option.value === windowValue) ?? WINDOWS[0]

  function contextCopy(): string {
    if (primary === "home") {
      return search
        ? t("app.context.search", { query: search, window: windowLabel(windowValue, t) })
        : t("app.context.homeDefault", { hint: t(windowOption.hintKey) })
    }
    if (primary === "latest") {
      return search ? t("app.context.latestSearch", { query: search }) : t("app.context.latestDefault")
    }
    if (primary === "following") {
      return t("app.context.following", { window: t(windowOption.shortKey) })
    }
    if (primary === "starred") {
      return search ? t("app.context.starredSearch", { query: search }) : t("app.context.starred")
    }
    return t("app.context.saved")
  }

  function countCopy(): string {
    if (primary === "saved") return t("app.count.saved", { count: visibleCards.length })
    if (primary === "starred") {
      if (starred.status === "loading" && starred.cards.length === 0) return t("app.count.loading")
      if (starred.status === "error") return t("app.count.error")
      return t("app.count.starred", { count: visibleCards.length })
    }
    if (feed.status === "loading" && feed.cards.length === 0) return t("app.count.loading")
    if (feed.status === "error") return t("app.count.error")
    if (primary === "following") return t("app.count.following", { count: visibleCards.length })
    return t("app.count.results", { count: formatCompact(feed.total, locale) })
  }

  function emptyCopy(): { title: string; description: string; action: React.ReactNode } {
    if (primary === "starred") {
      if (!starred.authenticated) {
        return {
          title: t("app.empty.starredAuthTitle"),
          description: t("app.empty.starredAuthBody"),
          action: (
            <Button variant="primary" onClick={() => setConnectOpen(true)}>
              {t("common.connectGitHub")}
            </Button>
          ),
        }
      }
      if (starred.cards.length === 0) {
        return {
          title: t("app.empty.starredTitle"),
          description: t("app.empty.starredBody"),
          action: (
            <Button variant="primary" onClick={() => setPrimary("home")}>
              {t("app.empty.discover")}
            </Button>
          ),
        }
      }
      return {
        title: t("app.empty.starredNoMatchTitle"),
        description: t("app.empty.starredNoMatchBody", { query: search }),
        action: (
          <Button variant="secondary" onClick={() => setSearchInput("")}>
            {t("common.clearSearch")}
          </Button>
        ),
      }
    }
    if (primary === "saved") {
      if (savedCards.length === 0) {
        return {
          title: t("app.empty.savedTitle"),
          description: t("app.empty.savedBody"),
          action: (
            <Button variant="primary" onClick={() => setPrimary("home")}>
              {t("app.empty.discover")}
            </Button>
          ),
        }
      }
      return {
        title: t("app.empty.savedNoMatchTitle"),
        description: t("app.empty.savedNoMatchBody", { query: search }),
        action: (
          <Button variant="secondary" onClick={() => setSearchInput("")}>
            {t("common.clearSearch")}
          </Button>
        ),
      }
    }
    if (primary === "following" && feed.authRequired) {
      return {
        title: t("app.empty.followingAuthTitle"),
        description: formatServerNote(feed.note, t, t("app.empty.followingAuthBody")),
        action: (
          <Button variant="primary" onClick={() => setConnectOpen(true)}>
            {t("common.connectGitHub")}
          </Button>
        ),
      }
    }
    if (search) {
      return {
        title: t("app.empty.searchNoMatchTitle", { query: search }),
        description: t("app.empty.searchNoMatchBody"),
        action: (
          <Button variant="secondary" onClick={() => setSearchInput("")}>
            {t("common.clearSearch")}
          </Button>
        ),
      }
    }
    if (primary === "following") {
      return {
        title: t("app.empty.followingTitle"),
        description: formatServerNote(feed.note, t, t("app.empty.followingBody")),
        action: (
          <Button variant="secondary" onClick={() => setPrimary("home")}>
            {t("app.empty.backHome")}
          </Button>
        ),
      }
    }
    if (primary === "latest") {
      return {
        title: t("app.empty.latestTitle"),
        description: formatServerNote(feed.note, t, t("app.empty.latestBody")),
        action: (
          <Button variant="secondary" onClick={() => feed.reload()}>
            {t("common.refresh")}
          </Button>
        ),
      }
    }
    return {
      title: t(feed.authRequired ? "app.empty.rateLimitedTitle" : "app.empty.channelTitle"),
      description: formatServerNote(
        feed.note,
        t,
        t(feed.authRequired ? "app.empty.rateLimitedBody" : "app.empty.channelBody"),
      ),
      action: (
        <Button variant={feed.authRequired ? "primary" : "secondary"} onClick={() => (feed.authRequired ? setConnectOpen(true) : feed.reload())}>
          {t(feed.authRequired ? "common.connectGitHub" : "common.refresh")}
        </Button>
      ),
    }
  }

  function renderDiscover() {
    const empty = emptyCopy()
    const activeError = starredEnabled ? starred.error : feed.error
    const activeReload = starredEnabled ? starred.reload : feed.reload
    const activeHasMore = starredEnabled ? starred.hasMore && !search : feedEnabled && feed.hasMore
    const activeLoadingMore = starredEnabled ? starred.loadingMore : feed.loadingMore
    const activeLoadMoreError = starredEnabled ? starred.loadMoreError : feed.loadMoreError
    const activeLoadMore = starredEnabled ? starred.loadMore : feed.loadMore
    const showFeedState =
      (feedEnabled && feed.status === "loading" && feed.cards.length === 0) ||
      (starredEnabled && starred.status === "loading" && starred.cards.length === 0)
        ? "loading"
        : (feedEnabled && feed.status === "error") || (starredEnabled && starred.status === "error")
          ? "error"
          : (feedEnabled && feed.status === "ready" && feed.cards.length === 0) ||
              (starredEnabled && starred.status === "ready" && visibleCards.length === 0)
            ? "empty"
            : primary === "saved" && visibleCards.length === 0
              ? "empty"
              : "cards"
    const masonryLabel =
      primary === "saved"
        ? t("app.masonry.saved")
        : primary === "starred"
          ? t("app.masonry.starred")
          : primary === "following"
            ? t("app.masonry.following")
            : t("app.masonry.feed")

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
                {feedEnabled && feed.cached ? <Badge>{t("app.cached")}</Badge> : null}
                <span aria-live="polite" className="rc-tabular">
                  {countCopy()}
                </span>
                {feedEnabled && feed.updatedAt && feed.status !== "loading" ? (
                  <span className="rc-tabular">{t("app.updatedAt", { time: formatClock(feed.updatedAt, locale) })}</span>
                ) : null}
              </span>
            </div>

            {showFeedState === "loading" ? (
              <FeedMasonry aria-label={t("app.loadingAria")}>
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
                title={t("app.errorTitle")}
                description={formatServerNote(activeError, t, t("app.errorBody"))}
                action={
                  <Button variant="primary" onClick={() => activeReload()}>
                    {t("common.retry")}
                  </Button>
                }
              />
            ) : null}

            {showFeedState === "empty" ? (
              <EmptyState
                icon={
                  primary === "saved" ? (
                    <Bookmark aria-hidden="true" className="h-5 w-5" />
                  ) : primary === "starred" ? (
                    !starred.authenticated ? (
                      <KeyRound aria-hidden="true" className="h-5 w-5" />
                    ) : (
                      <Star aria-hidden="true" className="h-5 w-5" />
                    )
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
                      <LocalizedPosterCard
                        index={index}
                        fullName={card.fullName}
                        owner={card.owner}
                        repoName={card.repoName}
                        title={card.hookTitle || card.description || card.repoName}
                        category={cardCategoryLabel(card.category, t)}
                        language={card.language}
                        languageColor={languageColor(card.language)}
                        stars={card.stars}
                        coverUrl={mediaSrc(card.coverUrl)}
                        coverKind={card.coverKind}
                        ownerAvatarUrl={mediaSrc(card.ownerAvatar)}
                        reason={cardReasonLabel(card.reason, t)}
                        note={notes[card.id]}
                        pinned={pinOrder.has(card.fullName)}
                        bookmarked={Boolean(bookmarked[card.id])}
                        focused={index === focusedIndex}
                        starred={Boolean(starredRepos[card.fullName])}
                        starring={Boolean(starringRepos[card.fullName])}
                        onOpen={() => setSelectedId(card.id)}
                        onBookmark={() => toggleBookmark(card)}
                        onStar={() => void toggleStar(card.fullName)}
                        formatCount={(value) => formatCompact(value, locale)}
                      />
                    </FeedMasonryItem>
                  ))}
                </FeedMasonry>

                {activeLoadMoreError ? (
                  <div className="mt-2 flex flex-wrap items-center justify-center gap-3 py-3 text-[var(--text-sm)] text-[var(--status-danger)]">
                    <span>{activeLoadMoreError}</span>
                    <Button size="sm" variant="secondary" onClick={() => void activeLoadMore()}>
                      {t("app.tryAgain")}
                    </Button>
                  </div>
                ) : null}

                {activeHasMore ? (
                  <div ref={loadMoreRef} className="mt-2 flex flex-col items-center gap-1.5 py-6">
                    {activeLoadingMore ? (
                      <span className="flex items-center gap-2 text-[var(--text-xs)] text-[var(--ink-muted)]">
                        <RefreshCw aria-hidden="true" className="h-3.5 w-3.5 animate-spin" />
                        {t("app.loadingMore")}
                      </span>
                    ) : (
                      <Button variant="ghost" size="sm" onClick={() => void activeLoadMore()}>
                        {t("app.loadMore")}
                      </Button>
                    )}
                    <p className="text-[11px] text-[var(--ink-muted)]">{t("app.autoLoadHint")}</p>
                  </div>
                ) : (
                  <p className="rc-tabular mt-2 py-6 text-center text-[var(--text-xs)] text-[var(--ink-muted)]">
                    {t("app.count.projects", { count: visibleCards.length })}
                  </p>
                )}

                <div className="mt-3 flex flex-wrap items-center justify-center gap-x-4 gap-y-2 border-t border-[var(--border-subtle)] pt-4 text-[11px] text-[var(--ink-muted)]">
                  <span>
                    <kbd className="rc-mono">J</kbd> <kbd className="rc-mono">K</kbd> {t("app.shortcutMove")}
                  </span>
                  <span>
                    <kbd className="rc-mono">Enter</kbd> {t("app.shortcutDetails")}
                  </span>
                  <span>
                    <kbd className="rc-mono">S</kbd> {t("app.shortcutSave")}
                  </span>
                  <span>
                    <kbd className="rc-mono">O</kbd> {t("app.shortcutOpen")}
                  </span>
                  <span>
                    <kbd className="rc-mono">⌘K</kbd> {t("app.shortcutCommands")}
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
            onOpenSettings={() => setSettingsOpen(true)}
            plugins={plugins}
          />
        }
      >
        {primary === "overview" ? (
          <OverviewView
            refreshNonce={overviewNonce}
            profile={profile}
            profileLoading={profileState.loading}
            plugins={plugins}
            savedCount={savedCards.length}
            pinnedRepos={pinnedRepos}
            notes={notes}
            locale={locale}
            onNavigate={setPrimary}
            onOpenPinnedRepo={openPinnedRepo}
            onOpenAI={() => setAiOpen(true)}
            onConnect={() => setConnectOpen(true)}
          />
        ) : primary === "digest" ? (
          <DigestView
            refreshNonce={digestNonce}
            onOpenUrl={openUrl}
            onOpenSettings={() => setAiOpen(true)}
            autoRegenerate={digestAutoRegenerate}
            onAutoRegenerateConsumed={handleDigestAutoRegenerateConsumed}
            starredRepos={starredRepos}
            starringRepos={starringRepos}
            onToggleStar={(repo) => void toggleStar(repo)}
          />
        ) : personalTab ? (
          <PersonalView
            key={`${personalTab}-${personalNonce}`}
            tab={personalTab}
            profile={profile}
            profileLoading={profileState.loading}
            profileError={profileState.error}
            pinnedRepos={pinnedRepos}
            onTogglePin={togglePin}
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
        starred={selectedStarred}
        starring={selectedStarring}
        pinned={selectedCard ? pinOrder.has(selectedCard.fullName) : false}
        note={selectedCard ? (notes[selectedCard.id] ?? "") : ""}
        onClose={() => setSelectedId(null)}
        onToggleBookmark={toggleBookmark}
        onToggleStar={(card) => void toggleStar(card.fullName)}
        onTogglePin={(card) => togglePin(card.fullName)}
        onSaveNote={saveNote}
        onOpenExternal={(card) => openUrl(card.url)}
        translationProvider={translationProvider}
        translationTargetLanguage={
          translationTargetLanguage === "auto" ? (locale === "zh" ? "zh-CN" : "en") : translationTargetLanguage
        }
        onOpenAISettings={() => {
          setSelectedId(null)
          setAiOpen(true)
        }}
      />

      <QuickNoteBar
        card={quickNoteCard}
        initialNote={quickNoteCard ? (notes[quickNoteCard.id] ?? "") : ""}
        onSave={saveNote}
        onDismiss={() => setQuickNoteCard(null)}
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
          githubClientId={githubClientId}
          onSaveGithubClientId={handleSaveGithubClientId}
          currentLogin={profile?.authenticated ? profile.login : undefined}
          onUseExisting={() => void handleUseExistingAuth()}
        />
      ) : null}

      {aiOpen ? <AISettingsDialog onClose={handleAISettingsClose} onSaved={handleAISettingsSaved} /> : null}
      {settingsOpen ? (
        <SettingsDialog
          theme={theme}
          onThemeChange={setTheme}
          locale={locale}
          onLocaleChange={setLocale}
          accentColor={accentColor}
          githubLogin={profile?.authenticated ? profile.login : undefined}
          githubAuthSource={profile?.authSource}
          githubClientId={githubClientId}
          onGithubClientIdChange={setGithubClientId}
          githubLoggingOut={githubLoggingOut}
          githubAIEnabled={!githubDisableAI}
          onGithubAIChange={handleGithubAIChange}
          translationProvider={translationProvider}
          onTranslationProviderChange={setTranslationProvider}
          translationTargetLanguage={translationTargetLanguage}
          onTranslationTargetLanguageChange={setTranslationTargetLanguage}
          updateState={updateState}
          updateBusy={updateAction !== "idle"}
          onCheckUpdates={() => void handleCheckUpdates()}
          onApplyUpdate={() => void handleApplyUpdate()}
          onOpenGitHub={() => {
            setSettingsOpen(false)
            setConnectOpen(true)
          }}
          onLogoutGitHub={handleLogoutGitHub}
          refreshing={refreshing}
          onClose={() => setSettingsOpen(false)}
          onOpenPalette={() => {
            setSettingsOpen(false)
            setPaletteDialogOpen(true)
          }}
          onOpenAI={() => {
            setSettingsOpen(false)
            setAiOpen(true)
          }}
          onRefresh={() => {
            setSettingsOpen(false)
            refreshActive()
          }}
        />
      ) : null}
      {paletteDialogOpen ? (
        <PaletteDialog
          current={accentColor}
          onClose={() => setPaletteDialogOpen(false)}
          onSave={(next) => {
            setAccentColor(next)
            toast(next ? t("palette.toastSaved") : t("palette.toastDefault"), { tone: "success" })
          }}
        />
      ) : null}
    </>
  )
}
