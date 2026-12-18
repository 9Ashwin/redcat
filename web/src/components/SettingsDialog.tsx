import { useEffect, type ReactNode } from "react"
import {
  Bot,
  ChevronRight,
  Languages,
  Moon,
  Palette,
  RefreshCw,
  Settings,
  Sun,
  X,
} from "lucide-react"
import { Button, cn, type Theme } from "@redcat/ui"
import { useI18n } from "../i18n"
import { accentInk, DEFAULT_ACCENT, normalizeAccent } from "../lib/accent"
import type { Locale } from "../lib/types"

interface SettingsDialogProps {
  theme: Theme
  onThemeChange: (theme: Theme) => void
  locale: Locale
  onLocaleChange: (locale: Locale) => void
  accentColor: string
  refreshing?: boolean
  onOpenPalette: () => void
  onOpenAI: () => void
  onRefresh: () => void
  onClose: () => void
}

function Row({
  icon,
  label,
  children,
  onClick,
}: {
  icon: ReactNode
  label: string
  children?: ReactNode
  onClick?: () => void
}) {
  const content = (
    <>
      <span className="flex h-8 w-8 shrink-0 items-center justify-center rounded-full bg-[var(--bg-subtle)] text-[var(--ink-secondary)]">
        {icon}
      </span>
      <span className="min-w-0 flex-1 truncate text-[13px] text-[var(--ink-primary)]">{label}</span>
      {children}
    </>
  )
  if (onClick) {
    return (
      <button
        type="button"
        onClick={onClick}
        className="rc-transition flex h-11 w-full items-center gap-3 rounded-[var(--radius-control)] px-2 text-left hover:bg-[var(--bg-subtle)]"
      >
        {content}
        <ChevronRight aria-hidden="true" className="h-4 w-4 shrink-0 text-[var(--ink-muted)]" />
      </button>
    )
  }
  return <div className="flex min-h-11 items-center gap-3 px-2">{content}</div>
}

function Segmented({ options }: { options: Array<{ active: boolean; label: string; icon?: ReactNode; onClick: () => void }> }) {
  return (
    <div className="flex shrink-0 items-center gap-0.5 rounded-full bg-[var(--bg-subtle)] p-0.5">
      {options.map((option) => (
        <button
          key={option.label}
          type="button"
          aria-pressed={option.active}
          onClick={option.onClick}
          className={cn(
            "rc-transition inline-flex h-7 items-center gap-1.5 rounded-full px-2.5 text-[11.5px]",
            option.active
              ? "bg-[var(--bg-surface)] font-medium text-[var(--ink-primary)] shadow-[var(--shadow-card)]"
              : "text-[var(--ink-muted)] hover:text-[var(--ink-primary)]",
          )}
        >
          {option.icon}
          {option.label}
        </button>
      ))}
    </div>
  )
}

export function SettingsDialog({
  theme,
  onThemeChange,
  locale,
  onLocaleChange,
  accentColor,
  refreshing = false,
  onOpenPalette,
  onOpenAI,
  onRefresh,
  onClose,
}: SettingsDialogProps) {
  const { t } = useI18n()
  const accent = normalizeAccent(accentColor) || DEFAULT_ACCENT

  useEffect(() => {
    function onKeyDown(event: KeyboardEvent) {
      if (event.key === "Escape") onClose()
    }
    window.addEventListener("keydown", onKeyDown)
    return () => window.removeEventListener("keydown", onKeyDown)
  }, [onClose])

  return (
    <div
      role="dialog"
      aria-modal="true"
      aria-label={t("settings.title")}
      onMouseDown={(event) => {
        if (event.target === event.currentTarget) onClose()
      }}
      className="fixed inset-0 z-[80] flex items-center justify-center bg-[var(--overlay)] p-4 backdrop-blur-[2px]"
    >
      <section className="relative flex max-h-[min(92dvh,720px)] w-full max-w-[420px] flex-col overflow-hidden rounded-[var(--radius-sheet)] border border-[var(--border-subtle)] bg-[var(--bg-surface)] shadow-[var(--shadow-panel)]">
        <header className="flex shrink-0 items-center justify-between gap-3 border-b border-[var(--border-subtle)] px-5 py-4">
          <div className="flex items-center gap-2.5">
            <span className="flex h-8 w-8 items-center justify-center rounded-full bg-[var(--accent-soft)] text-[var(--accent)]">
              <Settings aria-hidden="true" className="h-4 w-4" strokeWidth={1.75} />
            </span>
            <h2 className="text-[17px] font-semibold tracking-[-0.015em] text-[var(--ink-primary)]">{t("settings.title")}</h2>
          </div>
          <button
            type="button"
            aria-label={t("settings.closeAria")}
            onClick={onClose}
            className="rc-transition flex h-8 w-8 items-center justify-center rounded-full text-[var(--ink-muted)] hover:bg-[var(--bg-subtle)] hover:text-[var(--ink-primary)]"
          >
            <X aria-hidden="true" className="h-4 w-4" />
          </button>
        </header>

        <div className="rc-scroll min-h-0 flex-1 space-y-5 overflow-y-auto px-3 py-5">
          <section>
            <h3 className="px-2 pb-1.5 text-[10.5px] font-medium tracking-[0.12em] text-[var(--ink-muted)] uppercase">
              {t("settings.appearance")}
            </h3>
            <div className="space-y-1">
              <Row
                icon={
                  theme === "dark" ? (
                    <Moon aria-hidden="true" className="h-4 w-4" />
                  ) : (
                    <Sun aria-hidden="true" className="h-4 w-4" />
                  )
                }
                label={t("settings.theme")}
              >
                <Segmented
                  options={[
                    {
                      label: t("settings.light"),
                      icon: <Sun aria-hidden="true" className="h-3.5 w-3.5" />,
                      active: theme === "light",
                      onClick: () => onThemeChange("light"),
                    },
                    {
                      label: t("settings.dark"),
                      icon: <Moon aria-hidden="true" className="h-3.5 w-3.5" />,
                      active: theme === "dark",
                      onClick: () => onThemeChange("dark"),
                    },
                  ]}
                />
              </Row>
              <Row icon={<Languages aria-hidden="true" className="h-4 w-4" />} label={t("settings.language")}>
                <Segmented
                  options={[
                    { label: t("settings.chinese"), active: locale === "zh", onClick: () => onLocaleChange("zh") },
                    { label: "EN", active: locale === "en", onClick: () => onLocaleChange("en") },
                  ]}
                />
              </Row>
              <Row icon={<Palette aria-hidden="true" className="h-4 w-4" />} label={t("settings.palette")} onClick={onOpenPalette}>
                <span
                  aria-hidden="true"
                  className="flex h-6 w-6 shrink-0 items-center justify-center rounded-full ring-1 ring-[var(--border-subtle)]"
                  style={{ backgroundColor: accent, color: accentInk(accent) }}
                >
                  <Palette className="h-3 w-3" />
                </span>
                <span className="font-mono text-[10.5px] text-[var(--ink-muted)]">{accentColor ? accent : t("settings.default")}</span>
              </Row>
            </div>
          </section>

          <section>
            <h3 className="px-2 pb-1.5 text-[10.5px] font-medium tracking-[0.12em] text-[var(--ink-muted)] uppercase">
              {t("settings.ai")}
            </h3>
            <Row icon={<Bot aria-hidden="true" className="h-4 w-4" />} label={t("settings.providers")} onClick={onOpenAI} />
          </section>

          <section>
            <h3 className="px-2 pb-1.5 text-[10.5px] font-medium tracking-[0.12em] text-[var(--ink-muted)] uppercase">
              {t("settings.workspace")}
            </h3>
            <Row
              icon={<RefreshCw aria-hidden="true" className={cn("h-4 w-4", refreshing && "animate-spin")} />}
              label={t("settings.refresh")}
              onClick={onRefresh}
            />
          </section>
        </div>

        <footer className="flex shrink-0 items-center justify-between border-t border-[var(--border-subtle)] px-5 py-3">
          <span className="font-mono text-[10.5px] text-[var(--ink-muted)]">v0.1.0 · local-first</span>
          <Button size="sm" variant="ghost" onClick={onClose} className="rounded-full">
            {t("common.close")}
          </Button>
        </footer>
      </section>
    </div>
  )
}
