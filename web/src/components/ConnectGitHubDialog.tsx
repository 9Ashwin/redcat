import { useEffect, useRef, useState } from "react"
import { Check, Copy, ExternalLink, KeyRound, LoaderCircle, X } from "lucide-react"
import { Button, useToast } from "@redcat/ui"
import {
  ApiRequestError,
  fetchAuthOptions,
  pollDeviceFlow,
  startDeviceFlow,
  type AuthOptions,
  type DeviceFlow,
} from "../lib/api"
import { formatError, localizeServerText } from "../lib/errors"
import { translate, useI18n, type TFunction } from "../i18n"

interface ConnectGitHubDialogProps {
  onClose: () => void
  onAuthenticated: () => void
  onUseExisting: () => void
  currentLogin?: string
}

/**
 * GitHub OAuth Device Flow sign-in. It needs only a public OAuth App Client
 * ID on the host; the access token never reaches the browser. The local gh
 * CLI / GITHUB_TOKEN path stays available when no client ID is configured.
 */
export function ConnectGitHubDialog({ onClose, onAuthenticated, onUseExisting, currentLogin }: ConnectGitHubDialogProps) {
  const { toast } = useToast()
  const { locale, t } = useI18n()
  const [options, setOptions] = useState<AuthOptions | null>(null)
  const [optionsError, setOptionsError] = useState<unknown>(null)
  const [includePrivate, setIncludePrivate] = useState(false)
  const [flow, setFlow] = useState<DeviceFlow | null>(null)
  const [starting, setStarting] = useState(false)
  const [error, setError] = useState<unknown>(null)
  const [checking, setChecking] = useState(0)

  const localeRef = useRef(locale)
  useEffect(() => {
    localeRef.current = locale
  }, [locale])

  useEffect(() => {
    let cancelled = false
    fetchAuthOptions()
      .then((value) => {
        if (!cancelled) setOptions(value)
      })
      .catch((err: unknown) => {
        if (!cancelled) setOptionsError(err)
      })
    return () => {
      cancelled = true
    }
  }, [checking])

  useEffect(() => {
    function onKeyDown(event: KeyboardEvent) {
      if (event.key === "Escape") onClose()
    }
    window.addEventListener("keydown", onKeyDown)
    return () => window.removeEventListener("keydown", onKeyDown)
  }, [onClose])

  useEffect(() => {
    if (!flow) return
    const deviceCode = flow.deviceCode
    let cancelled = false
    let timer: number | undefined
    let interval = Math.max(flow.interval || 5, 5)
    const deadline = flow.expiresIn > 0 ? Date.now() + flow.expiresIn * 1000 : Number.POSITIVE_INFINITY
    const tr: TFunction = (key, params) => translate(localeRef.current, key, params)

    async function poll() {
      if (cancelled) return
      if (Date.now() >= deadline) {
        setError(tr("connect.expired"))
        setFlow(null)
        return
      }
      try {
        const result = await pollDeviceFlow(deviceCode)
        if (cancelled) return
        if (result.status === "authenticated") {
          setFlow(null)
          if (result.warning) {
            toast(localizeServerText(result.warning, tr) ?? result.warning, { tone: "info" })
          }
          toast(
            result.login ? tr("connect.toastConnectedAs", { login: result.login }) : tr("connect.toastConnected"),
            { tone: "success" },
          )
          onAuthenticated()
          return
        }
        if (result.status === "error") {
          setError(result.error ?? "")
          setFlow(null)
          return
        }
        if (result.status === "slow_down") {
          interval = Math.max(result.interval ?? interval + 5, 5)
        }
        timer = window.setTimeout(() => void poll(), interval * 1000)
      } catch (err) {
        if (cancelled) return
        setError(err)
        setFlow(null)
      }
    }

    timer = window.setTimeout(() => void poll(), interval * 1000)
    return () => {
      cancelled = true
      if (timer) window.clearTimeout(timer)
    }
  }, [flow, onAuthenticated, toast])

  async function begin() {
    setError(null)
    setStarting(true)
    try {
      const next = await startDeviceFlow(includePrivate)
      setFlow(next)
    } catch (err) {
      setError(err)
      if (err instanceof ApiRequestError && err.code === "device_flow_unconfigured") {
        setOptions({ deviceFlow: false })
      }
    } finally {
      setStarting(false)
    }
  }

  async function copyCode() {
    if (!flow) return
    try {
      await navigator.clipboard.writeText(flow.userCode)
      toast(t("connect.toastCodeCopied"), { tone: "success" })
    } catch {
      toast(t("connect.toastCopyFailed"), { tone: "danger" })
    }
  }

  const unconfigured = options !== null && !options.deviceFlow
  const optionsErrorMessage = optionsError == null ? null : formatError(optionsError, t)
  const errorMessage = error == null ? null : formatError(error, t, "connect.authFailed")

  return (
    <div
      role="dialog"
      aria-modal="true"
      aria-label={t("connect.dialogAria")}
      onMouseDown={(event) => {
        if (event.target === event.currentTarget) onClose()
      }}
      className="fixed inset-0 z-[70] flex items-center justify-center bg-[var(--overlay)] p-4 backdrop-blur-[2px]"
    >
      <section className="relative w-full max-w-[480px] rounded-[var(--radius-sheet)] border border-[var(--border-subtle)] bg-[var(--bg-surface)] p-6 shadow-[var(--shadow-panel)]">
        <button
          type="button"
          aria-label={t("connect.closeAria")}
          onClick={onClose}
          className="rc-transition absolute top-4 right-4 flex h-8 w-8 items-center justify-center rounded-full text-[var(--ink-muted)] hover:bg-[var(--bg-subtle)] hover:text-[var(--ink-primary)]"
        >
          <X aria-hidden="true" className="h-4 w-4" />
        </button>

        <div className="flex items-center gap-2.5 pr-8">
          <span className="flex h-9 w-9 items-center justify-center rounded-full bg-[var(--accent-soft)] text-[var(--accent)]">
            <KeyRound aria-hidden="true" className="h-4 w-4" strokeWidth={1.75} />
          </span>
          <div>
            <h2 className="text-[19px] leading-tight font-semibold tracking-[-0.02em] text-[var(--ink-primary)]">{t("connect.title")}</h2>
            <p className="mt-0.5 text-[var(--text-xs)] text-[var(--ink-muted)]">{t("connect.subtitle")}</p>
          </div>
        </div>

        <div className="mt-5 space-y-4 text-[var(--text-sm)] leading-relaxed text-[var(--ink-secondary)]">
          {currentLogin ? (
            <p className="flex items-center gap-2 rounded-[var(--radius-control)] bg-[var(--accent-soft)] px-3 py-2 text-[var(--text-xs)] text-[var(--ink-secondary)]">
              <Check aria-hidden="true" className="h-3.5 w-3.5 shrink-0 text-[var(--accent)]" />
              {t("connect.currentAccount", { login: currentLogin })}
            </p>
          ) : null}
          {optionsErrorMessage ? (
            <div className="rounded-[var(--radius-control)] border border-[var(--border-subtle)] bg-[var(--bg-subtle)] p-3.5">
              <p className="text-[var(--status-danger)]">{optionsErrorMessage}</p>
              <div className="mt-3 flex flex-wrap gap-2">
                <Button size="sm" variant="secondary" onClick={() => { setOptionsError(null); setChecking((v) => v + 1) }}>
                  {t("connect.checkAgain")}
                </Button>
                <Button size="sm" variant="ghost" onClick={onUseExisting}>
                  {t("connect.useExisting")}
                </Button>
              </div>
            </div>
          ) : null}

          {!options && !optionsErrorMessage ? (
            <div className="flex items-center gap-2 py-4 text-[var(--ink-muted)]">
              <LoaderCircle aria-hidden="true" className="h-4 w-4 animate-spin" />
              {t("connect.loadingOptions")}
            </div>
          ) : null}

          {unconfigured ? (
            <>
              <div className="rounded-[var(--radius-control)] border border-[var(--border-subtle)] bg-[var(--bg-subtle)] p-4">
                <p className="font-medium text-[var(--ink-primary)]">{t("connect.unconfiguredTitle")}</p>
                <p className="mt-1.5 text-[var(--text-xs)] leading-relaxed text-[var(--ink-secondary)]">
                  {t("connect.unconfiguredDetailBefore")} <code className="rc-mono">REDCAT_GITHUB_CLIENT_ID</code>{t("connect.unconfiguredDetailAfter")}
                </p>
                <p className="mt-2 text-[var(--text-xs)] leading-relaxed text-[var(--ink-muted)]">
                  {t("connect.fallbackBefore")} <code className="rc-mono">gh auth login</code> {t("connect.fallbackMiddle")} <code className="rc-mono">GITHUB_TOKEN</code> {t("connect.fallbackAfter")}
                </p>
              </div>
              <div className="flex flex-wrap gap-2">
                <Button variant="secondary" onClick={onUseExisting}>
                  {t("connect.useExisting")}
                </Button>
                <Button
                  variant="ghost"
                  onClick={() => {
                    setOptions(null)
                    setChecking((value) => value + 1)
                  }}
                >
                  {t("connect.checkAgain")}
                </Button>
              </div>
            </>
          ) : null}

          {options?.deviceFlow ? (
            flow ? (
              <div className="space-y-4">
                <div className="rounded-[var(--radius-control)] border border-[var(--border-subtle)] bg-[var(--bg-subtle)] p-4 text-center">
                  <div className="text-[var(--text-xs)] text-[var(--ink-muted)]">{t("connect.codePrompt")}</div>
                  <div className="rc-mono mt-2 text-[30px] leading-none font-semibold tracking-[0.12em] text-[var(--ink-primary)]">
                    {flow.userCode}
                  </div>
                  <div className="mt-3 flex justify-center gap-2">
                    <Button
                      size="sm"
                      variant="primary"
                      trailingIcon={<ExternalLink aria-hidden="true" className="h-3.5 w-3.5" />}
                      onClick={() => window.open(flow.verificationUriComplete || flow.verificationUri, "_blank", "noopener,noreferrer")}
                    >
                      {t("common.openOnGitHub")}
                    </Button>
                    <Button
                      size="sm"
                      variant="ghost"
                      leadingIcon={<Copy aria-hidden="true" className="h-3.5 w-3.5" />}
                      onClick={() => void copyCode()}
                    >
                      {t("connect.copyCode")}
                    </Button>
                  </div>
                </div>
                <div className="flex items-center gap-2 text-[var(--text-xs)] text-[var(--ink-muted)]">
                  <LoaderCircle aria-hidden="true" className="h-3.5 w-3.5 animate-spin" />
                  {t("connect.waiting")}
                </div>
                <button
                  type="button"
                  onClick={() => {
                    setFlow(null)
                    setError(null)
                  }}
                  className="text-[var(--text-xs)] text-[var(--ink-muted)] underline-offset-2 hover:text-[var(--ink-primary)] hover:underline"
                >
                  {t("connect.requestNewCode")}
                </button>
              </div>
            ) : (
              <div className="space-y-4">
                <p>{t("connect.intro")}</p>
                <label className="flex items-start gap-2.5 rounded-[var(--radius-control)] border border-[var(--border-subtle)] p-3 text-[var(--text-xs)] leading-relaxed">
                  <input
                    type="checkbox"
                    checked={includePrivate}
                    onChange={(event) => setIncludePrivate(event.target.checked)}
                    className="mt-0.5 accent-[var(--accent)]"
                  />
                  <span>
                    {t("connect.privateBefore")} <code className="rc-mono">repo</code> {t("connect.privateAfter")}
                    <span className="block text-[var(--ink-muted)]">{t("connect.privateNote")}</span>
                  </span>
                </label>
                <div className="flex flex-wrap items-center gap-2">
                  <Button
                    variant="primary"
                    loading={starting}
                    leadingIcon={<KeyRound aria-hidden="true" className="h-4 w-4" />}
                    onClick={() => void begin()}
                  >
                    {t("connect.getCode")}
                  </Button>
                  <Button variant="ghost" onClick={onUseExisting}>
                    {t("connect.useExisting")}
                  </Button>
                </div>
              </div>
            )
          ) : null}

          {errorMessage ? (
            <p role="alert" className="rounded-[var(--radius-control)] bg-[var(--accent-soft)] px-3 py-2 text-[var(--text-xs)] leading-relaxed text-[var(--status-danger)]">
              {errorMessage}
            </p>
          ) : null}

          {options?.deviceFlow && !flow ? (
            <p className="flex items-center gap-1.5 text-[11px] text-[var(--ink-muted)]">
              <Check aria-hidden="true" className="h-3 w-3" />
              {t("connect.fallbackNote")}
            </p>
          ) : null}
        </div>
      </section>
    </div>
  )
}
