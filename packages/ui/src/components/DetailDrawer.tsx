import type { ReactNode } from "react"
import { X } from "lucide-react"
import { IconButton } from "./Button"

export interface DetailDrawerProps {
  eyebrow?: ReactNode
  title: ReactNode
  subtitle?: ReactNode
  actions?: ReactNode
  onClose: () => void
  footer?: ReactNode
  children: ReactNode
}

/** Content layout for the right-hand detail drawer. The shell owns the overlay. */
export function DetailDrawer({ eyebrow, title, subtitle, actions, onClose, footer, children }: DetailDrawerProps) {
  return (
    <section role="dialog" aria-modal="true" aria-label="条目详情" className="flex h-full min-h-0 flex-col">
      <header className="flex shrink-0 items-start gap-3 border-b border-[var(--border-subtle)] px-6 py-4">
        <div className="min-w-0 flex-1">
          {eyebrow ? <div className="mb-1 text-[var(--text-xs)] text-[var(--ink-muted)]">{eyebrow}</div> : null}
          <h2 className="text-[19px] leading-snug font-semibold tracking-[-0.015em] text-[var(--ink-primary)]">
            {title}
          </h2>
          {subtitle ? (
            <div className="mt-1 text-[var(--text-sm)] text-[var(--ink-secondary)]">{subtitle}</div>
          ) : null}
        </div>
        <div className="flex shrink-0 items-center gap-1.5">
          {actions}
          <IconButton label="关闭详情" onClick={onClose} autoFocus>
            <X aria-hidden className="h-4 w-4" />
          </IconButton>
        </div>
      </header>

      <div className="rc-scroll min-h-0 flex-1 overflow-y-auto px-6 py-5">{children}</div>

      {footer ? (
        <footer className="flex shrink-0 items-center gap-2 border-t border-[var(--border-subtle)] px-6 py-3">
          {footer}
        </footer>
      ) : null}
    </section>
  )
}
