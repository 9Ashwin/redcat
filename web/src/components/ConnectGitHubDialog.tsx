import { useEffect, useRef, useState } from "react"
import { Check, Copy, ExternalLink, Globe, KeyRound, LoaderCircle, X } from "lucide-react"
import { Button, IconButton, useToast } from "@redcat/ui"
import {
  ApiRequestError,
  fetchAuthOptions,
  openExternal,
  pollBrowserFlow,
  saveGithubClientSecret,
  pollDeviceFlow,
  startBrowserFlow,
  startDeviceFlow,
  type AuthOptions,
  type BrowserFlowStart,
  type DeviceFlow,
} from "../lib/api"
import { formatError, localizeServerText } from "../lib/errors"
import { translate, useI18n, type TFunction } from "../i18n"

interface ConnectGitHubDialogProps {
  onClose: () => void
  onAuthenticated: () => void
  onUseExisting: () => void
  githubClientId: string
  onSaveGithubClientId: (value: string) => Promise<void>
  currentLogin?: string
}

const CREATE_OAUTH_APP_URL = "https://github.com/settings/applications/new"
const SETUP_APP_NAME = "redcat"
const SETUP_HOMEPAGE = "https://github.com/9Ashwin/redcat"
const SETUP_REDIRECT_URI = "http://127.0.0.1/"

/**
 * GitHub sign-in dialog. When a locally stored OAuth Client Secret is present
 * it prefers the browser authorization-code flow (PKCE + loopback callback);
 * Device Flow remains available as a no-secret fallback.
 */
export function ConnectGitHubDialog({
  onClose,
  onAuthenticated,
  onUseExisting,
  githubClientId,
  onSaveGithubClientId,
  currentLogin,
}: ConnectGitHubDialogProps) {
  const { toast } = useToast()
  const { locale, t } = useI18n()
  const [options, setOptions] = useState<AuthOptions | null>(null)
  const [optionsError, setOptionsError] = useState<unknown>(null)
  const [includePrivate, setIncludePrivate] = useState(false)
  const [mode, setMode] = useState<"browser" | "device" | "setup">("setup")
  const [flow, setFlow] = useState<DeviceFlow | null>(null)
  const [starting, setStarting] = useState(false)
  const [error, setError] = useState<unknown>(null)
  const [checking, setChecking] = useState(0)
  const [browserFlow, setBrowserFlow] = useState<BrowserFlowStart | null>(null)
  const [browserStarting, setBrowserStarting] = useState(false)
  const [setupClientId, setSetupClientId] = useState(githubClientId)
  const [setupSecret, setSetupSecret] = useState("")
  const [savingSetup, setSavingSetup] = useState(false)
  const [browserSetupOpen, setBrowserSetupOpen] = useState(false)

  const localeRef = useRef(locale)
  useEffect(() => {
    localeRef.current = locale
  }, [locale])

  useEffect(() => {
    let cancelled = false
    fetchAuthOptions()
      .then((value) => {
        if (cancelled) return
        setOptions(value)
        setMode((current) => {
          // Device Flow is the default sign-in; browser authorization is an
          // explicit choice (or the only option when Device Flow is absent).
          if (value.deviceFlow) return current === "browser" ? "browser" : "device"
          if (value.browserFlow) return current === "device" ? "device" : "browser"
          return "setup"
        })
      })
      .catch((err: unknown) => {
        if (!cancelled) setOptionsError(err)
      })
    return () => {
      cancelled = true
    }
  }, [checking])

  useEffect(() => {
    setSetupClientId(githubClientId)
  }, [githubClientId])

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

  useEffect(() => {
    if (!browserFlow) return
    const state = browserFlow.state
    let cancelled = false
    let timer: number | undefined
    const deadline = Date.now() + Math.max(browserFlow.expiresIn || 600, 60) * 1000
    const tr: TFunction = (key, params) => translate(localeRef.current, key, params)

    async function poll() {
      if (cancelled) return
      if (Date.now() >= deadline) {
        setError(tr("host.browserTimedOut"))
        setBrowserFlow(null)
        return
      }
      try {
        const result = await pollBrowserFlow(state)
        if (cancelled) return
        if (result.status === "authenticated") {
          setBrowserFlow(null)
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
          setError(localizeServerText(result.error, tr) ?? result.error ?? tr("connect.browserError"))
          setBrowserFlow(null)
          return
        }
        timer = window.setTimeout(() => void poll(), 1000)
      } catch (err) {
        if (cancelled) return
        if (err instanceof ApiRequestError && err.code === "browser_flow_expired") {
          setError(formatError(err, tr))
          setBrowserFlow(null)
          return
        }
        timer = window.setTimeout(() => void poll(), 1500)
      }
    }

    timer = window.setTimeout(() => void poll(), 1000)
    return () => {
      cancelled = true
      if (timer) window.clearTimeout(timer)
    }
  }, [browserFlow, onAuthenticated, toast])

  async function beginDevice() {
    setError(null)
    setStarting(true)
    try {
      const next = await startDeviceFlow(includePrivate)
      setFlow(next)
      if (next.userCode) {
        void navigator.clipboard.writeText(next.userCode).then(
          () => toast(t("connect.toastCodeCopied"), { tone: "success" }),
          () => {},
        )
      }
    } catch (err) {
      setError(err)
      if (err instanceof ApiRequestError && err.code === "device_flow_unconfigured") {
        setOptions((previous) => ({
          deviceFlow: false,
          browserFlow: false,
          hasClientSecret: previous?.hasClientSecret ?? false,
        }))
      }
    } finally {
      setStarting(false)
    }
  }

  async function beginBrowser() {
    setError(null)
    setBrowserStarting(true)
    try {
      const next = await startBrowserFlow(includePrivate)
      setBrowserFlow(next)
      openInBrowser(next.authorizeUrl)
    } catch (err) {
      if (err instanceof ApiRequestError && err.code === "browser_flow_unconfigured") {
        setError(t("connect.browserUnconfigured"))
      } else {
        setError(err)
      }
    } finally {
      setBrowserStarting(false)
    }
  }

  function openInBrowser(url: string) {
    // The host opens the system browser; window.open is only a fallback for
    // plain-browser development where no native host is present.
    void openExternal(url).catch(() => {
      window.open(url, "_blank", "noopener,noreferrer")
    })
  }

  async function copyValue(value: string, label: string) {
    try {
      await navigator.clipboard.writeText(value)
      toast(t("connect.copied", { label }), { tone: "success" })
    } catch {
      toast(t("connect.toastCopyFailed"), { tone: "danger" })
    }
  }

  async function switchToDeviceFlow() {
    const clientId = setupClientId.trim()
    if (!clientId) {
      setError(t("connect.setupIncompleteClientId"))
      return
    }
    setError(null)
    setSavingSetup(true)
    try {
      await onSaveGithubClientId(clientId)
      setMode("device")
      setChecking((value) => value + 1)
    } catch (err) {
      setError(err)
    } finally {
      setSavingSetup(false)
    }
  }

  async function saveSetup() {
    const clientId = setupClientId.trim()
    const secret = setupSecret.trim()
    if (!clientId || (!secret && !options?.hasClientSecret)) {
      setError(t("connect.setupIncomplete"))
      return
    }
    setError(null)
    setSavingSetup(true)
    try {
      await onSaveGithubClientId(clientId)
      const updated = secret ? await saveGithubClientSecret(secret) : await fetchAuthOptions()
      setSetupSecret("")
      setOptions(updated)
      if (updated.browserFlow) {
        setMode("browser")
        toast(t("connect.setupSaved"), { tone: "success" })
      } else {
        setChecking((value) => value + 1)
      }
    } catch (err) {
      setError(err)
    } finally {
      setSavingSetup(false)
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

  const optionsErrorMessage = optionsError == null ? null : formatError(optionsError, t)
  const errorMessage = error == null ? null : formatError(error, t, "connect.authFailed")
  const showBrowser = Boolean(options?.browserFlow) && mode === "browser"
  const showSetup = Boolean(options && mode === "setup")
  const setupValues = [
    { label: t("connect.setupAppName"), value: SETUP_APP_NAME },
    { label: t("connect.setupHomepage"), value: SETUP_HOMEPAGE },
    { label: t("connect.setupRedirect"), value: SETUP_REDIRECT_URI },
  ]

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

          {showSetup ? (
            <>
              <div className="space-y-2.5 rounded-[var(--radius-control)] border border-[var(--border-subtle)] bg-[var(--bg-subtle)] p-3.5">
                <p className="text-[13px] font-medium text-[var(--ink-primary)]">{t("connect.setupTitle")}</p>
                <p className="text-[11.5px] font-medium text-[var(--ink-primary)]">{t("connect.setupStepCreate")}</p>
                <Button
                  size="sm"
                  variant="secondary"
                  trailingIcon={<ExternalLink aria-hidden="true" className="h-3.5 w-3.5" />}
                  onClick={() => openInBrowser(CREATE_OAUTH_APP_URL)}
                >
                  {t("connect.createOAuthApp")}
                </Button>
                <div className="space-y-1 rounded-[var(--radius-control)] border border-[var(--border-subtle)] bg-[var(--bg-surface)] p-2.5">
                  {setupValues.map((item) => (
                    <div key={item.label} className="flex items-center gap-2 text-[11px]">
                      <span className="w-[92px] shrink-0 text-[var(--ink-muted)]">{item.label}</span>
                      <code className="min-w-0 flex-1 truncate font-mono text-[11px] text-[var(--ink-primary)]" title={item.value}>
                        {item.value}
                      </code>
                      <IconButton
                        label={t("connect.copyValueAria", { label: item.label })}
                        variant="ghost"
                        size="sm"
                        onClick={() => void copyValue(item.value, item.label)}
                      >
                        <Copy aria-hidden="true" className="h-3.5 w-3.5" />
                      </IconButton>
                    </div>
                  ))}
                </div>
                <p className="text-[10.5px] leading-relaxed text-[var(--ink-muted)]">{t("connect.setupOptionsHint")}</p>
              </div>
              <div className="space-y-2.5">
                <p className="text-[11.5px] font-medium text-[var(--ink-primary)]">{t("connect.setupStepPasteDevice")}</p>
                <input
                  value={setupClientId}
                  onChange={(event) => setSetupClientId(event.target.value.replace(/[^A-Za-z0-9._-]/g, "").slice(0, 80))}
                  placeholder={t("connect.setupClientIdPlaceholder")}
                  autoComplete="off"
                  spellCheck={false}
                  className="rc-mono h-9 w-full rounded-[var(--radius-control)] border border-[var(--border-subtle)] bg-[var(--bg-inset)] px-3 text-[12px] text-[var(--ink-primary)] outline-none placeholder:text-[var(--ink-muted)] focus:border-[var(--border-strong)] focus-visible:ring-2 focus-visible:ring-[var(--focus-ring)]"
                />
                <div className="flex flex-wrap items-center gap-2">
                  <Button
                    size="sm"
                    variant="primary"
                    loading={savingSetup}
                    disabled={!setupClientId.trim() || savingSetup}
                    onClick={() => void switchToDeviceFlow()}
                  >
                    {t("connect.setupDeviceContinue")}
                  </Button>
                  <Button
                    size="sm"
                    variant="ghost"
                    disabled={savingSetup}
                    onClick={() => {
                      setError(null)
                      setBrowserSetupOpen((value) => !value)
                    }}
                  >
                    {t("connect.setupBrowserOptional")}
                  </Button>
                </div>
                {browserSetupOpen ? (
                  <div className="space-y-2 rounded-[var(--radius-control)] border border-[var(--border-subtle)] bg-[var(--bg-surface)] p-3">
                    <p className="text-[10.5px] leading-relaxed text-[var(--ink-muted)]">{t("connect.setupBrowserOptionalHint")}</p>
                    <input
                      type="password"
                      value={setupSecret}
                      onChange={(event) => setSetupSecret(event.target.value)}
                      placeholder={options?.hasClientSecret ? t("settings.githubSecretSavedPlaceholder") : t("connect.setupSecretPlaceholder")}
                      autoComplete="new-password"
                      spellCheck={false}
                      className="rc-mono h-9 w-full rounded-[var(--radius-control)] border border-[var(--border-subtle)] bg-[var(--bg-inset)] px-3 text-[12px] text-[var(--ink-primary)] outline-none placeholder:text-[var(--ink-muted)] focus:border-[var(--border-strong)] focus-visible:ring-2 focus-visible:ring-[var(--focus-ring)]"
                    />
                    <Button
                      size="sm"
                      variant="secondary"
                      loading={savingSetup}
                      disabled={!setupClientId.trim() || savingSetup}
                      onClick={() => void saveSetup()}
                    >
                      {t("connect.setupSaveBrowser")}
                    </Button>
                  </div>
                ) : null}
                <button
                  type="button"
                  onClick={onUseExisting}
                  className="text-[var(--text-xs)] text-[var(--ink-muted)] underline-offset-2 hover:text-[var(--ink-primary)] hover:underline"
                >
                  {t("connect.useExisting")}
                </button>
              </div>
            </>
          ) : null}

          {options && showBrowser ? (
            browserFlow ? (
              <div className="space-y-4">
                <div className="rounded-[var(--radius-control)] border border-[var(--border-subtle)] bg-[var(--bg-subtle)] p-4">
                  <div className="flex items-center gap-2 font-medium text-[var(--ink-primary)]">
                    <LoaderCircle aria-hidden="true" className="h-4 w-4 animate-spin text-[var(--accent)]" />
                    {t("connect.browserWaiting")}
                  </div>
                  <p className="mt-2 text-[var(--text-xs)] text-[var(--ink-muted)]">{t("connect.browserIntro")}</p>
                  <div className="mt-3 flex flex-wrap gap-2">
                    <Button
                      size="sm"
                      variant="primary"
                      trailingIcon={<ExternalLink aria-hidden="true" className="h-3.5 w-3.5" />}
                      onClick={() => openInBrowser(browserFlow.authorizeUrl)}
                    >
                      {t("connect.browserReopen")}
                    </Button>
                    <Button
                      size="sm"
                      variant="ghost"
                      onClick={() => {
                        setBrowserFlow(null)
                        setError(null)
                      }}
                    >
                      {t("connect.browserCancel")}
                    </Button>
                  </div>
                </div>
              </div>
            ) : (
              <div className="space-y-4">
                <p>{t("connect.browserIntro")}</p>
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
                    loading={browserStarting}
                    leadingIcon={<Globe aria-hidden="true" className="h-4 w-4" />}
                    onClick={() => void beginBrowser()}
                  >
                    {t("connect.browserStart")}
                  </Button>
                  <Button variant="ghost" onClick={onUseExisting}>
                    {t("connect.useExisting")}
                  </Button>
                </div>
              </div>
            )
          ) : null}

          {options?.deviceFlow && mode === "device" ? (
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
                      onClick={() => {
                        if (flow.userCode) {
                          void navigator.clipboard.writeText(flow.userCode).catch(() => {})
                        }
                        openInBrowser(flow.verificationUriComplete || flow.verificationUri)
                      }}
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
                    onClick={() => void beginDevice()}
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

          {options?.browserFlow && options?.deviceFlow && !browserFlow && !flow ? (
            <button
              type="button"
              onClick={() => {
                setError(null)
                setFlow(null)
                setMode(mode === "browser" ? "device" : "browser")
              }}
              className="text-[var(--text-xs)] text-[var(--accent)] underline-offset-2 hover:underline"
            >
              {mode === "browser" ? t("connect.browserSwitch") : t("connect.browserSwitchBack")}
            </button>
          ) : null}

          {options?.deviceFlow && options?.hasClientSecret && mode === "device" && !flow ? (
            <p className="flex items-center gap-1.5 text-[11px] text-[var(--ink-muted)]">
              <Check aria-hidden="true" className="h-3 w-3 shrink-0" />
              {t("connect.fallbackNote")}
            </p>
          ) : null}
          {options?.deviceFlow && !options.browserFlow && mode === "device" && !flow ? (
            <button
              type="button"
              onClick={() => {
                setError(null)
                setBrowserSetupOpen(true)
                setMode("setup")
              }}
              className="text-[var(--text-xs)] text-[var(--ink-muted)] underline-offset-2 hover:text-[var(--ink-primary)] hover:underline"
            >
              {t("connect.setupBackToSetup")}
            </button>
          ) : null}
        </div>
      </section>
    </div>
  )
}
