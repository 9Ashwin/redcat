import { forwardRef, type InputHTMLAttributes } from "react"
import { Search, X } from "lucide-react"
import { cn } from "../cn"
import { Kbd } from "./Badge"

export interface SearchFieldProps
  extends Omit<InputHTMLAttributes<HTMLInputElement>, "value" | "onChange" | "type"> {
  value: string
  onChange: (value: string) => void
  shortcut?: string
  ariaLabel?: string
  /** Pill uses the large Xiaohongshu-style search capsule with a white surface. */
  pill?: boolean
}

export const SearchField = forwardRef<HTMLInputElement, SearchFieldProps>(function SearchField(
  { value, onChange, shortcut, ariaLabel, placeholder = "搜索", className, pill = false, ...props },
  ref,
) {
  return (
    <div className={cn("group relative flex w-full items-center", pill ? "h-11" : "h-9", className)}>
      <Search
        aria-hidden
        className={cn(
          "pointer-events-none absolute h-4 w-4 text-[var(--ink-muted)]",
          pill ? "left-4" : "left-3",
        )}
        strokeWidth={1.75}
      />
      <input
        ref={ref}
        type="text"
        role="searchbox"
        aria-label={ariaLabel ?? placeholder}
        value={value}
        onChange={(event) => onChange(event.target.value)}
        placeholder={placeholder}
        spellCheck={false}
        autoComplete="off"
        className={cn(
          "h-full w-full border text-[var(--ink-primary)] placeholder:text-[var(--ink-muted)] focus:outline-none",
          pill
            ? "rounded-full border-[var(--border-subtle)] bg-[var(--bg-surface)] pr-[4.5rem] pl-11 text-[var(--text-base)] shadow-[var(--shadow-card)] focus:border-[var(--border-strong)]"
            : "rounded-[var(--radius-control)] border-[var(--border-subtle)] bg-[var(--bg-subtle)] pr-16 pl-9 text-[var(--text-sm)] focus:border-[var(--border-strong)] focus:bg-[var(--bg-surface)]",
        )}
        {...props}
      />
      {value ? (
        <button
          type="button"
          aria-label="清空搜索"
          onClick={() => onChange("")}
          className={cn(
            "absolute inline-flex h-6 w-6 items-center justify-center rounded-[var(--radius-badge)] text-[var(--ink-muted)] hover:bg-[var(--bg-subtle)] hover:text-[var(--ink-primary)]",
            pill ? "right-3" : "right-2",
          )}
        >
          <X aria-hidden className="h-3.5 w-3.5" />
        </button>
      ) : shortcut ? (
        <Kbd className={cn("pointer-events-none absolute", pill ? "right-4" : "right-2.5")}>{shortcut}</Kbd>
      ) : null}
    </div>
  )
})
