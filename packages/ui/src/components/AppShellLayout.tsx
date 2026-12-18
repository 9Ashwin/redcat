import { useEffect, type ReactNode } from "react"
import { cn } from "../cn"

export interface AppShellLayoutProps {
  sidebar: ReactNode
  topbar: ReactNode
  children: ReactNode
  detail?: ReactNode
  detailOpen?: boolean
  onDismissDetail?: () => void
  className?: string
}

/**
 * Three-zone shell: 216px sidebar, 52px topbar, scrolling canvas; an optional
 * detail drawer overlays the canvas from the right and leaves scroll state
 * (and the tree of the canvas) untouched.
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
      className={cn("flex h-full min-h-0 w-full overflow-hidden bg-[var(--bg-canvas)] text-[var(--ink-primary)]", className)}
    >
      <aside className="flex w-[var(--sidebar-width)] shrink-0 flex-col border-r border-[var(--border-subtle)] bg-[var(--bg-canvas)]">
        {sidebar}
      </aside>

      <div className="flex min-w-0 flex-1 flex-col">
        <header className="flex h-[var(--topbar-height)] shrink-0 items-center gap-2 border-b border-[var(--border-subtle)] bg-[var(--bg-canvas)] px-4">
          {topbar}
        </header>

        <main className="relative min-h-0 flex-1 overflow-hidden">
          <div className="rc-scroll h-full overflow-y-auto">{children}</div>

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
        </main>
      </div>
    </div>
  )
}
