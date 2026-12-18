import { useCallback, useEffect, useRef, useState } from "react"
import { ApiRequestError, fetchDiscover } from "./api"
import type { DiscoverCard, DiscoverMode, DiscoverWindow } from "./types"

export interface DiscoverQuery {
  mode: DiscoverMode
  window: DiscoverWindow
  channel: string
  language: string
  search: string
}

export interface DiscoverState {
  status: "loading" | "ready" | "error"
  cards: DiscoverCard[]
  page: number
  total: number
  hasMore: boolean
  loadingMore: boolean
  error: string | null
  loadMoreError: string | null
  updatedAt: string | null
  cached: boolean
  note: string | null
  authRequired: boolean
}

function initialState(): DiscoverState {
  return {
    status: "loading",
    cards: [],
    page: 1,
    total: 0,
    hasMore: false,
    loadingMore: false,
    error: null,
    loadMoreError: null,
    updatedAt: null,
    cached: false,
    note: null,
    authRequired: false,
  }
}

function messageOf(error: unknown): string {
  if (error instanceof ApiRequestError) return error.message
  if (error instanceof Error) return error.message || "出错了，请稍后重试。"
  return "出错了，请稍后重试。"
}

export function useDiscoverFeed(query: DiscoverQuery, enabled = true) {
  const { mode, window: windowKey, channel, language, search } = query
  const [state, setState] = useState<DiscoverState>(initialState)
  const [tick, setTick] = useState(0)
  const seq = useRef(0)
  const loadingMoreRef = useRef(false)

  useEffect(() => {
    const controller = new AbortController()
    const id = ++seq.current
    loadingMoreRef.current = false
    if (!enabled) {
      return () => controller.abort()
    }
    setState(initialState())

    fetchDiscover(
      { mode, window: windowKey, channel, language, search, page: 1, refresh: tick > 0 },
      controller.signal,
    )
      .then((response) => {
        if (id !== seq.current) return
        setState({
          status: "ready",
          cards: response.cards,
          page: response.page,
          total: response.total,
          hasMore: response.hasMore,
          loadingMore: false,
          error: null,
          loadMoreError: null,
          updatedAt: response.updatedAt,
          cached: Boolean(response.cached),
          note: response.note ?? null,
          authRequired: Boolean(response.authRequired),
        })
      })
      .catch((error: unknown) => {
        if (controller.signal.aborted || id !== seq.current) return
        setState((previous) => ({
          ...previous,
          status: "error",
          loadingMore: false,
          error: messageOf(error),
        }))
      })

    return () => controller.abort()
  }, [enabled, mode, windowKey, channel, language, search, tick])

  const loadMore = useCallback(async () => {
    if (!enabled || loadingMoreRef.current || state.status !== "ready" || !state.hasMore) return
    loadingMoreRef.current = true
    const id = seq.current
    const nextPage = state.page + 1
    setState((previous) => ({ ...previous, loadingMore: true, loadMoreError: null }))

    try {
      const response = await fetchDiscover({ mode, window: windowKey, channel, language, search, page: nextPage })
      if (id !== seq.current) return
      setState((previous) => {
        const seen = new Set(previous.cards.map((card) => card.id))
        const fresh = response.cards.filter((card) => !seen.has(card.id))
        return {
          ...previous,
          cards: [...previous.cards, ...fresh],
          page: response.page,
          total: response.total,
          hasMore: response.hasMore,
          loadingMore: false,
          loadMoreError: null,
          updatedAt: response.updatedAt,
          cached: Boolean(response.cached),
          note: response.note ?? null,
          authRequired: Boolean(response.authRequired),
        }
      })
    } catch (error: unknown) {
      if (id !== seq.current) return
      setState((previous) => ({
        ...previous,
        loadingMore: false,
        loadMoreError: messageOf(error),
      }))
    } finally {
      loadingMoreRef.current = false
    }
  }, [enabled, mode, windowKey, channel, language, search, state.status, state.hasMore, state.page])

  const reload = useCallback(() => setTick((value) => value + 1), [])

  return { ...state, loadMore, reload }
}
