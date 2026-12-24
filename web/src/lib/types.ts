export type Locale = "zh" | "en"

export type DiscoverWindow = "24h" | "3d" | "7d"
export type DiscoverMode = "home" | "latest" | "following"

export type Primary = "overview" | "home" | "following" | "latest" | "saved" | "starred" | "notifications" | "review" | "authored" | "issues" | "repos" | "digest"
export type PersonalTab = "notifications" | "review" | "authored" | "issues" | "repos"

export interface DiscoverCard {
  id: string
  fullName: string
  owner: string
  repoName: string
  url: string
  description: string
  language: string
  stars: number
  forks: number
  openIssues: number
  topics: string[]
  createdAt: string
  pushedAt: string
  updatedAt: string
  ownerAvatar: string
  isArchived?: boolean
  hookTitle?: string
  summary?: string
  category?: string
  coverKind?: string
  coverUrl?: string
  group?: string
  reason?: string
  starsPerDay?: number
}

export interface DiscoverResponse {
  mode?: DiscoverMode
  window: DiscoverWindow
  channel: string
  language: string
  search?: string
  page: number
  limit: number
  total: number
  hasMore: boolean
  updatedAt: string
  cards: DiscoverCard[]
  note?: string
  cached?: boolean
  authRequired?: boolean
}

export interface GitHubProfile {
  authenticated: boolean
  authSource?: "env" | "keychain" | "gh" | "none"
  login?: string
  name?: string
  avatarUrl?: string
  unreadCount: number
  actionableUnread: number
  error?: string
}

export interface GitHubNotification {
  id: string
  unread: boolean
  reason: string
  title: string
  repo: string
  type: string
  url: string
  updatedAt: string
}

export interface NotificationsResponse {
  items: GitHubNotification[]
  authenticated: boolean
  error?: string
}

export interface Pull {
  number: number
  title: string
  repo: string
  url: string
  draft: boolean
  updatedAt: string
  author: string
}

export interface PullsResponse {
  items: Pull[]
  authenticated: boolean
  error?: string
}

export interface Issue {
  number: number
  title: string
  repo: string
  url: string
  updatedAt: string
  author: string
}

export interface IssuesResponse {
  items: Issue[]
  authenticated: boolean
  error?: string
}

export interface Repo {
  nameWithOwner: string
  description: string
  updatedAt: string
  pushedAt?: string
  isPrivate: boolean
  url: string
}

export interface ReposResponse {
  items: Repo[]
  authenticated: boolean
  error?: string
}

export interface StarredResponse {
  items: DiscoverCard[]
  page: number
  limit: number
  hasMore: boolean
  authenticated: boolean
  error?: string
}

export interface GitHubReadme {
  repo: string
  text: string
  characters: number
  truncated?: boolean
  cached?: boolean
}

export interface GitHubAnalysis {
  repo: string
  hookTitle?: string
  summary: string
  intro?: string
  features?: string[]
  category: string
  tags?: string[]
  stack?: string[]
  audience?: string
  caution?: string
  engine: "claude" | "codex" | "heuristic" | string
  model?: string
  degraded?: boolean
  degradedReason?: string
  cached?: boolean
  generatedAt: string
  version: number
}

export interface AIProvider {
  id: "claude" | "codex" | string
  label: string
  description: string
  kind?: "cli" | "api" | string
  detected: boolean
  available: boolean
  enabled: boolean
  binary?: string
  binaryOverride?: string
  version?: string
  model?: string
  baseUrl?: string
  protocol?: "openai" | "anthropic" | "gemini" | string
  catalogSource?: string
  headers?: Record<string, string>
  hasApiKey?: boolean
  source: "auto" | "custom" | string
}

export interface AIProvidersResponse {
  preferred: string
  providers: AIProvider[]
}

export interface AIProviderUpdate {
  id: string
  enabled: boolean
  binary?: string
  model?: string
  baseUrl?: string
  protocol?: "openai" | "anthropic" | "gemini" | string
  catalogSource?: string
  headers?: Record<string, string>
  apiKey?: string
}

export interface CatalogModel {
  id: string
  name: string
  family?: string
  releaseDate?: string
  reasoning?: boolean
  toolCall?: boolean
  attachment?: boolean
  context?: number
  output?: number
  inputModalities?: string[]
  outputModalities?: string[]
  cost?: Record<string, number>
}

export interface CatalogProvider {
  id: string
  name: string
  protocol?: "openai" | "anthropic" | "gemini" | string
  api?: string
  doc?: string
  env?: string[]
  models?: CatalogModel[]
  total: number
}

export interface ModelCatalogResponse {
  source: string
  fetchedAt: string
  stale?: boolean
  providers: CatalogProvider[]
}

export interface PluginManifest {
  id: string
  name: string
  description: string
  version: string
  kind: string
  primary: string
  icon: string
  builtIn: boolean
}

export interface DigestHighlight {
  repo: string
  fullName: string
  hookTitle?: string
  summary: string
  reason?: string
  language?: string
  category?: string
  url: string
  stars: number
}

export interface DigestSignal {
  lead?: string
  body: string
  takeaway?: string
}

export interface DigestGroupItem {
  name: string
  url?: string
  meta?: string
  summary: string
  takeaway?: string
}

export interface DigestGroup {
  title: string
  items: DigestGroupItem[]
}

export interface DigestProject {
  name: string
  url: string
  source: string
  kind?: string
  heat?: string
  summary: string
  repo?: string
  stars?: number
}

export interface DigestSourceLink {
  title: string
  url: string
  source: string
  kind?: string
  meta?: string
}

export interface DailyDigest {
  id: string
  date: string
  title: string
  summary: string
  intro?: string
  content?: string
  signals?: DigestSignal[]
  groups?: DigestGroup[]
  projects?: DigestProject[]
  sources?: DigestSourceLink[]
  highlights: DigestHighlight[]
  tags?: string[]
  engine: string
  model?: string
  reviewModel?: string
  degraded?: boolean
  degradedReason?: string
  cached?: boolean
  generatedAt: string
  version: number
  sourceCount?: number
  repeatRate?: number
  freshRatio?: number
  warnings?: string[]
  durationMs?: number
}

export interface DigestArchiveEntry {
  date: string
  title: string
  summary: string
  engine: string
  generatedAt: string
  highlightCount: number
  sourceCount?: number
}

export interface DigestWeeklyDay {
  date: string
  title: string
  highlightCount: number
  topics?: string[]
}

export interface DigestWeeklyTopic {
  topic: string
  count: number
  dates: string[]
}

export interface DigestWeeklyResponse {
  days: DigestWeeklyDay[]
  topics: DigestWeeklyTopic[]
}

export interface AppState {
  version?: number
  theme?: "light" | "dark"
  channel?: string
  window?: DiscoverWindow
  language?: string
  locale?: Locale
  accentColor?: string
  githubClientId?: string
  githubDisableGhCli?: boolean
  githubDisableAI?: boolean
  translationProvider?: "bing" | "google" | "model" | string
  translationTargetLanguage?: string
  bookmarks?: Record<string, DiscoverCard>
  notes?: Record<string, string>
  pinnedRepos?: string[]
}

export interface TranslationRequest {
  text: string
  targetLanguage: string
  sourceLanguage?: string
  provider?: string
}

export interface TranslationResult {
  text: string
  provider: string
  targetLanguage: string
  sourceLanguage?: string
  fragments: number
  cached?: boolean
}

export interface UpdateState {
  status: "idle" | "checking" | "up_to_date" | "available" | "downloading" | "installing" | "error" | string
  currentVersion: string
  latestVersion?: string
  tagName?: string
  releaseTitle?: string
  releaseUrl?: string
  assetName?: string
  assetUrl?: string
  checksumUrl?: string
  canApply?: boolean
  recovered?: boolean
  notes?: string
  publishedAt?: string
  prerelease?: boolean
  message?: string
  checkedAt?: string
}
