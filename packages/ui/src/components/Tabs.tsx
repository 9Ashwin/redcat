import { useRef, type KeyboardEvent, type ReactNode } from "react"
import { cn } from "../cn"

export interface TabItem {
  id: string
  label: ReactNode
  count?: number
}

export interface TabsProps {
  items: TabItem[]
  value: string
  onChange: (id: string) => void
  ariaLabel?: string
  className?: string
}

/** Channel / view tabs. Roving tabindex + arrow keys; no routing built in. */
export function Tabs({ items, value, onChange, ariaLabel = "视图", className }: TabsProps) {
  const refs = useRef<Array<HTMLButtonElement | null>>([])

  function move(to: number) {
    const next = (to + items.length) % items.length
    const item = items[next]
    if (!item) return
    onChange(item.id)
    refs.current[next]?.focus()
  }

  function onKeyDown(event: KeyboardEvent<HTMLDivElement>) {
    if (event.key === "ArrowRight") {
      event.preventDefault()
      move(Math.max(0, items.findIndex((item) => item.id === value)) + 1)
    } else if (event.key === "ArrowLeft") {
      event.preventDefault()
      move(Math.max(0, items.findIndex((item) => item.id === value)) - 1)
    } else if (event.key === "Home") {
      event.preventDefault()
      move(0)
    } else if (event.key === "End") {
      event.preventDefault()
      move(items.length - 1)
    }
  }

  return (
    <div
      role="tablist"
      aria-label={ariaLabel}
      onKeyDown={onKeyDown}
      className={cn("rc-scroll flex min-w-0 items-center gap-1 overflow-x-auto", className)}
    >
      {items.map((item, index) => {
        const active = item.id === value
        return (
          <button
            key={item.id}
            ref={(node) => {
              refs.current[index] = node
            }}
            type="button"
            role="tab"
            aria-selected={active}
            tabIndex={active ? 0 : -1}
            onClick={() => onChange(item.id)}
            className={cn(
              "rc-transition inline-flex h-8 shrink-0 items-center gap-1.5 rounded-[var(--radius-control)] px-3 text-[var(--text-sm)] whitespace-nowrap",
              active
                ? "bg-[var(--bg-subtle)] font-semibold text-[var(--ink-primary)]"
                : "text-[var(--ink-secondary)] hover:bg-[var(--bg-subtle)] hover:text-[var(--ink-primary)]",
            )}
          >
            {item.label}
            {typeof item.count === "number" ? (
              <span className="rc-tabular text-[11px] font-normal text-[var(--ink-muted)]">{item.count}</span>
            ) : null}
          </button>
        )
      })}
    </div>
  )
}
