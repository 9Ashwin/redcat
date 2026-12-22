import { useEffect, useState, type ReactNode } from "react"
import {
  ArrowRight,
  Bell,
  Bookmark,
  Bot,
  CalendarDays,
  CircleDot,
  Clock,
  Compass,
  GitBranch,
  GitCommit,
  GitPullRequest,
  KeyRound,
  LayoutDashboard,
  Newspaper,
  Pin,
  RefreshCw,
  Sparkles,
} from "lucide-react"
import { Button, IconButton, cn } from "@redcat/ui"
import { fetchAIProviders, fetchDigest, fetchDigestArchive, mediaSrc } from "../lib/api"
import { formatCompact, formatDateTime } from "../lib/format"
import { useI18n } from "../i18n"
import type {
  AIProvidersResponse,
  DailyDigest,
  GitHubProfile,
  Locale,
  PluginManifest,
  Primary,
} from "../lib/types"

interface OverviewViewProps {
  refreshNonce: number
  profile: GitHubProfile | null
  profileLoading: boolean
  plugins: PluginManifest[]
  savedCount: number
  pinnedRepos?: string[]
  notes?: Record<string, string>
  locale: Locale
  onNavigate: (primary: Primary) => void
  onOpenPinnedRepo?: (repo: string) => void
  onOpenAI: () => void
  onConnect: () => void
}

function Card({
  icon,
  eyebrow,
  title,
  children,
  action,
}: {
  icon: ReactNode
  eyebrow: string
  title: string
  children: ReactNode
  action?: ReactNode
}) {
  return (
    <section className="flex min-w-0 flex-col rounded-[var(--radius-card)] border border-[var(--border-subtle)] bg-[var(--bg-surface)] p-5 shadow-[var(--shadow-card)]">
      <div className="flex items-start justify-between gap-3">
        <div className="flex min-w-0 items-start gap-3">
          <span className="flex h-9 w-9 shrink-0 items-center justify-center rounded-full bg-[var(--accent-soft)] text-[var(--accent)]">
            {icon}
          </span>
          <div className="min-w-0">
            <div className="text-[10.5px] font-medium tracking-[0.1em] text-[var(--ink-muted)] uppercase">{eyebrow}</div>
            <h2 className="mt-0.5 text-[17px] leading-tight font-semibold tracking-[-0.015em] text-[var(--ink-primary)]">
              {title}
            </h2>
          </div>
        </div>
        {action}
      </div>
      <div className="mt-4 min-h-0 flex-1">{children}</div>
    </section>
  )
}

function QuickLink({ icon, label, onClick }: { icon: ReactNode; label: string; onClick: () => void }) {
  return (
    <button
      type="button"
      onClick={onClick}
      title={label}
      aria-label={label}
      className="rc-transition inline-flex h-9 items-center gap-2 rounded-full border border-[var(--border-subtle)] bg-[var(--bg-surface)] px-3.5 text-[12px] text-[var(--ink-secondary)] hover:border-[var(--border-strong)] hover:bg-[var(--bg-subtle)] hover:text-[var(--ink-primary)]"
    >
      <span className="flex h-4 w-4 items-center justify-center text-[var(--ink-muted)]">{icon}</span>
      {label}
    </button>
  )
}

export function OverviewView({
  refreshNonce,
  profile,
  profileLoading,
  plugins,
  savedCount,
  pinnedRepos = [],
  notes = {},
  locale,
  onNavigate,
  onOpenPinnedRepo,
  onOpenAI,
  onConnect,
}: OverviewViewProps) {
  const { t } = useI18n()
  const [providers, setProviders] = useState<AIProvidersResponse | null>(null)
  const [digest, setDigest] = useState<DailyDigest | null>(null)
  const [archiveCount, setArchiveCount] = useState(0)
  const [loading, setLoading] = useState(true)
  const [reloadKey, setReloadKey] = useState(0)

  useEffect(() => {
    const controller = new AbortController()
    setLoading(true)
    Promise.allSettled([fetchAIProviders(), fetchDigest(undefined, controller.signal), fetchDigestArchive()]).then(
      (results) => {
        if (controller.signal.aborted) return
        const [providerResult, digestResult, archiveResult] = results
        if (providerResult.status === "fulfilled") setProviders(providerResult.value)
        if (digestResult.status === "fulfilled") setDigest(digestResult.value.digest)
        if (archiveResult.status === "fulfilled") setArchiveCount(archiveResult.value.items.length)
        setLoading(false)
      },
    )
    return () => controller.abort()
  }, [refreshNonce, reloadKey])

  const authenticated = Boolean(profile?.authenticated)
  const availableProviders = providers?.providers.filter((provider) => provider.available) ?? []
  const detectedProviders = providers?.providers.filter((provider) => provider.detected) ?? []
  const unread = profile?.unreadCount ?? 0
  const todayLabel = new Date().toLocaleDateString(locale === "en" ? "en-US" : "zh-CN", {
    month: "long",
    day: "numeric",
    weekday: "long",
  })
  const preferred = providers?.preferred ?? "auto"
  const preferredLabel =
    preferred === "auto"
      ? t("overview.autoPreferred")
      : providers?.providers.find((provider) => provider.id === preferred)?.label ?? preferred

  return (
    <div className="rc-scroll h-full overflow-y-auto">
      <div className="mx-auto w-full max-w-[1160px] px-5 pt-6 pb-14 md:px-8">
        <header className="flex flex-wrap items-start justify-between gap-4">
          <div>
            <div className="flex items-center gap-2 text-[11px] font-medium tracking-[0.14em] text-[var(--ink-muted)] uppercase">
              <LayoutDashboard aria-hidden="true" className="h-3.5 w-3.5" />
              {t("overview.eyebrow")}
            </div>
            <h1 className="mt-2 text-[30px] leading-[1.15] font-semibold tracking-[-0.03em] text-[var(--ink-primary)]">
              {t("overview.title")}
            </h1>
            <p className="mt-2 text-[var(--text-sm)] text-[var(--ink-secondary)]">{t("overview.subtitle")}</p>
          </div>
          <div className="flex items-center gap-2">
            <span className="inline-flex h-9 items-center gap-1.5 rounded-full bg-[var(--bg-subtle)] px-3 text-[12px] text-[var(--ink-secondary)]">
              <CalendarDays aria-hidden="true" className="h-3.5 w-3.5" />
              {todayLabel}
            </span>
            <IconButton
              label={t("overview.refresh")}
              variant="secondary"
              onClick={() => setReloadKey((value) => value + 1)}
              disabled={loading}
            >
              <RefreshCw aria-hidden="true" className={cn("h-4 w-4", loading && "animate-spin")} />
            </IconButton>
          </div>
        </header>

        <div className="mt-4 flex flex-wrap items-center gap-2">
          <Button
            variant="primary"
            size="sm"
            leadingIcon={<Compass aria-hidden="true" className="h-4 w-4" />}
            onClick={() => onNavigate("home")}
            className="rounded-full px-4"
          >
            {t("overview.browseGitHub")}
          </Button>
          <Button
            variant="secondary"
            size="sm"
            leadingIcon={<Newspaper aria-hidden="true" className="h-4 w-4" />}
            onClick={() => onNavigate("digest")}
            className="rounded-full px-4"
          >
            {t("overview.openDigest")}
          </Button>
        </div>

        <div className="mt-6 grid gap-4 lg:grid-cols-3">
          <Card
            icon={<GitBranch aria-hidden="true" className="h-[17px] w-[17px]" strokeWidth={1.75} />}
            eyebrow={t("overview.pluginSource")}
            title="GitHub"
            action={
              <span
                className={cn(
                  "rounded-full px-2.5 py-0.5 text-[10.5px] font-medium",
                  authenticated
                    ? "bg-[var(--accent-soft)] text-[var(--accent)]"
                    : "bg-[var(--bg-subtle)] text-[var(--ink-muted)]",
                )}
              >
                {authenticated
                  ? t("overview.connected")
                  : profileLoading
                    ? t("overview.checking")
                    : t("overview.notConnected")}
              </span>
            }
          >
            {authenticated ? (
              <div className="flex items-center gap-3">
                {mediaSrc(profile?.avatarUrl) ? (
                  <img
                    src={mediaSrc(profile?.avatarUrl)}
                    alt=""
                    className="h-9 w-9 rounded-full bg-[var(--bg-subtle)] object-cover"
                  />
                ) : (
                  <span className="flex h-9 w-9 items-center justify-center rounded-full bg-[var(--accent-soft)] text-[13px] font-semibold text-[var(--accent)]">
                    {(profile?.login ?? "G").slice(0, 1).toUpperCase()}
                  </span>
                )}
                <div className="min-w-0">
                  <div className="truncate text-[15px] font-semibold text-[var(--ink-primary)]">@{profile?.login}</div>
                  <div className="mt-0.5 text-[12px] text-[var(--ink-muted)]">{t("overview.githubHint")}</div>
                </div>
              </div>
            ) : (
              <p className="text-[13px] text-[var(--ink-secondary)]">{t("overview.githubHint")}</p>
            )}
            <div className="mt-4 grid grid-cols-3 gap-2">
              <div className="rounded-[var(--radius-control)] bg-[var(--bg-subtle)] px-3 py-2.5">
                <div className="rc-tabular text-[19px] leading-none font-semibold text-[var(--ink-primary)]">
                  {authenticated ? formatCompact(unread, locale) : "—"}
                </div>
                <div className="mt-1.5 text-[11px] text-[var(--ink-muted)]">{t("overview.unread")}</div>
              </div>
              <div className="rounded-[var(--radius-control)] bg-[var(--bg-subtle)] px-3 py-2.5">
                <div className="rc-tabular text-[19px] leading-none font-semibold text-[var(--ink-primary)]">
                  {formatCompact(savedCount, locale)}
                </div>
                <div className="mt-1.5 text-[11px] text-[var(--ink-muted)]">{t("overview.saved")}</div>
              </div>
              <div className="rounded-[var(--radius-control)] bg-[var(--bg-subtle)] px-3 py-2.5">
                <div className="rc-tabular text-[19px] leading-none font-semibold text-[var(--ink-primary)]">
                  {plugins.length}
                </div>
                <div className="mt-1.5 text-[11px] text-[var(--ink-muted)]">{t("overview.plugins")}</div>
              </div>
            </div>
            <div className="mt-3 flex flex-wrap gap-2">
              {authenticated ? (
                <Button size="sm" variant="secondary" onClick={() => onNavigate("notifications")} className="rounded-full">
                  {t("overview.openNotifications")}
                </Button>
              ) : (
                <Button size="sm" variant="secondary" onClick={onConnect} className="rounded-full">
                  {t("overview.connectGitHub")}
                </Button>
              )}
              <Button size="sm" variant="ghost" onClick={() => onNavigate("home")} className="rounded-full">
                {t("overview.browseGitHub")}
                <ArrowRight aria-hidden="true" className="ml-1 h-3.5 w-3.5" />
              </Button>
            </div>
          </Card>

          <Card
            icon={<Bot aria-hidden="true" className="h-[17px] w-[17px]" strokeWidth={1.75} />}
            eyebrow={t("overview.modelsEyebrow")}
            title={t("overview.modelsTitle")}
          >
            <div className="flex items-baseline gap-2">
              <span className="rc-tabular text-[30px] leading-none font-semibold text-[var(--ink-primary)]">
                {providers ? availableProviders.length : "—"}
              </span>
              <span className="text-[12px] text-[var(--ink-muted)]">
                {t("overview.availableOf", { total: providers?.providers.length ?? 0 })}
              </span>
            </div>
            <p className="mt-2 text-[12.5px] text-[var(--ink-secondary)]">
              {t("overview.preferred")}: <span className="font-medium text-[var(--ink-primary)]">{preferredLabel}</span>
            </p>
            <div className="mt-3 flex flex-wrap gap-1.5">
              {detectedProviders.length > 0 ? (
                detectedProviders.map((provider) => (
                  <span
                    key={provider.id}
                    title={provider.id === "api" ? t("ai.providerLabelApi") : provider.label}
                    className="inline-flex items-center gap-1.5 rounded-full bg-[var(--bg-subtle)] px-2.5 py-1 text-[11px] text-[var(--ink-secondary)]"
                  >
                    <span
                      className={cn(
                        "h-1.5 w-1.5 rounded-full",
                        provider.available ? "bg-[var(--status-success)]" : "bg-[var(--border-strong)]",
                      )}
                    />
                    {provider.id === "api" ? t("ai.providerLabelApi") : provider.label}
                  </span>
                ))
              ) : (
                <span className="text-[12px] text-[var(--ink-muted)]">{t("overview.noProviders")}</span>
              )}
            </div>
            <div className="mt-4">
              <Button
                size="sm"
                variant="secondary"
                leadingIcon={<Bot aria-hidden="true" className="h-3.5 w-3.5" />}
                onClick={onOpenAI}
                className="rounded-full"
              >
                {t("overview.configureModels")}
              </Button>
            </div>
          </Card>

          <Card
            icon={<Newspaper aria-hidden="true" className="h-[17px] w-[17px]" strokeWidth={1.75} />}
            eyebrow={t("overview.featurePlugin")}
            title={t("plugins.aiDigest.name")}
          >
            {digest ? (
              <>
                <div className="flex items-center gap-1.5 text-[11px] text-[var(--ink-muted)]">
                  <span className="rounded-full bg-[var(--accent-soft)] px-2 py-0.5 font-medium text-[var(--accent)]">
                    {digest.date}
                  </span>
                  <Clock aria-hidden="true" className="h-3 w-3" />
                  {formatDateTime(digest.generatedAt, locale)}
                </div>
                <h3 className="mt-2 line-clamp-2 text-[15px] leading-[1.45] font-semibold text-[var(--ink-primary)]">
                  {digest.title}
                </h3>
                <p className="mt-1.5 line-clamp-2 text-[12.5px] leading-relaxed text-[var(--ink-secondary)]">
                  {digest.summary}
                </p>
              </>
            ) : (
              <p className="text-[13px] text-[var(--ink-secondary)]">
                {loading ? t("overview.digestLoading") : t("overview.digestEmpty")}
              </p>
            )}
            <div className="mt-4 flex items-center gap-3">
              <Button size="sm" variant="secondary" onClick={() => onNavigate("digest")} className="rounded-full">
                {digest ? t("overview.generatedDigest") : t("overview.generateDigest")}
                <ArrowRight aria-hidden="true" className="ml-1 h-3.5 w-3.5" />
              </Button>
              {archiveCount > 0 ? (
                <span className="text-[11px] text-[var(--ink-muted)]">
                  {t("overview.digestArchiveCount", { count: archiveCount })}
                </span>
              ) : null}
            </div>
          </Card>
        </div>

        <section className="mt-8">
          <div className="flex items-end justify-between gap-2">
            <h2 className="text-[16px] font-semibold tracking-[-0.01em] text-[var(--ink-primary)]">
              {t("overview.pluginsTitle")}
            </h2>
            <span className="text-[11px] text-[var(--ink-muted)]">{t("overview.pluginCount", { count: plugins.length })}</span>
          </div>
          <div className="mt-3 grid gap-3 md:grid-cols-2">
            {plugins.map((plugin) => {
              const name = plugin.id === "github" ? "GitHub" : plugin.id === "ai-digest" ? t("plugins.aiDigest.name") : plugin.name
              return (
                <article
                  key={plugin.id}
                  className="flex min-w-0 items-center gap-3 rounded-[var(--radius-card)] border border-[var(--border-subtle)] bg-[var(--bg-surface)] p-4 shadow-[var(--shadow-card)]"
                >
                  <span className="flex h-9 w-9 shrink-0 items-center justify-center rounded-[var(--radius-control)] bg-[var(--bg-subtle)] text-[var(--ink-secondary)]">
                    {plugin.icon === "github" ? (
                      <GitBranch aria-hidden="true" className="h-4 w-4" />
                    ) : (
                      <Sparkles aria-hidden="true" className="h-4 w-4" />
                    )}
                  </span>
                  <div className="min-w-0 flex-1">
                    <h3 className="text-[14px] font-semibold text-[var(--ink-primary)]">{name}</h3>
                    <p className="mt-0.5 truncate text-[12px] text-[var(--ink-secondary)]">
                      {plugin.id === "github"
                        ? t("overview.githubPluginDescription")
                        : plugin.id === "ai-digest"
                          ? t("overview.digestPluginDescription")
                          : plugin.description}
                    </p>
                  </div>
                  <IconButton
                    label={t("overview.openPlugin", { name })}
                    variant="ghost"
                    size="sm"
                    onClick={() => onNavigate(plugin.primary as Primary)}
                    className="rounded-full"
                  >
                    <ArrowRight aria-hidden="true" className="h-4 w-4" />
                  </IconButton>
                </article>
              )
            })}
          </div>
        </section>

        {pinnedRepos.length > 0 ? (
          <section className="mt-8">
            <div className="mb-3 flex items-center justify-between gap-2">
              <h2 className="flex items-center gap-1.5 text-[16px] font-semibold tracking-[-0.01em] text-[var(--ink-primary)]">
                <Pin aria-hidden="true" className="h-4 w-4 text-[var(--accent)]" />
                {t("pins.overviewTitle")}
              </h2>
              <span className="rc-tabular text-[12px] text-[var(--ink-muted)]">
                {t("pins.overviewCount", { count: pinnedRepos.length })}
              </span>
            </div>
            <div className="flex flex-wrap gap-2">
              {pinnedRepos.map((repo) => {
                const note = notes[repo]?.trim()
                return (
                  <button
                    key={repo}
                    type="button"
                    onClick={() => onOpenPinnedRepo?.(repo)}
                    title={note ? `${repo} · ${note}` : repo}
                    className="rc-transition inline-flex max-w-[300px] items-center gap-2 rounded-full border border-[var(--border-subtle)] bg-[var(--bg-surface)] px-3.5 py-2 text-left text-[12px] text-[var(--ink-primary)] hover:border-[var(--border-strong)] hover:bg-[var(--bg-subtle)]"
                  >
                    <Pin aria-hidden="true" className="h-3.5 w-3.5 shrink-0 text-[var(--accent)]" />
                    <span className="truncate font-mono font-medium">{repo}</span>
                    {note ? <span className="truncate text-[11px] text-[var(--ink-muted)]">· {note}</span> : null}
                  </button>
                )
              })}
            </div>
          </section>
        ) : null}

        <section className="mt-8">
          <h2 className="mb-3 text-[16px] font-semibold tracking-[-0.01em] text-[var(--ink-primary)]">
            {t("overview.shortcutsTitle")}
          </h2>
          <div className="flex flex-wrap gap-2">
            <QuickLink icon={<Bell className="h-3.5 w-3.5" />} label={t("sidebar.notifications")} onClick={() => onNavigate("notifications")} />
            <QuickLink icon={<GitPullRequest className="h-3.5 w-3.5" />} label={t("sidebar.review")} onClick={() => onNavigate("review")} />
            <QuickLink icon={<GitCommit className="h-3.5 w-3.5" />} label={t("sidebar.authored")} onClick={() => onNavigate("authored")} />
            <QuickLink icon={<CircleDot className="h-3.5 w-3.5" />} label={t("sidebar.issues")} onClick={() => onNavigate("issues")} />
            <QuickLink icon={<KeyRound className="h-3.5 w-3.5" />} label={t("commands.repos")} onClick={() => onNavigate("repos")} />
            <QuickLink icon={<Bookmark className="h-3.5 w-3.5" />} label={t("sidebar.saved")} onClick={() => onNavigate("saved")} />
          </div>
        </section>
      </div>
    </div>
  )
}
