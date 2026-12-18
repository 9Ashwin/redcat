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
  RefreshCw,
  ShieldAlert,
} from "lucide-react"
import { Badge, Button, EmptyState, cn, useToast } from "@redcat/ui"
import { markAllNotificationsRead, markNotificationRead } from "../lib/api"
import { formatDateTime, formatRelativeTime } from "../lib/format"
import { useIssues, useNotifications, usePulls, useRepos } from "../lib/useGitHub"
import type { GitHubProfile, PersonalTab } from "../lib/types"

export interface PersonalViewProps {
  tab: PersonalTab
  profile: GitHubProfile | null
  profileLoading: boolean
  profileError: string | null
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

const REASON_LABELS: Record<string, string> = {
  review_requested: "请求审查",
  mention: "提到你",
  team_mention: "提到你的团队",
  assign: "指派给你",
  comment: "新评论",
  author: "你创建的",
  ci_activity: "CI 动态",
  manual: "手动订阅",
  state_change: "状态变更",
  subscribed: "已订阅",
  security_alert: "安全告警",
  invitation: "邀请",
  approval_requested: "请求批准",
}

const TYPE_LABELS: Record<string, string> = {
  PullRequest: "Pull Request",
  Issue: "Issue",
  CheckSuite: "检查套件",
  Discussion: "讨论",
  Release: "发布",
  Commit: "提交",
  RepositoryVulnerabilityAlert: "安全告警",
  RepositoryInvitation: "仓库邀请",
}

const TAB_COPY: Record<PersonalTab, { title: string; subtitle: string; emptyTitle: string; emptyBody: string }> = {
  notifications: {
    title: "通知",
    subtitle: "来自 GitHub 的提及、审查请求与仓库动态",
    emptyTitle: "没有未读通知",
    emptyBody: "有新的审查请求、提及或评论时会出现在这里。",
  },
  review: {
    title: "待审 PR",
    subtitle: "待你审查的 open Pull Request",
    emptyTitle: "没有待你审查的 PR",
    emptyBody: "需要你 review 的 open PR 会出现在这里。",
  },
  authored: {
    title: "我的 PR",
    subtitle: "你创建的 open Pull Request",
    emptyTitle: "没有你创建的 open PR",
    emptyBody: "你发起的 open PR 会出现在这里，方便跟踪进展。",
  },
  issues: {
    title: "Issue",
    subtitle: "指派给你的 open Issue",
    emptyTitle: "没有指派给你的 Issue",
    emptyBody: "有人把 Issue 指派给你时会出现在这里。",
  },
  repos: {
    title: "仓库",
    subtitle: "最近更新的仓库",
    emptyTitle: "没有可展示的仓库",
    emptyBody: "你的仓库和参与协作的仓库会出现在这里。",
  },
}

function reasonLabel(reason?: string): string {
  if (!reason) return "通知"
  return REASON_LABELS[reason] ?? reason
}

function typeLabel(type?: string): string {
  return type ? (TYPE_LABELS[type] ?? type) : ""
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

function errorText(error: unknown): string {
  return error instanceof Error ? error.message : "请求失败，请稍后重试。"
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
  onProfileReload,
  onOpenExternal,
  onConnect,
}: PersonalViewProps) {
  const { toast } = useToast()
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

  const copy = TAB_COPY[tab]
  let rows: Row[] = []
  let loading = false
  let error: string | null = null
  let authenticatedByResource = true
  let reload = () => {}

  switch (tab) {
    case "notifications": {
      loading = notifications.loading
      error = notifications.error ?? notifications.data?.error ?? null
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
      error = resource.error ?? resource.data?.error ?? null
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
      error = issues.error ?? issues.data?.error ?? null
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
      error = repos.error ?? repos.data?.error ?? null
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
      toast("已标为已读", { tone: "success" })
    } catch (err) {
      toast(errorText(err), { tone: "danger" })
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
      toast("全部通知已标为已读", { tone: "success" })
    } catch (err) {
      toast(errorText(err), { tone: "danger" })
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
            全部已读
          </Button>
        ) : null}
        <Button
          size="sm"
          variant="ghost"
          leadingIcon={<RefreshCw aria-hidden="true" className={cn("h-3.5 w-3.5", loading && "animate-spin")} />}
          onClick={refreshActive}
        >
          刷新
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
            <p className="text-[var(--text-sm)] text-[var(--ink-muted)]">正在检查 GitHub 登录…</p>
          ) : (
            <EmptyState
              icon={<KeyRound aria-hidden="true" className="h-5 w-5" />}
              title="连接 GitHub，解锁你的工作区"
              description={profile?.error || profileError || "通知、PR、Issue 和仓库需要先登录 GitHub。"}
              action={
                <div className="flex max-w-[420px] flex-col items-center gap-2">
                  <Button variant="primary" onClick={onConnect}>
                    连接 GitHub
                  </Button>
                  <p className="text-center text-[var(--text-xs)] leading-relaxed text-[var(--ink-muted)]">
                    推荐用 GitHub Device Flow 登录；也可以在终端运行 <code className="rc-mono">gh auth login</code>，或设置{" "}
                    <code className="rc-mono">GITHUB_TOKEN</code> 后重启。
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
            title="读取 GitHub 数据失败"
            description={error}
            action={
              <div className="flex items-center gap-2">
                <Button variant="primary" onClick={refreshActive}>
                  重试
                </Button>
                {!authenticatedByResource ? (
                  <Button variant="ghost" onClick={onConnect}>
                    重新连接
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
              <span className="min-w-0 flex-1">检查动态 · {ciRows.length} 条{showCI ? "" : "（已折叠）"}</span>
              <span className="shrink-0 text-[10.5px]">{showCI ? "收起" : "展开"}</span>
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
                      <span>{formatRelativeTime(row.updatedAt)}</span>
                      {row.kind === "notification" ? <span>· {reasonLabel(row.reason)}</span> : null}
                      {row.draft ? <Badge>草稿</Badge> : null}
                    </span>
                  </span>
                  {row.unread ? <span aria-label="未读" className="mt-1.5 h-1.5 w-1.5 shrink-0 rounded-full bg-[var(--accent)]" /> : null}
                </button>
              )
            })}
          </div>
        </aside>

        <section className="rc-scroll min-w-0 flex-1 overflow-y-auto bg-[var(--bg-canvas)] px-7 py-5">
          {selectedRow ? (
            <article className="mx-auto max-w-[720px]">
              <div className="flex flex-wrap items-center gap-2">
                <Badge tone={selectedRow.unread ? "accent" : "neutral"}>{reasonForDetail(selectedRow)}</Badge>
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
                    <DetailField label="更新时间">{formatDateTime(selectedRow.updatedAt)}</DetailField>
                    <DetailField label="原因">{reasonLabel(selectedRow.reason)}</DetailField>
                    {selectedRow.type ? <DetailField label="类型">{typeLabel(selectedRow.type)}</DetailField> : null}
                  </>
                ) : null}
                {selectedRow.kind === "pull" || selectedRow.kind === "issue" ? (
                  <>
                    <DetailField label="作者">{selectedRow.author || "未知"}</DetailField>
                    <DetailField label="更新时间">{formatDateTime(selectedRow.updatedAt)}</DetailField>
                    {selectedRow.kind === "pull" ? <DetailField label="状态">{selectedRow.draft ? "草稿" : "待处理"}</DetailField> : null}
                  </>
                ) : null}
                {selectedRow.kind === "repo" ? (
                  <>
                    <DetailField label="最近更新">{formatDateTime(selectedRow.updatedAt)}</DetailField>
                    {selectedRow.pushedAt ? <DetailField label="最近推送">{formatDateTime(selectedRow.pushedAt)}</DetailField> : null}
                    <DetailField label="可见性">{selectedRow.isPrivate ? "私有仓库" : "公开仓库"}</DetailField>
                  </>
                ) : null}
              </dl>

              <div className="mt-5 flex flex-wrap items-center gap-2">
                <Button
                  variant="primary"
                  leadingIcon={<ExternalLink aria-hidden="true" className="h-4 w-4" />}
                  onClick={() => onOpenExternal(selectedRow.url)}
                >
                  在 GitHub 打开
                </Button>
                {selectedRow.kind === "notification" && selectedRow.unread ? (
                  <Button
                    variant="secondary"
                    loading={pendingId === selectedRow.key}
                    leadingIcon={<Check aria-hidden="true" className="h-4 w-4" />}
                    onClick={() => void handleMarkRead(selectedRow)}
                  >
                    标为已读
                  </Button>
                ) : null}
              </div>
            </article>
          ) : (
            <div className="flex h-full items-center justify-center">
              <EmptyState
                icon={<MousePointerClick aria-hidden="true" className="h-5 w-5" />}
                title="从左侧选择一项"
                description="在这里查看它的详情，或直接打开 GitHub。"
              />
            </div>
          )}
        </section>
      </div>
    </div>
  )
}

function reasonForDetail(row: Row): string {
  if (row.kind === "notification") return reasonLabel(row.reason)
  if (row.kind === "pull") return "Pull Request"
  if (row.kind === "issue") return "Issue"
  return row.isPrivate ? "私有仓库" : "仓库"
}
