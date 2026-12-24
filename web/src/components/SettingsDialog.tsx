import { useEffect, useState, type ReactNode } from "react"
import {
  Bot,
  ChevronRight,
  Download,
  GitBranch,
  Globe,
  KeyRound,
  Languages,
  LoaderCircle,
  LogOut,
  Moon,
  Palette,
  RefreshCw,
  Settings,
  Sun,
  Trash2,
  X,
} from "lucide-react"
import { Button, IconButton, cn, useToast, type Theme } from "@redcat/ui"
import { fetchAuthOptions, openExternal, saveGithubClientSecret } from "../lib/api"
import { formatError } from "../lib/errors"
import { useI18n } from "../i18n"
import { accentInk, DEFAULT_ACCENT, normalizeAccent } from "../lib/accent"
import type { Locale, UpdateState } from "../lib/types"
import { version } from "../../../package.json"

interface SettingsDialogProps {
  theme: Theme
  onThemeChange: (theme: Theme) => void
  locale: Locale
  onLocaleChange: (locale: Locale) => void
  accentColor: string
  githubLogin?: string
  githubAuthSource?: string
  githubClientId: string
  onGithubClientIdChange: (value: string) => void
  githubLoggingOut?: boolean
  githubAIEnabled: boolean
  onGithubAIChange: (enabled: boolean) => void
  translationProvider: string
  onTranslationProviderChange: (provider: string) => void
  translationTargetLanguage: string
  onTranslationTargetLanguageChange: (language: string) => void
  updateState: UpdateState | null
  updateBusy?: boolean
  onCheckUpdates: () => void
  onApplyUpdate: () => void
  onOpenGitHub: () => void
  onLogoutGitHub: () => void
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
  githubLogin,
  githubAuthSource,
  githubClientId,
  onGithubClientIdChange,
  githubLoggingOut = false,
  githubAIEnabled,
  onGithubAIChange,
  translationProvider,
  onTranslationProviderChange,
  translationTargetLanguage,
  onTranslationTargetLanguageChange,
  updateState,
  updateBusy = false,
  onCheckUpdates,
  onApplyUpdate,
  onOpenGitHub,
  onLogoutGitHub,
  refreshing = false,
  onOpenPalette,
  onOpenAI,
  onRefresh,
  onClose,
}: SettingsDialogProps) {
  const { t } = useI18n()
  const { toast } = useToast()
  const accent = normalizeAccent(accentColor) || DEFAULT_ACCENT
  const [hasSecret, setHasSecret] = useState(false)
  const [secretDraft, setSecretDraft] = useState("")
  const [savingSecret, setSavingSecret] = useState(false)
  const githubSourceLabel =
    githubAuthSource === "env"
      ? t("settings.githubSourceEnv")
      : githubAuthSource === "gh"
        ? t("settings.githubSourceGh")
        : githubAuthSource === "keychain"
          ? t("settings.githubSourceKeychain")
          : ""
  const updateStatus = updateState?.status ?? "idle"
  const updateWorking =
    updateBusy || updateStatus === "checking" || updateStatus === "downloading" || updateStatus === "installing"
  const updateStatusLabel =
    updateStatus === "checking"
      ? t("settings.updateChecking")
      : updateStatus === "downloading"
        ? t("settings.updateDownloading")
        : updateStatus === "installing"
          ? t("settings.updateInstalling")
          : updateStatus === "up_to_date"
            ? t("settings.updateUpToDate")
            : updateStatus === "available"
              ? t("settings.updateAvailable")
              : updateStatus === "error"
                ? t("settings.updateError")
                : t("settings.updateIdle")

  useEffect(() => {
    function onKeyDown(event: KeyboardEvent) {
      if (event.key === "Escape") onClose()
    }
    window.addEventListener("keydown", onKeyDown)
    return () => window.removeEventListener("keydown", onKeyDown)
  }, [onClose])

  useEffect(() => {
    let cancelled = false
    fetchAuthOptions()
      .then((options) => {
        if (!cancelled) setHasSecret(Boolean(options.hasClientSecret))
      })
      .catch(() => {
        // The field still works; a failed options read only hides the saved hint.
      })
    return () => {
      cancelled = true
    }
  }, [])

  async function persistSecret(secret: string) {
    if (savingSecret) return
    setSavingSecret(true)
    try {
      const options = await saveGithubClientSecret(secret)
      setHasSecret(Boolean(options.hasClientSecret))
      setSecretDraft("")
      toast(secret ? t("settings.githubSecretSaved") : t("settings.githubSecretCleared"), { tone: "success" })
    } catch (err) {
      toast(formatError(err, t), { tone: "danger" })
    } finally {
      setSavingSecret(false)
    }
  }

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
              {t("settings.github")}
            </h3>
            <div className="space-y-1">
              <Row icon={<GitBranch aria-hidden="true" className="h-4 w-4" />} label={t("settings.githubAccount")} onClick={onOpenGitHub}>
                <span
                  className={cn(
                    "inline-flex min-w-0 max-w-[220px] items-center gap-1.5 truncate rounded-full px-2.5 py-0.5 text-[11px]",
                    githubLogin
                      ? "bg-[var(--accent-soft)] font-medium text-[var(--accent)]"
                      : "bg-[var(--bg-subtle)] text-[var(--ink-muted)]",
                  )}
                >
                  <span
                    aria-hidden="true"
                    className={cn(
                      "h-1.5 w-1.5 shrink-0 rounded-full",
                      githubLogin ? "bg-[var(--status-success)]" : "bg-[var(--border-strong)]",
                    )}
                  />
                  <span className="truncate">
                    {githubLogin
                      ? `@${githubLogin}${githubSourceLabel ? ` · ${githubSourceLabel}` : ""}`
                      : t("settings.githubNotConnected")}
                  </span>
                </span>
              </Row>
              <div className="px-2 pt-1 pb-2">
                <label htmlFor="github-client-id" className="text-[10.5px] font-medium text-[var(--ink-muted)]">
                  {t("settings.githubClientId")}
                </label>
                <input
                  id="github-client-id"
                  value={githubClientId}
                  onChange={(event) =>
                    onGithubClientIdChange(event.target.value.replace(/[^A-Za-z0-9._-]/g, "").slice(0, 80))
                  }
                  placeholder={t("settings.githubClientIdPlaceholder")}
                  autoComplete="off"
                  spellCheck={false}
                  className="rc-mono mt-1.5 h-9 w-full rounded-[var(--radius-control)] border border-[var(--border-subtle)] bg-[var(--bg-inset)] px-3 text-[12px] text-[var(--ink-primary)] outline-none placeholder:text-[var(--ink-muted)] focus:border-[var(--border-strong)] focus-visible:ring-2 focus-visible:ring-[var(--focus-ring)]"
                />
                <p className="mt-1.5 text-[10.5px] leading-relaxed text-[var(--ink-muted)]">
                  {t("settings.githubClientIdHint")}
                </p>
                <div className="mt-3">
                  <label htmlFor="github-client-secret" className="text-[10.5px] font-medium text-[var(--ink-muted)]">
                    {t("settings.githubClientSecret")}
                  </label>
                  <div className="mt-1.5 flex items-center gap-1.5">
                    <input
                      id="github-client-secret"
                      type="password"
                      value={secretDraft}
                      onChange={(event) => setSecretDraft(event.target.value)}
                      onKeyDown={(event) => {
                        if (event.key === "Enter" && secretDraft.trim()) void persistSecret(secretDraft.trim())
                      }}
                      placeholder={
                        hasSecret
                          ? t("settings.githubSecretSavedPlaceholder")
                          : t("settings.githubSecretPlaceholder")
                      }
                      autoComplete="new-password"
                      spellCheck={false}
                      className="rc-mono h-9 min-w-0 flex-1 rounded-[var(--radius-control)] border border-[var(--border-subtle)] bg-[var(--bg-inset)] px-3 text-[12px] text-[var(--ink-primary)] outline-none placeholder:text-[var(--ink-muted)] focus:border-[var(--border-strong)] focus-visible:ring-2 focus-visible:ring-[var(--focus-ring)]"
                    />
                    <Button
                      size="sm"
                      variant="secondary"
                      loading={savingSecret}
                      disabled={!secretDraft.trim() || savingSecret}
                      onClick={() => void persistSecret(secretDraft.trim())}
                      className="h-9 shrink-0 rounded-[var(--radius-control)] px-3"
                    >
                      {t("settings.githubSecretSave")}
                    </Button>
                    {hasSecret ? (
                      <IconButton
                        label={t("settings.githubSecretClearAria")}
                        variant="ghost"
                        disabled={savingSecret}
                        onClick={() => void persistSecret("")}
                        className="text-[var(--ink-muted)] hover:text-[var(--status-danger)]"
                      >
                        <Trash2 aria-hidden="true" className="h-4 w-4" />
                      </IconButton>
                    ) : null}
                  </div>
                  <p className="mt-1.5 text-[10.5px] leading-relaxed text-[var(--ink-muted)]">
                    {t("settings.githubSecretHint")}
                  </p>
                </div>
              </div>
              {githubLogin && githubAuthSource === "env" ? (
                <p className="flex items-center gap-2 px-2 py-1.5 text-[11px] text-[var(--ink-muted)]">
                  <KeyRound aria-hidden="true" className="h-3.5 w-3.5 shrink-0" />
                  {t("settings.githubEnvNote")}
                </p>
              ) : githubLogin ? (
                <button
                  type="button"
                  disabled={githubLoggingOut}
                  onClick={onLogoutGitHub}
                  className="rc-transition flex h-9 w-full items-center gap-2.5 rounded-[var(--radius-control)] px-2 text-left text-[12px] text-[var(--ink-muted)] hover:bg-[var(--bg-subtle)] hover:text-[var(--status-danger)] disabled:opacity-50"
                >
                  {githubLoggingOut ? (
                    <LoaderCircle aria-hidden="true" className="h-4 w-4 animate-spin" />
                  ) : (
                    <LogOut aria-hidden="true" className="h-4 w-4" />
                  )}
                  <span>{t("settings.githubLogout")}</span>
                </button>
              ) : null}
            </div>
          </section>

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
              {t("settings.translation")}
            </h3>
            <div className="space-y-1">
              <Row icon={<Languages aria-hidden="true" className="h-4 w-4" />} label={t("settings.translationProvider")}>
                <select
                  aria-label={t("settings.translationProvider")}
                  value={translationProvider}
                  onChange={(event) => onTranslationProviderChange(event.target.value)}
                  className="h-8 max-w-[170px] rounded-full border border-[var(--border-subtle)] bg-[var(--bg-surface)] px-2.5 text-[11.5px] text-[var(--ink-primary)] outline-none"
                >
                  <option value="bing">{t("settings.translationBing")}</option>
                  <option value="google">{t("settings.translationGoogle")}</option>
                  <option value="model">{t("settings.translationModel")}</option>
                </select>
              </Row>
              <Row icon={<Globe aria-hidden="true" className="h-4 w-4" />} label={t("settings.translationTarget")}>
                <select
                  aria-label={t("settings.translationTarget")}
                  value={translationTargetLanguage}
                  onChange={(event) => onTranslationTargetLanguageChange(event.target.value)}
                  className="h-8 max-w-[170px] rounded-full border border-[var(--border-subtle)] bg-[var(--bg-surface)] px-2.5 text-[11.5px] text-[var(--ink-primary)] outline-none"
                >
                  <option value="auto">{t("settings.translationTargetAuto")}</option>
                  <option value="zh-CN">{t("settings.translationChineseSimplified")}</option>
                  <option value="zh-TW">{t("settings.translationChineseTraditional")}</option>
                  <option value="en">{t("settings.translationEnglish")}</option>
                  <option value="ja">{t("settings.translationJapanese")}</option>
                  <option value="ko">{t("settings.translationKorean")}</option>
                </select>
              </Row>
              <p className="px-2 pt-1 text-[10.5px] leading-relaxed text-[var(--ink-muted)]">
                {t("settings.translationHint")}
              </p>
            </div>
          </section>

          <section>
            <h3 className="px-2 pb-1.5 text-[10.5px] font-medium tracking-[0.12em] text-[var(--ink-muted)] uppercase">
              {t("settings.ai")}
            </h3>
            <Row icon={<Bot aria-hidden="true" className="h-4 w-4" />} label={t("settings.providers")} onClick={onOpenAI} />
            <label className="mt-1 flex cursor-pointer items-start gap-2.5 rounded-[var(--radius-control)] px-2 py-2 text-[12px] text-[var(--ink-secondary)] hover:bg-[var(--bg-subtle)]">
              <input
                type="checkbox"
                checked={githubAIEnabled}
                onChange={(event) => onGithubAIChange(event.target.checked)}
                className="mt-0.5 h-3.5 w-3.5 accent-[var(--accent)]"
              />
              <span>
                <span className="block text-[var(--ink-primary)]">{t("settings.githubAI")}</span>
                <span className="block text-[10.5px] leading-relaxed text-[var(--ink-muted)]">{t("settings.githubAIHint")}</span>
              </span>
            </label>
          </section>

          <section>
            <h3 className="px-2 pb-1.5 text-[10.5px] font-medium tracking-[0.12em] text-[var(--ink-muted)] uppercase">
              {t("settings.workspace")}
            </h3>
            <div className="mb-2 space-y-2 rounded-[var(--radius-control)] border border-[var(--border-subtle)] p-3">
              <div className="flex items-center justify-between gap-3">
                <div className="flex min-w-0 items-center gap-2.5">
                  <span className="flex h-8 w-8 shrink-0 items-center justify-center rounded-full bg-[var(--bg-subtle)] text-[var(--ink-secondary)]">
                    <Download aria-hidden="true" className="h-4 w-4" />
                  </span>
                  <div className="min-w-0">
                    <div className="text-[13px] text-[var(--ink-primary)]">{t("settings.updateTitle")}</div>
                    <div className="truncate font-mono text-[10.5px] text-[var(--ink-muted)]">
                      v{updateState?.currentVersion ?? version} · {updateStatusLabel}
                    </div>
                  </div>
                </div>
                <Button
                  size="sm"
                  variant="secondary"
                  loading={updateBusy || updateStatus === "checking"}
                  disabled={updateWorking}
                  onClick={onCheckUpdates}
                  className="shrink-0 rounded-full"
                >
                  {t("settings.updateCheck")}
                </Button>
              </div>
              {updateStatus === "available" ? (
                <div className="space-y-2 rounded-[var(--radius-control)] bg-[var(--accent-soft)] px-3 py-2.5 text-[11.5px]">
                  <div className="flex flex-wrap items-center justify-between gap-2">
                    <span className="text-[var(--ink-primary)]">
                      {t("settings.updateAvailableVersion", { version: updateState?.latestVersion ?? "" })}
                      {updateState?.prerelease ? (
                        <span className="ml-1.5 rounded-full bg-[var(--bg-surface)] px-1.5 py-0.5 text-[10px] text-[var(--ink-muted)]">
                          {t("settings.updatePrerelease")}
                        </span>
                      ) : null}
                    </span>
                    {updateState?.canApply ? <Button
                      size="sm"
                      variant="primary"
                      loading={updateBusy}
                      disabled={!updateState?.assetUrl || updateWorking}
                      onClick={onApplyUpdate}
                      className="rounded-full"
                    >
                      {t("settings.updateApply", { version: updateState?.latestVersion ?? "" })}
                    </Button> : null}
                  </div>
                  {updateState?.notes ? (
                    <p className="rc-scroll max-h-20 overflow-y-auto whitespace-pre-line text-[10.5px] leading-relaxed text-[var(--ink-muted)]">
                      {updateState.notes}
                    </p>
                  ) : null}
                  {updateState?.message ? <p className="text-[var(--status-danger)]">{updateState.message}</p> : null}
                  <div className="flex flex-wrap items-center justify-between gap-2 text-[10.5px] text-[var(--ink-muted)]">
                    {updateState?.canApply ? <span>{t("settings.updateVerifyNote")}</span> : null}
                    {updateState?.releaseUrl ? (
                      <button
                        type="button"
                        onClick={() => {
                          const target = updateState.releaseUrl!
                          void openExternal(target).catch(() => {
                            window.open(target, "_blank", "noopener,noreferrer")
                          })
                        }}
                        className="text-[var(--link)] hover:underline"
                      >
                        {t("settings.updateReleasePage")}
                      </button>
                    ) : null}
                  </div>
                </div>
              ) : null}
              {updateStatus === "downloading" || updateStatus === "installing" ? (
                <p className="flex items-center gap-2 rounded-[var(--radius-control)] bg-[var(--bg-subtle)] px-3 py-2 text-[11px] text-[var(--ink-muted)]">
                  <LoaderCircle aria-hidden="true" className="h-3.5 w-3.5 animate-spin" />
                  {updateStatus === "downloading" ? t("settings.updateDownloadingNote") : t("settings.updateInstallingNote")}
                </p>
              ) : null}
              {updateStatus === "error" ? (
                <p role="alert" className="rounded-[var(--radius-control)] bg-[var(--accent-soft)] px-3 py-2 text-[11px] text-[var(--status-danger)]">
                  {updateState?.recovered ? t("settings.updateRecovered") : updateState?.message || t("settings.updateError")}
                </p>
              ) : null}
              {updateStatus === "up_to_date" ? (
                <p className="text-[10.5px] text-[var(--ink-muted)]">{t("settings.updateUpToDate")}</p>
              ) : null}
            </div>
            <Row
              icon={<RefreshCw aria-hidden="true" className={cn("h-4 w-4", refreshing && "animate-spin")} />}
              label={t("settings.refresh")}
              onClick={onRefresh}
            />
          </section>
        </div>

        <footer className="flex shrink-0 items-center justify-between border-t border-[var(--border-subtle)] px-5 py-3">
          <span className="font-mono text-[10.5px] text-[var(--ink-muted)]">
            v{updateState?.currentVersion ?? version} · local-first
          </span>
          <Button size="sm" variant="ghost" onClick={onClose} className="rounded-full">
            {t("common.close")}
          </Button>
        </footer>
      </section>
    </div>
  )
}
