import type { HTMLAttributes } from "react"
import { cn } from "../cn"

export type BadgeTone = "neutral" | "accent" | "success" | "warning" | "danger"

const toneStyle: Record<BadgeTone, React.CSSProperties> = {
  neutral: { background: "var(--bg-subtle)", color: "var(--ink-secondary)" },
  accent: { background: "var(--accent-soft)", color: "var(--accent)" },
  success: {
    background: "color-mix(in oklab, var(--status-success) 12%, transparent)",
    color: "var(--status-success)",
  },
  warning: {
    background: "color-mix(in oklab, var(--status-warning) 13%, transparent)",
    color: "var(--status-warning)",
  },
  danger: {
    background: "color-mix(in oklab, var(--status-danger) 12%, transparent)",
    color: "var(--status-danger)",
  },
}

export interface BadgeProps extends HTMLAttributes<HTMLSpanElement> {
  tone?: BadgeTone
  dot?: boolean
  mono?: boolean
}

export function Badge({ tone = "neutral", dot = false, mono = false, className, children, style, ...props }: BadgeProps) {
  return (
    <span
      className={cn(
        "inline-flex max-w-full items-center gap-1 rounded-[var(--radius-badge)] px-1.5 py-0.5 text-[11px] leading-4 font-medium whitespace-nowrap",
        mono && "rc-mono",
        className,
      )}
      style={{ ...toneStyle[tone], ...style }}
      {...props}
    >
      {dot ? <span aria-hidden className="h-1.5 w-1.5 shrink-0 rounded-full bg-current opacity-80" /> : null}
      {children}
    </span>
  )
}

export function Kbd({ children, className }: { children: React.ReactNode; className?: string }) {
  return (
    <kbd
      className={cn(
        "rc-mono inline-flex h-5 min-w-5 items-center justify-center rounded-[var(--radius-badge)] border border-[var(--border-subtle)] bg-[var(--bg-surface)] px-1 text-[10px] leading-none text-[var(--ink-muted)]",
        className,
      )}
    >
      {children}
    </kbd>
  )
}
