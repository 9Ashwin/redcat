import {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useMemo,
  useState,
  type ReactNode,
} from "react"
import zhCatalog from "./locales/zh.json"
import enCatalog from "./locales/en.json"
import type { Locale } from "../lib/types"

export type { Locale }

export const DEFAULT_LOCALE: Locale = "zh"

type NestedRecord = { [key: string]: string | NestedRecord }

type FlattenKeys<T, Prefix extends string = ""> = {
  [K in keyof T & string]: T[K] extends string
    ? `${Prefix}${K}`
    : T[K] extends Record<string, unknown>
      ? FlattenKeys<T[K], `${Prefix}${K}.`>
      : never
}[keyof T & string]

/** Every valid message key, derived from the Chinese catalog (the source of truth). */
export type MessageKey = FlattenKeys<typeof zhCatalog>

export type TranslationParams = Record<string, string | number>

export type TFunction = (key: MessageKey, params?: TranslationParams) => string

function flattenCatalog(
  obj: NestedRecord,
  prefix = "",
  out: Record<string, string> = {},
): Record<string, string> {
  for (const [key, value] of Object.entries(obj)) {
    const full = prefix ? `${prefix}.${key}` : key
    if (typeof value === "string") {
      out[full] = value
    } else if (value && typeof value === "object") {
      flattenCatalog(value, full, out)
    }
  }
  return out
}

const MESSAGES: Record<Locale, Record<string, string>> = {
  zh: flattenCatalog(zhCatalog as NestedRecord),
  en: flattenCatalog(enCatalog as NestedRecord),
}

/** Translate a key with locale → English → key fallback and `{name}` interpolation. */
export function translate(locale: Locale, key: MessageKey, params?: TranslationParams): string {
  const raw = MESSAGES[locale][key] ?? MESSAGES.en[key] ?? key
  if (!params) return raw
  return raw.replace(/\{(\w+)\}/g, (match, name: string) =>
    Object.prototype.hasOwnProperty.call(params, name) ? String(params[name]) : match,
  )
}

/**
 * Read the optional `?lang=zh|en` launch override. It is intentionally not
 * persisted in the browser; the host-owned app state is the durable source.
 */
export function getUrlLocale(): Locale | null {
  if (typeof window === "undefined") return null
  try {
    const value = new URLSearchParams(window.location.search).get("lang")
    return value === "zh" || value === "en" ? value : null
  } catch {
    return null
  }
}

interface I18nContextValue {
  locale: Locale
  setLocale: (locale: Locale) => void
  toggleLocale: () => void
  t: TFunction
}

const I18nContext = createContext<I18nContextValue>({
  locale: DEFAULT_LOCALE,
  setLocale: () => {},
  toggleLocale: () => {},
  t: (key, params) => translate(DEFAULT_LOCALE, key, params),
})

export function I18nProvider({ children }: { children: ReactNode }) {
  const [locale, setLocaleState] = useState<Locale>(() => getUrlLocale() ?? DEFAULT_LOCALE)

  useEffect(() => {
    if (typeof document === "undefined") return
    document.documentElement.lang = locale === "en" ? "en" : "zh-CN"
    document.title = translate(locale, "brand.title")
  }, [locale])

  const setLocale = useCallback((next: Locale) => setLocaleState(next), [])

  const toggleLocale = useCallback(() => {
    setLocaleState((current) => (current === "zh" ? "en" : "zh"))
  }, [])

  const t = useCallback<TFunction>((key, params) => translate(locale, key, params), [locale])

  const value = useMemo<I18nContextValue>(
    () => ({ locale, setLocale, toggleLocale, t }),
    [locale, setLocale, toggleLocale, t],
  )

  return <I18nContext.Provider value={value}>{children}</I18nContext.Provider>
}

export function useI18n(): I18nContextValue {
  return useContext(I18nContext)
}
