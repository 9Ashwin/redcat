import { forwardRef } from "react"
import { Search, X } from "lucide-react"
import { Kbd, cn, type SearchFieldProps } from "@redcat/ui"
import { useI18n } from "../i18n"

/**
 * Same capsule search field as `@redcat/ui`'s SearchField, but with the
 * localized placeholder and the clear button's accessible label supplied by
 * the app's i18n catalog (the shared UI package's label is not translatable).
 */
export const LocalizedSearchField = forwardRef<HTMLInputElement, SearchFieldProps>(
  function LocalizedSearchField(
    { value, onChange, shortcut, ariaLabel, placeholder, className, pill = false, ...props },
    ref,
  ) {
    const { t } = useI18n()
    const resolvedPlaceholder = placeholder ?? t("common.search")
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
          aria-label={ariaLabel ?? resolvedPlaceholder}
          value={value}
          onChange={(event) => onChange(event.target.value)}
          placeholder={resolvedPlaceholder}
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
            aria-label={t("common.clearSearch")}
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
  },
)
