import { useCallback, useEffect, useState } from "react"
import { useI18n } from "../i18n"
import {
  fetchIssues,
  fetchNotifications,
  fetchProfile,
  fetchPulls,
  fetchRepos,
} from "./api"
import { formatError } from "./errors"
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
