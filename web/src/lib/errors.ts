import { ApiRequestError } from "./api"
import type { MessageKey, TFunction } from "../i18n"

const ERROR_CODE_KEYS: Record<string, MessageKey> = {
  network: "errors.network",
  invalid_host: "errors.codes.invalidHost",
  unauthorized: "errors.codes.unauthorized",
  state_read_failed: "errors.codes.stateReadFailed",
  invalid_state: "errors.codes.invalidState",
  state_write_failed: "errors.codes.stateWriteFailed",
  github_unavailable: "errors.codes.githubUnavailable",
  invalid_mode: "errors.codes.invalidMode",
  invalid_window: "errors.codes.invalidWindow",
  invalid_channel: "errors.codes.invalidChannel",
  invalid_page: "errors.codes.invalidPage",
  invalid_limit: "errors.codes.invalidLimit",
  missing_url: "errors.codes.missingUrl",
  media_host_not_allowed: "errors.codes.mediaHostNotAllowed",
  media_unavailable: "errors.codes.mediaUnavailable",
  media_upstream: "errors.codes.mediaUpstream",
  github_auth_unavailable: "errors.codes.githubAuthUnavailable",
  github_analysis_unavailable: "errors.codes.githubAnalysisUnavailable",
  invalid_id: "errors.codes.invalidId",
  invalid_filter: "errors.codes.invalidFilter",
  invalid_body: "errors.codes.invalidBody",
  invalid_request: "errors.codes.invalidRequest",
  device_flow_unconfigured: "errors.codes.deviceFlowUnconfigured",
  browser_flow_unconfigured: "errors.codes.browserFlowUnconfigured",
  browser_flow_expired: "errors.codes.browserFlowExpired",
  invalid_client_secret: "errors.codes.invalidClientSecret",
  github_secret_save_failed: "errors.codes.githubSecretSaveFailed",
  browser_auth_unavailable: "errors.codes.browserAuthUnavailable",
  invalid_device_code: "errors.codes.invalidDeviceCode",
  missing_repo: "errors.codes.missingRepo",
  ai_unavailable: "errors.codes.aiUnavailable",
  invalid_translate_request: "errors.codes.invalidTranslateRequest",
  translation_invalid_provider: "errors.codes.translationInvalidProvider",
  translation_invalid_language: "errors.codes.translationInvalidLanguage",
  translation_text_too_long: "errors.codes.translationTextTooLong",
  translation_failed: "errors.codes.translationFailed",
  translation_timeout: "errors.codes.translationTimeout",
  translation_unavailable: "errors.codes.translationUnavailable",
  catalog_unavailable: "errors.codes.catalogUnavailable",
  invalid_ai_config: "errors.codes.invalidAiConfig",
  digest_unavailable: "errors.codes.digestUnavailable",
  invalid_digest_date: "errors.codes.invalidDigestDate",
  invalid_digest_request: "errors.codes.invalidDigestRequest",
  digest_failed: "errors.codes.digestFailed",
  digest_archive_failed: "errors.codes.digestArchiveFailed",
  github_auth_required: "errors.codes.githubAuthRequired",
  rate_limited: "errors.codes.rateLimited",
  github_bad_query: "errors.codes.githubBadQuery",
  github_upstream: "errors.codes.githubUpstream",
  timeout: "errors.codes.timeout",
  method_not_allowed: "errors.codes.methodNotAllowed",
  not_found: "errors.codes.notFound",
}

// Host-emitted text that still needs to be understood in English mode. The
// host currently returns these messages verbatim; we map the known ones to
// catalog keys and fall back to the raw text for anything unrecognized.
const SERVER_MESSAGE_KEYS: Record<string, MessageKey> = {
  "登录 GitHub 后可以查看关注动态：设置 GITHUB_TOKEN，或先运行 gh auth login。": "host.discoverAuthRequired",
  "无法读取当前 GitHub 账户。": "host.profileUnavailable",
  "你关注的人在这段时间里还没有新的 Star、Release 或新建仓库。": "host.followingEmpty",
  "关注动态里暂时没有可读取的仓库。": "host.followingNoRepos",
  "尚未登录 GitHub：设置 GITHUB_TOKEN，或先运行 gh auth login。": "host.authRequired",
  "验证码已过期，请重新获取。": "host.deviceExpired",
  "你取消了 GitHub 授权。": "host.deviceCancelled",
  "系统钥匙串不可用，登录仅在本次会话有效。": "host.keychainUnavailable",
  "这个 OAuth App 还没有启用 Device Flow。": "host.deviceFlowDisabled",
  "OAuth App Client ID 无效。": "host.invalidClientId",
  "GitHub 设备授权请求无效，请重新获取验证码。": "host.invalidDeviceRequest",
  "GitHub 登录失败。": "host.loginFailed",
  "授权码无效或已过期，请重试。": "host.browserCodeExpired",
  "授权超时，请重新开始。": "host.browserTimedOut",
  "OAuth App Client ID 或 Client Secret 无效。": "host.invalidClientCredentials",
}

const SERVER_PREFIX_KEYS: Array<[string, MessageKey]> = [
  ["读取关注动态失败：", "host.followingFailed"],
  ["GitHub 登录失败：", "host.loginFailedPrefix"],
]

/** Map a known host message to the active locale, or return null when unknown. */
export function localizeServerText(message: string | null | undefined, t: TFunction): string | null {
  if (!message) return null
  const exact = SERVER_MESSAGE_KEYS[message]
  if (exact) return t(exact)
  for (const [prefix, key] of SERVER_PREFIX_KEYS) {
    if (message.startsWith(prefix)) return t(key)
  }
  return null
}

/** Show a known server note in the active locale, keeping unknown notes as-is. */
export function formatServerNote(
  message: string | null | undefined,
  t: TFunction,
  fallback: string,
): string {
  if (!message) return fallback
  return localizeServerText(message, t) ?? message
}

/**
 * Turn any thrown value into user-facing copy. Known API error codes and
 * known host messages are translated; unknown host text is kept verbatim so
 * the actual diagnostic is never hidden.
 */
export function formatError(
  error: unknown,
  t: TFunction,
  fallbackKey: MessageKey = "errors.generic",
): string {
  if (error instanceof ApiRequestError) {
    const key = ERROR_CODE_KEYS[error.code]
    if (key) return t(key)
    const httpMatch = /^http_(\d+)$/.exec(error.code)
    if (httpMatch) return t("errors.http", { status: httpMatch[1] })
    const known = localizeServerText(error.message, t)
    if (known) return known
    return error.message || t(fallbackKey)
  }
  if (error instanceof Error) {
    if (!error.message) return t(fallbackKey)
    return localizeServerText(error.message, t) ?? error.message
  }
  if (typeof error === "string" && error) {
    return localizeServerText(error, t) ?? error
  }
  return t(fallbackKey)
}
