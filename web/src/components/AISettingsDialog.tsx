import { useEffect, useMemo, useState } from "react"
import { Bot, Check, ChevronDown, KeyRound, LoaderCircle, RefreshCw, Terminal, X } from "lucide-react"
import { Button, cn, useToast } from "@redcat/ui"
import { fetchAIProviders, fetchModelCatalog, fetchModelProviders, saveAIProviders } from "../lib/api"
import { formatError } from "../lib/errors"
import type { AIProvider, AIProvidersResponse, CatalogModel, CatalogProvider } from "../lib/types"
import { useI18n, type MessageKey, type TFunction } from "../i18n"

interface AISettingsDialogProps {
  onClose: () => void
  onSaved?: () => void
}

interface DraftProvider {
  enabled: boolean
  binaryOverride: string
  model: string
  baseURL: string
  protocol: string
  catalogSource: string
  headersText: string
  apiKey: string
}

function headersToText(headers?: Record<string, string>): string {
  if (!headers) return ""
  return Object.entries(headers)
    .map(([name, value]) => `${name}: ${value}`)
    .join("\n")
}

function parseHeaders(text: string): Record<string, string> {
  const headers: Record<string, string> = {}
  for (const line of text.split(/\r?\n/)) {
    const trimmed = line.trim()
    if (!trimmed) continue
    const index = trimmed.indexOf(":")
    if (index <= 0) continue
    const name = trimmed.slice(0, index).trim()
    const value = trimmed.slice(index + 1).trim()
    if (name) headers[name] = value
  }
  return headers
}

function draftFrom(response: AIProvidersResponse): Record<string, DraftProvider> {
  const draft: Record<string, DraftProvider> = {}
  for (const provider of response.providers) {
    draft[provider.id] = {
      enabled: provider.enabled,
      binaryOverride: provider.binaryOverride ?? "",
      model: provider.model ?? "",
      baseURL: provider.baseUrl ?? "",
      protocol: provider.protocol ?? "openai",
      catalogSource: provider.catalogSource ?? "",
      headersText: headersToText(provider.headers),
      apiKey: "",
    }
  }
  return draft
}

function providerHint(provider: AIProvider, t: TFunction): string {
  if (provider.kind === "api") {
    return provider.baseUrl || t("ai.hintApiUrl")
  }
  if (provider.detected) return provider.binary ?? ""
  if (provider.id === "claude") return t("ai.hintClaudeMissing")
  if (provider.id === "opencode") return t("ai.hintOpencodeMissing")
  if (provider.id === "agy") return t("ai.hintAgyMissing")
  return t("ai.hintCodexMissing")
}

function providerLabel(provider: AIProvider, t: TFunction): string {
  if (provider.kind === "api") return t("ai.providerLabelApi")
  return provider.label
}

function ProviderIcon({ id, api }: { id: string; api: boolean }) {
  if (api) return <KeyRound aria-hidden="true" className="h-4 w-4" strokeWidth={1.75} />
  if (id === "claude") return <Bot aria-hidden="true" className="h-4 w-4" strokeWidth={1.75} />
  return <Terminal aria-hidden="true" className="h-4 w-4" strokeWidth={1.75} />
}

function defaultBaseURL(protocol: string): string {
  switch (protocol) {
    case "anthropic":
      return "https://api.anthropic.com"
    case "gemini":
      return "https://generativelanguage.googleapis.com/v1beta"
    default:
      return "https://api.openai.com/v1"
  }
}

function modelPlaceholder(protocol: string): string {
  switch (protocol) {
    case "anthropic":
      return "claude-sonnet-4-6"
    case "gemini":
      return "gemini-2.5-flash"
    default:
      return "gpt-4.1-mini / deepseek-chat"
  }
}

export function AISettingsDialog({ onClose, onSaved }: AISettingsDialogProps) {
  const { toast } = useToast()
  const { t } = useI18n()
  const [data, setData] = useState<AIProvidersResponse | null>(null)
  const [draft, setDraft] = useState<Record<string, DraftProvider>>({})
  const [preferred, setPreferred] = useState("auto")
  const [loading, setLoading] = useState(true)
  const [saving, setSaving] = useState(false)
  const [error, setError] = useState<{ value: unknown; fallback: MessageKey } | null>(null)
  const [reloadKey, setReloadKey] = useState(0)
  const [catalogModels, setCatalogModels] = useState<CatalogModel[]>([])
  const [catalogState, setCatalogState] = useState<"idle" | "loading" | "ready" | "error">("idle")
  const [catalogProviders, setCatalogProviders] = useState<CatalogProvider[]>([])
  const [catalogProvidersState, setCatalogProvidersState] = useState<"idle" | "loading" | "ready" | "error">("idle")
  const [vendorPickerOpen, setVendorPickerOpen] = useState(false)
  const [vendorSearch, setVendorSearch] = useState("")

  const apiProvider = data?.providers.find((provider) => provider.kind === "api")
  const apiProviderId = apiProvider?.id ?? ""
  const apiCatalogSource = apiProvider ? (draft[apiProvider.id]?.catalogSource ?? "") : ""
  const selectedVendor = catalogProviders.find((provider) => provider.id === apiCatalogSource)
  const filteredVendors = useMemo(() => {
    const query = vendorSearch.trim().toLowerCase()
    if (!query) return catalogProviders
    return catalogProviders.filter((provider) => provider.name.toLowerCase().includes(query) || provider.id.toLowerCase().includes(query))
  }, [catalogProviders, vendorSearch])

  useEffect(() => {
    let cancelled = false
    setLoading(true)
    setError(null)
    fetchAIProviders()
      .then((response) => {
        if (cancelled) return
        setData(response)
        setDraft(draftFrom(response))
        setPreferred(response.preferred || "auto")
      })
      .catch((err: unknown) => {
        if (!cancelled) setError({ value: err, fallback: "ai.loadFailed" })
      })
      .finally(() => {
        if (!cancelled) setLoading(false)
      })
    return () => {
      cancelled = true
    }
  }, [reloadKey])

  useEffect(() => {
    const controller = new AbortController()
    setCatalogProvidersState("loading")
    fetchModelProviders(controller.signal)
      .then((response) => {
        if (controller.signal.aborted) return
        setCatalogProviders(response.providers)
        setCatalogProvidersState("ready")
      })
      .catch(() => {
        if (controller.signal.aborted) return
        setCatalogProviders([])
        setCatalogProvidersState("error")
      })
    return () => controller.abort()
  }, [reloadKey])

  useEffect(() => {
    if (!apiProviderId || !apiCatalogSource) {
      setCatalogModels([])
      setCatalogState("idle")
      return
    }
    const controller = new AbortController()
    setCatalogState("loading")
    fetchModelCatalog(apiCatalogSource, controller.signal)
      .then((response) => {
        if (controller.signal.aborted) return
        setCatalogModels(response.providers[0]?.models ?? [])
        setCatalogState("ready")
      })
      .catch(() => {
        if (controller.signal.aborted) return
        setCatalogModels([])
        setCatalogState("error")
      })
    return () => controller.abort()
  }, [apiProviderId, apiCatalogSource, reloadKey])

  useEffect(() => {
    function onKeyDown(event: KeyboardEvent) {
      if (event.key === "Escape") onClose()
    }
    window.addEventListener("keydown", onKeyDown)
    return () => window.removeEventListener("keydown", onKeyDown)
  }, [onClose])

  function updateDraft(id: string, patch: Partial<DraftProvider>) {
    setDraft((current) => ({ ...current, [id]: { ...current[id], ...patch } }))
  }

  function selectVendor(providerId: string, vendor: CatalogProvider | null) {
    setVendorPickerOpen(false)
    setVendorSearch("")
    if (!vendor) {
      updateDraft(providerId, { catalogSource: "" })
      return
    }
    updateDraft(providerId, {
      catalogSource: vendor.id,
      protocol: vendor.protocol || "openai",
      baseURL: vendor.api ?? "",
      model: "",
    })
  }

  async function handleSave() {
    if (!data) return
    setSaving(true)
    setError(null)
    try {
      const response = await saveAIProviders(
        preferred,
        data.providers.map((provider) => {
          const entry =
            draft[provider.id] ??
            { enabled: provider.enabled, binaryOverride: "", model: "", baseURL: "", protocol: "openai", catalogSource: "", headersText: "", apiKey: "" }
          const base = {
            id: provider.id,
            enabled: provider.kind === "api" ? entry.enabled : provider.detected ? entry.enabled : provider.enabled || entry.enabled,
            model: entry.model.trim(),
          }
          if (provider.kind === "api") {
            return {
              ...base,
              protocol: entry.protocol,
              catalogSource: entry.catalogSource.trim(),
              baseUrl: entry.baseURL.trim(),
              headers: parseHeaders(entry.headersText),
              ...(entry.apiKey.trim() ? { apiKey: entry.apiKey.trim() } : {}),
            }
          }
          return { ...base, binary: entry.binaryOverride.trim() }
        }),
      )
      setData(response)
      setDraft(draftFrom(response))
      setPreferred(response.preferred || "auto")
      setError(null)
      toast(t("ai.toastSaved"), { tone: "success" })
      onSaved?.()
    } catch (err) {
      setError({ value: err, fallback: "ai.saveFailed" })
    } finally {
      setSaving(false)
    }
  }

  const errorMessage = error ? formatError(error.value, t, error.fallback) : null

  return (
    <div
      role="dialog"
      aria-modal="true"
      aria-label={t("ai.dialogAria")}
      onMouseDown={(event) => {
        if (event.target === event.currentTarget) onClose()
      }}
      className="fixed inset-0 z-[80] flex items-center justify-center bg-[var(--overlay)] p-4 backdrop-blur-[2px]"
    >
      <section className="relative flex max-h-[min(92dvh,860px)] w-full max-w-[660px] flex-col overflow-hidden rounded-[var(--radius-sheet)] border border-[var(--border-subtle)] bg-[var(--bg-surface)] shadow-[var(--shadow-panel)]">
        <header className="flex shrink-0 items-start justify-between gap-4 border-b border-[var(--border-subtle)] px-6 py-5">
          <div className="flex items-start gap-3">
            <span className="flex h-10 w-10 shrink-0 items-center justify-center rounded-full bg-[var(--accent-soft)] text-[var(--accent)]">
              <Bot aria-hidden="true" className="h-[18px] w-[18px]" strokeWidth={1.75} />
            </span>
            <div>
              <h2 className="text-[19px] leading-tight font-semibold tracking-[-0.02em] text-[var(--ink-primary)]">{t("ai.title")}</h2>
              <p className="mt-1 text-[var(--text-xs)] leading-relaxed text-[var(--ink-secondary)]">
                {t("ai.subtitle")}
              </p>
            </div>
          </div>
          <button
            type="button"
            aria-label={t("ai.closeAria")}
            onClick={onClose}
            className="rc-transition flex h-8 w-8 shrink-0 items-center justify-center rounded-full text-[var(--ink-muted)] hover:bg-[var(--bg-subtle)] hover:text-[var(--ink-primary)]"
          >
            <X aria-hidden="true" className="h-4 w-4" />
          </button>
        </header>

        <div className="rc-scroll min-h-0 flex-1 space-y-4 overflow-y-auto px-6 py-5">
          {loading && !data ? (
            <div className="flex items-center gap-2 py-8 text-[var(--text-sm)] text-[var(--ink-muted)]">
              <LoaderCircle aria-hidden="true" className="h-4 w-4 animate-spin" />
              {t("ai.loading")}
            </div>
          ) : null}

          {data ? (
            <>
              <div className="flex flex-wrap items-center gap-x-2 gap-y-1 rounded-[var(--radius-control)] border border-[var(--border-subtle)] bg-[var(--bg-subtle)] px-3.5 py-2.5 text-[11px] leading-relaxed text-[var(--ink-secondary)]">
                <span className="font-medium text-[var(--ink-primary)]">{t("ai.onboardingTitle")}</span>
                <span>{t("ai.onboardingSteps")}</span>
              </div>
              <div className="flex flex-wrap items-center justify-between gap-2 rounded-[var(--radius-control)] bg-[var(--bg-subtle)] px-3.5 py-3">
                <div>
                  <div className="text-[var(--text-sm)] font-medium text-[var(--ink-primary)]">{t("ai.preferredTitle")}</div>
                  <div className="mt-0.5 text-[11px] text-[var(--ink-muted)]">{t("ai.preferredHint")}</div>
                </div>
                <select
                  aria-label={t("ai.preferredAria")}
                  value={preferred}
                  onChange={(event) => setPreferred(event.target.value)}
                  className="h-8 rounded-full border border-[var(--border-subtle)] bg-[var(--bg-surface)] px-3 text-[var(--text-xs)] text-[var(--ink-primary)] outline-none"
                >
                  <option value="auto">{t("ai.preferredAuto")}</option>
                  <option value="claude">Claude Code</option>
                  <option value="codex">Codex CLI</option>
                  <option value="opencode">OpenCode</option>
                  <option value="agy">{t("ai.preferredAgy")}</option>
                  <option value="api">{t("ai.preferredApi")}</option>
                </select>
              </div>

              {data.providers.map((provider) => {
                const api = provider.kind === "api"
                const entry =
                  draft[provider.id] ??
                  { enabled: provider.enabled, binaryOverride: "", model: "", baseURL: "", protocol: "openai", catalogSource: "", headersText: "", apiKey: "" }
                const checked = api ? entry.enabled : provider.detected && entry.enabled
                return (
                  <section
                    key={provider.id}
                    className={cn(
                      "rounded-[var(--radius-control)] border bg-[var(--bg-surface)] p-4",
                      provider.detected || api ? "border-[var(--border-subtle)]" : "border-dashed border-[var(--border-strong)]",
                    )}
                  >
                    <div className="flex items-start justify-between gap-3">
                      <div className="flex min-w-0 items-start gap-3">
                        <span
                          className={cn(
                            "flex h-9 w-9 shrink-0 items-center justify-center rounded-full",
                            provider.detected || api
                              ? "bg-[var(--accent-soft)] text-[var(--accent)]"
                              : "bg-[var(--bg-subtle)] text-[var(--ink-muted)]",
                          )}
                        >
                          <ProviderIcon id={provider.id} api={api} />
                        </span>
                        <div className="min-w-0">
                          <div className="flex flex-wrap items-center gap-2">
                            <h3 className="text-[var(--text-md)] font-semibold text-[var(--ink-primary)]">{providerLabel(provider, t)}</h3>
                            {provider.detected ? (
                              <span className="inline-flex items-center gap-1 rounded-full bg-[var(--accent-soft)] px-2 py-0.5 text-[10.5px] font-medium text-[var(--accent)]">
                                <Check aria-hidden="true" className="h-3 w-3" />
                                {api
                                  ? t("ai.statusApiConfigured")
                                  : entry.enabled
                                    ? t("ai.statusImported")
                                    : t("ai.statusDiscovered")}
                              </span>
                            ) : (
                              <span className="rounded-full bg-[var(--bg-subtle)] px-2 py-0.5 text-[10.5px] text-[var(--ink-muted)]">
                                {api ? t("ai.statusApiUnconfigured") : t("ai.statusNotDetected")}
                              </span>
                            )}
                          </div>
                          <div className="mt-1 break-all font-mono text-[11px] leading-relaxed text-[var(--ink-muted)]">
                            {providerHint(provider, t)}
                            {provider.version ? ` · ${provider.version}` : ""}
                            {api && provider.hasApiKey ? t("ai.hasKeySuffix") : ""}
                          </div>
                        </div>
                      </div>
                      <label
                        className={cn(
                          "flex shrink-0 items-center gap-1.5 text-[var(--text-xs)]",
                          api || provider.detected ? "cursor-pointer text-[var(--ink-secondary)]" : "cursor-not-allowed text-[var(--ink-muted)]",
                        )}
                        title={
                          api
                            ? t("ai.enableTitleApi")
                            : provider.detected
                              ? t("ai.enableTitleDetected")
                              : t("ai.enableTitleUndetected")
                        }
                      >
                        <input
                          type="checkbox"
                          checked={checked}
                          disabled={!api && !provider.detected}
                          onChange={(event) => updateDraft(provider.id, { enabled: event.target.checked })}
                          className="accent-[var(--accent)]"
                        />
                        {api || !provider.detected || entry.enabled ? t("ai.enable") : t("ai.importEnable")}
                      </label>
                    </div>

                    {api ? (
                      <div className="mt-3 space-y-2">
                        <div className="block">
                          <span className="mb-1 block text-[10.5px] text-[var(--ink-muted)]">{t("ai.vendorLabel")}</span>
                          <button
                            type="button"
                            aria-label={t("ai.vendorLabel")}
                            aria-expanded={vendorPickerOpen}
                            onClick={() => setVendorPickerOpen((value) => !value)}
                            className="flex h-8 w-full items-center justify-between gap-2 rounded-[var(--radius-control)] border border-[var(--border-subtle)] bg-[var(--bg-surface)] px-2.5 text-left text-[11px] text-[var(--ink-primary)] outline-none focus:border-[var(--accent)]"
                          >
                            <span className={cn("truncate", !apiCatalogSource && "text-[var(--ink-muted)]")}>
                              {selectedVendor ? selectedVendor.name : apiCatalogSource ? apiCatalogSource : t("ai.vendorCustom")}
                            </span>
                            <span className="flex shrink-0 items-center gap-1.5 text-[10px] text-[var(--ink-muted)]">
                              {selectedVendor ? t("ai.vendorModelCount", { count: selectedVendor.total }) : null}
                              <ChevronDown aria-hidden="true" className={cn("h-3.5 w-3.5 transition-transform", vendorPickerOpen && "rotate-180")} />
                            </span>
                          </button>
                          {vendorPickerOpen ? (
                            <div className="mt-1.5 space-y-1.5 rounded-[var(--radius-control)] border border-[var(--border-subtle)] bg-[var(--bg-surface)] p-2 shadow-[var(--shadow-card)]">
                              <input
                                type="text"
                                value={vendorSearch}
                                onChange={(event) => setVendorSearch(event.target.value)}
                                aria-label={t("ai.vendorSearchAria")}
                                placeholder={t("ai.vendorSearchPlaceholder")}
                                spellCheck={false}
                                className="h-7 w-full rounded-[var(--radius-control)] border border-[var(--border-subtle)] bg-[var(--bg-inset)] px-2 text-[11px] text-[var(--ink-primary)] outline-none placeholder:text-[var(--ink-muted)] focus:border-[var(--accent)]"
                              />
                              <div className="rc-scroll max-h-44 space-y-0.5 overflow-y-auto">
                                {!vendorSearch.trim() ? (
                                  <button
                                    type="button"
                                    onClick={() => selectVendor(provider.id, null)}
                                    className={cn(
                                      "flex w-full items-center justify-between gap-2 rounded-[var(--radius-control)] px-2 py-1.5 text-left text-[11px] hover:bg-[var(--bg-subtle)]",
                                      !apiCatalogSource ? "text-[var(--accent)]" : "text-[var(--ink-secondary)]",
                                    )}
                                  >
                                    <span>{t("ai.vendorCustom")}</span>
                                  </button>
                                ) : null}
                                {filteredVendors.map((vendor) => (
                                  <button
                                    key={vendor.id}
                                    type="button"
                                    onClick={() => selectVendor(provider.id, vendor)}
                                    className={cn(
                                      "flex w-full items-center justify-between gap-2 rounded-[var(--radius-control)] px-2 py-1.5 text-left text-[11px] hover:bg-[var(--bg-subtle)]",
                                      apiCatalogSource === vendor.id ? "text-[var(--accent)]" : "text-[var(--ink-primary)]",
                                    )}
                                  >
                                    <span className="truncate">
                                      {vendor.name}
                                      <span className="ml-1.5 font-mono text-[10px] text-[var(--ink-muted)]">{vendor.id}</span>
                                    </span>
                                    <span className="shrink-0 text-[10px] text-[var(--ink-muted)]">{t("ai.vendorModelCount", { count: vendor.total })}</span>
                                  </button>
                                ))}
                                {filteredVendors.length === 0 && catalogProvidersState === "ready" ? (
                                  <p className="px-2 py-1.5 text-[11px] text-[var(--ink-muted)]">{t("ai.vendorEmpty")}</p>
                                ) : null}
                                {catalogProvidersState === "loading" ? (
                                  <p className="px-2 py-1.5 text-[11px] text-[var(--ink-muted)]">{t("ai.vendorLoading")}</p>
                                ) : null}
                                {catalogProvidersState === "error" ? (
                                  <p className="px-2 py-1.5 text-[11px] text-[var(--ink-muted)]">{t("ai.catalogUnavailable")}</p>
                                ) : null}
                              </div>
                            </div>
                          ) : null}
                          {selectedVendor?.env?.length ? (
                            <p className="mt-1 block text-[10px] text-[var(--ink-muted)]">
                              {t("ai.vendorEnvHint", { env: selectedVendor.env[0] })}
                            </p>
                          ) : null}
                        </div>
                        <div className="grid gap-2 sm:grid-cols-2">
                          <label className="block">
                            <span className="mb-1 block text-[10.5px] text-[var(--ink-muted)]">{t("ai.protocolLabel")}</span>
                            <select
                              aria-label={t("ai.protocolLabel")}
                              value={entry.protocol || "openai"}
                              onChange={(event) => {
                                const protocol = event.target.value
                                const currentBase = entry.baseURL.trim()
                                const nextBase =
                                  !currentBase || currentBase === defaultBaseURL(entry.protocol || "openai")
                                    ? defaultBaseURL(protocol)
                                    : currentBase
                                updateDraft(provider.id, { protocol, baseURL: nextBase })
                              }}
                              className="h-8 w-full rounded-[var(--radius-control)] border border-[var(--border-subtle)] bg-[var(--bg-surface)] px-2.5 text-[11px] text-[var(--ink-primary)] outline-none focus:border-[var(--accent)]"
                            >
                              <option value="openai">{t("ai.protocolOpenAI")}</option>
                              <option value="anthropic">{t("ai.protocolAnthropic")}</option>
                              <option value="gemini">{t("ai.protocolGemini")}</option>
                            </select>
                          </label>
                          <label className="block">
                            <span className="mb-1 block text-[10.5px] text-[var(--ink-muted)]">Base URL</span>
                            <input
                              type="text"
                              value={entry.baseURL}
                              onChange={(event) => updateDraft(provider.id, { baseURL: event.target.value })}
                              placeholder={defaultBaseURL(entry.protocol || "openai")}
                              spellCheck={false}
                              className="h-8 w-full rounded-[var(--radius-control)] border border-[var(--border-subtle)] bg-[var(--bg-surface)] px-2.5 font-mono text-[11px] text-[var(--ink-primary)] outline-none placeholder:text-[var(--ink-muted)] focus:border-[var(--accent)]"
                            />
                          </label>
                        </div>
                        <div className="grid gap-2 sm:grid-cols-2">
                          <label className="block">
                            <span className="mb-1 block text-[10.5px] text-[var(--ink-muted)]">{t("ai.modelLabel")}</span>
                            <input
                              type="text"
                              value={entry.model}
                              onChange={(event) => updateDraft(provider.id, { model: event.target.value })}
                              list={`catalog-models-${provider.id}`}
                              placeholder={modelPlaceholder(entry.protocol || "openai")}
                              spellCheck={false}
                              className="h-8 w-full rounded-[var(--radius-control)] border border-[var(--border-subtle)] bg-[var(--bg-surface)] px-2.5 font-mono text-[11px] text-[var(--ink-primary)] outline-none placeholder:text-[var(--ink-muted)] focus:border-[var(--accent)]"
                            />
                            <datalist id={`catalog-models-${provider.id}`}>
                              {catalogModels.map((model) => (
                                <option key={model.id} value={model.id}>
                                  {model.name}
                                  {model.context ? ` · ${Math.round(model.context / 1000)}k` : ""}
                                </option>
                              ))}
                            </datalist>
                            <span className="mt-1 block text-[10px] text-[var(--ink-muted)]">
                              {catalogState === "loading"
                                ? t("ai.catalogLoading")
                                : catalogState === "error"
                                  ? t("ai.catalogUnavailable")
                                  : catalogState === "ready"
                                    ? t("ai.catalogReady", { count: catalogModels.length })
                                    : t("ai.catalogChooseVendor")}
                            </span>
                          </label>
                          <label className="block">
                            <span className="mb-1 block text-[10.5px] text-[var(--ink-muted)]">{t("ai.apiKeyLabel")}</span>
                            <input
                              type="password"
                              value={entry.apiKey}
                              onChange={(event) => updateDraft(provider.id, { apiKey: event.target.value })}
                              placeholder={provider.hasApiKey ? t("ai.apiKeyPlaceholderSaved") : t("ai.apiKeyPlaceholderNew")}
                              autoComplete="off"
                              spellCheck={false}
                              className="h-8 w-full rounded-[var(--radius-control)] border border-[var(--border-subtle)] bg-[var(--bg-surface)] px-2.5 font-mono text-[11px] text-[var(--ink-primary)] outline-none placeholder:text-[var(--ink-muted)] focus:border-[var(--accent)]"
                            />
                          </label>
                        </div>
                        <label className="block">
                            <span className="mb-1 block text-[10.5px] text-[var(--ink-muted)]">{t("ai.headersLabel")}</span>
                            <textarea
                              value={entry.headersText}
                              onChange={(event) => updateDraft(provider.id, { headersText: event.target.value })}
                              placeholder={t("ai.headersPlaceholder")}
                              rows={2}
                              spellCheck={false}
                              className="min-h-[52px] w-full resize-y rounded-[var(--radius-control)] border border-[var(--border-subtle)] bg-[var(--bg-surface)] px-2.5 py-1.5 font-mono text-[11px] leading-[1.5] text-[var(--ink-primary)] outline-none placeholder:text-[var(--ink-muted)] focus:border-[var(--accent)]"
                            />
                          </label>
                        <p className="text-[10.5px] leading-relaxed text-[var(--ink-muted)]">
                          {t("ai.apiNote")}
                        </p>
                      </div>
                    ) : (
                      <div className="mt-3 grid gap-2 sm:grid-cols-2">
                        <label className="block">
                          <span className="mb-1 block text-[10.5px] text-[var(--ink-muted)]">{t("ai.binaryLabel")}</span>
                          <input
                            type="text"
                            value={entry.binaryOverride}
                            onChange={(event) => updateDraft(provider.id, { binaryOverride: event.target.value })}
                            placeholder={provider.binary || provider.id}
                            spellCheck={false}
                            className="h-8 w-full rounded-[var(--radius-control)] border border-[var(--border-subtle)] bg-[var(--bg-surface)] px-2.5 font-mono text-[11px] text-[var(--ink-primary)] outline-none placeholder:text-[var(--ink-muted)] focus:border-[var(--accent)]"
                          />
                        </label>
                        <label className="block">
                          <span className="mb-1 block text-[10.5px] text-[var(--ink-muted)]">{t("ai.modelLabelCli")}</span>
                          <input
                            type="text"
                            value={entry.model}
                            onChange={(event) => updateDraft(provider.id, { model: event.target.value })}
                            placeholder={
                              provider.id === "claude"
                                ? t("ai.modelPlaceholderClaude")
                                : provider.id === "opencode"
                                  ? t("ai.modelPlaceholderOpencode")
                                  : provider.id === "agy"
                                    ? t("ai.modelPlaceholderAgy")
                                    : t("ai.modelPlaceholderCodex")
                            }
                            spellCheck={false}
                            className="h-8 w-full rounded-[var(--radius-control)] border border-[var(--border-subtle)] bg-[var(--bg-surface)] px-2.5 font-mono text-[11px] text-[var(--ink-primary)] outline-none placeholder:text-[var(--ink-muted)] focus:border-[var(--accent)]"
                          />
                        </label>
                        {provider.id === "opencode" ? (
                          <p className="text-[10.5px] leading-relaxed text-[var(--ink-muted)] sm:col-span-2">
                            {t("ai.opencodeNoteBefore")} <code className="rc-mono">opencode.json / opencode.jsonc</code> {t("ai.opencodeNoteMiddle")} <code className="rc-mono">opencode run --model …</code>{t("ai.opencodeNoteAfter")}
                          </p>
                        ) : null}
                        {provider.id === "agy" ? (
                          <p className="text-[10.5px] leading-relaxed text-[var(--ink-muted)] sm:col-span-2">
                            {t("ai.agyNote")}
                          </p>
                        ) : null}
                      </div>
                    )}
                  </section>
                )
              })}

              <p className="text-[11px] leading-relaxed text-[var(--ink-muted)]">
                {t("ai.footerNote")}
              </p>
            </>
          ) : null}

          {errorMessage ? (
            <p role="alert" className="rounded-[var(--radius-control)] bg-[var(--accent-soft)] px-3 py-2 text-[var(--text-xs)] text-[var(--status-danger)]">
              {errorMessage}
            </p>
          ) : null}
        </div>

        <footer className="flex shrink-0 items-center justify-between gap-3 border-t border-[var(--border-subtle)] px-6 py-4">
          <Button
            size="sm"
            variant="ghost"
            leadingIcon={<RefreshCw aria-hidden="true" className="h-3.5 w-3.5" />}
            disabled={loading || saving}
            onClick={() => setReloadKey((value) => value + 1)}
          >
            {t("ai.detectAgain")}
          </Button>
          <div className="flex items-center gap-2">
            <Button size="sm" variant="ghost" onClick={onClose}>
              {t("common.close")}
            </Button>
            <Button
              size="sm"
              variant="primary"
              loading={saving}
              disabled={!data || loading}
              onClick={() => void handleSave()}
              className="rounded-full px-4"
            >
              {t("ai.save")}
            </Button>
          </div>
        </footer>
      </section>
    </div>
  )
}
