import { useEffect, type ReactNode } from "react"
import { cn } from "../cn"

export interface AppShellLayoutProps {
  /** Brand, primary navigation and account/actions; rendered in the 208px rail. */
  sidebar: ReactNode
  /** Optional fixed area above the content. New Xiaohongshu screens usually omit it. */
  topbar?: ReactNode
  children: ReactNode
  /** Optional legacy right-hand drawer; the editorial detail uses a modal instead. */
  detail?: ReactNode
  detailOpen?: boolean
  onDismissDetail?: () => void
  className?: string
}

/**
 * Full-height shell for the editorial desktop UI: a white navigation rail on
 * the left and a warm canvas on the right. Children own their internal scroll
 * so headers can stay fixed while the feed scrolls independently.
 */
export function AppShellLayout({
  sidebar,
  topbar,
  children,
  detail,
  detailOpen = false,
  onDismissDetail,
  className,
}: AppShellLayoutProps) {
  useEffect(() => {
    if (!detailOpen) return
    function onKeyDown(event: KeyboardEvent) {
      if (event.key === "Escape") onDismissDetail?.()
    }
    window.addEventListener("keydown", onKeyDown)
    return () => window.removeEventListener("keydown", onKeyDown)
  }, [detailOpen, onDismissDetail])

  return (
    <div
      className={cn(
        "flex h-full min-h-0 w-full overflow-hidden bg-[var(--bg-canvas)] text-[var(--ink-primary)]",
        className,
      )}
    >
      <aside className="flex w-[var(--sidebar-width)] shrink-0 flex-col overflow-hidden border-r border-[var(--border-subtle)] bg-[var(--bg-canvas)]">
        {sidebar}
      </aside>

      <div className="relative flex min-h-0 min-w-0 flex-1 flex-col overflow-hidden">
        {topbar ? <div className="shrink-0">{topbar}</div> : null}
        <div className="relative min-h-0 flex-1 overflow-hidden">
          {children}

          {detailOpen && detail ? (
            <div className="absolute inset-0 z-30 flex justify-end">
              <button
                type="button"
                aria-label="关闭详情遮罩"
                tabIndex={-1}
                onClick={onDismissDetail}
                className="rc-fade-enter absolute inset-0 cursor-default border-0 bg-[var(--overlay)]"
              />
              <div className="rc-drawer-enter relative flex h-full w-[min(100%,var(--detail-width))] flex-col border-l border-[var(--border-subtle)] bg-[var(--bg-surface)] shadow-[var(--shadow-panel)]">
                {detail}
              </div>
            </div>
          ) : null}
        </div>
      </div>
    </div>
  )
}
