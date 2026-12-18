import type { ReactNode } from "react"

interface DigestMarkdownProps {
  content: string
  onOpenUrl: (url: string) => void
}

const SAFE_LINK = /^https?:\/\//i
const INLINE = /(\*\*[^*]+\*\*|\[[^\]]+\]\((?:https?:\/\/)[^)]+\)|`[^`]+`)/g

function renderInline(text: string, onOpenUrl: (url: string) => void, keyPrefix: string): ReactNode[] {
  const nodes: ReactNode[] = []
  const parts = text.split(INLINE)
  parts.forEach((part, index) => {
    if (!part) return
    const key = `${keyPrefix}-${index}`
    if (part.startsWith("**") && part.endsWith("**") && part.length > 4) {
      nodes.push(<strong key={key} className="font-semibold text-[var(--ink-primary)]">{part.slice(2, -2)}</strong>)
      return
    }
    if (part.startsWith("`") && part.endsWith("`") && part.length > 2) {
      nodes.push(
        <code key={key} className="rounded bg-[var(--bg-subtle)] px-1 py-0.5 font-mono text-[0.92em] text-[var(--ink-secondary)]">
          {part.slice(1, -1)}
        </code>,
      )
      return
    }
    const link = part.match(/^\[([^\]]+)\]\(([^)]+)\)$/)
    if (link && SAFE_LINK.test(link[2])) {
      nodes.push(
        <a
          key={key}
          href={link[2]}
          rel="noreferrer"
          onClick={(event) => {
            event.preventDefault()
            onOpenUrl(link[2])
          }}
          className="font-medium text-[var(--link)] hover:underline"
        >
          {link[1]}
        </a>,
      )
      return
    }
    nodes.push(part)
  })
  return nodes
}

function splitTableRow(line: string): string[] {
  return line
    .trim()
    .replace(/^\|/, "")
    .replace(/\|$/, "")
    .split(/(?<!\\)\|/)
    .map((cell) => cell.replace(/\\\|/g, "|").trim())
}

function isTableSeparator(line: string): boolean {
  return /^\|?\s*:?-{2,}:?\s*(\|\s*:?-{2,}:?\s*)*\|?$/.test(line.trim())
}

/** Safe Markdown renderer for digest "raw" view: builds React nodes only. */
export function DigestMarkdown({ content, onOpenUrl }: DigestMarkdownProps) {
  const lines = content.replace(/\r\n/g, "\n").split("\n")
  const blocks: ReactNode[] = []
  let i = 0
  let blockKey = 0

  while (i < lines.length) {
    const line = lines[i]
    const trimmed = line.trim()
    if (!trimmed) {
      i++
      continue
    }
    if (trimmed.startsWith("```")) {
      const code: string[] = []
      i++
      while (i < lines.length && !lines[i].trim().startsWith("```")) {
        code.push(lines[i])
        i++
      }
      i++
      blocks.push(
        <pre key={blockKey++} className="overflow-x-auto rounded-[var(--radius-control)] bg-[var(--bg-subtle)] p-3 font-mono text-[12px] leading-relaxed text-[var(--ink-secondary)]">
          {code.join("\n")}
        </pre>,
      )
      continue
    }
    if (trimmed.startsWith("### ")) {
      blocks.push(
        <h3 key={blockKey++} className="mt-4 text-[15px] font-semibold text-[var(--ink-primary)]">
          {renderInline(trimmed.slice(4), onOpenUrl, `h3-${blockKey}`)}
        </h3>,
      )
      i++
      continue
    }
    if (trimmed.startsWith("## ")) {
      blocks.push(
        <h2 key={blockKey++} className="mt-6 border-b border-[var(--border-subtle)] pb-2 text-[18px] font-semibold tracking-[-0.01em] text-[var(--ink-primary)]">
          {renderInline(trimmed.slice(3), onOpenUrl, `h2-${blockKey}`)}
        </h2>,
      )
      i++
      continue
    }
    if (trimmed.startsWith("# ")) {
      blocks.push(
        <h1 key={blockKey++} className="text-[24px] font-semibold tracking-[-0.02em] text-[var(--ink-primary)]">
          {renderInline(trimmed.slice(2), onOpenUrl, `h1-${blockKey}`)}
        </h1>,
      )
      i++
      continue
    }
    if (trimmed.startsWith("> ")) {
      const quote: string[] = []
      while (i < lines.length && lines[i].trim().startsWith("> ")) {
        quote.push(lines[i].trim().slice(2))
        i++
      }
      blocks.push(
        <blockquote key={blockKey++} className="rounded-[var(--radius-control)] border-l-2 border-[var(--accent)] bg-[var(--bg-subtle)] px-3.5 py-2.5 text-[13px] leading-relaxed text-[var(--ink-secondary)]">
          {renderInline(quote.join(" "), onOpenUrl, `quote-${blockKey}`)}
        </blockquote>,
      )
      continue
    }
    if (trimmed.startsWith("|") && i + 1 < lines.length && isTableSeparator(lines[i + 1])) {
      const header = splitTableRow(trimmed)
      i += 2
      const rows: string[][] = []
      while (i < lines.length && lines[i].trim().startsWith("|")) {
        rows.push(splitTableRow(lines[i]))
        i++
      }
      blocks.push(
        <div key={blockKey++} className="overflow-x-auto rounded-[var(--radius-control)] border border-[var(--border-subtle)]">
          <table className="w-full border-collapse text-left text-[12.5px]">
            <thead className="bg-[var(--bg-subtle)] text-[var(--ink-secondary)]">
              <tr>
                {header.map((cell, index) => (
                  <th key={index} className="px-3 py-2 font-medium">
                    {renderInline(cell, onOpenUrl, `th-${blockKey}-${index}`)}
                  </th>
                ))}
              </tr>
            </thead>
            <tbody>
              {rows.map((row, rowIndex) => (
                <tr key={rowIndex} className="border-t border-[var(--border-subtle)] align-top">
                  {row.map((cell, cellIndex) => (
                    <td key={cellIndex} className="px-3 py-2 leading-relaxed text-[var(--ink-secondary)]">
                      {renderInline(cell, onOpenUrl, `td-${blockKey}-${rowIndex}-${cellIndex}`)}
                    </td>
                  ))}
                </tr>
              ))}
            </tbody>
          </table>
        </div>,
      )
      continue
    }
    if (/^\d+\.\s+/.test(trimmed)) {
      const items: string[] = []
      while (i < lines.length && /^\d+\.\s+/.test(lines[i].trim())) {
        items.push(lines[i].trim().replace(/^\d+\.\s+/, ""))
        i++
      }
      blocks.push(
        <ol key={blockKey++} className="space-y-2">
          {items.map((item, index) => (
            <li key={index} className="flex gap-2 text-[13.5px] leading-relaxed text-[var(--ink-secondary)]">
              <span className="rc-tabular shrink-0 font-mono text-[12px] text-[var(--ink-muted)]">{index + 1}.</span>
              <span>{renderInline(item, onOpenUrl, `ol-${blockKey}-${index}`)}</span>
            </li>
          ))}
        </ol>,
      )
      continue
    }
    if (trimmed.startsWith("- ")) {
      const items: string[] = []
      while (i < lines.length && lines[i].trim().startsWith("- ")) {
        items.push(lines[i].trim().slice(2))
        i++
      }
      blocks.push(
        <ul key={blockKey++} className="space-y-1.5">
          {items.map((item, index) => (
            <li key={index} className="flex gap-2 text-[13px] leading-relaxed text-[var(--ink-secondary)]">
              <span aria-hidden="true" className="mt-[7px] h-1.5 w-1.5 shrink-0 rounded-full bg-[var(--border-strong)]" />
              <span>{renderInline(item, onOpenUrl, `ul-${blockKey}-${index}`)}</span>
            </li>
          ))}
        </ul>,
      )
      continue
    }
    const paragraph: string[] = [trimmed]
    i++
    while (i < lines.length) {
      const next = lines[i].trim()
      if (
        !next ||
        /^(#{1,3}\s|>\s|\||\d+\.\s|-\s|```)/.test(next)
      ) {
        break
      }
      paragraph.push(next)
      i++
    }
    blocks.push(
      <p key={blockKey++} className="text-[13.5px] leading-[1.75] text-[var(--ink-secondary)]">
        {renderInline(paragraph.join(" "), onOpenUrl, `p-${blockKey}`)}
      </p>,
    )
  }

  return <div className="space-y-3.5">{blocks}</div>
}
