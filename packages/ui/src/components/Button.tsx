import { forwardRef, type ButtonHTMLAttributes, type ReactNode } from "react"
import { LoaderCircle } from "lucide-react"
import { cn } from "../cn"

export type ButtonVariant = "primary" | "secondary" | "ghost" | "soft" | "danger"
export type ButtonSize = "sm" | "md"

const variantClass: Record<ButtonVariant, string> = {
  primary: "bg-[var(--accent)] text-[var(--ink-on-accent)] hover:bg-[var(--accent-strong)]",
  secondary:
    "border border-[var(--border-strong)] bg-[var(--bg-surface)] text-[var(--ink-primary)] hover:bg-[var(--bg-subtle)]",
  ghost: "text-[var(--ink-secondary)] hover:bg-[var(--bg-subtle)] hover:text-[var(--ink-primary)]",
  soft: "bg-[var(--accent-soft)] text-[var(--accent)] hover:brightness-95",
  danger: "bg-[var(--status-danger)] text-[var(--ink-on-accent)] hover:brightness-90",
}

const sizeClass: Record<ButtonSize, string> = {
  sm: "h-8 px-2.5 text-[var(--text-sm)]",
  md: "h-9 px-3.5 text-[var(--text-base)]",
}

export interface ButtonProps extends ButtonHTMLAttributes<HTMLButtonElement> {
  variant?: ButtonVariant
  size?: ButtonSize
  loading?: boolean
  leadingIcon?: ReactNode
  trailingIcon?: ReactNode
}

export const Button = forwardRef<HTMLButtonElement, ButtonProps>(function Button(
  {
    variant = "secondary",
    size = "md",
    loading = false,
    leadingIcon,
    trailingIcon,
    disabled,
    className,
    children,
    type = "button",
    ...props
  },
  ref,
) {
  return (
    <button
      ref={ref}
      type={type}
      disabled={disabled || loading}
      aria-busy={loading || undefined}
      className={cn(
        "rc-transition inline-flex shrink-0 items-center justify-center gap-1.5 rounded-[var(--radius-control)] font-medium whitespace-nowrap select-none disabled:pointer-events-none disabled:opacity-50",
        variantClass[variant],
        sizeClass[size],
        className,
      )}
      {...props}
    >
      {loading ? <LoaderCircle aria-hidden className="h-4 w-4 animate-spin" /> : leadingIcon}
      {children}
      {trailingIcon}
    </button>
  )
})

export interface IconButtonProps extends Omit<ButtonHTMLAttributes<HTMLButtonElement>, "aria-label"> {
  label: string
  variant?: "ghost" | "secondary" | "soft"
  size?: "sm" | "md"
}

const iconVariantClass: Record<NonNullable<IconButtonProps["variant"]>, string> = {
  ghost: "text-[var(--ink-secondary)] hover:bg-[var(--bg-subtle)] hover:text-[var(--ink-primary)]",
  secondary:
    "border border-[var(--border-strong)] bg-[var(--bg-surface)] text-[var(--ink-secondary)] hover:bg-[var(--bg-subtle)] hover:text-[var(--ink-primary)]",
  soft: "bg-[var(--accent-soft)] text-[var(--accent)] hover:brightness-95",
}

export const IconButton = forwardRef<HTMLButtonElement, IconButtonProps>(function IconButton(
  { label, variant = "ghost", size = "md", className, children, type = "button", ...props },
  ref,
) {
  return (
    <button
      ref={ref}
      type={type}
      aria-label={label}
      title={label}
      className={cn(
        "rc-transition inline-flex shrink-0 items-center justify-center rounded-[var(--radius-control)] disabled:pointer-events-none disabled:opacity-50",
        size === "sm" ? "h-7 w-7" : "h-9 w-9",
        iconVariantClass[variant],
        className,
      )}
      {...props}
    >
      {children}
    </button>
  )
})
