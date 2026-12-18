import { useEffect, useMemo, useRef, useState, type ReactNode } from "react"
import { Search } from "lucide-react"
import { Kbd } from "@redcat/ui"
import { useI18n } from "../i18n"

export interface PaletteCommand {
  id: string
  label: string
  hint?: string
  icon?: ReactNode
  keywords?: string
  run: () => void
}

export interface CommandPaletteProps {
  open: boolean
  onClose: () => void
  commands: PaletteCommand[]
  onSearch?: (query: string) => void
}

export function CommandPalette({ open, onClose, commands, onSearch }: CommandPaletteProps) {
  const { t } = useI18n()
  const [query, setQuery] = useState("")
  const [active, setActive] = useState(0)
  const inputRef = useRef<HTMLInputElement>(null)

  useEffect(() => {
    if (!open) return
    setQuery("")
    setActive(0)
    const frame = window.requestAnimationFrame(() => inputRef.current?.focus())
    return () => window.cancelAnimationFrame(frame)
  }, [open])

  const trimmed = query.trim()
  const filtered = useMemo(() => {
    const lower = trimmed.toLowerCase()
    const base = lower
      ? commands.filter((command) =>
          `${command.label} ${command.hint ?? ""} ${command.keywords ?? ""}`.toLowerCase().includes(lower),
        )
      : commands
    if (trimmed && onSearch) {
      return [
        {
          id: "__search",
          label: t("palette.searchSuggestion", { query: trimmed }),
          hint: "Enter",
          icon: <Search aria-hidden className="h-4 w-4" />,
          run: () => onSearch(trimmed),
        },
        ...base,
      ]
    }
    return base
  }, [commands, onSearch, t, trimmed])

  if (!open) return null

  function runIndex(index: number) {
    const command = filtered[index]
    if (!command) return
    command.run()
    onClose()
  }

  function move(step: number) {
    if (filtered.length === 0) return
    setActive((index) => (index + step + filtered.length) % filtered.length)
  }

  return (
    <div
      className="fixed inset-0 z-[60] flex items-start justify-center bg-[var(--overlay)] px-4 pt-[12vh]"
      onMouseDown={(event) => {
        if (event.target === event.currentTarget) onClose()
      }}
    >
      <section
        role="dialog"
        aria-modal="true"
        aria-label={t("palette.dialogAria")}
        className="rc-fade-enter w-full max-w-[560px] overflow-hidden rounded-[var(--radius-panel)] border border-[var(--border-subtle)] bg-[var(--bg-elevated)] shadow-[var(--shadow-panel)]"
      >
        <div className="flex items-center gap-2 border-b border-[var(--border-subtle)] px-4 py-3">
          <Search aria-hidden className="h-4 w-4 shrink-0 text-[var(--ink-muted)]" />
          <input
            ref={inputRef}
            value={query}
            onChange={(event) => {
              setQuery(event.target.value)
              setActive(0)
            }}
            onKeyDown={(event) => {
              if (event.key === "ArrowDown") {
                event.preventDefault()
                move(1)
              } else if (event.key === "ArrowUp") {
                event.preventDefault()
                move(-1)
              } else if (event.key === "Enter") {
                event.preventDefault()
                runIndex(Math.min(active, filtered.length - 1))
              } else if (event.key === "Escape") {
                event.preventDefault()
                onClose()
              }
            }}
            placeholder={t("palette.inputPlaceholder")}
            aria-label={t("palette.inputAria")}
            autoComplete="off"
            spellCheck={false}
            className="h-7 min-w-0 flex-1 bg-transparent text-[var(--text-base)] text-[var(--ink-primary)] outline-none placeholder:text-[var(--ink-muted)]"
          />
          <Kbd>Esc</Kbd>
        </div>

        <div role="listbox" aria-label={t("palette.listAria")} className="rc-scroll max-h-[46vh] overflow-y-auto p-1.5">
          {filtered.length === 0 ? (
            <div className="px-3 py-8 text-center text-[var(--text-sm)] text-[var(--ink-muted)]">{t("palette.empty")}</div>
          ) : (
            filtered.map((command, index) => (
              <button
                key={command.id}
                type="button"
                role="option"
                aria-selected={index === active}
                onMouseEnter={() => setActive(index)}
                onClick={() => runIndex(index)}
                className={`flex w-full items-center gap-2.5 rounded-[var(--radius-control)] px-2.5 py-2 text-left text-[var(--text-sm)] ${
                  index === active
                    ? "bg-[var(--bg-subtle)] text-[var(--ink-primary)]"
                    : "text-[var(--ink-secondary)]"
                }`}
              >
                <span className="flex h-4 w-4 shrink-0 items-center justify-center text-[var(--ink-muted)]">
                  {command.icon}
                </span>
                <span className="min-w-0 flex-1 truncate">{command.label}</span>
                {command.hint ? (
                  <span className="shrink-0 text-[var(--text-xs)] text-[var(--ink-muted)]">{command.hint}</span>
                ) : null}
                {index === active ? <Kbd>↵</Kbd> : null}
              </button>
            ))
          )}
        </div>

        <div className="flex items-center gap-3 border-t border-[var(--border-subtle)] px-4 py-2 text-[11px] text-[var(--ink-muted)]">
          <span>
            <Kbd>↑</Kbd> <Kbd>↓</Kbd> {t("palette.hintSelect")}
          </span>
          <span>
            <Kbd>↵</Kbd> {t("palette.hintRun")}
          </span>
          <span>
            <Kbd>Esc</Kbd> {t("palette.hintClose")}
          </span>
        </div>
      </section>
    </div>
  )
}
