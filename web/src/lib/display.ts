import type { MessageKey, TFunction } from "../i18n"

// These values mirror labels emitted by the host (discovery cards, following
// reasons, and heuristic digest notes). They are data contracts, so matching
// literals stay here while the displayed text comes from the locale catalog.
const CATEGORY_LABEL_KEYS: Record<string, MessageKey> = {
  "AI": "categories.ai",
  "效率": "categories.productivity",
  "桌面": "categories.desktop",
  "前端": "categories.frontend",
  "后端": "categories.backend",
  "自托管": "categories.selfHosted",
  "工具": "categories.tools",
  "其他": "categories.other",
  "开源": "categories.openSource",
}

export function categoryLabel(category: string | undefined | null, t: TFunction): string {
  if (!category) return ""
  const key = CATEGORY_LABEL_KEYS[category]
  return key ? t(key) : category
}

export function cardCategoryLabel(category: string | undefined | null, t: TFunction): string {
  return categoryLabel(category, t) || t("categories.openSource")
}

const CARD_REASON_RE = /^(.+?) (Star 了它|发布了新版本|新建了仓库)$/

export function cardReasonLabel(reason: string | undefined | null, t: TFunction): string {
  if (!reason) return ""
  const match = CARD_REASON_RE.exec(reason)
  if (!match) return reason
  const actor = match[1] === "你关注的人" ? t("reasons.someoneYouFollow") : match[1]
  switch (match[2]) {
    case "Star 了它":
      return t("reasons.starred", { actor })
    case "发布了新版本":
      return t("reasons.released", { actor })
    default:
      return t("reasons.createdRepo", { actor })
  }
}

const LANGUAGE_CATEGORY_RE = /^语言 (.+?) · 分类 (.+)$/
const STARS_PER_DAY_RE = /^约 \+(\d+) Star\/天 · (.+)$/

export function digestReasonLabel(reason: string | undefined | null, t: TFunction): string {
  if (!reason) return ""
  const languageCategory = LANGUAGE_CATEGORY_RE.exec(reason)
  if (languageCategory) {
    return t("reasons.languageCategory", {
      language: languageCategory[1] === "未标注" ? t("time.languageUnknown") : languageCategory[1],
      category: categoryLabel(languageCategory[2], t),
    })
  }
  const starsPerDay = STARS_PER_DAY_RE.exec(reason)
  if (starsPerDay) {
    return t("reasons.starsPerDay", { count: starsPerDay[1], language: starsPerDay[2] })
  }
  return reason
}
