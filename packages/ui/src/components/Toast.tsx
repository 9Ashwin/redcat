import {
  createContext,
  useCallback,
  useContext,
  useMemo,
  useRef,
  useState,
  type ReactNode,
} from "react"
import { cn } from "../cn"

export type ToastTone = "info" | "success" | "danger"

interface ToastItem {
  id: number
  message: string
  tone: ToastTone
}

interface ToastApi {
  toast: (message: string, options?: { tone?: ToastTone; duration?: number }) => void
}

const ToastContext = createContext<ToastApi | null>(null)

const dotColor: Record<ToastTone, string> = {
  info: "var(--ink-muted)",
  success: "var(--status-success)",
  danger: "var(--status-danger)",
}

export function ToastProvider({ children }: { children: ReactNode }) {
  const [items, setItems] = useState<ToastItem[]>([])
  const seq = useRef(0)

  const toast = useCallback<ToastApi["toast"]>((message, options) => {
    const id = ++seq.current
    setItems((current) => [...current, { id, message, tone: options?.tone ?? "info" }])
    window.setTimeout(() => {
      setItems((current) => current.filter((item) => item.id !== id))
    }, options?.duration ?? 2400)
  }, [])

  const value = useMemo(() => ({ toast }), [toast])

  return (
    <ToastContext.Provider value={value}>
      {children}
      <div
        aria-live="polite"
        aria-atomic="false"
        className="pointer-events-none fixed inset-x-0 bottom-6 z-[100] flex flex-col items-center gap-2 px-4"
      >
        {items.map((item) => (
          <div
            key={item.id}
            role="status"
            className="rc-fade-enter pointer-events-auto flex max-w-[min(92vw,32rem)] items-center gap-2 rounded-[var(--radius-control)] border border-[var(--border-subtle)] bg-[var(--bg-elevated)] px-3 py-2 text-[var(--text-sm)] text-[var(--ink-primary)] shadow-[var(--shadow-panel)]"
          >
            <span
              aria-hidden
              className={cn("h-1.5 w-1.5 shrink-0 rounded-full")}
              style={{ background: dotColor[item.tone] }}
            />
            {item.message}
          </div>
        ))}
      </div>
    </ToastContext.Provider>
  )
}

export function useToast(): ToastApi {
  const value = useContext(ToastContext)
  if (!value) throw new Error("useToast must be used inside <ToastProvider>")
  return value
}
