import { useCallback, useEffect, useState } from "react"
import { useI18n } from "../i18n"
import {
  fetchIssues,
  fetchNotifications,
  fetchProfile,
  fetchPulls,
  fetchRepos,
  fetchStarred,
} from "./api"
import { formatError } from "./errors"
import type {
  DiscoverCard,
  GitHubProfile,
  IssuesResponse,
  NotificationsResponse,
  PullsResponse,
  ReposResponse,
} from "./types"

export interface Resource<T> {
  data: T | null
  loading: boolean
  error: string | null
}

interface ResourceState<T> {
  data: T | null
  loading: boolean
  error: unknown
}

function initialResource<T>(): ResourceState<T> {
  return { data: null, loading: false, error: null }
}

function localizeResource<T>(state: ResourceState<T>, t: ReturnType<typeof useI18n>["t"]): Resource<T> {
  return {
    data: state.data,
    loading: state.loading,
    error: state.error == null ? null : formatError(state.error, t),
  }
}

export function useGitHubProfile() {
  const { t } = useI18n()
  const [state, setState] = useState<ResourceState<GitHubProfile>>({ data: null, loading: true, error: null })
  const [tick, setTick] = useState(0)

  useEffect(() => {
    let cancelled = false
    setState((previous) => ({ ...previous, loading: true, error: null }))
    fetchProfile(tick > 0)
      .then((profile) => {
        if (!cancelled) setState({ data: profile, loading: false, error: null })
      })
      .catch((error: unknown) => {
        if (!cancelled) {
          setState((previous) => ({ ...previous, loading: false, error }))
        }
      })
    return () => {
      cancelled = true
    }
  }, [tick])

  const reload = useCallback(() => setTick((value) => value + 1), [])
  return { ...localizeResource(state, t), reload }
}

export function useNotifications(enabled: boolean) {
  const { t } = useI18n()
  const [state, setState] = useState<ResourceState<NotificationsResponse>>(initialResource)
  const [tick, setTick] = useState(0)

  useEffect(() => {
    if (!enabled) return
    let cancelled = false
    setState((previous) => ({ ...previous, loading: true, error: null }))
    fetchNotifications(30, tick > 0)
      .then((response) => {
        if (!cancelled) setState({ data: response, loading: false, error: null })
      })
      .catch((error: unknown) => {
        if (!cancelled) {
          setState((previous) => ({ ...previous, loading: false, error }))
        }
      })
    return () => {
      cancelled = true
    }
  }, [enabled, tick])

  const reload = useCallback(() => setTick((value) => value + 1), [])
  return { ...localizeResource(state, t), reload }
}

export function usePulls(filter: "review" | "authored", enabled: boolean) {
  const { t } = useI18n()
  const [state, setState] = useState<ResourceState<PullsResponse>>(initialResource)
  const [tick, setTick] = useState(0)

  useEffect(() => {
    if (!enabled) return
    let cancelled = false
    setState((previous) => ({ ...previous, loading: true, error: null }))
    fetchPulls(filter, tick > 0)
      .then((response) => {
        if (!cancelled) setState({ data: response, loading: false, error: null })
      })
      .catch((error: unknown) => {
        if (!cancelled) {
          setState((previous) => ({ ...previous, loading: false, error }))
        }
      })
    return () => {
      cancelled = true
    }
  }, [enabled, filter, tick])

  const reload = useCallback(() => setTick((value) => value + 1), [])
  return { ...localizeResource(state, t), reload }
}

export function useIssues(enabled: boolean) {
  const { t } = useI18n()
  const [state, setState] = useState<ResourceState<IssuesResponse>>(initialResource)
  const [tick, setTick] = useState(0)

  useEffect(() => {
    if (!enabled) return
    let cancelled = false
    setState((previous) => ({ ...previous, loading: true, error: null }))
    fetchIssues(tick > 0)
      .then((response) => {
        if (!cancelled) setState({ data: response, loading: false, error: null })
      })
      .catch((error: unknown) => {
        if (!cancelled) {
          setState((previous) => ({ ...previous, loading: false, error }))
        }
      })
    return () => {
      cancelled = true
    }
  }, [enabled, tick])

  const reload = useCallback(() => setTick((value) => value + 1), [])
  return { ...localizeResource(state, t), reload }
}

export function useRepos(enabled: boolean) {
  const { t } = useI18n()
  const [state, setState] = useState<ResourceState<ReposResponse>>(initialResource)
  const [tick, setTick] = useState(0)

  useEffect(() => {
    if (!enabled) return
    let cancelled = false
    setState((previous) => ({ ...previous, loading: true, error: null }))
    fetchRepos(tick > 0)
      .then((response) => {
        if (!cancelled) setState({ data: response, loading: false, error: null })
      })
      .catch((error: unknown) => {
        if (!cancelled) {
          setState((previous) => ({ ...previous, loading: false, error }))
        }
      })
    return () => {
      cancelled = true
    }
  }, [enabled, tick])

  const reload = useCallback(() => setTick((value) => value + 1), [])
  return { ...localizeResource(state, t), reload }
}

export interface StarredFeedState {
  status: "idle" | "loading" | "ready" | "error"
  cards: DiscoverCard[]
  page: number
  hasMore: boolean
  loadingMore: boolean
  loadMoreError: string | null
  authenticated: boolean
  error: string | null
  reload: () => void
  loadMore: () => Promise<void>
}

export function useStarredFeed(enabled: boolean): StarredFeedState {
  const { t } = useI18n()
  const [status, setStatus] = useState<"idle" | "loading" | "ready" | "error">("idle")
  const [cards, setCards] = useState<DiscoverCard[]>([])
  const [page, setPage] = useState(1)
  const [hasMore, setHasMore] = useState(false)
  const [loadingMore, setLoadingMore] = useState(false)
  const [loadMoreError, setLoadMoreError] = useState<unknown>(null)
  const [authenticated, setAuthenticated] = useState(true)
  const [error, setError] = useState<unknown>(null)
  const [tick, setTick] = useState(0)

  useEffect(() => {
    if (!enabled) return
    const controller = new AbortController()
    setStatus("loading")
    setError(null)
    setLoadMoreError(null)
    fetchStarred(1, 24, tick > 0, controller.signal)
      .then((response) => {
        if (controller.signal.aborted) return
        setAuthenticated(response.authenticated)
        if (response.error && response.authenticated) {
          setError(response.error)
          setCards([])
          setHasMore(false)
          setStatus("error")
          return
        }
        setCards(response.items ?? [])
        setPage(response.page || 1)
        setHasMore(Boolean(response.hasMore))
        setStatus("ready")
      })
      .catch((err: unknown) => {
        if (controller.signal.aborted) return
        setError(err)
        setStatus("error")
      })
    return () => controller.abort()
  }, [enabled, tick])

  const loadMore = useCallback(async () => {
    if (!enabled || loadingMore || !hasMore || !authenticated) return
    setLoadingMore(true)
    setLoadMoreError(null)
    const nextPage = page + 1
    try {
      const response = await fetchStarred(nextPage, 24, false)
      setAuthenticated(response.authenticated)
      if (response.error) {
        setLoadMoreError(response.error)
        return
      }
      setCards((previous) => {
        const seen = new Set(previous.map((item) => item.id))
        const merged = [...previous]
        for (const item of response.items ?? []) {
          if (!seen.has(item.id)) {
            seen.add(item.id)
            merged.push(item)
          }
        }
        return merged
      })
      setPage(response.page || nextPage)
      setHasMore(Boolean(response.hasMore))
    } catch (err: unknown) {
      setLoadMoreError(err)
    } finally {
      setLoadingMore(false)
    }
  }, [authenticated, enabled, hasMore, loadingMore, page])

  const reload = useCallback(() => setTick((value) => value + 1), [])

  return {
    status,
    cards,
    page,
    hasMore,
    loadingMore,
    loadMoreError: loadMoreError == null ? null : formatError(loadMoreError, t),
    authenticated,
    error: error == null ? null : formatError(error, t),
    reload,
    loadMore,
  }
}
