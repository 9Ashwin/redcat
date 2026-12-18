import type { ReactNode } from "react"
import { cn } from "../cn"

export interface FeedMasonryProps {
  children: ReactNode
  className?: string
  "aria-label"?: string
}

/** CSS-columns masonry: one column on phones, 2/3/4 from lg/xl/2xl. */
export function FeedMasonry({ children, className, "aria-label": ariaLabel }: FeedMasonryProps) {
  return (
    <div
      role="feed"
      aria-label={ariaLabel ?? "信息流"}
      className={cn(
        "columns-1 gap-[var(--feed-gap)] lg:columns-2 xl:columns-3 2xl:columns-4",
        className,
      )}
    >
      {children}
    </div>
  )
}

export function FeedMasonryItem({
  children,
  index,
  className,
}: {
  children: ReactNode
  index?: number
  className?: string
}) {
  return (
    <div
      data-feed-item
      data-feed-item-index={index}
      className={cn("mb-[var(--feed-gap)] break-inside-avoid", className)}
    >
      {children}
    </div>
  )
}
