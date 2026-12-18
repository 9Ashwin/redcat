import type { ReactNode } from "react"
import { cn } from "../cn"

export interface FeedMasonryProps {
  children: ReactNode
  className?: string
  "aria-label"?: string
}

/** CSS-columns masonry: 1/2/3/4 columns from phones to desktop. */
export function FeedMasonry({ children, className, "aria-label": ariaLabel }: FeedMasonryProps) {
  return (
    <div
      role="feed"
      aria-label={ariaLabel ?? "信息流"}
      className={cn(
        "columns-1 gap-[var(--feed-gap)] sm:columns-2 lg:columns-3 xl:columns-4",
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
