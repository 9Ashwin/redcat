import { useEffect, useState } from "react"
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

interface ConnectGitHubDialogProps {
  onClose: () => void
  onAuthenticated: () => void
  onUseExisting: () => void
}

function errorText(error: unknown): string {
  if (error instanceof Error) return error.message
  return "请求失败，请稍后重试。"
}

/**
 * GitHub OAuth Device Flow sign-in. It needs only a public OAuth App Client
 * ID on the host; the access token never reaches the browser. The local gh
 * CLI / GITHUB_TOKEN path stays available when no client ID is configured.
 */
export function ConnectGitHubDialog({ onClose, onAuthenticated, onUseExisting }: ConnectGitHubDialogProps) {
  const { toast } = useToast()
  const [options, setOptions] = useState<AuthOptions | null>(null)
  const [optionsError, setOptionsError] = useState<string | null>(null)
  const [includePrivate, setIncludePrivate] = useState(false)
  const [flow, setFlow] = useState<DeviceFlow | null>(null)
  const [starting, setStarting] = useState(false)
  const [error, setError] = useState<string | null>(null)
  const [checking, setChecking] = useState(0)

  useEffect(() => {
    let cancelled = false
    fetchAuthOptions()
      .then((value) => {
        if (!cancelled) setOptions(value)
      })
      .catch((err: unknown) => {
        if (!cancelled) setOptionsError(errorText(err))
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

    async function poll() {
      if (cancelled) return
      if (Date.now() >= deadline) {
        setError("验证码已过期，请重新获取。")
        setFlow(null)
        return
      }
      try {
        const result = await pollDeviceFlow(deviceCode)
        if (cancelled) return
        if (result.status === "authenticated") {
          setFlow(null)
          if (result.warning) toast(result.warning, { tone: "info" })
          toast(result.login ? `已连接 GitHub @${result.login}` : "已连接 GitHub", { tone: "success" })
          onAuthenticated()
          return
        }
        if (result.status === "error") {
          setError(result.error ?? "GitHub 授权失败，请重试。")
          setFlow(null)
          return
        }
        if (result.status === "slow_down") {
          interval = Math.max(result.interval ?? interval + 5, 5)
        }
        timer = window.setTimeout(() => void poll(), interval * 1000)
      } catch (err) {
        if (cancelled) return
        setError(errorText(err))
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
      setError(errorText(err))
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
      toast("已复制验证码", { tone: "success" })
    } catch {
      toast("复制失败，请手动选择验证码", { tone: "danger" })
    }
  }

  const unconfigured = options !== null && !options.deviceFlow

  return (
    <div
      role="dialog"
      aria-modal="true"
      aria-label="连接 GitHub"
      onMouseDown={(event) => {
        if (event.target === event.currentTarget) onClose()
      }}
      className="fixed inset-0 z-[70] flex items-center justify-center bg-[var(--overlay)] p-4 backdrop-blur-[2px]"
    >
      <section className="relative w-full max-w-[480px] rounded-[var(--radius-sheet)] border border-[var(--border-subtle)] bg-[var(--bg-surface)] p-6 shadow-[var(--shadow-panel)]">
        <button
          type="button"
          aria-label="关闭登录"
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
            <h2 className="text-[19px] leading-tight font-semibold tracking-[-0.02em] text-[var(--ink-primary)]">连接 GitHub</h2>
            <p className="mt-0.5 text-[var(--text-xs)] text-[var(--ink-muted)]">登录后提高 API 额度，并解锁通知、PR、Issue 与仓库。</p>
          </div>
        </div>

        <div className="mt-5 space-y-4 text-[var(--text-sm)] leading-relaxed text-[var(--ink-secondary)]">
          {optionsError ? (
            <div className="rounded-[var(--radius-control)] border border-[var(--border-subtle)] bg-[var(--bg-subtle)] p-3.5">
              <p className="text-[var(--status-danger)]">{optionsError}</p>
              <div className="mt-3 flex flex-wrap gap-2">
                <Button size="sm" variant="secondary" onClick={() => { setOptionsError(null); setChecking((v) => v + 1) }}>
                  重新检查
                </Button>
                <Button size="sm" variant="ghost" onClick={onUseExisting}>
                  使用本机已有认证
                </Button>
              </div>
            </div>
          ) : null}

          {!options && !optionsError ? (
            <div className="flex items-center gap-2 py-4 text-[var(--ink-muted)]">
              <LoaderCircle aria-hidden="true" className="h-4 w-4 animate-spin" />
              正在检查可用的登录方式…
            </div>
          ) : null}

          {unconfigured ? (
            <>
              <div className="rounded-[var(--radius-control)] border border-[var(--border-subtle)] bg-[var(--bg-subtle)] p-4">
                <p className="font-medium text-[var(--ink-primary)]">Device Flow 还需要一个 OAuth App Client ID</p>
                <p className="mt-1.5 text-[var(--text-xs)] leading-relaxed text-[var(--ink-secondary)]">
                  Client ID 是公开标识，不需要 client secret。维护者在 GitHub 的 Developer settings 创建 OAuth App 并勾选
                  Device Flow，然后把它设为 <code className="rc-mono">REDCAT_GITHUB_CLIENT_ID</code>；发布版应随应用一起提供。
                </p>
                <p className="mt-2 text-[var(--text-xs)] leading-relaxed text-[var(--ink-muted)]">
                  没有配置时，仍可先用本机已有的 <code className="rc-mono">gh auth login</code> 结果，或{" "}
                  <code className="rc-mono">GITHUB_TOKEN</code> 环境变量。
                </p>
              </div>
              <div className="flex flex-wrap gap-2">
                <Button variant="secondary" onClick={onUseExisting}>
                  使用本机已有认证
                </Button>
                <Button
                  variant="ghost"
                  onClick={() => {
                    setOptions(null)
                    setChecking((value) => value + 1)
                  }}
                >
                  重新检查
                </Button>
              </div>
            </>
          ) : null}

          {options?.deviceFlow ? (
            flow ? (
              <div className="space-y-4">
                <div className="rounded-[var(--radius-control)] border border-[var(--border-subtle)] bg-[var(--bg-subtle)] p-4 text-center">
                  <div className="text-[var(--text-xs)] text-[var(--ink-muted)]">在 GitHub 输入下面的验证码</div>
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
                      在 GitHub 打开
                    </Button>
                    <Button
                      size="sm"
                      variant="ghost"
                      leadingIcon={<Copy aria-hidden="true" className="h-3.5 w-3.5" />}
                      onClick={() => void copyCode()}
                    >
                      复制验证码
                    </Button>
                  </div>
                </div>
                <div className="flex items-center gap-2 text-[var(--text-xs)] text-[var(--ink-muted)]">
                  <LoaderCircle aria-hidden="true" className="h-3.5 w-3.5 animate-spin" />
                  等待你在 GitHub 完成授权…这个窗口会自动继续
                </div>
                <button
                  type="button"
                  onClick={() => {
                    setFlow(null)
                    setError(null)
                  }}
                  className="text-[var(--text-xs)] text-[var(--ink-muted)] underline-offset-2 hover:text-[var(--ink-primary)] hover:underline"
                >
                  重新获取验证码
                </button>
              </div>
            ) : (
              <div className="space-y-4">
                <p>
                  用 GitHub 的一次性验证码登录。redcat 只把 access token 保存在本机系统钥匙串里，不会把它交给页面或日志。
                </p>
                <label className="flex items-start gap-2.5 rounded-[var(--radius-control)] border border-[var(--border-subtle)] p-3 text-[var(--text-xs)] leading-relaxed">
                  <input
                    type="checkbox"
                    checked={includePrivate}
                    onChange={(event) => setIncludePrivate(event.target.checked)}
                    className="mt-0.5 accent-[var(--accent)]"
                  />
                  <span>
                    同时读取私有仓库、私有通知与组织内容（额外请求 <code className="rc-mono">repo</code> 权限）。
                    <span className="block text-[var(--ink-muted)]">不勾选时只请求公开数据所需的权限。</span>
                  </span>
                </label>
                <div className="flex flex-wrap items-center gap-2">
                  <Button
                    variant="primary"
                    loading={starting}
                    leadingIcon={<KeyRound aria-hidden="true" className="h-4 w-4" />}
                    onClick={() => void begin()}
                  >
                    获取 GitHub 验证码
                  </Button>
                  <Button variant="ghost" onClick={onUseExisting}>
                    使用本机已有认证
                  </Button>
                </div>
              </div>
            )
          ) : null}

          {error ? (
            <p role="alert" className="rounded-[var(--radius-control)] bg-[var(--accent-soft)] px-3 py-2 text-[var(--text-xs)] leading-relaxed text-[var(--status-danger)]">
              {error}
            </p>
          ) : null}

          {options?.deviceFlow && !flow ? (
            <p className="flex items-center gap-1.5 text-[11px] text-[var(--ink-muted)]">
              <Check aria-hidden="true" className="h-3 w-3" />
              未配置 Client ID 时仍可用本机 gh CLI 或 GITHUB_TOKEN 作为兜底
            </p>
          ) : null}
        </div>
      </section>
    </div>
  )
}
