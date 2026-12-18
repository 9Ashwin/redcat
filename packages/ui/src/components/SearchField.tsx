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
}

export const SearchField = forwardRef<HTMLInputElement, SearchFieldProps>(function SearchField(
  { value, onChange, shortcut, ariaLabel, placeholder = "搜索", className, ...props },
  ref,
) {
  return (
    <div className={cn("group relative flex h-9 w-full items-center", className)}>
      <Search
        aria-hidden
        className="pointer-events-none absolute left-3 h-4 w-4 text-[var(--ink-muted)]"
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
        className="h-full w-full rounded-[var(--radius-control)] border border-[var(--border-subtle)] bg-[var(--bg-subtle)] pr-16 pl-9 text-[var(--text-sm)] text-[var(--ink-primary)] placeholder:text-[var(--ink-muted)] focus:border-[var(--border-strong)] focus:bg-[var(--bg-surface)] focus:outline-none"
        {...props}
      />
      {value ? (
        <button
          type="button"
          aria-label="清空搜索"
          onClick={() => onChange("")}
          className="absolute right-2 inline-flex h-6 w-6 items-center justify-center rounded-[var(--radius-badge)] text-[var(--ink-muted)] hover:bg-[var(--bg-subtle)] hover:text-[var(--ink-primary)]"
        >
          <X aria-hidden className="h-3.5 w-3.5" />
        </button>
      ) : shortcut ? (
        <Kbd className="pointer-events-none absolute right-2.5">{shortcut}</Kbd>
      ) : null}
    </div>
  )
})
