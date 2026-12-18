import { useMemo, useState } from "react"
import { BrainCircuit, ExternalLink, Flame, Heart, Layers, Link2, RefreshCw } from "lucide-react"
import { Button, cn } from "@redcat/ui"
import { formatDateTime, formatNumber } from "../lib/format"
import type { DailyDigest, DigestGroup, DigestProject, DigestSignal, DigestSourceLink } from "../lib/types"
import { useI18n, type TFunction } from "../i18n"

interface DigestBriefProps {
  digest: DailyDigest
  query: string
  isToday: boolean
  running: boolean
  starredRepos?: Record<string, boolean>
  starringRepos?: Record<string, boolean>
  onToggleStar?: (repo: string) => void
  onOpenUrl: (url: string) => void
  onOpenSettings: () => void
  onRegenerate: () => void
  onBackToToday: () => void
}

type SourceId = "all" | "github" | "hn" | "arxiv" | "blog" | "other"

const SOURCE_FILTERS: SourceId[] = ["all", "github", "hn", "arxiv", "blog", "other"]

function sourceKind(project: DigestProject): Exclude<SourceId, "all"> {
  const kind = (project.kind ?? "").toLowerCase()
  if (kind === "github" || kind === "hn" || kind === "arxiv" || kind === "blog") return kind
  const haystack = `${project.source} ${project.url}`.toLowerCase()
  if (haystack.includes("github")) return "github"
  if (haystack.includes("hacker news") || haystack.includes("ycombinator")) return "hn"
  if (haystack.includes("arxiv") || haystack.includes("huggingface.co/papers") || haystack.includes("hf daily papers")) return "arxiv"
  if (haystack.includes("blog") || haystack.includes("openai") || haystack.includes("latent") || haystack.includes("simon willison")) return "blog"
  return "other"
}

function kindWhenGrouped(source: string, url?: string): Exclude<SourceId, "all"> {
  return sourceKind({ name: source, url: url ?? "", source, summary: "" })
}

function matches(query: string, ...values: Array<string | undefined | null>): boolean {
  const needle = query.trim().toLowerCase()
  if (!needle) return true
  return values.some((value) => (value ?? "").toLowerCase().includes(needle))
}

function sourceLabel(kind: Exclude<SourceId, "all">, t: TFunction): string {
  switch (kind) {
    case "github":
      return t("digest.sourceGithub")
    case "hn":
      return t("digest.sourceHn")
    case "arxiv":
      return t("digest.sourceArxiv")
    case "blog":
      return t("digest.sourceBlog")
    default:
      return t("digest.sourceOther")
  }
}

function sourceDotClass(kind: Exclude<SourceId, "all">): string {
  switch (kind) {
    case "hn":
      return "bg-[var(--status-warning)]"
    case "arxiv":
      return "bg-[var(--link)]"
    case "blog":
      return "bg-[var(--status-success)]"
    case "github":
      return "bg-[var(--ink-muted)]"
    default:
      return "bg-[var(--border-strong)]"
  }
}

function engineLabel(engine: string, t: TFunction): string {
  switch (engine) {
    case "claude":
      return "Claude Code"
    case "codex":
      return "Codex CLI"
    case "opencode":
      return "OpenCode"
    case "agy":
      return "Antigravity (agy)"
    case "api":
      return t("digest.engineApi")
    default:
      return t("digest.engineHeuristic")
  }
}

function filterSignals(signals: DigestSignal[], query: string): DigestSignal[] {
  return signals.filter((signal) => matches(query, signal.lead, signal.body, signal.takeaway))
}

function filterProjects(projects: DigestProject[], query: string, sourceFilter: SourceId): DigestProject[] {
  return projects.filter((project) => {
    if (sourceFilter !== "all" && sourceKind(project) !== sourceFilter) return false
    return matches(query, project.name, project.source, project.heat, project.summary, project.repo)
  })
}

function filterGroups(groups: DigestGroup[], query: string): DigestGroup[] {
  if (!query.trim()) return groups
  const needle = query.trim().toLowerCase()
  return groups
    .map((group) => {
      if (group.title.toLowerCase().includes(needle)) return group
      return { ...group, items: group.items.filter((item) => matches(query, item.name, item.meta, item.summary, item.takeaway)) }
    })
    .filter((group) => group.items.length > 0)
}

function filterSources(sources: DigestSourceLink[], query: string): DigestSourceLink[] {
  return sources.filter((source) => matches(query, source.title, source.source, source.meta, source.url))
}

export function DigestBrief({
  digest,
  query,
  isToday,
  running,
  starredRepos = {},
  starringRepos = {},
  onToggleStar,
  onOpenUrl,
  onOpenSettings,
  onRegenerate,
  onBackToToday,
}: DigestBriefProps) {
  const { locale, t } = useI18n()
  const [sourceFilter, setSourceFilter] = useState<SourceId>("all")

  const signals = useMemo(() => filterSignals(digest.signals ?? [], query), [digest.signals, query])
  const queryProjects = useMemo(() => filterProjects(digest.projects ?? [], query, "all"), [digest.projects, query])
  const projects = useMemo(() => filterProjects(digest.projects ?? [], query, sourceFilter), [digest.projects, query, sourceFilter])
  const groups = useMemo(() => filterGroups(digest.groups ?? [], query), [digest.groups, query])
  const sources = useMemo(() => filterSources(digest.sources ?? [], query), [digest.sources, query])
  const sourceCounts = useMemo(() => {
    const counts: Record<Exclude<SourceId, "all">, number> = { github: 0, hn: 0, arxiv: 0, blog: 0, other: 0 }
    for (const project of queryProjects) counts[sourceKind(project)]++
    return counts
  }, [queryProjects])
  const engine = engineLabel(digest.engine, t)
  const hasDynamics = (digest.groups?.length ?? 0) > 0 || (digest.projects?.length ?? 0) > 0

  return (
    <article className="overflow-hidden rounded-[var(--radius-card)] border border-[var(--border-subtle)] bg-[var(--bg-surface)] shadow-[var(--shadow-card)]">
      <header className="border-b border-[var(--border-subtle)] px-6 py-6 md:px-8 md:py-7">
        <div className="flex flex-wrap items-center gap-2 text-[11.5px] text-[var(--ink-muted)]">
          <span className="rounded-full bg-[var(--accent-soft)] px-2.5 py-0.5 font-medium text-[var(--accent)]">{engine}</span>
          <span className="rc-tabular">{digest.date}</span>
          <span>·</span>
          <span>{t("digest.generatedAt", { time: formatDateTime(digest.generatedAt, locale) })}</span>
          {digest.sourceCount ? (
            <>
              <span>·</span>
              <span>{t("digest.sourceCount", { count: digest.sourceCount })}</span>
            </>
          ) : null}
          {digest.model ? <span className="font-mono">· {digest.model}</span> : null}
          {digest.cached ? <span>{t("digest.archived")}</span> : null}
          {digest.degraded ? (
            <span className="rounded-full border border-[var(--border-strong)] px-2 py-0.5 text-[10.5px] font-medium text-[var(--ink-secondary)]">
              {t("digest.degradedBadge")}
            </span>
          ) : null}
        </div>
        <h1 className="mt-3 text-[26px] leading-[1.3] font-semibold tracking-[-0.025em] text-[var(--ink-primary)] md:text-[30px]">
          {digest.title}
        </h1>
        <p className="mt-3 text-[15px] leading-[1.75] text-[var(--ink-secondary)]">{digest.summary}</p>
        {digest.tags && digest.tags.length > 0 ? (
          <div className="mt-4 flex flex-wrap gap-x-2 gap-y-1 text-[13px] text-[var(--link)]">
            {digest.tags.map((tag) => (
              <span key={tag}>#{tag}</span>
            ))}
          </div>
        ) : null}
        {digest.engine === "heuristic" ? (
          <div className="mt-4 flex flex-wrap items-center justify-between gap-2 rounded-[var(--radius-control)] bg-[var(--bg-subtle)] px-3.5 py-2.5 text-[12px] text-[var(--ink-muted)]">
            <span>{digest.degradedReason ? t("digest.heuristicFailedNote", { reason: digest.degradedReason }) : t("digest.heuristicNote")}</span>
            <span className="flex shrink-0 items-center gap-3">
              {isToday ? (
                <button
                  type="button"
                  onClick={onRegenerate}
                  disabled={running}
                  className="text-[var(--link)] hover:underline disabled:opacity-60"
                >
                  {t("digest.regenerate")}
                </button>
              ) : null}
              <button type="button" onClick={onOpenSettings} className="text-[var(--link)] hover:underline">
                {t("digest.configure")}
              </button>
            </span>
          </div>
        ) : null}
        {digest.warnings && digest.warnings.length > 0 ? (
          <details className="mt-3 rounded-[var(--radius-control)] border border-[var(--border-subtle)] px-3.5 py-2 text-[11.5px] text-[var(--ink-muted)]">
            <summary className="cursor-pointer select-none font-medium text-[var(--ink-secondary)]">
              {t("digest.warningsTitle")} · {digest.warnings.length}
            </summary>
            <ul className="mt-1.5 space-y-1">
              {digest.warnings.map((warning, index) => (
                <li key={index} className="break-words">· {warning}</li>
              ))}
            </ul>
          </details>
        ) : null}
      </header>

      <div className="space-y-7 px-6 py-6 md:px-8 md:py-7">
        <section>
          <div className="mb-3 flex items-center gap-2">
            <Flame aria-hidden="true" className="h-4 w-4 text-[var(--ink-muted)]" strokeWidth={1.75} />
            <h2 className="text-[14px] font-semibold text-[var(--ink-primary)]">{t("digest.signalsTitle")}</h2>
            <span className="text-[11.5px] text-[var(--ink-muted)]">{t("digest.signalsSubtitle")}</span>
          </div>
          {signals.length === 0 ? (
            <p className="rounded-[var(--radius-control)] border border-dashed border-[var(--border-strong)] px-4 py-5 text-center text-[12px] text-[var(--ink-muted)]">
              {t("digest.signalsEmpty")}
            </p>
          ) : (
            <ol className="divide-y divide-[var(--border-subtle)] overflow-hidden rounded-[var(--radius-control)] border border-[var(--border-subtle)]">
              {signals.map((signal, index) => (
                <li key={index} className="flex items-start gap-3 px-4 py-3.5">
                  <span className="rc-tabular mt-0.5 w-5 shrink-0 font-mono text-[12px] font-medium text-[var(--ink-muted)]">
                    {index + 1}.
                  </span>
                  <div className="min-w-0 flex-1 space-y-2">
                    <p className="text-[13.5px] leading-relaxed text-[var(--ink-secondary)]">
                      {signal.lead ? <strong className="font-semibold text-[var(--ink-primary)]">{signal.lead} </strong> : null}
                      {signal.body}
                    </p>
                    {signal.takeaway ? (
                      <div className="rounded-[var(--radius-control)] border-l-2 border-[var(--border-strong)] bg-[var(--bg-subtle)] px-3 py-1.5 text-[12px] leading-relaxed text-[var(--ink-secondary)]">
                        <span className="font-medium text-[var(--ink-primary)]">{t("digest.takeawayLabel")}</span>
                        {signal.takeaway}
                      </div>
                    ) : null}
                  </div>
                </li>
              ))}
            </ol>
          )}
        </section>

        <section>
          <div className="mb-3 flex flex-wrap items-center gap-2">
            <Layers aria-hidden="true" className="h-4 w-4 text-[var(--ink-muted)]" strokeWidth={1.75} />
            <h2 className="text-[14px] font-semibold text-[var(--ink-primary)]">{t("digest.projectsTitle")}</h2>
            <div role="group" aria-label={t("digest.sourceFilterAria")} className="ml-auto flex flex-wrap items-center gap-1.5">
              {SOURCE_FILTERS.filter((id) => id === "all" || sourceCounts[id] > 0).map((id) => (
                <button
                  key={id}
                  type="button"
                  aria-pressed={sourceFilter === id}
                  onClick={() => setSourceFilter(id)}
                  className={cn(
                    "rc-transition rounded-full border px-2.5 py-0.5 text-[11px] font-medium",
                    sourceFilter === id
                      ? "border-[var(--accent)] bg-[var(--accent-soft)] text-[var(--accent)]"
                      : "border-[var(--border-subtle)] text-[var(--ink-muted)] hover:border-[var(--border-strong)] hover:text-[var(--ink-primary)]",
                  )}
                >
                  {id === "all" ? t("digest.sourceAll") : sourceLabel(id, t)} · {id === "all" ? queryProjects.length : sourceCounts[id]}
                </button>
              ))}
            </div>
          </div>
          {projects.length === 0 ? (
            <p className="rounded-[var(--radius-control)] border border-dashed border-[var(--border-strong)] px-4 py-5 text-center text-[12px] text-[var(--ink-muted)]">
              {t("digest.projectsEmpty")}
            </p>
          ) : (
            <div className="grid gap-3 md:grid-cols-2">
              {projects.map((project) => {
                const kind = sourceKind(project)
                const starred = Boolean(project.repo && starredRepos[project.repo])
                const starring = Boolean(project.repo && starringRepos[project.repo])
                return (
                  <article
                    key={`${project.name}-${project.url}`}
                    className="group flex min-w-0 flex-col rounded-[var(--radius-control)] border border-[var(--border-subtle)] bg-[var(--bg-surface)] p-3.5 transition-colors hover:border-[var(--border-strong)]"
                  >
                    <div className="flex items-center gap-1.5 text-[11px] text-[var(--ink-muted)]">
                      <span aria-hidden="true" className={cn("h-1.5 w-1.5 shrink-0 rounded-full", sourceDotClass(kind))} />
                      <span className="font-medium text-[var(--ink-secondary)]">{project.source}</span>
                      {project.heat ? (
                        <>
                          <span>·</span>
                          <span className="font-mono truncate">{project.heat}</span>
                        </>
                      ) : null}
                    </div>
                    <h3 className="mt-1.5 text-[14px] leading-snug font-semibold text-[var(--ink-primary)]">
                      <button
                        type="button"
                        onClick={() => onOpenUrl(project.url)}
                        aria-label={t("digest.openLinkAria", { title: project.name })}
                        className="inline-flex items-start gap-1 text-left hover:text-[var(--link)] hover:underline"
                      >
                        <span>{project.name}</span>
                        <ExternalLink aria-hidden="true" className="mt-0.5 h-3 w-3 shrink-0 opacity-60" strokeWidth={1.75} />
                      </button>
                    </h3>
                    <p className="mt-1.5 text-[12.5px] leading-relaxed text-[var(--ink-secondary)]">{project.summary}</p>
                    <div className="mt-auto flex items-center justify-between gap-2 pt-3">
                      {project.repo && onToggleStar ? (
                        <button
                          type="button"
                          aria-pressed={starred}
                          aria-label={starred ? t("card.unstar", { repo: project.repo }) : t("card.star", { repo: project.repo })}
                          title={starred ? t("card.starredTitle") : t("card.starTitle")}
                          disabled={starring}
                          onClick={() => onToggleStar(project.repo!)}
                          className="rc-transition rc-tabular inline-flex min-w-0 items-center gap-1.5 rounded-full text-[11.5px] text-[var(--ink-muted)] hover:text-[var(--ink-primary)] disabled:opacity-60"
                        >
                          <Heart
                            aria-hidden="true"
                            className={cn("h-3.5 w-3.5 shrink-0", starred && "fill-[var(--accent)] text-[var(--accent)]")}
                            strokeWidth={1.75}
                          />
                          {formatNumber(project.stars ?? 0, locale)}
                          <span className="truncate font-mono">· {project.repo}</span>
                        </button>
                      ) : (
                        <span className="text-[11px] text-[var(--ink-muted)]">{sourceLabel(kind, t)}</span>
                      )}
                      <button
                        type="button"
                        onClick={() => onOpenUrl(project.url)}
                        aria-label={t("digest.openLinkAria", { title: project.name })}
                        className="rc-transition inline-flex h-7 w-7 shrink-0 items-center justify-center rounded-full text-[var(--ink-secondary)] hover:bg-[var(--bg-subtle)] hover:text-[var(--ink-primary)]"
                      >
                        <ExternalLink aria-hidden="true" className="h-3.5 w-3.5" strokeWidth={1.75} />
                      </button>
                    </div>
                  </article>
                )
              })}
            </div>
          )}
        </section>

        <section>
          <div className="mb-3 flex items-center gap-2">
            <BrainCircuit aria-hidden="true" className="h-4 w-4 text-[var(--ink-muted)]" strokeWidth={1.75} />
            <h2 className="text-[14px] font-semibold text-[var(--ink-primary)]">{t("digest.groupsTitle")}</h2>
          </div>
          {groups.length === 0 && hasDynamics ? (
            <p className="rounded-[var(--radius-control)] border border-dashed border-[var(--border-strong)] px-4 py-5 text-center text-[12px] text-[var(--ink-muted)]">
              {t("digest.groupsEmpty")}
            </p>
          ) : (
            <div className="space-y-3">
              {groups.map((group) => (
                <div key={group.title} className="overflow-hidden rounded-[var(--radius-control)] border border-[var(--border-subtle)]">
                  <div className="border-b border-[var(--border-subtle)] bg-[var(--bg-subtle)] px-4 py-2 text-[12px] font-semibold text-[var(--ink-secondary)]">
                    {group.title} · {group.items.length}
                  </div>
                  <ul className="divide-y divide-[var(--border-subtle)]">
                    {group.items.map((item, index) => (
                      <li key={`${group.title}-${item.name}-${index}`} className="space-y-1 px-4 py-2.5">
                        <div className="flex flex-wrap items-baseline gap-2">
                          {item.name ? (
                            item.url ? (
                              <button
                                type="button"
                                onClick={() => onOpenUrl(item.url!)}
                                aria-label={t("digest.openLinkAria", { title: item.name })}
                                className="inline-flex items-center gap-1 text-left text-[13px] font-semibold text-[var(--ink-primary)] hover:text-[var(--link)] hover:underline"
                              >
                                <span>{item.name}</span>
                                <ExternalLink aria-hidden="true" className="h-3 w-3 shrink-0 opacity-60" strokeWidth={1.75} />
                              </button>
                            ) : (
                              <span className="text-[13px] font-semibold text-[var(--ink-primary)]">{item.name}</span>
                            )
                          ) : null}
                          {item.meta ? <span className="font-mono text-[11px] text-[var(--ink-muted)]">{item.meta}</span> : null}
                        </div>
                        {item.summary ? (
                          <p className="text-[12.5px] leading-relaxed text-[var(--ink-secondary)]">{item.summary}</p>
                        ) : null}
                        {item.takeaway ? (
                          <p className="text-[11.5px] leading-relaxed text-[var(--ink-muted)]">
                            {t("digest.takeawayLabel")}{item.takeaway}
                          </p>
                        ) : null}
                      </li>
                    ))}
                  </ul>
                </div>
              ))}
            </div>
          )}
        </section>

        <section>
          <div className="mb-3 flex items-center gap-2">
            <Link2 aria-hidden="true" className="h-4 w-4 text-[var(--ink-muted)]" strokeWidth={1.75} />
            <h2 className="text-[14px] font-semibold text-[var(--ink-primary)]">{t("digest.sourcesTitle")}</h2>
            <span className="rc-tabular text-[11.5px] text-[var(--ink-muted)]">{sources.length}</span>
          </div>
          {sources.length === 0 ? (
            <p className="rounded-[var(--radius-control)] border border-dashed border-[var(--border-strong)] px-4 py-5 text-center text-[12px] text-[var(--ink-muted)]">
              {t("digest.sourcesEmpty")}
            </p>
          ) : (
            <ul className="divide-y divide-[var(--border-subtle)] overflow-hidden rounded-[var(--radius-control)] border border-[var(--border-subtle)]">
              {sources.map((source, index) => (
                <li key={`${source.url}-${index}`} className="flex items-baseline gap-2 px-3.5 py-2.5 text-[12.5px]">
                  <span aria-hidden="true" className={cn("mt-1.5 h-1.5 w-1.5 shrink-0 rounded-full", sourceDotClass(kindWhenGrouped(source.source, source.url)))} />
                  <div className="min-w-0 flex-1">
                    <button
                      type="button"
                      onClick={() => onOpenUrl(source.url)}
                      aria-label={t("digest.openLinkAria", { title: source.title })}
                      className="inline-flex max-w-full items-start gap-1 text-left font-medium text-[var(--ink-secondary)] hover:text-[var(--link)] hover:underline"
                    >
                      <span className="truncate">{source.title}</span>
                      <ExternalLink aria-hidden="true" className="mt-0.5 h-3 w-3 shrink-0 opacity-60" strokeWidth={1.75} />
                    </button>
                    <div className="mt-0.5 flex flex-wrap gap-x-1.5 text-[11px] text-[var(--ink-muted)]">
                      <span>{source.source}</span>
                      {source.meta ? <span className="font-mono">· {source.meta}</span> : null}
                    </div>
                  </div>
                </li>
              ))}
            </ul>
          )}
        </section>

        <footer className="flex flex-wrap items-center justify-between gap-3 border-t border-[var(--border-subtle)] pt-4">
          <p className="text-[11px] leading-relaxed text-[var(--ink-muted)]">{t("digest.footer", { engine })}</p>
          {isToday ? (
            <Button
              size="sm"
              variant="secondary"
              leadingIcon={<RefreshCw aria-hidden="true" className="h-3.5 w-3.5" />}
              disabled={running}
              onClick={onRegenerate}
              className="rounded-full"
            >
              {t("digest.regenerate")}
            </Button>
          ) : (
            <Button size="sm" variant="ghost" onClick={onBackToToday}>
              {t("digest.backToToday")}
            </Button>
          )}
        </footer>
      </div>
    </article>
  )
}
