import type { ReactNode } from "react"
import {
  Bell,
  Bookmark,
  CircleDot,
  Compass,
  GitCommit,
  GitBranch,
  GitPullRequest,
  KeyRound,
  LayoutDashboard,
  Newspaper,
  Settings,
  Sparkles,
  Star,
  Users,
} from "lucide-react"
import { cn, type Theme } from "@redcat/ui"
import { mediaSrc } from "../lib/api"
import type { GitHubProfile, PluginManifest, Primary } from "../lib/types"
import { brandMarkLarge, brandMarkOnDark } from "../brand"
import { useI18n, type TFunction } from "../i18n"
import { version } from "../../../package.json"

export interface SidebarProps {
  primary: Primary
  onPrimaryChange: (primary: Primary) => void
  unread: number
  profile: GitHubProfile | null
  profileLoading?: boolean
  onProfileClick: () => void
  theme: Theme
  onOpenSettings: () => void
  plugins?: PluginManifest[]
}

interface NavRowProps {
  active: boolean
  icon: ReactNode
  label: string
  count?: number
  onClick: () => void
}

function NavRow({ active, icon, label, count, onClick }: NavRowProps) {
  return (
    <button
      type="button"
      onClick={onClick}
      aria-current={active ? "page" : undefined}
      className={cn(
        "rc-transition flex h-10 w-full items-center gap-3 rounded-full px-4 text-left text-[var(--text-base)]",
        active
          ? "bg-[var(--bg-subtle)] font-semibold text-[var(--ink-primary)]"
          : "text-[var(--ink-secondary)] hover:bg-[var(--bg-subtle)] hover:text-[var(--ink-primary)]",
      )}
    >
      <span aria-hidden="true" className="flex h-5 w-5 shrink-0 items-center justify-center">
        {icon}
      </span>
      <span className="min-w-0 flex-1 truncate">{label}</span>
      {typeof count === "number" && count > 0 ? (
        <span className="rc-tabular flex h-[18px] min-w-[18px] shrink-0 items-center justify-center rounded-full bg-[var(--accent)] px-1.5 text-[10.5px] leading-none font-semibold text-[var(--ink-on-accent)]">
          {count > 99 ? "99+" : count}
        </span>
      ) : null}
    </button>
  )
}

const iconProps = { className: "h-[18px] w-[18px]", strokeWidth: 1.75 } as const

function ProfileRow({
  profile,
  loading,
  active,
  onClick,
}: {
  profile: GitHubProfile | null
  loading: boolean
  active: boolean
  onClick: () => void
}) {
  const { t } = useI18n()
  const authenticated = Boolean(profile?.authenticated)
  const login = profile?.login?.trim() ?? ""
  const avatar = mediaSrc(profile?.avatarUrl)
  const label = authenticated
    ? login || t("sidebar.connected")
    : loading
      ? t("sidebar.loadingGitHub")
      : t("common.connectGitHub")

  return (
    <button
      type="button"
      onClick={onClick}
      aria-current={active ? "page" : undefined}
      title={authenticated ? t("sidebar.profileTitleConnected", { login }) : t("common.connectGitHub")}
      className={cn(
        "rc-transition flex h-11 w-full items-center gap-2.5 rounded-full px-3 text-left text-[var(--text-sm)]",
        active
          ? "bg-[var(--bg-subtle)] font-semibold text-[var(--ink-primary)]"
          : "text-[var(--ink-secondary)] hover:bg-[var(--bg-subtle)] hover:text-[var(--ink-primary)]",
      )}
    >
      {authenticated ? (
        avatar ? (
          <img
            src={avatar}
            alt=""
            className="h-7 w-7 shrink-0 rounded-full bg-[var(--bg-subtle)] object-cover"
          />
        ) : (
          <span className="flex h-7 w-7 shrink-0 items-center justify-center rounded-full bg-[var(--accent-soft)] text-[11px] font-semibold text-[var(--accent)]">
            {(login || "G").slice(0, 1).toUpperCase()}
          </span>
        )
      ) : (
        <span className="flex h-7 w-7 shrink-0 items-center justify-center rounded-full bg-[var(--accent-soft)] text-[var(--accent)]">
          <KeyRound aria-hidden="true" className="h-3.5 w-3.5" strokeWidth={1.75} />
        </span>
      )}
      <span className="min-w-0 flex-1 truncate">{label}</span>
    </button>
  )
}

function pluginLabel(plugin: PluginManifest, t: TFunction): string {
  if (plugin.id === "github") return t("plugins.github.name")
  if (plugin.id === "ai-digest") return t("plugins.aiDigest.name")
  return plugin.name
}

export function Sidebar({
  primary,
  onPrimaryChange,
  unread,
  profile,
  profileLoading = false,
  onProfileClick,
  theme,
  onOpenSettings,
  plugins = [],
}: SidebarProps) {
  const { t } = useI18n()
  const activePluginId =
    plugins.find((plugin) => plugin.primary === primary)?.id ??
    (plugins.length === 0 || (primary !== "digest" && primary !== "overview") ? "github" : "")
  const showGitHubNav = activePluginId === "github"

  return (
    <div className="flex h-full min-h-0 flex-col px-3 pt-5 pb-4">
      <div className="mb-4 flex items-center gap-2.5 px-2">
        <img
          src={theme === "dark" ? brandMarkOnDark : brandMarkLarge}
          alt=""
          width={34}
          height={34}
          className="h-[34px] w-[34px] shrink-0 object-contain select-none"
          draggable={false}
        />
        <div className="min-w-0">
          <div className="text-[19px] leading-none font-bold tracking-[-0.03em] text-[var(--ink-primary)]">
            {t("brand.name")}
          </div>
          <div className="mt-1 text-[11px] leading-none text-[var(--ink-muted)]">{t("brand.tagline")}</div>
        </div>
      </div>

      <nav aria-label={t("sidebar.mainNav")} className="rc-scroll min-h-0 flex-1 overflow-y-auto">
        <p className="px-4 pb-1.5 text-[11px] font-medium tracking-[0.12em] text-[var(--ink-muted)]">
          {t("sidebar.workspacePlugins")}
        </p>
        <div className="space-y-1">
          <NavRow
            active={primary === "overview"}
            icon={<LayoutDashboard {...iconProps} />}
            label={t("sidebar.overview")}
            onClick={() => onPrimaryChange("overview")}
          />
          {plugins.map((plugin) => (
            <NavRow
              key={plugin.id}
              active={activePluginId === plugin.id}
              icon={
                plugin.icon === "github" ? (
                  <GitBranch {...iconProps} />
                ) : plugin.icon === "newspaper" ? (
                  <Newspaper {...iconProps} />
                ) : (
                  <Sparkles {...iconProps} />
                )
              }
              label={pluginLabel(plugin, t)}
              onClick={() => onPrimaryChange(plugin.primary as Primary)}
            />
          ))}
        </div>

        {showGitHubNav ? (
          <div className="mt-4 border-t border-[var(--border-subtle)] pt-3">
        <div className="space-y-1">
          <NavRow
            active={primary === "home"}
            icon={<Compass {...iconProps} />}
            label={t("sidebar.home")}
            onClick={() => onPrimaryChange("home")}
          />
          <NavRow
            active={primary === "following"}
            icon={<Users {...iconProps} />}
            label={t("sidebar.following")}
            onClick={() => onPrimaryChange("following")}
          />
          <NavRow
            active={primary === "latest"}
            icon={<Sparkles {...iconProps} />}
            label={t("sidebar.latest")}
            onClick={() => onPrimaryChange("latest")}
          />
          <NavRow
            active={primary === "saved"}
            icon={<Bookmark {...iconProps} />}
            label={t("sidebar.saved")}
            onClick={() => onPrimaryChange("saved")}
          />
        </div>

        <p className="px-4 pt-5 pb-1.5 text-[11px] font-medium tracking-[0.12em] text-[var(--ink-muted)]">
          {t("sidebar.myGitHub")}
        </p>
        <div className="space-y-1">
          <NavRow
            active={primary === "starred"}
            icon={<Star {...iconProps} />}
            label={t("sidebar.starred")}
            onClick={() => onPrimaryChange("starred")}
          />
          <NavRow
            active={primary === "notifications"}
            icon={<Bell {...iconProps} />}
            label={t("sidebar.notifications")}
            count={unread}
            onClick={() => onPrimaryChange("notifications")}
          />
          <NavRow
            active={primary === "review"}
            icon={<GitPullRequest {...iconProps} />}
            label={t("sidebar.review")}
            onClick={() => onPrimaryChange("review")}
          />
          <NavRow
            active={primary === "authored"}
            icon={<GitCommit {...iconProps} />}
            label={t("sidebar.authored")}
            onClick={() => onPrimaryChange("authored")}
          />
          <NavRow
            active={primary === "issues"}
            icon={<CircleDot {...iconProps} />}
            label={t("sidebar.issues")}
            onClick={() => onPrimaryChange("issues")}
          />
          <ProfileRow
            profile={profile}
            loading={profileLoading}
            active={primary === "repos"}
            onClick={onProfileClick}
          />
        </div>

          </div>
        ) : null}
      </nav>

      <div className="mt-3 shrink-0 space-y-1 border-t border-[var(--border-subtle)] pt-3">
        <button
          type="button"
          onClick={onOpenSettings}
          className="rc-transition flex h-9 w-full items-center gap-3 rounded-full px-4 text-left text-[var(--text-sm)] text-[var(--ink-muted)] hover:bg-[var(--bg-subtle)] hover:text-[var(--ink-primary)]"
        >
          <Settings aria-hidden="true" className="h-[15px] w-[15px]" strokeWidth={1.75} />
          <span>{t("sidebar.settings")}</span>
        </button>
        <div className="px-4 pt-1 font-mono text-[10.5px] text-[var(--ink-muted)]">{t("sidebar.localFirst", { version })}</div>
      </div>
    </div>
  )
}
