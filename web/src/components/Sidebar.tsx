import { Bookmark, Compass, Moon, Sun } from "lucide-react"
import { Badge, IconButton, cn, type Theme } from "@redcat/ui"
import type { DiscoverView } from "../lib/types"
import { brandMark, brandMarkOnDark } from "../brand"

export interface SidebarProps {
  view: DiscoverView
  onViewChange: (view: DiscoverView) => void
  savedCount: number
  theme: Theme
  onToggleTheme: () => void
}

function NavItem({
  active,
  icon,
  label,
  count,
  onClick,
}: {
  active: boolean
  icon: React.ReactNode
  label: string
  count?: number
  onClick: () => void
}) {
  return (
    <button
      type="button"
      onClick={onClick}
      aria-current={active ? "page" : undefined}
      className={cn(
        "rc-transition flex w-full items-center gap-2 rounded-[var(--radius-control)] px-2.5 py-2 text-left text-[var(--text-sm)]",
        active
          ? "bg-[var(--bg-subtle)] font-semibold text-[var(--ink-primary)]"
          : "text-[var(--ink-secondary)] hover:bg-[var(--bg-subtle)] hover:text-[var(--ink-primary)]",
      )}
    >
      <span className={cn("shrink-0", active ? "text-[var(--accent)]" : "text-[var(--ink-muted)]")}>{icon}</span>
      <span className="min-w-0 flex-1 truncate">{label}</span>
      {typeof count === "number" && count > 0 ? (
        <span className="rc-tabular shrink-0 rounded-[var(--radius-badge)] bg-[var(--bg-subtle)] px-1.5 text-[11px] font-normal text-[var(--ink-muted)]">
          {count}
        </span>
      ) : null}
    </button>
  )
}

export function Sidebar({ view, onViewChange, savedCount, theme, onToggleTheme }: SidebarProps) {
  return (
    <div className="flex h-full min-h-0 flex-col">
      <div className="flex items-center gap-2.5 px-4 pt-5 pb-5">
        <img
          src={theme === "dark" ? brandMarkOnDark : brandMark}
          alt=""
          width={30}
          height={30}
          className="h-[30px] w-[30px] shrink-0 select-none object-contain"
          draggable={false}
        />
        <div className="min-w-0">
          <div className="text-[17px] leading-none font-semibold tracking-[-0.02em] text-[var(--ink-primary)]">
            redcat
          </div>
          <div className="mt-1 text-[11px] leading-none text-[var(--ink-muted)]">小红猫 · 刷 GitHub</div>
        </div>
      </div>

      <nav aria-label="主导航" className="rc-scroll min-h-0 flex-1 overflow-y-auto px-3 pb-3">
        <p className="px-2.5 pb-1.5 text-[11px] font-medium tracking-[0.14em] text-[var(--ink-muted)]">浏览</p>
        <div className="space-y-0.5">
          <NavItem
            active={view === "discover"}
            icon={<Compass aria-hidden className="h-[17px] w-[17px]" strokeWidth={1.75} />}
            label="发现"
            onClick={() => onViewChange("discover")}
          />
          <NavItem
            active={view === "saved"}
            icon={<Bookmark aria-hidden className="h-[17px] w-[17px]" strokeWidth={1.75} />}
            label="收藏"
            count={savedCount}
            onClick={() => onViewChange("saved")}
          />
        </div>

        <p className="mt-6 px-2.5 pb-1.5 text-[11px] font-medium tracking-[0.14em] text-[var(--ink-muted)]">数据源</p>
        <div className="space-y-1 px-2.5 text-[var(--text-xs)]">
          <div className="flex items-center gap-2 py-1 text-[var(--ink-secondary)]">
            <span aria-hidden className="h-1.5 w-1.5 shrink-0 rounded-full bg-[var(--status-success)]" />
            <span className="min-w-0 flex-1 truncate">GitHub 搜索</span>
            <span className="text-[var(--ink-muted)]">在线</span>
          </div>
          <div className="flex items-center gap-2 py-1 text-[var(--ink-muted)]">
            <span aria-hidden className="h-1.5 w-1.5 shrink-0 rounded-full bg-[var(--border-strong)]" />
            <span className="min-w-0 flex-1 truncate">RSS 等插件</span>
            <Badge>0.3</Badge>
          </div>
        </div>
      </nav>

      <div className="flex shrink-0 items-center justify-between gap-2 border-t border-[var(--border-subtle)] px-3 py-3">
        <div className="pl-1.5 text-[11px] leading-tight text-[var(--ink-muted)]">
          <div className="rc-mono">v0.1.0</div>
          <div className="mt-0.5">本地优先</div>
        </div>
        <IconButton
          label={theme === "dark" ? "切换到浅色模式" : "切换到深色模式"}
          onClick={onToggleTheme}
          variant="secondary"
          className="h-8 w-8"
        >
          {theme === "dark" ? <Sun aria-hidden className="h-4 w-4" /> : <Moon aria-hidden className="h-4 w-4" />}
        </IconButton>
      </div>
    </div>
  )
}
