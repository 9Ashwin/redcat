export type DiscoverWindow = "24h" | "3d" | "7d"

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
}

export interface DiscoverResponse {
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
}

export type DiscoverView = "discover" | "saved"
