import type {
  AIProviderUpdate,
  AIProvidersResponse,
  AppState,
  DailyDigest,
  DiscoverCard,
  DiscoverMode,
  DiscoverResponse,
  DiscoverWindow,
  GitHubProfile,
  GitHubAnalysis,
  GitHubReadme,
  DigestArchiveEntry,
  DigestWeeklyResponse,
  IssuesResponse,
  ModelCatalogResponse,
  NotificationsResponse,
  PluginManifest,
  PullsResponse,
  ReposResponse,
  StarredResponse,
  TranslationRequest,
  TranslationResult,
  UpdateState,
} from "./types"
import { consumeSSE } from "./sse"

export type { AppState } from "./types"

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

export function fetchState(): Promise<AppState> {
  return request<AppState>("/api/state")
}

export function saveState(state: AppState): Promise<AppState> {
  return request<AppState>("/api/state", { method: "PUT", body: JSON.stringify(state) })
}

export function openExternal(url: string): Promise<{ ok: boolean }> {
  return request<{ ok: boolean }>("/api/system/open", {
    method: "POST",
    body: JSON.stringify({ url }),
  })
}

/** Adds the per-launch token to same-origin media URLs (img tags cannot send headers). */
export function withApiToken(path: string): string {
  if (!apiToken) return path
  const separator = path.includes("?") ? "&" : "?"
  return `${path}${separator}token=${encodeURIComponent(apiToken)}`
}

/** Routes external GitHub images through the host's allowlisted media proxy. */
export function mediaSrc(raw?: string | null): string | undefined {
  if (!raw) return undefined
  if (raw.startsWith("/api/")) return withApiToken(raw)
  if (/^https?:\/\//i.test(raw)) {
    return withApiToken(`/api/github/media?url=${encodeURIComponent(raw)}`)
  }
  return raw
}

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

interface RequestOptions {
  signal?: AbortSignal
  method?: "GET" | "POST" | "PUT" | "PATCH"
  body?: string
}

async function request<T>(path: string, options: RequestOptions = {}): Promise<T> {
  const headers: Record<string, string> = {}
  if (apiToken) headers.Authorization = `Bearer ${apiToken}`
  if (options.body) headers["Content-Type"] = "application/json"

  let response: Response
  try {
    response = await fetch(path, {
      signal: options.signal,
      method: options.method,
      body: options.body,
      headers,
    })
  } catch (error) {
    if (error instanceof DOMException && error.name === "AbortError") throw error
    throw new ApiRequestError("Connection to the local host failed", 0, "network")
  }

  if (!response.ok) {
    let code = "http_" + response.status
    let message = `Request failed (${response.status})`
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
  mode: DiscoverMode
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
    mode: params.mode,
    window: params.window,
    language: params.language,
    page: String(params.page),
    limit: String(params.limit ?? 24),
  })
  if (params.mode === "home" && params.channel) query.set("channel", params.channel)
  const search = params.search.trim()
  if (search) query.set("q", search)
  if (params.refresh) query.set("refresh", "1")
  return request<DiscoverResponse>(`/api/github/discover?${query.toString()}`, { signal })
}

export interface DiscoverStreamHandlers {
  onSnapshot?: (response: DiscoverResponse) => void
  onCard?: (card: DiscoverCard) => void
  onCover?: (update: { cardId: string; coverKind: DiscoverCard["coverKind"]; coverUrl: string }) => void
  onDone?: (meta: { total?: number; hasMore?: boolean; updatedAt?: string }) => void
}

export async function streamDiscover(
  params: DiscoverParams,
  handlers: DiscoverStreamHandlers,
  signal?: AbortSignal,
): Promise<void> {
  const query = new URLSearchParams({
    mode: params.mode,
    window: params.window,
    language: params.language,
    page: String(params.page),
    limit: String(params.limit ?? 24),
  })
  if (params.mode === "home" && params.channel) query.set("channel", params.channel)
  const search = params.search.trim()
  if (search) query.set("q", search)
  if (params.refresh) query.set("refresh", "1")

  const headers: Record<string, string> = {}
  if (apiToken) headers.Authorization = `Bearer ${apiToken}`

  let streamError: ApiRequestError | null = null
  await consumeSSE(
    `/api/github/discover/stream?${query.toString()}`,
    headers,
    (ev) => {
      try {
        const parsed = JSON.parse(ev.data) as Record<string, unknown>
        if (ev.event === "snapshot" && parsed.response) {
          handlers.onSnapshot?.(parsed.response as DiscoverResponse)
        } else if (ev.event === "card" && parsed.card) {
          handlers.onCard?.(parsed.card as DiscoverCard)
        } else if (ev.event === "cover" && typeof parsed.cardId === "string") {
          handlers.onCover?.({
            cardId: parsed.cardId,
            coverKind: parsed.coverKind as DiscoverCard["coverKind"],
            coverUrl: String(parsed.coverUrl ?? ""),
          })
        } else if (ev.event === "done") {
          handlers.onDone?.(parsed as { total?: number; hasMore?: boolean; updatedAt?: string })
        } else if (ev.event === "error") {
          streamError = new ApiRequestError(
            String(parsed.message ?? "Request failed"),
            502,
            String(parsed.code ?? "github_unavailable"),
          )
        }
      } catch {
        // Ignore malformed SSE frames.
      }
    },
    signal,
  )
  if (streamError) throw streamError
}

function refreshQuery(refresh: boolean): string {
  return refresh ? "?refresh=1" : ""
}

export function fetchProfile(refresh = false): Promise<GitHubProfile> {
  return request<GitHubProfile>(`/api/github/profile${refreshQuery(refresh)}`)
}

export function fetchNotifications(limit = 30, refresh = false): Promise<NotificationsResponse> {
  const params = new URLSearchParams({ limit: String(limit) })
  if (refresh) params.set("refresh", "1")
  return request<NotificationsResponse>(`/api/github/notifications?${params.toString()}`)
}

export function markNotificationRead(id: string): Promise<{ ok: boolean }> {
  return request<{ ok: boolean }>("/api/github/notifications/read", {
    method: "POST",
    body: JSON.stringify({ id }),
  })
}

export function markAllNotificationsRead(): Promise<{ ok: boolean }> {
  return request<{ ok: boolean }>("/api/github/notifications/read-all", { method: "POST" })
}

export function fetchPulls(filter: "review" | "authored", refresh = false): Promise<PullsResponse> {
  const params = new URLSearchParams({ filter })
  if (refresh) params.set("refresh", "1")
  return request<PullsResponse>(`/api/github/pulls?${params.toString()}`)
}

export function fetchIssues(refresh = false): Promise<IssuesResponse> {
  return request<IssuesResponse>(`/api/github/issues${refreshQuery(refresh)}`)
}

export function fetchRepos(refresh = false): Promise<ReposResponse> {
  return request<ReposResponse>(`/api/github/repos${refreshQuery(refresh)}`)
}

export function fetchStarred(page = 1, limit = 24, refresh = false, signal?: AbortSignal): Promise<StarredResponse> {
  const params = new URLSearchParams({ page: String(page), limit: String(limit) })
  if (refresh) params.set("refresh", "1")
  return request<StarredResponse>(`/api/github/starred?${params.toString()}`, { signal })
}

export interface AuthOptions {
  deviceFlow: boolean
  browserFlow: boolean
  hasClientSecret: boolean
}

export interface BrowserFlowStart {
  state: string
  authorizeUrl: string
  expiresIn: number
}

export interface BrowserFlowPoll {
  status: "pending" | "authenticated" | "error"
  login?: string
  error?: string
  warning?: string
}

export interface DeviceFlow {
  deviceCode: string
  userCode: string
  verificationUri: string
  verificationUriComplete?: string
  expiresIn: number
  interval: number
}

export interface DevicePoll {
  status: "pending" | "slow_down" | "authenticated" | "error"
  login?: string
  interval?: number
  error?: string
  warning?: string
}

export function fetchAuthOptions(): Promise<AuthOptions> {
  return request<AuthOptions>("/api/github/auth/options")
}

export function saveGithubClientSecret(clientSecret: string): Promise<AuthOptions> {
  return request<AuthOptions>("/api/github/auth/client-secret", {
    method: "PUT",
    body: JSON.stringify({ clientSecret }),
  })
}

export function startBrowserFlow(includePrivate: boolean): Promise<BrowserFlowStart> {
  return request<BrowserFlowStart>("/api/github/auth/browser/start", {
    method: "POST",
    body: JSON.stringify({ includePrivate }),
  })
}

export function pollBrowserFlow(state: string): Promise<BrowserFlowPoll> {
  return request<BrowserFlowPoll>(`/api/github/auth/browser/status?state=${encodeURIComponent(state)}`)
}

export function startDeviceFlow(includePrivate: boolean): Promise<DeviceFlow> {
  return request<DeviceFlow>("/api/github/auth/device", {
    method: "POST",
    body: JSON.stringify({ includePrivate }),
  })
}

export function pollDeviceFlow(deviceCode: string): Promise<DevicePoll> {
  return request<DevicePoll>("/api/github/auth/device/poll", {
    method: "POST",
    body: JSON.stringify({ deviceCode }),
  })
}

export function logoutGitHub(): Promise<{ ok: boolean }> {
  return request<{ ok: boolean }>("/api/github/auth/logout", { method: "POST" })
}

export function fetchReadme(repo: string, refresh = false, signal?: AbortSignal): Promise<GitHubReadme> {
  const params = new URLSearchParams({ repo })
  if (refresh) params.set("refresh", "1")
  return request<GitHubReadme>(`/api/github/readme?${params.toString()}`, { signal })
}

export function fetchAnalysis(
  repo: string,
  description: string,
  refresh = false,
  signal?: AbortSignal,
): Promise<GitHubAnalysis> {
  const params = new URLSearchParams({ repo })
  if (description) params.set("description", description)
  if (refresh) params.set("refresh", "1")
  return request<GitHubAnalysis>(`/api/github/analysis?${params.toString()}`, { signal })
}

export interface AnalysisStreamHandlers {
  onStatus?: (stage: string) => void
  onPartial?: (partial: GitHubAnalysis) => void
  onDone?: (analysis: GitHubAnalysis) => void
}

export async function streamAnalysis(
  repo: string,
  description: string,
  refresh: boolean,
  handlers: AnalysisStreamHandlers,
  signal?: AbortSignal,
): Promise<void> {
  const params = new URLSearchParams({ repo })
  if (description) params.set("description", description)
  if (refresh) params.set("refresh", "1")

  const headers: Record<string, string> = {}
  if (apiToken) headers.Authorization = `Bearer ${apiToken}`

  let streamError: ApiRequestError | null = null
  await consumeSSE(
    `/api/github/analysis/stream?${params.toString()}`,
    headers,
    (ev) => {
      try {
        const parsed = JSON.parse(ev.data) as Record<string, unknown>
        if (ev.event === "status" && typeof parsed.stage === "string") {
          handlers.onStatus?.(parsed.stage)
        } else if (ev.event === "partial" && parsed.partial) {
          handlers.onPartial?.(parsed.partial as GitHubAnalysis)
        } else if (ev.event === "done" && parsed.analysis) {
          handlers.onDone?.(parsed.analysis as GitHubAnalysis)
        } else if (ev.event === "error") {
          streamError = new ApiRequestError(
            String(parsed.message ?? "Request failed"),
            502,
            String(parsed.code ?? "github_unavailable"),
          )
        }
      } catch {
        // Ignore malformed SSE frames.
      }
    },
    signal,
  )
  if (streamError) throw streamError
}

export function fetchAIProviders(): Promise<AIProvidersResponse> {
  return request<AIProvidersResponse>("/api/ai/providers")
}

export function saveAIProviders(
  preferred: string,
  providers: AIProviderUpdate[],
): Promise<AIProvidersResponse> {
  return request<AIProvidersResponse>("/api/ai/providers", {
    method: "PUT",
    body: JSON.stringify({ preferred, providers }),
  })
}

export function fetchModelProviders(signal?: AbortSignal): Promise<ModelCatalogResponse> {
  return request<ModelCatalogResponse>("/api/ai/catalog", { signal })
}

export function translateText(
  payload: TranslationRequest,
  signal?: AbortSignal,
): Promise<TranslationResult> {
  return request<TranslationResult>("/api/translate", {
    method: "POST",
    body: JSON.stringify(payload),
    signal,
  })
}

export function setRepoStar(repo: string, starred: boolean): Promise<{ repo: string; starred: boolean }> {
  return request<{ repo: string; starred: boolean }>("/api/github/star", {
    method: "POST",
    body: JSON.stringify({ repo, starred }),
  })
}

export function fetchUpdateStatus(): Promise<UpdateState> {
  return request<UpdateState>("/api/updates/status")
}

export function checkForUpdates(): Promise<UpdateState> {
  return request<UpdateState>("/api/updates/check", { method: "POST" })
}

export function applyUpdate(): Promise<UpdateState> {
  return request<UpdateState>("/api/updates/apply", { method: "POST" })
}

export function fetchModelCatalog(source: string, signal?: AbortSignal): Promise<ModelCatalogResponse> {
  const query = new URLSearchParams({ source })
  return request<ModelCatalogResponse>(`/api/ai/catalog?${query.toString()}`, { signal })
}

export function fetchPlugins(): Promise<{ plugins: PluginManifest[] }> {
  return request<{ plugins: PluginManifest[] }>("/api/plugins")
}

export function fetchDigest(date?: string, signal?: AbortSignal): Promise<{ date: string; exists: boolean; digest: DailyDigest | null }> {
  const query = date ? `?date=${encodeURIComponent(date)}` : ""
  return request<{ date: string; exists: boolean; digest: DailyDigest | null }>(`/api/plugins/digest${query}`, { signal })
}

export function runDigest(force = false, date?: string): Promise<DailyDigest> {
  return request<DailyDigest>("/api/plugins/digest/run", {
    method: "POST",
    body: JSON.stringify({ force, date: date ?? "" }),
  })
}

export function fetchDigestArchive(): Promise<{ items: DigestArchiveEntry[] }> {
  return request<{ items: DigestArchiveEntry[] }>("/api/plugins/digest/archive")
}

export function fetchDigestWeekly(days = 7): Promise<DigestWeeklyResponse> {
  const query = days === 7 ? "" : `?days=${days}`
  return request<DigestWeeklyResponse>(`/api/plugins/digest/weekly${query}`)
}
