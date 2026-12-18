import type { ReactNode } from "react"
import {
  Bell,
  Bot,
  Bookmark,
  CircleDot,
  Compass,
  GitCommit,
  GitPullRequest,
  KeyRound,
  Moon,
  Newspaper,
  RefreshCw,
  Sparkles,
  Sun,
  Users,
} from "lucide-react"
import { cn, type Theme } from "@redcat/ui"
import { mediaSrc } from "../lib/api"
import type { GitHubProfile, PluginManifest, Primary } from "../lib/types"
import { brandMarkLarge, brandMarkOnDark } from "../brand"

export interface SidebarProps {
  primary: Primary
  onPrimaryChange: (primary: Primary) => void
  unread: number
  profile: GitHubProfile | null
  profileLoading?: boolean
  onProfileClick: () => void
  theme: Theme
  onToggleTheme: () => void
  onRefresh: () => void
  refreshing?: boolean
  onOpenAI: () => void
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
  const authenticated = Boolean(profile?.authenticated)
  const login = profile?.login?.trim() ?? ""
  const avatar = mediaSrc(profile?.avatarUrl)
  const label = authenticated ? login || "已连接 GitHub" : loading ? "读取 GitHub…" : "连接 GitHub"

  return (
    <button
      type="button"
      onClick={onClick}
      aria-current={active ? "page" : undefined}
      title={authenticated ? `@${login} · 最近更新的仓库` : "连接 GitHub"}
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

export function Sidebar({
  primary,
  onPrimaryChange,
  unread,
  profile,
  profileLoading = false,
  onProfileClick,
  theme,
  onToggleTheme,
  onRefresh,
  refreshing = false,
  onOpenAI,
  plugins = [],
}: SidebarProps) {
  const discoverActive = primary === "home" || primary === "following" || primary === "latest" || primary === "saved"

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
          <div className="text-[19px] leading-none font-bold tracking-[-0.03em] text-[var(--ink-primary)]">redcat</div>
          <div className="mt-1 text-[11px] leading-none text-[var(--ink-muted)]">小红猫 · 刷 GitHub</div>
        </div>
      </div>

      <nav aria-label="主导航" className="rc-scroll min-h-0 flex-1 overflow-y-auto">
        <div className="space-y-1">
          <NavRow
            active={primary === "home"}
            icon={<Compass {...iconProps} />}
            label="首页"
            onClick={() => onPrimaryChange("home")}
          />
          <NavRow
            active={primary === "following"}
            icon={<Users {...iconProps} />}
            label="关注"
            onClick={() => onPrimaryChange("following")}
          />
          <NavRow
            active={primary === "latest"}
            icon={<Sparkles {...iconProps} />}
            label="最新"
            onClick={() => onPrimaryChange("latest")}
          />
          <NavRow
            active={primary === "saved"}
            icon={<Bookmark {...iconProps} />}
            label="收藏"
            onClick={() => onPrimaryChange("saved")}
          />
        </div>

        <p className="px-4 pt-5 pb-1.5 text-[11px] font-medium tracking-[0.12em] text-[var(--ink-muted)]">我的 GitHub</p>
        <div className="space-y-1">
          <NavRow
            active={primary === "notifications"}
            icon={<Bell {...iconProps} />}
            label="通知"
            count={unread}
            onClick={() => onPrimaryChange("notifications")}
          />
          <NavRow
            active={primary === "review"}
            icon={<GitPullRequest {...iconProps} />}
            label="待审 PR"
            onClick={() => onPrimaryChange("review")}
          />
          <NavRow
            active={primary === "authored"}
            icon={<GitCommit {...iconProps} />}
            label="我的 PR"
            onClick={() => onPrimaryChange("authored")}
          />
          <NavRow
            active={primary === "issues"}
            icon={<CircleDot {...iconProps} />}
            label="Issue"
            onClick={() => onPrimaryChange("issues")}
          />
          <ProfileRow
            profile={profile}
            loading={profileLoading}
            active={primary === "repos"}
            onClick={onProfileClick}
          />
        </div>

        {plugins.length > 0 ? (
          <>
            <p className="px-4 pt-5 pb-1.5 text-[11px] font-medium tracking-[0.12em] text-[var(--ink-muted)]">插件</p>
            <div className="space-y-1">
              {plugins.filter((plugin) => plugin.id !== "github").map((plugin) => (
                <NavRow
                  key={plugin.id}
                  active={primary === plugin.primary}
                  icon={plugin.icon === "newspaper" ? <Newspaper {...iconProps} /> : <Sparkles {...iconProps} />}
                  label={plugin.name}
                  onClick={() => onPrimaryChange(plugin.primary as Primary)}
                />
              ))}
            </div>
          </>
        ) : null}
      </nav>

      <div className="mt-3 shrink-0 space-y-1 border-t border-[var(--border-subtle)] pt-3">
        <button
          type="button"
          onClick={onOpenAI}
          className="rc-transition flex h-9 w-full items-center gap-3 rounded-full px-4 text-left text-[var(--text-sm)] text-[var(--ink-muted)] hover:bg-[var(--bg-subtle)] hover:text-[var(--ink-primary)]"
        >
          <Bot aria-hidden="true" className="h-[15px] w-[15px]" strokeWidth={1.75} />
          <span>AI 分析工具</span>
        </button>
        <button
          type="button"
          onClick={onRefresh}
          disabled={refreshing}
          className="rc-transition flex h-9 w-full items-center gap-3 rounded-full px-4 text-left text-[var(--text-sm)] text-[var(--ink-muted)] hover:bg-[var(--bg-subtle)] hover:text-[var(--ink-primary)] disabled:opacity-60"
        >
          <RefreshCw aria-hidden="true" className={cn("h-[15px] w-[15px]", refreshing && "animate-spin")} strokeWidth={1.75} />
          <span>{primary === "digest" ? "刷新日报" : discoverActive ? "刷新推荐" : "刷新 GitHub"}</span>
        </button>
        <button
          type="button"
          onClick={onToggleTheme}
          aria-label={theme === "dark" ? "切换到浅色模式" : "切换到深色模式"}
          className="rc-transition flex h-9 w-full items-center gap-3 rounded-full px-4 text-left text-[var(--text-sm)] text-[var(--ink-muted)] hover:bg-[var(--bg-subtle)] hover:text-[var(--ink-primary)]"
        >
          {theme === "dark" ? (
            <Sun aria-hidden="true" className="h-[15px] w-[15px]" strokeWidth={1.75} />
          ) : (
            <Moon aria-hidden="true" className="h-[15px] w-[15px]" strokeWidth={1.75} />
          )}
          <span>{theme === "dark" ? "浅色外观" : "深色外观"}</span>
        </button>
        <div className="px-4 pt-1 font-mono text-[10.5px] text-[var(--ink-muted)]">v0.1.0 · 本地优先</div>
      </div>
    </div>
  )
}
