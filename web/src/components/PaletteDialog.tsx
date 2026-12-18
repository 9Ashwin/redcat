import { useEffect, useState } from "react"
import { Check, Palette, RotateCcw, X } from "lucide-react"
import { Button, cn } from "@redcat/ui"
import { useI18n, type MessageKey } from "../i18n"
import { ACCENT_PRESETS, accentInk, accentSoft, DEFAULT_ACCENT, normalizeAccent } from "../lib/accent"

interface PaletteDialogProps {
  current: string
  onClose: () => void
  onSave: (accent: string) => void
}

export function PaletteDialog({ current, onClose, onSave }: PaletteDialogProps) {
  const { t } = useI18n()
  const [draft, setDraft] = useState(normalizeAccent(current) || DEFAULT_ACCENT)
  const valid = Boolean(normalizeAccent(draft))
  const chosen = normalizeAccent(draft) || DEFAULT_ACCENT
  const isDefault = chosen === DEFAULT_ACCENT

  useEffect(() => {
    function onKeyDown(event: KeyboardEvent) {
      if (event.key === "Escape") onClose()
    }
    window.addEventListener("keydown", onKeyDown)
    return () => window.removeEventListener("keydown", onKeyDown)
  }, [onClose])

  function save() {
    if (!valid) return
    onSave(isDefault ? "" : chosen)
    onClose()
  }

  return (
    <div
      role="dialog"
      aria-modal="true"
      aria-label={t("palette.title")}
      onMouseDown={(event) => {
        if (event.target === event.currentTarget) onClose()
      }}
      className="fixed inset-0 z-[80] flex items-center justify-center bg-[var(--overlay)] p-4 backdrop-blur-[2px]"
    >
      <section className="relative flex max-h-[min(92dvh,760px)] w-full max-w-[500px] flex-col overflow-hidden rounded-[var(--radius-sheet)] border border-[var(--border-subtle)] bg-[var(--bg-surface)] shadow-[var(--shadow-panel)]">
        <header className="flex shrink-0 items-start justify-between gap-4 border-b border-[var(--border-subtle)] px-6 py-5">
          <div className="flex items-start gap-3">
            <span className="flex h-10 w-10 shrink-0 items-center justify-center rounded-full bg-[var(--accent-soft)] text-[var(--accent)]">
              <Palette aria-hidden="true" className="h-[18px] w-[18px]" strokeWidth={1.75} />
            </span>
            <div>
              <h2 className="text-[19px] leading-tight font-semibold tracking-[-0.02em] text-[var(--ink-primary)]">
                {t("palette.title")}
              </h2>
              <p className="mt-1 text-[var(--text-xs)] leading-relaxed text-[var(--ink-secondary)]">
                {t("palette.subtitle")}
              </p>
            </div>
          </div>
          <button
            type="button"
            aria-label={t("palette.closeAria")}
            onClick={onClose}
            className="rc-transition flex h-8 w-8 shrink-0 items-center justify-center rounded-full text-[var(--ink-muted)] hover:bg-[var(--bg-subtle)] hover:text-[var(--ink-primary)]"
          >
            <X aria-hidden="true" className="h-4 w-4" />
          </button>
        </header>

        <div className="rc-scroll min-h-0 flex-1 space-y-5 overflow-y-auto px-6 py-5">
          <div
            className="rounded-[var(--radius-card)] border border-[var(--border-subtle)] p-4"
            style={{ backgroundColor: "color-mix(in oklab, " + chosen + " 7%, var(--bg-surface))" }}
          >
            <div className="text-[10.5px] font-medium tracking-[0.1em] text-[var(--ink-muted)] uppercase">
              {t("palette.previewLabel")}
            </div>
            <div className="mt-3 flex flex-wrap items-center gap-2.5">
              <span
                className="inline-flex h-8 items-center gap-1.5 rounded-full px-4 text-[12px] font-semibold"
                style={{ backgroundColor: chosen, color: accentInk(chosen) }}
              >
                <Check aria-hidden="true" className="h-3.5 w-3.5" strokeWidth={2} />
                {t("palette.previewAction")}
              </span>
              <span
                className="inline-flex h-7 items-center gap-1.5 rounded-full px-2.5 text-[11px] font-medium"
                style={{ backgroundColor: accentSoft(chosen), color: chosen }}
              >
                <Palette aria-hidden="true" className="h-3 w-3" />
                {t("palette.previewBadge")}
              </span>
              <span
                className="inline-flex h-[18px] min-w-[18px] items-center justify-center rounded-full px-1.5 text-[10.5px] font-semibold"
                style={{ backgroundColor: chosen, color: accentInk(chosen) }}
              >
                3
              </span>
              <span className="relative inline-flex h-8 items-center px-1 text-[12px] font-semibold text-[var(--ink-primary)]">
                {t("palette.previewTab")}
                <span
                  aria-hidden="true"
                  className="absolute bottom-0.5 left-1/2 h-[2.5px] w-6 -translate-x-1/2 rounded-full"
                  style={{ backgroundColor: chosen }}
                />
              </span>
            </div>
            <div className="mt-3 font-mono text-[11px] text-[var(--ink-muted)]">{chosen}</div>
          </div>

          <div>
            <div className="mb-2 text-[11px] font-medium text-[var(--ink-muted)]">{t("palette.presetLabel")}</div>
            <div className="grid grid-cols-3 gap-2">
              {ACCENT_PRESETS.map((preset) => {
                const active = chosen === preset.color
                return (
                  <button
                    key={preset.color}
                    type="button"
                    aria-pressed={active}
                    onClick={() => setDraft(preset.color)}
                    className={cn(
                      "rc-transition flex items-center gap-2 rounded-[var(--radius-control)] border bg-[var(--bg-surface)] px-2.5 py-2 text-left text-[12px]",
                      active
                        ? "border-[var(--accent)] bg-[var(--accent-soft)] font-medium text-[var(--ink-primary)]"
                        : "border-[var(--border-subtle)] text-[var(--ink-secondary)] hover:border-[var(--border-strong)]",
                    )}
                  >
                    <span
                      aria-hidden="true"
                      className="flex h-5 w-5 shrink-0 items-center justify-center rounded-full"
                      style={{ backgroundColor: preset.color, color: accentInk(preset.color) }}
                    >
                      {active ? <Check className="h-3 w-3" strokeWidth={2.5} /> : null}
                    </span>
                    <span className="truncate">{t(preset.labelKey as MessageKey)}</span>
                  </button>
                )
              })}
            </div>
          </div>

          <div>
            <label className="mb-2 block text-[11px] font-medium text-[var(--ink-muted)]" htmlFor="palette-custom-hex">
              {t("palette.customLabel")}
            </label>
            <div className="flex flex-wrap items-center gap-2">
              <input
                type="color"
                aria-label={t("palette.pickerAria")}
                value={valid ? chosen : DEFAULT_ACCENT}
                onChange={(event) => setDraft(event.target.value)}
                className="h-9 w-11 cursor-pointer rounded-[var(--radius-control)] border border-[var(--border-subtle)] bg-[var(--bg-surface)] p-1"
              />
              <input
                id="palette-custom-hex"
                type="text"
                value={draft}
                onChange={(event) => setDraft(event.target.value)}
                maxLength={7}
                spellCheck={false}
                aria-invalid={!valid}
                aria-label={t("palette.hexAria")}
                placeholder={DEFAULT_ACCENT}
                className={cn(
                  "h-9 w-[130px] rounded-[var(--radius-control)] border bg-[var(--bg-surface)] px-2.5 font-mono text-[12px] text-[var(--ink-primary)] outline-none placeholder:text-[var(--ink-muted)] focus:border-[var(--accent)]",
                  valid ? "border-[var(--border-subtle)]" : "border-[var(--status-danger)]",
                )}
              />
              <span className={cn("text-[11px]", valid ? "text-[var(--ink-muted)]" : "text-[var(--status-danger)]")}>
                {valid ? t("palette.customHint") : t("palette.hexInvalid")}
              </span>
            </div>
          </div>

          <p className="rounded-[var(--radius-control)] bg-[var(--bg-subtle)] px-3.5 py-2.5 text-[11px] leading-relaxed text-[var(--ink-secondary)]">
            {t("palette.note")}
          </p>
        </div>

        <footer className="flex shrink-0 flex-wrap items-center justify-between gap-3 border-t border-[var(--border-subtle)] px-6 py-4">
          <Button
            size="sm"
            variant="ghost"
            leadingIcon={<RotateCcw aria-hidden="true" className="h-3.5 w-3.5" />}
            onClick={() => setDraft(DEFAULT_ACCENT)}
          >
            {t("palette.reset")}
          </Button>
          <div className="flex items-center gap-2">
            <Button size="sm" variant="ghost" onClick={onClose}>
              {t("common.close")}
            </Button>
            <Button size="sm" variant="primary" disabled={!valid} onClick={save} className="rounded-full px-4">
              {t("palette.save")}
            </Button>
          </div>
        </footer>
      </section>
    </div>
  )
}
