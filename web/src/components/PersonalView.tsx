import { useState, type ReactNode } from "react"
import {
  Bell,
  Check,
  CheckCheck,
  CircleDot,
  ExternalLink,
  FolderGit2,
  GitPullRequest,
  KeyRound,
  Lock,
  MousePointerClick,
  Pin,
  RefreshCw,
  ShieldAlert,
} from "lucide-react"
import { Badge, Button, EmptyState, cn, useToast } from "@redcat/ui"
import { markAllNotificationsRead, markNotificationRead } from "../lib/api"
import { formatError, localizeServerText } from "../lib/errors"
import { formatDateTime, formatRelativeTime } from "../lib/format"
import { useIssues, useNotifications, usePulls, useRepos } from "../lib/useGitHub"
import type { GitHubProfile, PersonalTab } from "../lib/types"
import { useI18n, type MessageKey, type TFunction } from "../i18n"

export interface PersonalViewProps {
  tab: PersonalTab
  profile: GitHubProfile | null
  profileLoading: boolean
  profileError: string | null
  pinnedRepos?: string[]
  onTogglePin?: (repo: string) => void
  onProfileReload: () => void
  onOpenExternal: (url: string) => void
  onConnect: () => void
}

type RowKind = "notification" | "pull" | "issue" | "repo"

interface Row {
  key: string
  kind: RowKind
  title: string
  repo: string
  url: string
  updatedAt: string
  unread?: boolean
  reason?: string
  type?: string
  author?: string
  number?: number
  draft?: boolean
  description?: string
  isPrivate?: boolean
  pushedAt?: string
}

const REASON_LABEL_KEYS: Record<string, MessageKey> = {
  review_requested: "personal.reasons.review_requested",
  mention: "personal.reasons.mention",
  team_mention: "personal.reasons.team_mention",
  assign: "personal.reasons.assign",
  comment: "personal.reasons.comment",
  author: "personal.reasons.author",
  ci_activity: "personal.reasons.ci_activity",
  manual: "personal.reasons.manual",
  state_change: "personal.reasons.state_change",
  subscribed: "personal.reasons.subscribed",
  security_alert: "personal.reasons.security_alert",
  invitation: "personal.reasons.invitation",
  approval_requested: "personal.reasons.approval_requested",
}

const TYPE_LABEL_KEYS: Record<string, MessageKey> = {
  PullRequest: "personal.types.PullRequest",
  Issue: "personal.types.Issue",
  CheckSuite: "personal.types.CheckSuite",
  Discussion: "personal.types.Discussion",
  Release: "personal.types.Release",
  Commit: "personal.types.Commit",
  RepositoryVulnerabilityAlert: "personal.types.RepositoryVulnerabilityAlert",
  RepositoryInvitation: "personal.types.RepositoryInvitation",
}

interface TabCopyKeys {
  title: MessageKey
  subtitle: MessageKey
  emptyTitle: MessageKey
  emptyBody: MessageKey
}

const TAB_COPY_KEYS: Record<PersonalTab, TabCopyKeys> = {
  notifications: {
    title: "personal.tabs.notifications.title",
    subtitle: "personal.tabs.notifications.subtitle",
    emptyTitle: "personal.tabs.notifications.emptyTitle",
    emptyBody: "personal.tabs.notifications.emptyBody",
  },
  review: {
    title: "personal.tabs.review.title",
    subtitle: "personal.tabs.review.subtitle",
    emptyTitle: "personal.tabs.review.emptyTitle",
    emptyBody: "personal.tabs.review.emptyBody",
  },
  authored: {
    title: "personal.tabs.authored.title",
    subtitle: "personal.tabs.authored.subtitle",
    emptyTitle: "personal.tabs.authored.emptyTitle",
    emptyBody: "personal.tabs.authored.emptyBody",
  },
  issues: {
    title: "personal.tabs.issues.title",
    subtitle: "personal.tabs.issues.subtitle",
    emptyTitle: "personal.tabs.issues.emptyTitle",
    emptyBody: "personal.tabs.issues.emptyBody",
  },
  repos: {
    title: "personal.tabs.repos.title",
    subtitle: "personal.tabs.repos.subtitle",
    emptyTitle: "personal.tabs.repos.emptyTitle",
    emptyBody: "personal.tabs.repos.emptyBody",
  },
}

function tabCopy(tab: PersonalTab, t: TFunction): { title: string; subtitle: string; emptyTitle: string; emptyBody: string } {
  const keys = TAB_COPY_KEYS[tab]
  return {
    title: t(keys.title),
    subtitle: t(keys.subtitle),
    emptyTitle: t(keys.emptyTitle),
    emptyBody: t(keys.emptyBody),
  }
}

function reasonLabel(reason: string | undefined, t: TFunction): string {
  if (!reason) return t("personal.reasons.default")
  const key = REASON_LABEL_KEYS[reason]
  return key ? t(key) : reason
}

function typeLabel(type: string | undefined, t: TFunction): string {
  if (!type) return ""
  const key = TYPE_LABEL_KEYS[type]
  return key ? t(key) : type
}

function rowIcon(row: Row): ReactNode {
  if (row.kind === "repo") {
    return row.isPrivate ? <Lock className="h-4 w-4" /> : <FolderGit2 className="h-4 w-4" />
  }
  if (row.kind === "issue") return <CircleDot className="h-4 w-4" />
  if (row.kind === "pull") return <GitPullRequest className="h-4 w-4" />
  switch (row.type) {
    case "PullRequest":
      return <GitPullRequest className="h-4 w-4" />
    case "Issue":
      return <CircleDot className="h-4 w-4" />
    case "RepositoryVulnerabilityAlert":
      return <ShieldAlert className="h-4 w-4" />
    default:
      return <Bell className="h-4 w-4" />
  }
}

function resourceError(resourceFailed: string | null, serverError: string | undefined, t: TFunction): string | null {
  if (resourceFailed) return resourceFailed
  if (!serverError) return null
  return localizeServerText(serverError, t) ?? serverError
}

function ListSkeleton() {
  return (
    <div className="space-y-2 p-2" aria-hidden="true">
      {Array.from({ length: 6 }, (_, index) => (
        <div key={index} className="flex gap-2.5 rounded-[10px] px-2.5 py-2.5">
          <span className="mt-1 h-4 w-4 animate-pulse rounded bg-[var(--bg-subtle)]" />
          <span className="min-w-0 flex-1 space-y-2">
            <span className="block h-3 animate-pulse rounded bg-[var(--bg-subtle)]" style={{ width: `${62 + ((index * 13) % 30)}%` }} />
            <span className="block h-2.5 w-1/2 animate-pulse rounded bg-[var(--bg-subtle)]" />
          </span>
        </div>
      ))}
    </div>
  )
}

function DetailField({ label, children }: { label: string; children: ReactNode }) {
  return (
    <div className="grid grid-cols-[84px_1fr] gap-3 text-[var(--text-sm)]">
      <dt className="text-[var(--ink-muted)]">{label}</dt>
      <dd className="min-w-0 break-words text-[var(--ink-secondary)]">{children}</dd>
    </div>
  )
}

export function PersonalView({
  tab,
  profile,
  profileLoading,
  profileError,
  pinnedRepos = [],
  onTogglePin,
  onProfileReload,
  onOpenExternal,
  onConnect,
}: PersonalViewProps) {
  const { toast } = useToast()
  const { locale, t } = useI18n()
  const authenticated = Boolean(profile?.authenticated)
  const notifications = useNotifications(tab === "notifications" && authenticated)
  const review = usePulls("review", tab === "review" && authenticated)
  const authored = usePulls("authored", tab === "authored" && authenticated)
  const issues = useIssues(tab === "issues" && authenticated)
  const repos = useRepos(tab === "repos" && authenticated)

  const [selectedKey, setSelectedKey] = useState<string | null>(null)
  const [showCI, setShowCI] = useState(false)
  const [pendingId, setPendingId] = useState<string | null>(null)
  const [markingAll, setMarkingAll] = useState(false)

  const copy = tabCopy(tab, t)
  let rows: Row[] = []
  let loading = false
  let error: string | null = null
  let authenticatedByResource = true
  let reload = () => {}

  switch (tab) {
    case "notifications": {
      loading = notifications.loading
      error = resourceError(notifications.error, notifications.data?.error, t)
      authenticatedByResource = notifications.data?.authenticated ?? true
      reload = notifications.reload
      rows = (notifications.data?.items ?? []).map((item) => ({
        key: item.id,
        kind: "notification",
        title: item.title,
        repo: item.repo,
        url: item.url,
        updatedAt: item.updatedAt,
        unread: item.unread,
        reason: item.reason,
        type: item.type,
      }))
      break
    }
    case "review":
    case "authored": {
      const resource = tab === "review" ? review : authored
      loading = resource.loading
      error = resourceError(resource.error, resource.data?.error, t)
      authenticatedByResource = resource.data?.authenticated ?? true
      reload = resource.reload
      rows = (resource.data?.items ?? []).map((pull) => ({
        key: `${pull.repo}#${pull.number}`,
        kind: "pull",
        title: pull.title,
        repo: pull.repo,
        url: pull.url,
        updatedAt: pull.updatedAt,
        author: pull.author,
        number: pull.number,
        draft: pull.draft,
      }))
      break
    }
    case "issues": {
      loading = issues.loading
      error = resourceError(issues.error, issues.data?.error, t)
      authenticatedByResource = issues.data?.authenticated ?? true
      reload = issues.reload
      rows = (issues.data?.items ?? []).map((issue) => ({
        key: `${issue.repo}#${issue.number}`,
        kind: "issue",
        title: issue.title,
        repo: issue.repo,
        url: issue.url,
        updatedAt: issue.updatedAt,
        author: issue.author,
        number: issue.number,
      }))
      break
    }
    case "repos": {
      loading = repos.loading
      error = resourceError(repos.error, repos.data?.error, t)
      authenticatedByResource = repos.data?.authenticated ?? true
      reload = repos.reload
      rows = (repos.data?.items ?? []).map((repo) => ({
        key: repo.nameWithOwner,
        kind: "repo",
        title: repo.nameWithOwner,
        repo: repo.nameWithOwner,
        url: repo.url,
        updatedAt: repo.updatedAt,
        description: repo.description,
        isPrivate: repo.isPrivate,
        pushedAt: repo.pushedAt,
      }))
      if (pinnedRepos.length > 0) {
        const pinRank = new Map(pinnedRepos.map((repo, index) => [repo, index]))
        rows.sort((a, b) => {
          const ra = pinRank.get(a.repo) ?? Number.MAX_SAFE_INTEGER
          const rb = pinRank.get(b.repo) ?? Number.MAX_SAFE_INTEGER
          return ra - rb
        })
      }
      break
    }
  }

  const unreadCount = tab === "notifications" ? rows.filter((row) => row.unread).length : 0
  const ciRows = tab === "notifications" ? rows.filter((row) => row.reason === "ci_activity") : []
  const displayedRows = tab === "notifications" && !showCI ? rows.filter((row) => row.reason !== "ci_activity") : rows
  const selectedRow = selectedKey ? (rows.find((row) => row.key === selectedKey) ?? null) : null

  async function handleMarkRead(row: Row) {
    if (pendingId) return
    setPendingId(row.key)
    try {
      await markNotificationRead(row.key)
      notifications.reload()
      onProfileReload()
      toast(t("personal.toastMarkedRead"), { tone: "success" })
    } catch (err) {
      toast(formatError(err, t), { tone: "danger" })
    } finally {
      setPendingId(null)
    }
  }

  async function handleMarkAllRead() {
    if (markingAll) return
    setMarkingAll(true)
    try {
      await markAllNotificationsRead()
      notifications.reload()
      onProfileReload()
      toast(t("personal.toastAllMarkedRead"), { tone: "success" })
    } catch (err) {
      toast(formatError(err, t), { tone: "danger" })
    } finally {
      setMarkingAll(false)
    }
  }

  function refreshActive() {
    reload()
    if (tab === "notifications") onProfileReload()
  }

  const header = (
    <header className="flex shrink-0 items-start justify-between gap-4 px-6 pt-5 pb-3">
      <div className="min-w-0">
        <h1 className="text-[22px] leading-none font-semibold tracking-[-0.03em] text-[var(--ink-primary)]">{copy.title}</h1>
        <p className="mt-2 text-[var(--text-sm)] text-[var(--ink-secondary)]">{copy.subtitle}</p>
      </div>
      <div className="flex shrink-0 items-center gap-1.5">
        {tab === "notifications" && unreadCount > 0 ? (
          <Button
            size="sm"
            variant="secondary"
            loading={markingAll}
            leadingIcon={<CheckCheck aria-hidden="true" className="h-3.5 w-3.5" />}
            onClick={() => void handleMarkAllRead()}
          >
            {t("personal.markAllRead")}
          </Button>
        ) : null}
        <Button
          size="sm"
          variant="ghost"
          leadingIcon={<RefreshCw aria-hidden="true" className={cn("h-3.5 w-3.5", loading && "animate-spin")} />}
          onClick={refreshActive}
        >
          {t("common.refresh")}
        </Button>
      </div>
    </header>
  )

  if (!authenticated) {
    return (
      <div className="flex h-full min-h-0 flex-col">
        {header}
        <div className="flex min-h-0 flex-1 items-center justify-center px-6 pb-10">
          {profileLoading && !profile ? (
            <p className="text-[var(--text-sm)] text-[var(--ink-muted)]">{t("personal.checkingAuth")}</p>
          ) : (
            <EmptyState
              icon={<KeyRound aria-hidden="true" className="h-5 w-5" />}
              title={t("personal.authTitle")}
              description={
                (profile?.error ? (localizeServerText(profile.error, t) ?? profile.error) : profileError) ||
                t("personal.authBody")
              }
              action={
                <div className="flex max-w-[420px] flex-col items-center gap-2">
                  <Button variant="primary" onClick={onConnect}>
                    {t("common.connectGitHub")}
                  </Button>
                  <p className="text-center text-[var(--text-xs)] leading-relaxed text-[var(--ink-muted)]">
                    {t("personal.authHintBefore")} <code className="rc-mono">gh auth login</code>{t("personal.authHintMiddle")} <code className="rc-mono">GITHUB_TOKEN</code>{" "}{t("personal.authHintAfter")}
                  </p>
                </div>
              }
            />
          )}
        </div>
      </div>
    )
  }

  if (error && rows.length === 0 && !loading) {
    return (
      <div className="flex h-full min-h-0 flex-col">
        {header}
        <div className="flex min-h-0 flex-1 items-center justify-center px-6 pb-10">
          <EmptyState
            icon={<ShieldAlert aria-hidden="true" className="h-5 w-5" />}
            title={t("personal.dataErrorTitle")}
            description={error}
            action={
              <div className="flex items-center gap-2">
                <Button variant="primary" onClick={refreshActive}>
                  {t("common.retry")}
                </Button>
                {!authenticatedByResource ? (
                  <Button variant="ghost" onClick={onConnect}>
                    {t("personal.reconnect")}
                  </Button>
                ) : null}
              </div>
            }
          />
        </div>
      </div>
    )
  }

  return (
    <div className="flex h-full min-h-0 flex-col">
      {header}
      <div className="flex min-h-0 flex-1 border-t border-[var(--border-subtle)]">
        <aside className="flex w-[336px] shrink-0 flex-col border-r border-[var(--border-subtle)] bg-[var(--bg-surface)]">
          {tab === "notifications" && ciRows.length > 0 ? (
            <button
              type="button"
              onClick={() => setShowCI((value) => !value)}
              className="mx-2 mt-2 flex shrink-0 items-center gap-2 rounded-[8px] px-2.5 py-1.5 text-left text-[11.5px] text-[var(--ink-muted)] transition-colors hover:bg-[var(--bg-subtle)] hover:text-[var(--ink-primary)]"
            >
              <span className="rounded-[5px] bg-[var(--bg-subtle)] px-1.5 py-0.5 text-[10.5px]">CI</span>
              <span className="min-w-0 flex-1">
                {t("personal.ciLabel", { count: ciRows.length })}{showCI ? "" : t("personal.ciFoldedSuffix")}
              </span>
              <span className="shrink-0 text-[10.5px]">
                {showCI ? t("personal.ciCollapse") : t("personal.ciExpand")}
              </span>
            </button>
          ) : null}

          <div className="rc-scroll min-h-0 flex-1 overflow-y-auto p-2">
            {loading && rows.length === 0 ? <ListSkeleton /> : null}

            {!loading && rows.length === 0 ? (
              <EmptyState icon={<Check aria-hidden="true" className="h-5 w-5" />} title={copy.emptyTitle} description={copy.emptyBody} />
            ) : null}

            {displayedRows.map((row) => {
              const selected = row.key === selectedKey
              return (
                <button
                  key={row.key}
                  type="button"
                  onClick={() => setSelectedKey(row.key)}
                  className={cn(
                    "rc-transition flex w-full items-start gap-2.5 rounded-[10px] px-2.5 py-2.5 text-left",
                    selected ? "bg-[var(--bg-subtle)]" : "hover:bg-[var(--bg-subtle)]",
                  )}
                >
                  <span
                    aria-hidden="true"
                    className={cn(
                      "mt-1 flex h-5 w-5 shrink-0 items-center justify-center rounded-full",
                      row.unread ? "bg-[var(--accent-soft)] text-[var(--accent)]" : "text-[var(--ink-muted)]",
                    )}
                  >
                    {rowIcon(row)}
                  </span>
                  <span className="min-w-0 flex-1">
                    <span className={cn("line-clamp-2 text-[13px] leading-snug text-[var(--ink-primary)]", row.unread && "font-semibold")}>
                      {row.title}
                    </span>
                    <span className="mt-1 flex flex-wrap items-center gap-x-1.5 gap-y-1 text-[11px] text-[var(--ink-muted)]">
                      {row.repo ? <span className="max-w-[160px] truncate font-mono">{row.repo}</span> : null}
                      {row.repo ? <span>·</span> : null}
                      <span>{formatRelativeTime(row.updatedAt, locale)}</span>
                      {row.kind === "notification" ? <span>· {reasonLabel(row.reason, t)}</span> : null}
                      {row.draft ? <Badge>{t("personal.draft")}</Badge> : null}
                    </span>
                  </span>
                  {row.unread ? <span aria-label={t("personal.unread")} className="mt-1.5 h-1.5 w-1.5 shrink-0 rounded-full bg-[var(--accent)]" /> : null}
                  {row.kind === "repo" && pinnedRepos.includes(row.repo) ? (
                    <Pin aria-label={t("pins.pinnedLabel")} className="mt-1.5 h-3.5 w-3.5 shrink-0 text-[var(--accent)]" />
                  ) : null}
                </button>
              )
            })}
          </div>
        </aside>

        <section className="rc-scroll min-w-0 flex-1 overflow-y-auto bg-[var(--bg-canvas)] px-7 py-5">
          {selectedRow ? (
            <article className="mx-auto max-w-[720px]">
              <div className="flex flex-wrap items-center gap-2">
                <Badge tone={selectedRow.unread ? "accent" : "neutral"}>{reasonForDetail(selectedRow, t)}</Badge>
                {selectedRow.repo ? <span className="font-mono text-[11.5px] text-[var(--ink-muted)]">{selectedRow.repo}</span> : null}
              </div>
              <h2 className="mt-3 text-[21px] leading-[1.4] font-semibold tracking-[-0.015em] text-[var(--ink-primary)]">
                {selectedRow.kind === "pull" || selectedRow.kind === "issue" ? `#${selectedRow.number} · ` : ""}
                {selectedRow.title}
              </h2>
              {selectedRow.description ? (
                <p className="mt-3 text-[var(--text-base)] leading-[1.65] text-[var(--ink-secondary)]">{selectedRow.description}</p>
              ) : null}

              <dl className="mt-5 space-y-2.5 rounded-[var(--radius-card)] border border-[var(--border-subtle)] bg-[var(--bg-surface)] p-4">
                {selectedRow.kind === "notification" ? (
                  <>
                    <DetailField label={t("personal.fieldUpdated")}>{formatDateTime(selectedRow.updatedAt, locale)}</DetailField>
                    <DetailField label={t("personal.fieldReason")}>{reasonLabel(selectedRow.reason, t)}</DetailField>
                    {selectedRow.type ? (
                      <DetailField label={t("personal.fieldType")}>{typeLabel(selectedRow.type, t)}</DetailField>
                    ) : null}
                  </>
                ) : null}
                {selectedRow.kind === "pull" || selectedRow.kind === "issue" ? (
                  <>
                    <DetailField label={t("personal.fieldAuthor")}>{selectedRow.author || t("personal.unknown")}</DetailField>
                    <DetailField label={t("personal.fieldUpdated")}>{formatDateTime(selectedRow.updatedAt, locale)}</DetailField>
                    {selectedRow.kind === "pull" ? (
                      <DetailField label={t("personal.fieldStatus")}>
                        {selectedRow.draft ? t("personal.draft") : t("personal.statusPending")}
                      </DetailField>
                    ) : null}
                  </>
                ) : null}
                {selectedRow.kind === "repo" ? (
                  <>
                    <DetailField label={t("personal.fieldLastUpdated")}>{formatDateTime(selectedRow.updatedAt, locale)}</DetailField>
                    {selectedRow.pushedAt ? (
                      <DetailField label={t("personal.fieldLastPushed")}>{formatDateTime(selectedRow.pushedAt, locale)}</DetailField>
                    ) : null}
                    <DetailField label={t("personal.fieldVisibility")}>
                      {selectedRow.isPrivate ? t("personal.visibilityPrivate") : t("personal.visibilityPublic")}
                    </DetailField>
                  </>
                ) : null}
              </dl>

              <div className="mt-5 flex flex-wrap items-center gap-2">
                <Button
                  variant="primary"
                  leadingIcon={<ExternalLink aria-hidden="true" className="h-4 w-4" />}
                  onClick={() => onOpenExternal(selectedRow.url)}
                >
                  {t("common.openOnGitHub")}
                </Button>
                {selectedRow.kind === "repo" && onTogglePin ? (
                  <Button
                    variant="secondary"
                    leadingIcon={<Pin aria-hidden="true" className="h-4 w-4" />}
                    onClick={() => onTogglePin(selectedRow.repo)}
                  >
                    {pinnedRepos.includes(selectedRow.repo) ? t("pins.unpin") : t("pins.pin")}
                  </Button>
                ) : null}
                {selectedRow.kind === "notification" && selectedRow.unread ? (
                  <Button
                    variant="secondary"
                    loading={pendingId === selectedRow.key}
                    leadingIcon={<Check aria-hidden="true" className="h-4 w-4" />}
                    onClick={() => void handleMarkRead(selectedRow)}
                  >
                    {t("personal.markRead")}
                  </Button>
                ) : null}
              </div>
            </article>
          ) : (
            <div className="flex h-full items-center justify-center">
              <EmptyState
                icon={<MousePointerClick aria-hidden="true" className="h-5 w-5" />}
                title={t("personal.selectTitle")}
                description={t("personal.selectBody")}
              />
            </div>
          )}
        </section>
      </div>
    </div>
  )
}

function reasonForDetail(row: Row, t: TFunction): string {
  if (row.kind === "notification") return reasonLabel(row.reason, t)
  if (row.kind === "pull") return t("personal.kinds.pullRequest")
  if (row.kind === "issue") return t("personal.kinds.issue")
  return row.isPrivate ? t("personal.kinds.privateRepo") : t("personal.kinds.repo")
}
