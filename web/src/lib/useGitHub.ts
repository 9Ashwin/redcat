import { useCallback, useEffect, useState } from "react"
import {
  ApiRequestError,
  fetchIssues,
  fetchNotifications,
  fetchProfile,
  fetchPulls,
  fetchRepos,
} from "./api"
import type {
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

function errorText(error: unknown): string {
  if (error instanceof ApiRequestError) return error.message
  if (error instanceof Error) return error.message
  return "请求失败，请稍后重试。"
}

export function useGitHubProfile() {
  const [state, setState] = useState<Resource<GitHubProfile>>({ data: null, loading: true, error: null })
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
          setState((previous) => ({ ...previous, loading: false, error: errorText(error) }))
        }
      })
    return () => {
      cancelled = true
    }
  }, [tick])

  const reload = useCallback(() => setTick((value) => value + 1), [])
  return { ...state, reload }
}

export function useNotifications(enabled: boolean) {
  const [state, setState] = useState<Resource<NotificationsResponse>>({ data: null, loading: false, error: null })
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
          setState((previous) => ({ ...previous, loading: false, error: errorText(error) }))
        }
      })
    return () => {
      cancelled = true
    }
  }, [enabled, tick])

  const reload = useCallback(() => setTick((value) => value + 1), [])
  return { ...state, reload }
}

export function usePulls(filter: "review" | "authored", enabled: boolean) {
  const [state, setState] = useState<Resource<PullsResponse>>({ data: null, loading: false, error: null })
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
          setState((previous) => ({ ...previous, loading: false, error: errorText(error) }))
        }
      })
    return () => {
      cancelled = true
    }
  }, [enabled, filter, tick])

  const reload = useCallback(() => setTick((value) => value + 1), [])
  return { ...state, reload }
}

export function useIssues(enabled: boolean) {
  const [state, setState] = useState<Resource<IssuesResponse>>({ data: null, loading: false, error: null })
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
          setState((previous) => ({ ...previous, loading: false, error: errorText(error) }))
        }
      })
    return () => {
      cancelled = true
    }
  }, [enabled, tick])

  const reload = useCallback(() => setTick((value) => value + 1), [])
  return { ...state, reload }
}

export function useRepos(enabled: boolean) {
  const [state, setState] = useState<Resource<ReposResponse>>({ data: null, loading: false, error: null })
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
          setState((previous) => ({ ...previous, loading: false, error: errorText(error) }))
        }
      })
    return () => {
      cancelled = true
    }
  }, [enabled, tick])

  const reload = useCallback(() => setTick((value) => value + 1), [])
  return { ...state, reload }
}
