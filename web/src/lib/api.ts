import type { DiscoverResponse, DiscoverWindow } from "./types"

const TOKEN_KEY = "redcat.apiToken"

function bootstrapToken(): string {
  if (typeof window === "undefined") return ""
  try {
    const url = new URL(window.location.href)
    const fromUrl = url.searchParams.get("token")
    if (fromUrl) {
      sessionStorage.setItem(TOKEN_KEY, fromUrl)
      url.searchParams.delete("token")
      window.history.replaceState({}, "", url.pathname + url.search + url.hash)
      return fromUrl
    }
    return sessionStorage.getItem(TOKEN_KEY) ?? ""
  } catch {
    return ""
  }
}

const apiToken = bootstrapToken()

export class ApiRequestError extends Error {
  readonly status: number
  readonly code: string

  constructor(message: string, status: number, code: string) {
    super(message)
    this.name = "ApiRequestError"
    this.status = status
    this.code = code
  }
}

async function request<T>(path: string, signal?: AbortSignal): Promise<T> {
  let response: Response
  try {
    response = await fetch(path, {
      signal,
      headers: apiToken ? { Authorization: `Bearer ${apiToken}` } : undefined,
    })
  } catch (error) {
    if (error instanceof DOMException && error.name === "AbortError") throw error
    throw new ApiRequestError("连接不到本地 host，请确认 redcat 还在运行。", 0, "network")
  }

  if (!response.ok) {
    let code = "http_" + response.status
    let message = `请求失败（${response.status}）`
    try {
      const payload = (await response.json()) as { error?: { code?: string; message?: string } }
      if (payload.error?.code) code = payload.error.code
      if (payload.error?.message) message = payload.error.message
    } catch {
      // keep the fallback message
    }
    throw new ApiRequestError(message, response.status, code)
  }
  return (await response.json()) as T
}

export interface DiscoverParams {
  window: DiscoverWindow
  channel: string
  language: string
  search: string
  page: number
  limit?: number
  refresh?: boolean
}

export function fetchDiscover(params: DiscoverParams, signal?: AbortSignal): Promise<DiscoverResponse> {
  const query = new URLSearchParams({
    window: params.window,
    channel: params.channel,
    language: params.language,
    page: String(params.page),
    limit: String(params.limit ?? 24),
  })
  const search = params.search.trim()
  if (search) query.set("q", search)
  if (params.refresh) query.set("refresh", "1")
  return request<DiscoverResponse>(`/api/github/discover?${query.toString()}`, signal)
}
