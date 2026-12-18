import type { ReactNode } from "react"
import { cn } from "../cn"

export interface EmptyStateProps {
  icon?: ReactNode
  title: string
  description?: ReactNode
  action?: ReactNode
  className?: string
}

export function EmptyState({ icon, title, description, action, className }: EmptyStateProps) {
  return (
    <div className={cn("flex flex-col items-center justify-center px-6 py-16 text-center", className)}>
      {icon ? (
        <div className="mb-4 flex h-11 w-11 items-center justify-center rounded-[var(--radius-panel)] bg-[var(--bg-subtle)] text-[var(--ink-muted)]">
          {icon}
        </div>
      ) : null}
      <p className="text-[var(--text-md)] font-semibold text-[var(--ink-primary)]">{title}</p>
      {description ? (
        <p className="mt-1.5 max-w-[34ch] text-[var(--text-sm)] leading-relaxed text-[var(--ink-secondary)]">
          {description}
        </p>
      ) : null}
      {action ? <div className="mt-5">{action}</div> : null}
    </div>
  )
}
