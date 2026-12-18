import { useEffect, useState } from "react"
import { Bot, Check, LoaderCircle, RefreshCw, Terminal, X } from "lucide-react"
import { Button, cn, useToast } from "@redcat/ui"
import { fetchAIProviders, saveAIProviders } from "../lib/api"
import type { AIProvider, AIProvidersResponse } from "../lib/types"

interface AISettingsDialogProps {
  onClose: () => void
}

interface DraftProvider {
  enabled: boolean
  binaryOverride: string
  model: string
}

function draftFrom(response: AIProvidersResponse): Record<string, DraftProvider> {
  const draft: Record<string, DraftProvider> = {}
  for (const provider of response.providers) {
    draft[provider.id] = {
      enabled: provider.enabled,
      binaryOverride: provider.binaryOverride ?? "",
      model: provider.model ?? "",
    }
  }
  return draft
}

function providerHint(provider: AIProvider): string {
  if (provider.detected) {
    return provider.binary ?? ""
  }
  return provider.id === "claude"
    ? "未在 PATH / ~/.local/bin 找到 claude；安装并执行 claude auth login。"
    : "未在 PATH / ~/.local/bin 找到 codex；安装并执行 codex login。"
}

export function AISettingsDialog({ onClose }: AISettingsDialogProps) {
  const { toast } = useToast()
  const [data, setData] = useState<AIProvidersResponse | null>(null)
  const [draft, setDraft] = useState<Record<string, DraftProvider>>({})
  const [preferred, setPreferred] = useState("auto")
  const [loading, setLoading] = useState(true)
  const [saving, setSaving] = useState(false)
  const [error, setError] = useState<string | null>(null)
  const [reloadKey, setReloadKey] = useState(0)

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
        if (!cancelled) setError(err instanceof Error ? err.message : "读取本机 AI 工具失败")
      })
      .finally(() => {
        if (!cancelled) setLoading(false)
      })
    return () => {
      cancelled = true
    }
  }, [reloadKey])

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

  async function handleSave() {
    if (!data) return
    setSaving(true)
    setError(null)
    try {
      const response = await saveAIProviders(
        preferred,
        data.providers.map((provider) => {
          const entry = draft[provider.id] ?? { enabled: provider.enabled, binaryOverride: "", model: "" }
          return {
            id: provider.id,
            // Keep absent CLIs ready to auto-enable if installed later.
            enabled: provider.detected ? entry.enabled : provider.enabled || entry.enabled,
            binary: entry.binaryOverride.trim(),
            model: entry.model.trim(),
          }
        }),
      )
      setData(response)
      setDraft(draftFrom(response))
      setPreferred(response.preferred || "auto")
      toast("AI 工具配置已保存", { tone: "success" })
    } catch (err) {
      setError(err instanceof Error ? err.message : "保存 AI 工具配置失败")
    } finally {
      setSaving(false)
    }
  }

  return (
    <div
      role="dialog"
      aria-modal="true"
      aria-label="AI 分析工具设置"
      onMouseDown={(event) => {
        if (event.target === event.currentTarget) onClose()
      }}
      className="fixed inset-0 z-[80] flex items-center justify-center bg-[var(--overlay)] p-4 backdrop-blur-[2px]"
    >
      <section className="relative flex max-h-[min(90vh,780px)] w-full max-w-[620px] flex-col overflow-hidden rounded-[var(--radius-sheet)] border border-[var(--border-subtle)] bg-[var(--bg-surface)] shadow-[var(--shadow-panel)]">
        <header className="flex shrink-0 items-start justify-between gap-4 border-b border-[var(--border-subtle)] px-6 py-5">
          <div className="flex items-start gap-3">
            <span className="flex h-10 w-10 shrink-0 items-center justify-center rounded-full bg-[var(--accent-soft)] text-[var(--accent)]">
              <Bot aria-hidden="true" className="h-[18px] w-[18px]" strokeWidth={1.75} />
            </span>
            <div>
              <h2 className="text-[19px] leading-tight font-semibold tracking-[-0.02em] text-[var(--ink-primary)]">AI 分析工具</h2>
              <p className="mt-1 text-[var(--text-xs)] leading-relaxed text-[var(--ink-secondary)]">
                自动发现并导入本机的 Claude Code 与 Codex CLI，用你已经登录的账户生成详情页的 README 速读。
              </p>
            </div>
          </div>
          <button
            type="button"
            aria-label="关闭 AI 工具设置"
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
              正在检测本机 CLI…
            </div>
          ) : null}

          {data ? (
            <>
              <div className="flex flex-wrap items-center justify-between gap-2 rounded-[var(--radius-control)] bg-[var(--bg-subtle)] px-3.5 py-3">
                <div>
                  <div className="text-[var(--text-sm)] font-medium text-[var(--ink-primary)]">首选分析工具</div>
                  <div className="mt-0.5 text-[11px] text-[var(--ink-muted)]">首选不可用或失败时，会自动尝试另一个已启用的 CLI。</div>
                </div>
                <select
                  aria-label="首选 AI 工具"
                  value={preferred}
                  onChange={(event) => setPreferred(event.target.value)}
                  className="h-8 rounded-full border border-[var(--border-subtle)] bg-[var(--bg-surface)] px-3 text-[var(--text-xs)] text-[var(--ink-primary)] outline-none"
                >
                  <option value="auto">自动（先 Claude Code）</option>
                  <option value="claude">Claude Code</option>
                  <option value="codex">Codex CLI</option>
                </select>
              </div>

              {data.providers.map((provider) => {
                const entry = draft[provider.id] ?? { enabled: provider.enabled, binaryOverride: "", model: "" }
                const checked = provider.detected && entry.enabled
                return (
                  <section
                    key={provider.id}
                    className={cn(
                      "rounded-[var(--radius-control)] border bg-[var(--bg-surface)] p-4",
                      provider.detected ? "border-[var(--border-subtle)]" : "border-dashed border-[var(--border-strong)]",
                    )}
                  >
                    <div className="flex items-start justify-between gap-3">
                      <div className="flex min-w-0 items-start gap-3">
                        <span
                          className={cn(
                            "flex h-9 w-9 shrink-0 items-center justify-center rounded-full",
                            provider.detected
                              ? "bg-[var(--accent-soft)] text-[var(--accent)]"
                              : "bg-[var(--bg-subtle)] text-[var(--ink-muted)]",
                          )}
                        >
                          {provider.id === "claude" ? (
                            <Bot aria-hidden="true" className="h-4 w-4" strokeWidth={1.75} />
                          ) : (
                            <Terminal aria-hidden="true" className="h-4 w-4" strokeWidth={1.75} />
                          )}
                        </span>
                        <div className="min-w-0">
                          <div className="flex flex-wrap items-center gap-2">
                            <h3 className="text-[var(--text-md)] font-semibold text-[var(--ink-primary)]">{provider.label}</h3>
                            {provider.detected ? (
                              <span className="inline-flex items-center gap-1 rounded-full bg-[var(--accent-soft)] px-2 py-0.5 text-[10.5px] font-medium text-[var(--accent)]">
                                <Check aria-hidden="true" className="h-3 w-3" />
                                {provider.source === "custom" ? "自定义路径已导入" : "已自动发现并导入"}
                              </span>
                            ) : (
                              <span className="rounded-full bg-[var(--bg-subtle)] px-2 py-0.5 text-[10.5px] text-[var(--ink-muted)]">
                                未检测到
                              </span>
                            )}
                          </div>
                          <div className="mt-1 break-all font-mono text-[11px] leading-relaxed text-[var(--ink-muted)]">
                            {providerHint(provider)}
                            {provider.version ? ` · ${provider.version}` : ""}
                          </div>
                        </div>
                      </div>
                      <label
                        className={cn(
                          "flex shrink-0 items-center gap-1.5 text-[var(--text-xs)]",
                          provider.detected ? "cursor-pointer text-[var(--ink-secondary)]" : "cursor-not-allowed text-[var(--ink-muted)]",
                        )}
                        title={provider.detected ? "取消勾选后不参与分析" : "检测到 CLI 后会自动启用"}
                      >
                        <input
                          type="checkbox"
                          checked={checked}
                          disabled={!provider.detected}
                          onChange={(event) => updateDraft(provider.id, { enabled: event.target.checked })}
                          className="accent-[var(--accent)]"
                        />
                        启用
                      </label>
                    </div>

                    <div className="mt-3 grid gap-2 sm:grid-cols-2">
                      <label className="block">
                        <span className="mb-1 block text-[10.5px] text-[var(--ink-muted)]">自定义可执行文件路径（留空自动发现）</span>
                        <input
                          type="text"
                          value={entry.binaryOverride}
                          onChange={(event) => updateDraft(provider.id, { binaryOverride: event.target.value })}
                          placeholder={provider.binary || (provider.id === "claude" ? "claude" : "codex")}
                          spellCheck={false}
                          className="h-8 w-full rounded-[var(--radius-control)] border border-[var(--border-subtle)] bg-[var(--bg-surface)] px-2.5 font-mono text-[11px] text-[var(--ink-primary)] outline-none placeholder:text-[var(--ink-muted)] focus:border-[var(--accent)]"
                        />
                      </label>
                      <label className="block">
                        <span className="mb-1 block text-[10.5px] text-[var(--ink-muted)]">模型（留空使用 CLI 默认）</span>
                        <input
                          type="text"
                          value={entry.model}
                          onChange={(event) => updateDraft(provider.id, { model: event.target.value })}
                          placeholder={provider.id === "claude" ? "例如 claude-sonnet-4-6" : "例如 gpt-5-codex"}
                          spellCheck={false}
                          className="h-8 w-full rounded-[var(--radius-control)] border border-[var(--border-subtle)] bg-[var(--bg-surface)] px-2.5 font-mono text-[11px] text-[var(--ink-primary)] outline-none placeholder:text-[var(--ink-muted)] focus:border-[var(--accent)]"
                        />
                      </label>
                    </div>
                  </section>
                )
              })}

              <p className="text-[11px] leading-relaxed text-[var(--ink-muted)]">
                两个 CLI 各自使用本机已有登录（Claude Code / Codex），redcat 只读取它们的文本输出，不读取或保存它们的 token。
                可先用 <code className="rc-mono">claude auth status</code> 或 <code className="rc-mono">codex login status</code> 检查登录。
              </p>
            </>
          ) : null}

          {error ? (
            <p role="alert" className="rounded-[var(--radius-control)] bg-[var(--accent-soft)] px-3 py-2 text-[var(--text-xs)] text-[var(--status-danger)]">
              {error}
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
            重新检测
          </Button>
          <div className="flex items-center gap-2">
            <Button size="sm" variant="ghost" onClick={onClose}>
              关闭
            </Button>
            <Button
              size="sm"
              variant="primary"
              loading={saving}
              disabled={!data || loading}
              onClick={() => void handleSave()}
              className="rounded-full px-4"
            >
              保存配置
            </Button>
          </div>
        </footer>
      </section>
    </div>
  )
}
