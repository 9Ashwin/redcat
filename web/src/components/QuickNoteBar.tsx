import { useEffect, useRef, useState } from "react"
import { BookmarkCheck, Check, StickyNote, X } from "lucide-react"
import type { DiscoverCard } from "../lib/types"
import { useI18n } from "../i18n"

export interface QuickNoteBarProps {
  card: DiscoverCard | null
  initialNote: string
  onSave: (card: DiscoverCard, note: string) => void
  onDismiss: () => void
}

export function QuickNoteBar({ card, initialNote, onSave, onDismiss }: QuickNoteBarProps) {
  const { t } = useI18n()
  const [value, setValue] = useState(initialNote)
  const [focused, setFocused] = useState(false)
  const inputRef = useRef<HTMLInputElement>(null)

  useEffect(() => {
    setValue(initialNote)
  }, [card?.id, initialNote])

  useEffect(() => {
    if (!card || focused || value.trim().length > 0) return
    const timer = window.setTimeout(onDismiss, 6500)
    return () => window.clearTimeout(timer)
  }, [card, focused, value, onDismiss])

  if (!card) return null

  function submit() {
    if (!card) return
    onSave(card, value)
    onDismiss()
  }

  return (
    <div
      role="region"
      aria-label={t("notes.quickBarAria")}
      className="rc-fade-enter fixed right-4 bottom-5 left-4 z-40 mx-auto flex w-full max-w-[560px] items-center gap-2 rounded-[var(--radius-panel)] border border-[var(--border-subtle)] bg-[var(--bg-elevated)] px-3.5 py-2.5 shadow-[var(--shadow-panel)]"
    >
      <span className="flex h-7 w-7 shrink-0 items-center justify-center rounded-full bg-[var(--accent-soft)] text-[var(--accent)]">
        <BookmarkCheck aria-hidden="true" className="h-3.5 w-3.5" />
      </span>

      <div className="flex min-w-0 flex-1 flex-col gap-0.5 sm:flex-row sm:items-center sm:gap-2">
        <span className="shrink-0 truncate text-[12px] font-medium text-[var(--ink-secondary)] sm:max-w-[160px]" title={card.fullName}>
          {card.repoName}
        </span>
        <div className="flex min-w-0 flex-1 items-center gap-1.5 rounded-[var(--radius-control)] bg-[var(--bg-subtle)] px-2.5 py-1.5 focus-within:ring-1 focus-within:ring-[var(--accent)]">
          <StickyNote aria-hidden="true" className="h-3.5 w-3.5 shrink-0 text-[var(--ink-muted)]" />
          <input
            ref={inputRef}
            type="text"
            value={value}
            maxLength={400}
            aria-label={t("notes.inputAria")}
            placeholder={t("notes.quickPlaceholder")}
            onFocus={() => setFocused(true)}
            onBlur={() => setFocused(false)}
            onChange={(event) => setValue(event.target.value)}
            onKeyDown={(event) => {
              if (event.key === "Enter") {
                event.preventDefault()
                submit()
              } else if (event.key === "Escape") {
                event.preventDefault()
                onDismiss()
              }
            }}
            className="min-w-0 flex-1 bg-transparent text-[12.5px] text-[var(--ink-primary)] placeholder:text-[var(--ink-muted)] outline-none"
          />
        </div>
      </div>

      <button
        type="button"
        onClick={submit}
        className="rc-transition inline-flex h-8 shrink-0 items-center gap-1 rounded-full bg-[var(--accent)] px-3 text-[12px] font-medium text-[var(--ink-on-accent)] hover:opacity-90"
      >
        <Check aria-hidden="true" className="h-3.5 w-3.5" />
        <span>{t("notes.save")}</span>
      </button>

      <button
        type="button"
        aria-label={t("common.close")}
        onClick={onDismiss}
        className="rc-transition flex h-7 w-7 shrink-0 items-center justify-center rounded-full text-[var(--ink-muted)] hover:bg-[var(--bg-subtle)] hover:text-[var(--ink-primary)]"
      >
        <X aria-hidden="true" className="h-3.5 w-3.5" />
      </button>
    </div>
  )
}
